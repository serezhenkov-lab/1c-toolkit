package main

import "maps"

// Select the response at the proxy boundary. The executor and the journal
// use the same request and receipt for both presentations.
func presentCodeOperation(args object, run func(object) (object, error)) (object, error) {
	mode, ok := args["error_details"]
	if !ok {
		return run(args)
	}
	if mode != "summary" {
		return inputFailure("invalid_params", "Use error_details=summary or omit error_details."), nil
	}
	raw := maps.Clone(args)
	delete(raw, "error_details")
	out, err := run(raw)
	if err != nil {
		return out, err
	}
	return summarizeCodeError(out), nil
}

func summarizeCodeError(out object) object {
	id, _ := out["operation_id"].(string)
	if id == "" || out["success"] != true || out["status"] != "failed" || out["execution_outcome"] != "failed" ||
		out["delivery_status"] != "stored" || out["result_available"] != true {
		return out
	}
	result, _ := out["result"].(object)
	diagnostics, _ := out["diagnostics"].(object)
	if result["success"] != false || (diagnostics["error_chain"] == nil && diagnostics["stack"] == nil && diagnostics["hidden_toolkit_frames"] == nil) {
		return out
	}
	view := maps.Clone(out)
	short := maps.Clone(diagnostics)
	delete(short, "error_chain")
	delete(short, "stack")
	delete(short, "hidden_toolkit_frames")
	view["diagnostics"] = short
	view["error_details_omitted"] = true
	return view
}
