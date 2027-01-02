package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
)

func queryJSON(t testing.TB, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func readQueryJSON(t testing.TB, raw []byte) object {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var out object
	if err := d.Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Independent consumer of the JSON on the wire. Reject the entire result
// before returning any rows if one cell or dictionary is invalid.
func restoreQueryRows(table object) ([]any, error) {
	if table["result_format"] != "table" || table["table_version"] != json.Number("1") {
		return nil, fmt.Errorf("unknown table format")
	}
	columns, ok := table["columns"].([]any)
	if !ok {
		return nil, fmt.Errorf("missing columns")
	}
	seen := map[string]bool{}
	for _, col := range columns {
		name, ok := col.(string)
		if !ok || name == "" || seen[name] {
			return nil, fmt.Errorf("bad column name")
		}
		seen[name] = true
	}
	dicts := map[string][]any{}
	if raw, present := table["ref_columns"]; present {
		refs, ok := raw.(object)
		if !ok || len(refs) == 0 {
			return nil, fmt.Errorf("invalid dictionaries")
		}
		for name, values := range refs {
			entries, ok := values.([]any)
			if !seen[name] || !ok || len(entries) == 0 {
				return nil, fmt.Errorf("invalid dictionary %q", name)
			}
			for _, entry := range entries {
				ref, _ := entry.(object)
				if ref["_objectRef"] != true {
					return nil, fmt.Errorf("invalid reference")
				}
				for _, field := range []string{"УникальныйИдентификатор", "ТипОбъекта", "Представление"} {
					if _, ok := ref[field].(string); !ok {
						return nil, fmt.Errorf("invalid %s", field)
					}
				}
			}
			dicts[name] = entries
		}
	}
	data, ok := table["data"].([]any)
	if !ok {
		return nil, fmt.Errorf("missing rows")
	}
	rows := make([]any, len(data))
	for i, raw := range data {
		cells, ok := raw.([]any)
		if !ok || len(cells) != len(columns) {
			return nil, fmt.Errorf("bad row %d", i)
		}
		row := object{}
		for j, cell := range cells {
			name := columns[j].(string)
			if refs, exists := dicts[name]; exists && cell != nil {
				n, ok := cell.(json.Number)
				index, err := strconv.Atoi(n.String())
				if !ok || err != nil || index < 0 || index >= len(refs) {
					return nil, fmt.Errorf("bad index at row %d column %q", i, name)
				}
				cell = refs[index]
			}
			row[name] = cell
		}
		rows[i] = row
	}
	return rows, nil
}

func checkQueryRoundTrip(t *testing.T, source object) object {
	t.Helper()
	before := queryJSON(t, source)
	table := compactQueryResult(source)
	if !bytes.Equal(before, queryJSON(t, source)) {
		t.Fatal("original result changed")
	}
	wire := readQueryJSON(t, queryJSON(t, table))
	rows, err := restoreQueryRows(wire)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"columns", "ref_columns", "result_format", "table_version"} {
		delete(wire, key)
	}
	wire["data"] = rows
	if !bytes.Equal(before, queryJSON(t, wire)) {
		t.Fatal("restored rows or result metadata differ from original JSON")
	}
	return table
}

func TestQueryAutoResult(t *testing.T) {
	const metadata = `,"columns":[],"result_format":"table","table_version":1`
	sameSize := strings.Repeat("A", len(metadata)-4)
	smallerByOne := "Я" + sameSize[1:]
	twoRows := func(column string) object {
		return object{"success": true, "data": []any{object{column: 0}, object{column: 1}}}
	}
	for _, tc := range []struct {
		name   string
		source object
		table  bool
	}{
		{"empty", object{"success": true, "data": []any{}}, false},
		{"small", object{"success": true, "data": []any{object{"Ответ": "0042"}}}, false},
		{"equalSize", twoRows(sameSize), false},
		{"oneByteSmaller", twoRows(smallerByOne), true},
		{"largeRepeated", queryTableSample(1000, 1), true},
		{"largeUnique", queryTableSample(1000, 1000), true},
		{"inconsistent", object{"success": true, "data": []any{object{"Ответ": "0042"}, object{"Другое": 43}}}, false},
		{"error", object{"success": false, "error": "query_failed", "data": []any{object{"Ответ": "0042"}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.source["truncated"] = true
			tc.source["diagnostics"] = object{"execution_ms": 7}
			before := queryJSON(t, tc.source)
			args := object{"query": "ВЫБРАТЬ 42 КАК Ответ", "result_format": "auto", "request_id": "read"}
			var calls int
			result, err := presentQuery(args["result_format"], args, func(raw object) (object, error) {
				calls++
				if _, exists := raw["result_format"]; exists || raw["request_id"] != "read" {
					t.Fatal("presentation must be outside execution", raw)
				}
				return tc.source, nil
			})
			if err != nil || calls != 1 || args["result_format"] != "auto" || !bytes.Equal(before, queryJSON(t, tc.source)) {
				t.Fatal("auto changed call arguments or source result", err, calls)
			}
			encoded := queryJSON(t, result)
			t.Logf("%d → %d bytes", len(before), len(encoded))
			if tc.name == "equalSize" && len(queryJSON(t, compactQueryResult(tc.source))) != len(before) {
				t.Fatal("boundary fixture no longer has equal sizes")
			}
			if tc.name == "oneByteSmaller" && len(encoded) != len(before)-1 {
				t.Fatal("UTF-8 boundary fixture no longer saves exactly one byte")
			}
			if tc.table {
				expected := checkQueryRoundTrip(t, tc.source)
				if len(encoded) >= len(before) || !bytes.Equal(encoded, queryJSON(t, expected)) {
					t.Fatal("auto did not return the smaller table")
				}
			} else if !bytes.Equal(before, encoded) {
				t.Fatal("auto did not return the original result")
			}
		})
	}
}

func TestQueryTableRows(t *testing.T) {
	schema := object{"columns": []any{object{"name": "я", "types": []any{"Строка"}}, object{"name": "A", "types": []any{"Число"}}}}
	for _, tc := range []struct {
		name    string
		source  object
		columns []string
		data    []any
	}{
		{"empty", object{"data": []any{}}, []string{}, []any{}},
		{"emptySchema", object{"schema": schema, "data": []any{}}, []string{"я", "A"}, []any{}},
		{"zeroWidth", object{"data": []any{object{}}}, []string{}, []any{[]any{}}},
		{"schema", object{"schema": schema, "truncated": false, "data": []any{object{"A": 0, "я": "001"}}}, []string{"я", "A"}, []any{[]any{"001", 0}}},
		{"utf8", object{"truncated": true, "data": []any{object{
			"а": nil, "А": "2027-01-02T03:04:05", "a": false, "A": "\"<&>\n\\", "B": "", "b": json.Number("9007199254740993"), "в": json.Number("12.345678901234567890"),
		}}}, []string{"A", "B", "a", "b", "А", "а", "в"}, []any{[]any{"\"<&>\n\\", "", false, json.Number("9007199254740993"), "2027-01-02T03:04:05", nil, json.Number("12.345678901234567890")}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.source["success"] = true
			tc.source["diagnostics"] = object{"execution_ms": 7}
			tc.source["base"] = "demo"
			tc.source["unknown"] = []any{true, nil}
			result := checkQueryRoundTrip(t, tc.source)
			if !reflect.DeepEqual(result["columns"], tc.columns) || !reflect.DeepEqual(result["data"], tc.data) {
				t.Fatalf("unexpected layout %v", result)
			}
		})
	}
}

func TestQueryTableFallback(t *testing.T) {
	stale := object{"success": true, "data": []any{object{"A": 0}}, "ref_columns": object{"A": []any{queryTableRef(1)}}}
	if got := compactQueryResult(stale); got["result_format"] != "json" || got["format_reason"] != "reserved_fields" {
		t.Fatal("stale dictionary could reinterpret the number 0")
	}
	for _, raw := range []string{
		`{"data":[{"":1}]}`,
		`{"data":[{"A":null},{}]}`,
		`{"data":[{"A":null},{"a":null}]}`,
		`{"data":[{},null]}`,
		`{"data":"unexpected"}`,
		`{"schema":{"columns":[{"name":"A"},{"name":"A"}]},"data":[]}`,
		`{"schema":{"columns":[{"name":"A"}]},"data":[{"B":1}]}`,
		`{"schema":{"columns":[{}]},"data":[]}`,
		`{"schema":{},"data":[]}`,
	} {
		input := readQueryJSON(t, []byte(raw))
		input["success"] = true
		expected := maps.Clone(input)
		expected["result_format"], expected["format_reason"] = "json", "inconsistent_columns"
		if got := compactQueryResult(input); !reflect.DeepEqual(got, expected) {
			t.Errorf("fallback for %s: %v", raw, got)
		}
	}
	for _, input := range []object{failure("denied"), {"success": true, "data": nil}, {"success": true, "status": "unavailable"}} {
		before := queryJSON(t, input)
		if !bytes.Equal(before, queryJSON(t, compactQueryResult(input))) {
			t.Fatal("changed error or missing body")
		}
	}
}

func queryTableRef(i int) object {
	return object{
		"_objectRef": true,
		"УникальныйИдентификатор": fmt.Sprintf("00000000-0000-4000-8000-%012d", i),
		"ТипОбъекта":              "СправочникСсылка.Контрагенты",
		"Представление":           fmt.Sprintf("Покупатель %d", i),
	}
}

func TestQueryTableReferences(t *testing.T) {
	ref := queryTableRef(1)
	ref["extra"] = []any{object{"n": json.Number("9007199254740993"), "flag": true}, "z"}
	variants := []any{ref}
	for _, field := range []struct {
		key   string
		value any
	}{
		{"ТипОбъекта", "ДокументСсылка.Заказ"},
		{"Представление", "покупатель 1"},
		{"extra", []any{object{"n": json.Number("9007199254740992"), "flag": true}, "z"}},
		{"extra", []any{"z", ref["extra"].([]any)[0]}},
		{"extra", []any{object{"n": "9007199254740993", "flag": true}, "z"}},
	} {
		r := maps.Clone(ref)
		r[field.key] = field.value
		variants = append(variants, r)
	}
	var rows []any
	for i, value := range append(variants, nil, maps.Clone(ref), ref) {
		row := object{"a": value, "b": queryTableRef(2), "missing": object{"_objectRef": true}, "mixed": ref, "null": nil, "unique": queryTableRef(i)}
		if i == len(variants) {
			row["mixed"] = 0
		}
		rows = append(rows, row)
	}
	source := object{"success": true, "data": rows}
	result := checkQueryRoundTrip(t, source)
	if !reflect.DeepEqual(result["ref_columns"], object{"a": variants, "b": []any{queryTableRef(2)}}) {
		t.Fatalf("unexpected dictionaries %v", result["ref_columns"])
	}
	before := queryJSON(t, result)
	ref["extra"].([]any)[0].(object)["flag"] = false
	rows[0].(object)["missing"].(object)["_objectRef"] = false
	if !bytes.Equal(before, queryJSON(t, result)) {
		t.Fatal("packed result aliases source values")
	}
}

func TestQueryTableRejectCorruption(t *testing.T) {
	row := object{"a": queryTableRef(1)}
	good := queryJSON(t, compactQueryResult(object{"success": true, "data": []any{row, row}}))
	for name, damage := range map[string]func(object){
		"version":     func(v object) { v["table_version"] = json.Number("2") },
		"width":       func(v object) { v["data"].([]any)[1] = []any{} },
		"duplicate":   func(v object) { v["columns"] = []any{"a", "a"}; v["data"] = []any{} },
		"otherColumn": func(v object) { v["ref_columns"].(object)["b"] = v["ref_columns"].(object)["a"] },
		"incomplete": func(v object) {
			delete(v["ref_columns"].(object)["a"].([]any)[0].(object), "Представление")
		},
		"wrongType": func(v object) { v["ref_columns"].(object)["a"].([]any)[0].(object)["_objectRef"] = "true" },
	} {
		v := readQueryJSON(t, good)
		damage(v)
		if rows, err := restoreQueryRows(v); err == nil || rows != nil {
			t.Errorf("accepted %s", name)
		}
	}
	for _, index := range []any{json.Number("-1"), json.Number("1"), json.Number("0.1"), json.Number("0.0"), json.Number("9223372036854775808"), false, "0"} {
		v := readQueryJSON(t, good)
		v["data"].([]any)[1].([]any)[0] = index
		if rows, err := restoreQueryRows(v); err == nil || rows != nil {
			t.Errorf("accepted %T %v", index, index)
		}
	}
}

// Compute the boundary independently by marshaling both complete alternatives.
// A second dictionary shares the wrapper, but adds a comma.
func TestQueryTableSavingsBoundary(t *testing.T) {
	ref := queryTableRef(1)
	for _, second := range []bool{false, true} {
		for _, delta := range []int{-1, 0, 1} {
			name := "я\"<&>"
			build := func(use bool) object {
				columns := []string{name}
				cells := []any{ref}
				dicts := object{}
				if use {
					cells[0] = 0
					dicts[name] = []any{ref}
				}
				if second {
					columns = append([]string{"A"}, columns...)
					cells = append([]any{0}, cells...)
					dicts["A"] = []any{ref}
				}
				result := object{"success": true, "result_format": "table", "table_version": 1, "columns": columns, "data": []any{cells, cells}}
				if len(dicts) > 0 {
					result["ref_columns"] = dicts
				}
				return result
			}
			name += strings.Repeat("x", len(queryJSON(t, build(false)))-len(queryJSON(t, build(true)))+delta)
			explicit, packed := queryJSON(t, build(false)), queryJSON(t, build(true))
			if len(packed)-len(explicit) != delta {
				t.Fatal("wrong fixture")
			}
			row := object{name: ref}
			if second {
				row["A"] = ref
			}
			actual := checkQueryRoundTrip(t, object{"success": true, "data": []any{row, row}})
			want := explicit
			if delta < 0 {
				want = packed
			}
			if !bytes.Equal(queryJSON(t, actual), want) {
				t.Fatalf("wrong selection for delta=%d second=%v", delta, second)
			}
		}
	}
}

var queryTableSizes = [][2]int{{100, 1}, {100, 10}, {100, 50}, {100, 90}, {100, 100}, {1000, 1}, {1000, 1000}}

func queryTableSample(count, distinct int) object {
	rows := make([]any, count)
	for i := range rows {
		rows[i] = object{
			"Дата":       fmt.Sprintf("2027-01-%02dT12:00:00", i%28+1),
			"Номер":      fmt.Sprintf("%09d", i+1),
			"Контрагент": queryTableRef(i%distinct + 1),
			"Сумма":      json.Number(fmt.Sprintf("%d.15", i+1)),
			"Проведен":   i%2 == 0,
		}
	}
	return object{"success": true, "data": rows, "truncated": false}
}

func TestQueryTableSamples(t *testing.T) {
	for _, size := range queryTableSizes {
		count, distinct := size[0], size[1]
		input := queryTableSample(count, distinct)
		table := checkQueryRoundTrip(t, input)
		plain := maps.Clone(table)
		delete(plain, "ref_columns")
		data := make([]any, count)
		for i, raw := range input["data"].([]any) {
			row := raw.(object)
			data[i] = []any{row["Дата"], row["Контрагент"], row["Номер"], row["Проведен"], row["Сумма"]}
		}
		plain["data"] = data
		source, unpacked, packed := queryJSON(t, input), queryJSON(t, plain), queryJSON(t, table)
		if distinct == count {
			if !bytes.Equal(unpacked, packed) {
				t.Fatalf("%v: unnecessary dictionary", size)
			}
		} else if len(packed) >= len(unpacked) {
			t.Fatalf("%v: no savings", size)
		}
		t.Logf("%v bytes: original=%d plain=%d table=%d", size, len(source), len(unpacked), len(packed))
		if os.Getenv("QUERY_TABLE_SAMPLES") == "1" {
			for i, data := range [][]byte{source, unpacked, packed} {
				fmt.Printf("SAMPLE %d %d %d %s\n", count, distinct, i, data)
			}
			t.Logf("%v heap growth without GC: %d bytes", size, queryTableHeap(input))
		}
	}
}

// Opt-in upper estimate for one conversion, excluding source construction.
// With GC disabled even unreachable temporaries remain in HeapAlloc.
func queryTableHeap(input object) uint64 {
	runtime.GC()
	previous := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(previous)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	output := compactQueryResult(input)
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(output)
	return after.HeapAlloc - before.HeapAlloc
}

func BenchmarkQueryTable(b *testing.B) {
	for _, size := range queryTableSizes {
		b.Run(fmt.Sprintf("%d/%d", size[0], size[1]), func(b *testing.B) {
			source := queryTableSample(size[0], size[1])
			b.ReportAllocs()
			for b.Loop() {
				compactQueryResult(source)
			}
		})
	}
}

func BenchmarkQueryAuto(b *testing.B) {
	for _, size := range [][2]int{{1, 1}, {2, 1}, {100, 1}, {1000, 1}, {1000, 1000}} {
		b.Run(fmt.Sprintf("%d/%d", size[0], size[1]), func(b *testing.B) {
			source := queryTableSample(size[0], size[1])
			b.ReportAllocs()
			for b.Loop() {
				autoQueryResult(source)
			}
		})
	}
}
