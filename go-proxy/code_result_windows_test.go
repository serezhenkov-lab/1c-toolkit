package main

import (
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"testing"
)

const codeErrorSource = `ВызватьИсключение "Учебная ошибка";`

func codeErrorBody() object {
	stack := make([]object, 12)
	for i := range stack {
		stack[i] = object{"module": "ОбщийМодуль.УчебнаяПроверка.Модуль", "line": 20 + i, "source_line": "УчебнаяПроверка(Параметры, Контекст, ВариантПроверки);"}
	}
	return object{
		"success": false, "error": "Учебная ошибка", "execution_error": "application_error",
		"error_location": object{"module": "ОбщийМодуль.УчебнаяПроверка.Модуль", "line": 31, "category": "application_exception"},
		"error_chain":    []object{{"description": "Операция завершилась с ошибкой"}, {"description": "Учебная ошибка"}},
		"stack":          stack, "hidden_toolkit_frames": 3, "messages": []string{"Учебное сообщение"},
	}
}

func TestCodeResultPresentationSkipsUnavailableAndUnknown(t *testing.T) {
	stored := object{
		"success": true, "operation_id": "test", "status": "failed", "execution_outcome": "failed", "delivery_status": "stored", "result_available": true,
		"result": object{"success": false, "error": "Учебная ошибка"}, "diagnostics": object{"stack": []object{{"line": 31}}},
	}
	for _, sc := range []struct {
		name    string
		changes object
	}{
		{"succeeded", object{"status": "succeeded", "execution_outcome": "succeeded", "result": object{"success": true, "data": strings.Repeat("данные", 20)}}},
		{"running", object{"status": "running", "execution_outcome": "unknown", "progress": object{"sequence": 4}}},
		{"approval", object{"status": "awaiting_approval", "execution_outcome": "unknown"}},
		{"unknown", object{"status": "unknown", "execution_outcome": "unknown", "error": "delivery_unknown"}},
		{"rejected", object{"status": "rejected", "execution_outcome": "rejected", "rejection_reason": "user_declined"}},
		{"expired", object{"status": "result_expired", "result_available": false, "delivery_status": "expired"}},
		{"body-unavailable", object{"result_available": false, "delivery_status": "summary_only", "result_unavailable_reason": "result_storage_quota"}},
		{"no-reference", object{"operation_id": ""}},
		{"no-details", object{"diagnostics": object{"code": "application_error"}}},
	} {
		t.Run(sc.name, func(t *testing.T) {
			out := maps.Clone(stored)
			maps.Copy(out, sc.changes)
			got, err := presentCodeOperation(object{"error_details": "summary"}, func(raw object) (object, error) {
				if len(raw) != 0 {
					t.Fatalf("presentation leaked to executor: %v", raw)
				}
				return out, nil
			})
			if err != nil || !reflect.DeepEqual(got, out) || got["error_details_omitted"] != nil {
				t.Fatalf("receipt changed: %v (%v)", got, err)
			}
		})
	}
}

func TestCodeResultRejectsUnsupportedDetailsBeforeDispatch(t *testing.T) {
	for _, invalid := range []any{"full", "", false, nil, object{}} {
		got, err := presentCodeOperation(object{"error_details": invalid}, func(object) (object, error) {
			t.Fatal("dispatched an invalid option")
			return nil, nil
		})
		if err != nil || got["error"] != "invalid_params" || got["dispatched"] != false {
			t.Fatalf("unexpected result for %v: %v (%v)", invalid, got, err)
		}
	}
}

