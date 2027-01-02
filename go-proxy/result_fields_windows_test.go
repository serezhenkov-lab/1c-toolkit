package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestResultFieldsREST(t *testing.T) {
	defs, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	form := testHello()
	reg := testRegistry(t, t.TempDir(), nil)
	if _, why := reg.bind(form.Channel, form.DB, form.Instance, form.Attempt, false, time.Now()); why != "" {
		t.Fatal(why)
	}
	l := reg.lanes[form.Channel]
	executor := receiptHandlers(reg)
	mux := http.NewServeMux()
	mountREST(mux, func(*http.Request) *lane { return l }, defs, reg.j)
	req := httptest.NewRequestWithContext(t.Context(), "POST", "/api/get_event_log",
		bytes.NewBufferString(`{"levels":["Error"],"fields":["date"],"start_date":"2027-01-02T00:00:00","limit":1}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { defer close(done); mux.ServeHTTP(w, req) }()
	var id string
	waitParityHandoff(t, "event log delivery", func() bool {
		l.mutex.Lock()
		defer l.mutex.Unlock()
		if l.active == nil {
			return false
		}
		id = l.active.id
		return true
	})
	body := object{"id": id, "success": true, "data": []any{object{"date": "2027-01-02T10:00:00", "comment": "fixture"}}, "count": 1, "has_more": true, "last_date": "2027-01-02T10:00:00", "next_same_second_offset": 7}
	parityControlHTTP(t, executor, form, body, func(job object) {
		params := job["params"].(object)
		if params["fields"] != nil || params["start_date"] != "2027-01-02T00:00:00" || job["tool"] != "get_event_log" {
			t.Fatal("wrong legacy parameters", job)
		}
	})
	<-done
	got := readQueryJSON(t, w.Body.Bytes())
	rows, _ := got["data"].([]any)
	if w.Code != 200 || got["success"] != true || got["next_same_second_offset"] != json.Number("7") ||
		got["has_more"] != true || len(rows) != 1 || len(rows[0].(object)) != 1 || rows[0].(object)["date"] != "2027-01-02T10:00:00" {
		t.Fatal(w.Code, got)
	}
}
