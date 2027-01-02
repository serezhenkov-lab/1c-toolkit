package main

import (
	"maps"
	"reflect"
	"testing"
)

func TestResultFields(t *testing.T) {
	one := object{"date": "2027-01-02T10:00:00", "comment": "", "user": "demo", "level": "Error"}
	page := object{"success": true, "data": []any{one}, "count": 1, "has_more": true, "last_date": one["date"], "next_same_second_offset": 7}
	args := object{"fields": []any{"date", "comment"}, "limit": 1, "same_second_offset": 6}
	var sent object
	out, err := presentResult("get_event_log", args, func(a object) (object, error) {
		sent = a
		return page, nil
	})
	want := maps.Clone(page)
	want["fields"] = []string{"date", "comment"}
	want["data"] = []any{object{"date": one["date"], "comment": ""}}
	if err != nil || !reflect.DeepEqual(out, want) || sent["fields"] != nil || sent["same_second_offset"] != 6 || args["fields"] == nil || page["fields"] != nil || one["user"] != "demo" {
		t.Fatal(out, err)
	}
	legacy, _ := presentResult("get_event_log", object{}, func(object) (object, error) { return page, nil })
	if !reflect.DeepEqual(legacy, page) {
		t.Fatal(legacy)
	}

	obj := object{"success": true, "data": object{"_type": "Справочник.Тест", "_presentation": "Тест", "Номер": "001", "Товары": []any{object{"Сумма": 5}}, "Срок": nil}}
	out = projectResultFields("get_object_by_link", []string{"Номер", "номер", "Срок", "Товары"}, obj)
	if !reflect.DeepEqual(out["missing_fields"], []string{"номер"}) || !reflect.DeepEqual(out["data"], obj["data"]) {
		t.Fatal(out)
	}
	out = projectResultFields("get_object_by_link", []string{"Товары"}, obj)
	if got := out["data"].(object); len(got) != 3 || got["Товары"] == nil || got["_type"] == nil || got["_presentation"] == nil {
		t.Fatal(out)
	}
	empty := projectResultFields("get_event_log", []string{"date"}, object{"success": true, "data": []any{}})
	if !reflect.DeepEqual(empty["data"], []any{}) || empty["missing_fields"] != nil {
		t.Fatal(empty)
	}
}

func TestResultFieldsRefusals(t *testing.T) {
	for _, v := range []any{nil, true, "date", []any{}, []any{"date", "date"}, []any{"DATE"}, []any{1}} {
		got, err := presentResult("get_event_log", object{"fields": v}, func(object) (object, error) {
			t.Fatal("invalid selector passed to executor")
			return nil, nil
		})
		if err != nil || got["error"] != "invalid_params" || got["dispatched"] != false {
			t.Fatal(got, err)
		}
	}
	for _, v := range []any{"encoded", []any{object{"date": "2027-01-02"}, true}} {
		got := projectResultFields("get_event_log", []string{"date"}, object{"success": true, "data": v, "last_date": "2027-01-02"})
		if got["success"] != false || got["data"] != nil || got["error"] != "projection_unavailable" || got["last_date"] != "2027-01-02" {
			t.Fatal(got)
		}
	}
	box := failure("denied")
	out, err := presentResult("get_event_log", object{"fields": []any{"date"}}, func(object) (object, error) { return box, nil })
	if err != nil || !reflect.DeepEqual(out, box) {
		t.Fatal(out, err)
	}
}
