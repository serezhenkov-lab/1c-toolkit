package main

import (
	"bytes"
	"reflect"
	"testing"
	"time"
)

func TestQueryTableDVC(t *testing.T) {
	h := testDVCHub(t)
	m := testHello()
	w := localDVC(t, h)
	gen := boundDVC(t, h, w, m, nil)
	readyDVC(t, h, w, gen)
	r := h.routes[m.Channel]
	for _, name := range []string{"execute_code", "get_metadata"} {
		for _, format := range []string{"table", "auto"} {
			args := object{"result_format": format}
			if v := r.invoke(t.Context(), name, args); v["dispatched"] != false {
				t.Fatal(v)
			}
			if v, err := h.index[name].execute(t.Context(), nil, nil, args); err != nil || v["dispatched"] != false {
				t.Fatal(v, err)
			}
		}
	}
	const query = "ВЫБРАТЬ 42 КАК Ответ"
	args := func() object { return object{"query": query, "request_id": "read-table"} }
	for _, format := range []any{nil, "json", "TABLE", 1, true, object{}, []any{}} {
		a := args()
		a["result_format"] = format
		if v := r.invoke(t.Context(), "execute_query", a); v["error"] != "invalid_params" || v["dispatched"] != false {
			t.Fatal(v)
		}
	}
	dispatchCount(t, h.j, "SELECT count(*) FROM operations", 0)
	done := make(chan object, 1)
	a := args()
	a["result_format"] = "auto"
	go func() { done <- r.invoke(t.Context(), "execute_query", a) }()
	req := receiveDVC(t, w, dRequest)
	params := req["job"].(object)["params"].(object)
	if _, ok := params["result_format"]; ok {
		t.Fatal("presentation sent to EPF")
	}
	wantFP := digest(queryJSON(t, object{"tool": "execute_query", "params": params}))
	if req["fp"] != wantFP {
		t.Fatal("wrong execution fingerprint", req["fp"])
	}
	body := queryTableSample(4, 1)
	body["id"], body["truncated"] = req["operation_id"], true
	rawBody := queryJSON(t, body)
	resp := keyDVC(req)
	resp["generation"], resp["body"], resp["digest"] = gen, body, digest(rawBody)
	sendDVC(t, w, dResult, resp)
	ack := receiveDVC(t, w, dAck)
	if ack["digest"] != resp["digest"] || ack["operation_id"] != req["operation_id"] || ack["generation"] != gen {
		t.Fatal("wrong receipt acknowledgement", ack)
	}
	readyDVC(t, h, w, gen)
	var auto object
	select {
	case auto = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("no reply")
	}
	delete(body, "id")
	if !bytes.Equal(queryJSON(t, auto), queryJSON(t, checkQueryRoundTrip(t, body))) {
		t.Fatal("first auto result differs from the table built from the executor reply", auto)
	}
	raw := r.invoke(t.Context(), "execute_query", args())
	if raw["result_format"] != nil || !reflect.DeepEqual(raw["data"], body["data"]) || raw["truncated"] != true {
		t.Fatal(raw)
	}
	rawTable := queryJSON(t, checkQueryRoundTrip(t, raw))
	a["result_format"] = "table"
	if got := r.invoke(t.Context(), "execute_query", a); !bytes.Equal(queryJSON(t, got), rawTable) {
		t.Fatal("table replay changed", got)
	}
	a["result_format"] = "auto"
	if got := r.invoke(t.Context(), "execute_query", a); !bytes.Equal(queryJSON(t, got), rawTable) {
		t.Fatal("auto replay changed", got)
	}
	var storedBody, storedFP string
	if err := h.j.db.QueryRow("SELECT result, fingerprint FROM operations WHERE id=?", req["operation_id"]).Scan(&storedBody, &storedFP); err != nil {
		t.Fatal(err)
	}
	if storedBody != string(rawBody) || storedFP != wantFP {
		t.Fatal("receipt or execution fingerprint changed after replay")
	}
	a["query"] = "ВЫБРАТЬ 43 КАК Ответ"
	if v := r.invoke(t.Context(), "execute_query", a); v["error"] != "request_conflict" {
		t.Fatal(v)
	}
	dispatchCount(t, h.j, "SELECT count(*) FROM operations", 1)
}
