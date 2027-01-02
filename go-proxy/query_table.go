package main

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
)

// Presentation is local to this call. In particular it must never enter
// the DVC fingerprint or reach a legacy executor.
func presentQuery(format any, args object, run func(object) (object, error)) (object, error) {
	if format != "table" {
		return inputFailure("invalid_params", "Use result_format=table or omit result_format."), nil
	}
	raw := maps.Clone(args)
	delete(raw, "result_format")
	out, err := run(raw)
	if err != nil {
		return out, err
	}
	return compactQueryResult(out), nil
}

// compactQueryResult works on decoded JSON. Keep the receipt and its nested
// values independent of the client copy, including on the JSON fallback path.
func compactQueryResult(out object) object {
	if out["success"] != true || out["data"] == nil {
		return out
	}
	result := make(object, len(out)+4)
	for key, value := range out {
		if key != "data" {
			result[key] = cloneQueryValue(value)
		}
	}
	fallback := func(reason string) object {
		result["result_format"] = "json"
		result["format_reason"] = reason
		result["data"] = cloneQueryValue(out["data"])
		return result
	}
	// A pre-existing dictionary must never reinterpret ordinary numbers.
	for _, field := range []string{"columns", "table_version", "ref_columns", "format_reason"} {
		if _, exists := out[field]; exists {
			return fallback("reserved_fields")
		}
	}
	rows, ok := out["data"].([]any)
	if !ok {
		return fallback("inconsistent_columns")
	}
	columns, ok := queryColumns(out["schema"], rows)
	if !ok {
		return fallback("inconsistent_columns")
	}
	data := make([]any, len(rows))
	for i, item := range rows {
		row, ok := item.(object)
		if !ok || len(row) != len(columns) {
			return fallback("inconsistent_columns")
		}
		cells := make([]any, len(columns))
		for j, name := range columns {
			value, present := row[name]
			if !present {
				return fallback("inconsistent_columns")
			}
			cells[j] = value
		}
		data[i] = cells
	}
	result["result_format"] = "table"
	result["table_version"] = 1
	result["columns"] = columns
	result["data"] = data
	refs := object{}
	for j, name := range columns {
		if entries := packQueryColumn(data, j, name, len(refs) == 0); entries != nil {
			// Copy only the winning entries, not every repeated reference.
			refs[name] = cloneQueryValue(entries)
			continue
		}
		for _, row := range data {
			cells := row.([]any)
			cells[j] = cloneQueryValue(cells[j])
		}
	}
	if len(refs) != 0 {
		result["ref_columns"] = refs
	}
	return result
}

func cloneQueryValue(v any) any {
	switch value := v.(type) {
	case object:
		out := make(object, len(value))
		for k, item := range value {
			out[k] = cloneQueryValue(item)
		}
		return out
	case []any:
		out := make([]any, len(value))
		for i, item := range value {
			out[i] = cloneQueryValue(item)
		}
		return out
	default:
		return v
	}
}

func queryColumns(schema any, rows []any) ([]string, bool) {
	if schema == nil {
		if len(rows) == 0 {
			return []string{}, true
		}
		first, ok := rows[0].(object)
		if _, empty := first[""]; empty {
			return nil, false
		}
		names := slices.AppendSeq(make([]string, 0, len(first)), maps.Keys(first))
		slices.Sort(names)
		return names, ok
	}
	description, _ := schema.(object)
	columns, ok := description["columns"].([]any)
	if !ok {
		return nil, false
	}
	names := make([]string, len(columns))
	seen := make(map[string]bool, len(columns))
	for i, column := range columns {
		fields, _ := column.(object)
		name, ok := fields["name"].(string)
		if !ok || name == "" || seen[name] {
			return nil, false
		}
		names[i], seen[name] = name, true
	}
	return names, true
}

// Only cell values and the new dictionary member change the compact JSON
// length. Count their exact delta without serializing the rest of the table.
func packQueryColumn(data []any, column int, name string, first bool) []any {
	count := 0
	for _, row := range data {
		value := row.([]any)[column]
		if value == nil {
			continue
		}
		ref, _ := value.(object)
		_, id := ref["УникальныйИдентификатор"].(string)
		_, kind := ref["ТипОбъекта"].(string)
		_, label := ref["Представление"].(string)
		if ref["_objectRef"] != true || !id || !kind || !label {
			return nil
		}
		count++
	}
	if count < 2 {
		return nil
	}
	key, _ := json.Marshal(name)
	delta := len(key) + len(":[]")
	if first {
		delta += len(`,"ref_columns":{}`)
	} else {
		delta++ // comma between dictionaries
	}
	indices := make([]int, len(data))
	seen := make(map[string]int)
	var entries []any
	for i, row := range data {
		value := row.([]any)[column]
		if value == nil {
			continue
		}
		// Marshal sorts object keys recursively and retains json.Number text.
		raw, err := json.Marshal(value)
		if err != nil {
			return nil
		}
		index, found := seen[string(raw)]
		if !found {
			index = len(entries)
			seen[string(raw)] = index
			entries = append(entries, value)
			if index > 0 {
				delta++ // comma between entries
			}
		} else {
			delta -= len(raw)
		}
		indices[i] = index
		delta += len(strconv.Itoa(index))
	}
	if delta >= 0 {
		return nil
	}
	for i, row := range data {
		cells := row.([]any)
		if cells[column] != nil {
			cells[column] = indices[i]
		}
	}
	return entries
}
