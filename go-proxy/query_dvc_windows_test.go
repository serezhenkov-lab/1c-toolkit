package main

import (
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
		args := object{"result_format": "table"}
		if v := r.invoke(t.Context(), name, args); v["dispatched"] != false {
			t.Fatal(v)
		}
		if v, err := h.index[name].execute(t.Context(), nil, nil, args); err != nil || v["dispatched"] != false {
			t.Fatal(v, err)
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
	a["result_format"] = "table"
	go func() { done <- r.invoke(t.Context(), "execute_query", a) }()
	req := receiveDVC(t, w, dRequest)
	if _, ok := req["job"].(object)["params"].(object)["result_format"]; ok {
		t.Fatal("presentation sent to EPF")
	}
	resultDVC(t, w, gen, req, "0042")
	readyDVC(t, h, w, gen)
	select {
	case v := <-done:
		if v["result_format"] != "table" || v["data"].([]any)[0].([]any)[0] != "0042" {
			t.Fatal(v)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no reply")
	}
	raw := r.invoke(t.Context(), "execute_query", args())
	if raw["result_format"] != nil || raw["data"].([]any)[0].(object)["Ответ"] != "0042" {
		t.Fatal(raw)
	}
	again := r.invoke(t.Context(), "execute_query", a)
	if again["result_format"] != "table" || again["data"].([]any)[0].([]any)[0] != "0042" {
		t.Fatal(again)
	}
	a["query"] = "ВЫБРАТЬ 43 КАК Ответ"
	if v := r.invoke(t.Context(), "execute_query", a); v["error"] != "request_conflict" {
		t.Fatal(v)
	}
	dispatchCount(t, h.j, "SELECT count(*) FROM operations", 1)
}