func TestCodeResultLocalReceipt(t *testing.T) {
	defs, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	l := newLane("code-result-test")
	l.legacy()
	j := admissionJournal(t)
	a := lookupArgs{RequestID: "error-001", Code: codeErrorSource, ExecutionContext: "server"}
	id, created, err := j.reserve(l, a, "", object{"diagnostics_enabled": true, "execution_context": "server"})
	if err != nil || !created {
		t.Fatalf("reserve: %v (%t)", err, created)
	}
	if err := j.running(id); err != nil {
		t.Fatal(err)
	}
	if err := j.finish(id, codeErrorBody()); err != nil {
		t.Fatal(err)
	}
	client := catalogClient(t, toolServer(l, j, defs, nil))
	params := object{"request_id": a.RequestID, "code": a.Code}
	full := catalogCall(t, client, "execute_code_operation", maps.Clone(params))
	params["error_details"] = "summary"
	short := catalogCall(t, client, "execute_code_operation", maps.Clone(params))
	checkCodeErrorSummary(t, full, short)
	fullSize, _ := json.Marshal(full)
	shortSize, _ := json.Marshal(short)
	t.Logf("synthetic receipt JSON: full=%d bytes summary=%d bytes", len(fullSize), len(shortSize))
	if len(shortSize) >= len(fullSize) {
		t.Fatal("summary should shorten the synthetic receipt")
	}
	byID := catalogCall(t, client, "get_operation", object{"operation_id": id})
	byKey := catalogCall(t, client, "get_operation_by_request_id", object{"request_id": a.RequestID})
	if !reflect.DeepEqual(full, byID) || !reflect.DeepEqual(full, byKey) {
		t.Fatal("the journal stopped serving the original receipt")
	}
	foreign := catalogClient(t, toolServer(newLane("another-channel"), j, defs, nil))
	if out := catalogCall(t, foreign, "get_operation", object{"operation_id": id}); out["error"] != "operation_not_found" || out["result"] != nil {
		t.Fatal("receipt visible on another channel", out)
	}
	if _, err := j.db.Exec("UPDATE operations SET expires=1 WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	expired := catalogCall(t, client, "execute_code_operation", params)
	if expired["operation_id"] != id || expired["status"] != "result_expired" || expired["result_available"] != false ||
		expired["execution_outcome"] != "failed" || expired["error_details_omitted"] != nil {
		t.Fatal("expired receipt lost its status or promised details", expired)
	}
	dispatchCount(t, j, "SELECT count(*) FROM operations", 1)
}

func checkCodeErrorSummary(t *testing.T, full, short object) {
	t.Helper()
	d, _ := full["diagnostics"].(object)
	result, _ := full["result"].(object)
	if full["status"] != "failed" || result["error"] != "Учебная ошибка" || result["messages"] == nil || d["code"] != "application_error" || d["error_location"] == nil {
		t.Fatal("incorrect error fixture", full)
	}
	want := maps.Clone(full)
	want["error_details_omitted"] = true
	shortDiagnostics := maps.Clone(d)
	for _, key := range []string{"error_chain", "stack", "hidden_toolkit_frames"} {
		if d[key] == nil {
			t.Fatalf("fixture has no %s", key)
		}
		delete(shortDiagnostics, key)
	}
	want["diagnostics"] = shortDiagnostics
	if !reflect.DeepEqual(short, want) {
		t.Fatal("wrong summary", short)
	}
}

func TestCodeResultDVCLeavesExecutorAndFingerprintUnchanged(t *testing.T) {
	h := testDVCHub(t)
	m := testHello()
	m.Tools = append(m.Tools, "execute_code")
	w := localDVC(t, h)
	gen := boundDVC(t, h, w, m, nil)
	readyDVC(t, h, w, gen)
	client := clientDVC(t, h, m.Channel)
	args := object{"request_id": "error-dvc-001", "code": codeErrorSource, "error_details": "summary"}
	first := catalogCall(t, client, "execute_code_operation", maps.Clone(args))
	id := first["operation_id"]
	if id == nil || first["error_details_omitted"] != nil {
		t.Fatal("no original operation", first)
	}
	req := receiveDVC(t, w, dRequest)
	params := req["job"].(object)["params"].(object)
	if req["operation_id"] != id || !reflect.DeepEqual(params, object{"code": codeErrorSource, "execution_context": "server"}) {
		t.Fatal("changed execution request", req)
	}
	event := keyDVC(req)
	event["generation"], event["state"] = gen, "running"
	sendDVC(t, w, dState, event)
	resp := keyDVC(req)
	body := codeErrorBody()
	body["id"] = id
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	resp["generation"], resp["digest"], resp["body"] = gen, digest(raw), body
	sendDVC(t, w, dResult, resp)
	receiveDVC(t, w, dAck)
	readyDVC(t, h, w, gen)
	lookup := catalogCall(t, client, "get_operation", object{"operation_id": id})
	delete(args, "error_details")
	replay := catalogCall(t, client, "execute_code_operation", args)
	result, _ := lookup["result"].(object)
	if lookup["operation_id"] != id || lookup["status"] != "failed" || lookup["error_details_omitted"] != nil ||
		result["error"] != "Учебная ошибка" || !reflect.DeepEqual(lookup, replay) {
		t.Fatal("DVC receipt changed on replay", lookup, replay)
	}
	dispatchCount(t, h.j, "SELECT count(*) FROM operations", 1)
}
