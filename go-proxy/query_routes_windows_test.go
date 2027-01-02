package main

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestQueryTableRoutes(t *testing.T) {
	for _, route := range []string{"http", "file", "host"} {
		for _, protocol := range []string{"Streamable HTTP", "SSE", "REST"} {
			t.Run(route+"/"+protocol, func(t *testing.T) {
				exerciseQueryRoute(t, route, protocol)
			})
		}
	}
}

// Use production client handlers and an isolated executor. The executor sees
// only legacy arguments and returns a normal result with rows of objects.
func exerciseQueryRoute(t *testing.T, route, protocol string) {
	defs, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	form := testHello()
	scope := map[string]channelInfo{form.Channel: {Connection: route, Details: true}}
	var l *lane
	var j *journal
	var executor http.Handler
	var lease string
	var history *callHistory
	if route == "host" {
		l = newLane(form.Channel)
		scope[form.Channel] = channelInfo{Connection: "http", Details: true}
		history = testHistory(t, scope)
		l.monitor = &proxyMonitor{history: history, channels: scope}
		registration, ok := l.register([5]string{"demo", "test", "", "instance", "1"}, map[string]bool{"execute_query": true})
		if !ok {
			t.Fatal("host registration failed")
		}
		lease = registration["lease"].(string)
		mux := http.NewServeMux()
		getLane := func(*http.Request) *lane { return l }
		mountHost(mux, getLane, nil)
		mountHTTPForms(mux, getLane, nil, nil)
		executor = mux
	} else {
		reg := testRegistry(t, t.TempDir(), scope)
		history = testHistory(t, scope)
		reg.monitor.history = history
		if _, why := reg.bind(form.Channel, form.DB, form.Instance, form.Attempt, route == "file", time.Now()); why != "" {
			t.Fatal(why)
		}
		l, j, executor = reg.lanes[form.Channel], reg.j, receiptHandlers(reg)
		waitParityHandoff(t, "query executor", l.available.Load)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	var client *mcp.ClientSession
	var tool *mcp.Tool
	rest := http.NewServeMux()
	if protocol == "REST" {
		mountREST(rest, func(*http.Request) *lane { return l }, defs, j)
	} else {
		server := toolServer(l, j, defs, nil)
		// Compare exact decimals before the Go SDK client decodes arbitrary
		// structured JSON numbers into float64. Also check the client below.
		server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
			return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
				out, err := next(ctx, method, req)
				if reply, ok := out.(*mcp.CallToolResult); ok && err == nil && reply != nil && len(reply.Content) == 1 {
					raw, marshalErr := json.Marshal(reply.StructuredContent.(object)["result"])
					if marshalErr != nil || string(raw) != reply.Content[0].(*mcp.TextContent).Text {
						t.Error("MCP server returned different JSON values")
					}
				}
				return out, err
			}
		})
		backend := httptest.NewServer(channelMCPHandler(func(*http.Request) *mcp.Server { return server }))
		defer backend.Close()
		endpoint := backend.URL + "/mcp?channel=" + l.name
		var tr mcp.Transport = &mcp.StreamableClientTransport{Endpoint: endpoint}
		if protocol == "SSE" {
			tr = &mcp.SSEClientTransport{Endpoint: endpoint}
		}
		sdk := mcp.NewClient(&mcp.Implementation{Name: "table", Version: "1"}, nil)
		client, err = sdk.Connect(ctx, tr, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		list, err := client.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range list.Tools {
			if entry.Name == "execute_query" {
				tool = entry
			}
		}
		if tool == nil {
			t.Fatal("execute_query missing from tools/list")
		}
		format, _ := catalogObject(t, tool.InputSchema)["properties"].(object)["result_format"].(object)
		if !reflect.DeepEqual(format["enum"], []any{"table", "auto"}) {
			t.Fatal("query result formats missing from tools/list", format)
		}
	}
	issued := map[string]int{}
	call := func(args, body object) object {
		t.Helper()
		var reply *mcp.CallToolResult
		var callErr error
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(ctx, "POST", "/api/execute_query", bytes.NewReader(queryJSON(t, args)))
		req.Header.Set("Content-Type", "application/json")
		done := make(chan struct{})
		go func() {
			defer close(done)
			if client == nil {
				rest.ServeHTTP(rec, req)
			} else {
				reply, callErr = client.CallTool(ctx, &mcp.CallToolParams{Name: "execute_query", Arguments: args})
			}
		}()
		if body != nil {
			var id string
			waitParityHandoff(t, "query delivery", func() bool {
				select {
				case <-done:
					t.Fatalf("premature response %v %v %s", reply, callErr, rec.Body)
				default:
				}
				l.mutex.Lock()
				defer l.mutex.Unlock()
				if l.active == nil || route == "file" && !l.active.dispatched {
					return false
				}
				id = l.active.id
				return true
			})
			if !canonical(id) {
				t.Fatal("invalid job", id)
			}
			if _, dup := issued[id]; dup {
				t.Fatal("reused job", id)
			}
			issued[id] = -1
			if data, ok := body["data"].([]any); ok {
				issued[id] = len(data)
			}
			body = maps.Clone(body)
			body["id"] = id
			expected := maps.Clone(args)
			delete(expected, "result_format")
			check := func(job object) {
				if _, found := job["result_format"]; found {
					t.Fatal("format leaked into job")
				}
				parity094Read{name: "execute_query", args: expected}.checkJob(t, id, job)
			}
			switch route {
			case "http":
				parityControlHTTP(t, executor, form, body, check)
			case "file":
				parityControlFile(t, l, id, body, check)
			case "host":
				check(queryHostRequest(t, executor, lease, "GET", "/1c/host/poll?timeout=1", nil))
				queryHostRequest(t, executor, lease, "POST", "/1c/result", body)
			}
		}
		select {
		case <-done:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if client == nil {
			want := http.StatusOK
			if body == nil {
				want = http.StatusUnprocessableEntity
			}
			if rec.Code != want {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
			}
			return readQueryJSON(t, rec.Body.Bytes())
		}
		if callErr != nil || reply.IsError || len(reply.Content) != 1 {
			t.Fatal(callErr, reply)
		}
		checkCatalogResponse(t, tool, reply)
		text := readQueryJSON(t, []byte(reply.Content[0].(*mcp.TextContent).Text))
		if !reflect.DeepEqual(catalogObject(t, text), reply.StructuredContent.(object)["result"]) {
			t.Fatal("MCP text and structured result disagree")
		}
		return text
	}

	args := object{"query": "ВЫБРАТЬ Ссылка, Номер, Сумма ИЗ Документ.Заказ", "params": object{}, "limit": 2, "include_schema": true, "result_format": "invalid"}
	if result := call(args, nil); result["success"] != false || result["dispatched"] != false || result["error"] != "invalid_params" {
		t.Fatal("unsupported format accepted", result)
	}
	args["result_format"] = "table"
	ref := queryTableRef(17)
	rows := []any{
		object{"Ссылка": ref, "Номер": "001", "Сумма": json.Number("9007199254740993")},
		object{"Ссылка": ref, "Номер": "002", "Сумма": json.Number("0.12345678901234567890")},
	}
	schema := object{"columns": []any{
		object{"name": "Ссылка", "types": []any{"СправочникСсылка.Контрагенты"}},
		object{"name": "Номер", "types": []any{"Строка"}},
		object{"name": "Сумма", "types": []any{"Число"}},
	}}
	body := object{"success": true, "data": rows, "schema": schema, "base": "synthetic", "execution_ms": 7, "truncated": true}
	table := call(args, body)
	restored, err := restoreQueryRows(table)
	if err != nil || !reflect.DeepEqual(restored, rows) || !reflect.DeepEqual(table["columns"], []any{"Ссылка", "Номер", "Сумма"}) ||
		!reflect.DeepEqual(table["ref_columns"], object{"Ссылка": []any{ref}}) || table["truncated"] != true ||
		!reflect.DeepEqual(table["schema"], schema) || table["base"] != "synthetic" ||
		!reflect.DeepEqual(table["diagnostics"], object{"execution_ms": json.Number("7")}) {
		t.Fatal("bad table response", err, table)
	}
	args["result_format"] = "auto"
	if got := call(args, body); !reflect.DeepEqual(got, table) {
		t.Fatal("auto did not return the smaller table", got)
	}
	// The next call omits the option. Its parameter is the recovered object,
	// not its numeric dictionary index or a copy of the input fixture.
	delete(args, "result_format")
	args["params"] = object{"Контрагент": restored[0].(object)["Ссылка"]}
	args["query"] = "ВЫБРАТЬ &Контрагент КАК Ссылка"
	args["include_schema"] = false
	legacy := object{"success": true, "data": []any{object{"Ссылка": ref}}}
	if got := call(args, legacy); !reflect.DeepEqual(got, legacy) {
		t.Fatal("changed legacy result", got)
	}
	args["result_format"] = "auto"
	if got := call(args, legacy); !reflect.DeepEqual(got, legacy) {
		t.Fatal("auto enlarged the smaller JSON result", got)
	}
	if got := call(args, failure("denied")); !reflect.DeepEqual(got, failure("denied")) {
		t.Fatal("changed error", got)
	}
	if history != nil && client != nil {
		checkQueryHistory(t, history, l.name, protocol, issued)
	}
}

