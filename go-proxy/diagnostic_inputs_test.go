package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDiagnosticInputs(t *testing.T) {
	defs, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	const dates = `"start":"2027-01-01T00:00:00","end":"2027-01-02T00:00:00"`
	const projection = `"right":"L","fields":["Дата"],"mode":"live","match":"key"`
	for _, tc := range []struct{ name, fields, code, hint string }{
		{"get_background_jobs", dates + `,"state":"failed"`, "job_filter_required", "scheduled_id"},
		{"get_background_jobs", dates + `,"method":"Модуль.Обмен"`, "", ""},
		{"get_background_jobs", dates + `,"job_id":"11111111-2222-4333-8444-555555555555","method":"Модуль.Обмен"`, "", ""},
		{"get_background_jobs", dates + `,"scheduled_id":"11111111-2222-4333-8444-555555555555"`, "", ""},
		{"get_background_jobs", `"state":"failed"`, "invalid_params", ""},
		{"inspect_form", `"dcs_source":"list"`, "invalid_projection", "instance_id"},
		{"inspect_form", `"instance_id":"id","dcs_source":"list","element":"Список"`, "invalid_projection", "element"},
		{"inspect_form", `"instance_id":"id","dcs_source":"report"`, "", ""},
		{"inspect_form", `"element":"Список"`, "", ""}, // legacy form listing
		{"compare_objects", projection, "invalid_projection", "left"},
		{"compare_objects", projection + `,"left":"A"`, "invalid_projection", "key"},
		{"compare_objects", projection + `,"left":"A","key":["Дата"],"baseline":"B"`, "invalid_projection", "baseline"},
		{"compare_objects", projection + `,"left":"A","key":["Дата"],"table":"T","register":"R"`, "invalid_projection", "register"},
		{"compare_objects", projection + `,"left":"A","key":["Дата"]`, "", ""},
		{"inspect_document", `"link":"L","registers":[{"name":"R","resources":["Y"],"details":["X"]},{"name":"S","resources":["Y"]}]`, "select_one_register", "details"},
		{"inspect_document", `"link":"L","registers":[{"name":"R","resources":["Y"]},{"name":"S","resources":["Y"]}]`, "", ""},
	} {
		var a object
		if err := json.Unmarshal([]byte("{"+tc.fields+"}"), &a); err != nil {
			t.Fatal(err)
		}
		d := defs[tc.name]
		out := d.prepare(a)
		if tc.code == "" {
			if out != nil {
				t.Errorf("%s rejected %s: %v", tc.name, tc.fields, out)
			}
			continue
		}
		hint, _ := out["hint"].(string)
		if out["error"] != tc.code || out["success"] != false ||
			tc.hint != "" && (out["dispatched"] != false || !strings.Contains(hint, tc.hint)) {
			t.Errorf("%s %s: got %v, want %s and hint %q", tc.name, tc.fields, out, tc.code, tc.hint)
		}
		if tc.code == "job_filter_required" && d.compiled.Validate(a) == nil {
			t.Error("job history without a selector passes the advertised schema")
		}
	}
}
