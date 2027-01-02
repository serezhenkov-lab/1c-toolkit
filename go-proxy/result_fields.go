package main

import (
	"maps"
	"slices"
	"unicode/utf8"
)

var eventLogFields = []string{
	"date", "level", "event", "comment", "user", "metadata", "data_presentation",
	"session", "application", "computer", "transaction_status",
}

func presentResult(name string, args object, run func(object) (object, error)) (object, error) {
	if format, present := args["result_format"]; present {
		if name != "execute_query" {
			return inputFailure("invalid_params", "Use result_format only with execute_query."), nil
		}
		return presentQuery(format, args, run)
	}
	switch name {
	case "execute_code_operation":
		return presentCodeOperation(args, run)
	case "get_event_log", "get_object_by_link":
		return presentResultFields(name, args, run)
	default:
		return run(args)
	}
}

// Apply the projection only to the client copy, after computing the cursor and recording the receipt.
func presentResultFields(name string, args object, run func(object) (object, error)) (object, error) {
	value, provided := args["fields"]
	if !provided {
		return run(args)
	}
	names, ok := value.([]any)
	if !ok || len(names) == 0 || len(names) > 32 {
		return inputFailure("invalid_params", "Use a nonempty fields array with at most 32 names."), nil
	}
	keep := make([]string, 0, len(names))
	for _, value := range names {
		field, ok := value.(string)
		if !ok || field == "" || utf8.RuneCountInString(field) > 128 ||
			slices.Contains(keep, field) || name == "get_event_log" && !slices.Contains(eventLogFields, field) {
			return inputFailure("invalid_params", "Use unique field names from the tool description or object metadata."), nil
		}
		keep = append(keep, field)
	}
	raw := maps.Clone(args)
	delete(raw, "fields")
	result, err := run(raw)
	if err != nil || result["success"] != true {
		return result, err
	}
	return projectResultFields(name, keep, result), nil
}

func projectResultFields(name string, fields []string, result object) object {
	data, present := result["data"]
	if !present || data == nil {
		return result
	}
	out := maps.Clone(result)
	out["fields"] = fields
	missing := map[string]bool{}
	pick := func(row object) object {
		item := object{}
		for _, name := range fields {
			if v, ok := row[name]; ok {
				item[name] = v
			} else {
				missing[name] = true
			}
		}
		return item
	}
	unavailable := func() object {
		delete(out, "data")
		out["success"], out["error"] = false, "projection_unavailable"
		return out
	}
	if name == "get_event_log" {
		rows, ok := data.([]any)
		if !ok {
			return unavailable()
		}
		page := make([]any, len(rows))
		for i, v := range rows {
			row, ok := v.(object)
			if !ok {
				return unavailable()
			}
			page[i] = pick(row)
		}
		out["data"] = page
	} else {
		row, ok := data.(object)
		if !ok {
			return unavailable()
		}
		item := pick(row)
		for _, key := range []string{"_type", "_presentation"} {
			if v, ok := row[key]; ok {
				item[key] = v
			}
		}
		out["data"] = item
	}
	if len(missing) != 0 {
		absent := []string{}
		for _, field := range fields {
			if missing[field] {
				absent = append(absent, field)
			}
		}
		out["missing_fields"] = absent
	}
	return out
}