func queryHostRequest(t *testing.T, handler http.Handler, lease, method, path string, body object) object {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(queryJSON(t, body)))
	req.Header.Set("X-MCP-Host-Lease", lease)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: HTTP %d", path, rec.Code)
	}
	return readQueryJSON(t, rec.Body.Bytes())
}

func checkQueryHistory(t *testing.T, history *callHistory, channel, protocol string, issued map[string]int) {
	t.Helper()
	filter := url.Values{"channel": {channel}, "tool": {"execute_query"}}
	waitParityHandoff(t, "query history", func() bool {
		summary := readMonitor(t, history, "stats", filter)["totals"].(totals)
		return summary.Count == len(issued)+1 && summary.Active == 0
	})
	calls := readMonitor(t, history, "log", filter)["calls"].([]callRecord)
	for _, item := range calls {
		if item.Transport != protocol {
			t.Fatal("wrong protocol", item)
		}
		if item.Job == "" {
			if item.Reason != "invalid_params" {
				t.Fatal("unexpected refusal", item)
			}
			continue
		}
		card := readMonitor(t, history, "call", url.Values{"channel": {channel}, "id": {item.ID}})
		record := card["call"].(callRecord)
		n, ok := issued[item.Job]
		if !ok || (n < 0 && record.Rows != nil) || (n >= 0 && (record.Rows == nil || *record.Rows != int64(n))) {
			t.Fatal("wrong row count", record)
		}
		raw := string(queryJSON(t, card))
		for _, value := range []string{"ref_columns", "Покупатель 17", "ВЫБРАТЬ", "УникальныйИдентификатор"} {
			if strings.Contains(raw, value) {
				t.Fatal("query data in history", value)
			}
		}
		delete(issued, item.Job)
	}
	if len(issued) > 0 {
		t.Fatal("job missing from history", issued)
	}
}
