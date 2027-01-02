package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func statusLane(t *testing.T, file bool) *lane {
	t.Helper()
	l := newLane("status")
	l.fileChannel = file
	l.available.Store(true)
	l.registration.channelBinding = channelBinding{name: l.name, database: strings.Repeat("a", 64), file: file}
	l.lastSeen = time.Now()
	id, attempt := uuid.NewString(), uuid.NewString()
	caps := []string{"registration", "connection_diagnostics"}
	l.registration.touch(id, attempt, l.lastSeen)
	if file {
		session := uuid.NewString()
		l.directory = filepath.Join(t.TempDir(), session)
		f := formObservation{formSignal: formSignal{Instance: id, Build: "26.D20.T41", Version: 1,
			Capabilities: append(caps, "presence"), State: "waiting_executor"}, seen: l.lastSeen}
		l.presence = presenceSnapshot{session: session, forms: map[string]formObservation{id: f}}
	} else {
		f := l.registration.forms[id]
		f.report = formReport{instance: id, build: "26.D20.T41", version: 1, capabilities: caps}
		l.registration.forms[id] = f
	}
	return l
}

func TestStatusOptionsMCP(t *testing.T) {
	for _, mode := range []string{"http", "file"} {
		t.Run(mode, func(t *testing.T) {
			l := statusLane(t, mode == "file")
			client := catalogClient(t, toolServer(l, nil, nil, nil))
			list, err := client.ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			tools := map[string]*mcp.Tool{}
			for _, tool := range list.Tools {
				tools[tool.Name] = tool
			}
			call := func(name string, args object) object {
				t.Helper()
				reply, e := client.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
				if e != nil || reply.IsError {
					t.Fatal(e, reply)
				}
				checkCatalogResponse(t, tools[name], reply)
				return reply.StructuredContent.(object)["result"].(object)
			}
			full := call("get_channel_status", object{})
			short := call("get_channel_status", object{"detail": "compact"})
			if full["instances"] == nil || full["detail"] != nil || full["wait_result"] != nil ||
				short["detail"] != "compact" || short["instances"] != nil || short["can_dispatch"] != true ||
				short["database_id"] != full["database_id"] || short["session_count"] != float64(1) {
				t.Fatal(full, short)
			}
			fullJSON, _ := json.Marshal(full)
			shortJSON, _ := json.Marshal(short)
			t.Logf("status payload: full %d bytes, compact %d bytes", len(fullJSON), len(shortJSON))
			if len(shortJSON)*3 >= len(fullJSON)*2 {
				t.Fatal("compact payload sizes", len(shortJSON), len(fullJSON))
			}
			shortList := call("list_channels", object{"detail": "compact"})
			if shortList["detail"] != "compact" || shortList["channel_count"] != float64(1) {
				t.Fatal(shortList)
			}
			if got := call("get_channel_status", object{"detail": "full", "wait_timeout_ms": 0}); got["instances"] == nil || got["wait_result"] != nil {
				t.Fatal(got)
			}
			for _, wait := range []json.Number{"1000.0", "1e3"} {
				if got := call("get_channel_status", object{"detail": "compact", "wait_timeout_ms": wait}); got["wait_result"] != "ready" || got["detail"] != "compact" {
					t.Fatal(wait, got)
				}
			}
			for _, args := range []object{{"detail": "brief"}, {"detail": nil}, {"wait_timeout_ms": nil}, {"wait_timeout_ms": -1},
				{"wait_timeout_ms": 30001}, {"wait_timeout_ms": 0.1}, {"wait_timeout_ms": "10"}, {"typo": true}} {
				if out := call("get_channel_status", args); out["error"] != "invalid_params" {
					t.Fatal(args, out)
				}
			}
			if out := call("list_channels", object{"wait_timeout_ms": 1}); out["error"] != "invalid_params" {
				t.Fatal(out)
			}
			l.mutex.Lock()
			l.active = &job{id: uuid.NewString(), dispatched: true, stage: "running", started: time.Now()}
			l.mutex.Unlock()
			if busy := call("get_channel_status", object{"detail": "compact"}); busy["instances"] == nil || busy["dispatch_reason"] != "channel_busy" {
				t.Fatal(busy)
			}
			if busy := call("list_channels", object{"detail": "compact"}); busy["detail"] != nil {
				t.Fatal(busy)
			}
			if mode == "file" {
				l.mutex.Lock()
				l.active = nil
				for id, form := range l.presence.forms {
					form.State = "paused"
					l.presence.forms[id] = form
				}
				l.mutex.Unlock()
				if got := call("get_channel_status", object{"detail": "compact", "wait_timeout_ms": 20}); got["instances"] == nil || got["wait_result"] != "timeout" {
					t.Fatal(got)
				}
			}
		})
	}
}

func TestStatusOptionsFullFallbacks(t *testing.T) {
	for _, scenario := range []string{"identity", "duplicate", "stale", "capability", "reconciliation"} {
		t.Run(scenario, func(t *testing.T) {
			l := statusLane(t, false)
			id := uuid.NewString()
			switch scenario {
			case "identity":
				l.registration.database = ""
			case "duplicate":
				l.registration.touch(id, uuid.NewString(), l.lastSeen)
			case "stale":
				for id, f := range l.registration.forms {
					f.seen = f.seen.Add(-registrationTTL)
					l.registration.forms[id] = f
				}
			case "capability":
				for id, f := range l.registration.forms {
					f.report.capabilities = nil
					l.registration.forms[id] = f
				}
			case "reconciliation":
				l.pendingHTTP = id
			}
			row, err := l.discoveryStatus(t.Context(), routeStamp{}, true, 0)
			if err != nil || row["detail"] != nil || row["instances"] == nil {
				t.Fatal(row, err)
			}
			if scenario == "reconciliation" && row["operation_id"] != id {
				t.Fatal(row)
			}
		})
	}
}

func TestStatusOptionsChannelWait(t *testing.T) {
	l := statusLane(t, false)
	l.active = &job{id: uuid.NewString(), dispatched: true}
	client := catalogClient(t, toolServer(l, nil, nil, nil))
	if out := catalogCall(t, client, "get_channel_status", object{"wait_timeout_ms": 20}); out["wait_result"] != "timeout" || out["dispatch_reason"] != "channel_busy" {
		t.Fatal(out)
	}
	changed := make(chan struct{})
	go func() {
		defer close(changed)
		time.Sleep(45 * time.Millisecond)
		l.mutex.Lock()
		l.active = nil
		l.mutex.Unlock()
	}()
	out := catalogCall(t, client, "get_channel_status", object{"detail": "compact", "wait_timeout_ms": 2000})
	<-changed
	if out["wait_result"] != "ready" || out["detail"] != "compact" || out["can_dispatch"] != true {
		t.Fatal(out)
	}
	l.mutex.Lock()
	l.pendingHTTP = uuid.NewString()
	l.mutex.Unlock()
	if out := catalogCall(t, client, "get_channel_status", object{"detail": "compact", "wait_timeout_ms": 30000}); out["wait_result"] != "blocked" ||
		out["instances"] == nil || out["operation_id"] == nil {
		t.Fatal(out)
	}
}

func TestStatusOptionsWaitWithFileIOPending(t *testing.T) {
	l := statusLane(t, true)
	l.diag.ioSince = time.Now().Add(-2 * time.Second)
	client := catalogClient(t, toolServer(l, nil, nil, nil))
	got := catalogCall(t, client, "get_channel_status", object{"detail": "compact", "wait_timeout_ms": 20})
	if got["wait_result"] != "timeout" || got["admission"] != "checking" {
		t.Fatal(got)
	}
}

func TestStatusOptionsWaitCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	out, err := waitForStatus(ctx, 10*time.Second, func() (string, bool) { return "", true }, func(context.Context) (object, error) {
		return object{"success": true, "status": "running"}, nil
	}, func(object) string {
		cancel()
		return ""
	})
	if err != nil || out["wait_result"] != "cancelled" || out["status"] != "running" {
		t.Fatal(out, err)
	}
}

func TestStatusOptionsWaitBusyLocks(t *testing.T) {
	l := statusLane(t, false)
	j := admissionJournal(t)
	h := &dvcHub{owners: &channelOwners{}, registry: &channelRegistry{}, j: j}
	r := &dvcRoute{h: h, name: "status"}
	lease, reason := h.owners.reserve(channelBinding{name: r.name, database: strings.Repeat("a", 64)}, routeDVC, uuid.NewString(), uuid.NewString())
	if reason != "" || !lease.commit() {
		t.Fatal(reason)
	}
	local := func(ctx context.Context, wait time.Duration) object {
		out, _ := l.discoveryStatus(ctx, routeStamp{}, true, wait)
		return out
	}
	localOperation := func(ctx context.Context, wait time.Duration) object {
		out, _ := l.getOperation(ctx, j, uuid.NewString(), wait)
		return out
	}
	dvc := func(ctx context.Context, wait time.Duration) object {
		return r.discoveryStatus(ctx, "", true, wait)
	}
	dvcOperation := func(ctx context.Context, wait time.Duration) object {
		return r.getOperation(ctx, uuid.NewString(), wait, "")
	}
	for _, tt := range []struct {
		name string
		mu   *sync.Mutex
		read func(context.Context, time.Duration) object
	}{
		{"local status", &l.mutex, local},
		{"local operation", &l.mutex, localOperation},
		{"DVC status", &r.mu, dvc},
		{"DVC operation", &r.mu, dvcOperation},
		{"DVC adapter index", &h.owners.mu, dvc},
		{"DVC channel owner", &lease.owner.mu, dvc},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.mu.Lock()
			defer tt.mu.Unlock()
			done := make(chan object, 1)
			go func() { done <- tt.read(t.Context(), 30*time.Millisecond) }()
			select {
			case out := <-done:
				if out["error"] != "timeout" || out["channel"] != nil || out["operation_id"] != nil {
					t.Fatal(out)
				}
			case <-time.After(time.Second):
				t.Fatal("wait exceeded the deadline while the lock was held")
			}

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			go func() { done <- tt.read(ctx, 10*time.Second) }()
			timer := time.AfterFunc(20*time.Millisecond, cancel)
			defer timer.Stop()
			select {
			case out := <-done:
				if out["error"] != "timeout" || out["channel"] != nil || out["operation_id"] != nil {
					t.Fatal(out)
				}
			case <-time.After(time.Second):
				t.Fatal("cancellation did not interrupt the wait on a busy lock")
			}
		})
	}
}

func TestStatusOptionsWaitLocalHandoff(t *testing.T) {
	h := &dvcHub{owners: &channelOwners{}, registry: &channelRegistry{}}
	binding := channelBinding{name: "status", database: strings.Repeat("a", 64)}
	r := &dvcRoute{h: h, name: binding.name, db: binding.database}
	lease, reason := h.owners.reserve(binding, routeDVC, uuid.NewString(), uuid.NewString())
	if reason != "" || !lease.commit() {
		t.Fatal(reason)
	}
	lease.leave()
	lease.owner.reconciled(lease.generation)

	observed := make(chan struct{}, 1)
	done := make(chan object, 1)
	guard := r.newStatusWaitGuard("")
	go func() {
		row, _ := waitForStatus(t.Context(), 2*time.Second, guard, func(context.Context) (object, error) {
			select {
			case observed <- struct{}{}:
			default:
			}
			return r.status(), nil
		}, dispatchSignal)
		done <- row
	}()
	select {
	case <-observed:
	case <-time.After(time.Second):
		t.Fatal("idle protected route was not sampled")
	}
	local, reason := h.owners.reserve(binding, routeHTTP, uuid.NewString(), uuid.NewString())
	if reason != "" || !local.commit() {
		t.Fatal(reason)
	}
	select {
	case out := <-done:
		if out["error"] != "consumer_changed" || out["channel"] != nil {
			t.Fatal(out)
		}
	case <-time.After(time.Second):
		t.Fatal("wait did not stop after the local adapter became active")
	}
}

func TestStatusOptionsLocalOwnershipChange(t *testing.T) {
	l := statusLane(t, false)
	j := admissionJournal(t)
	id, created, err := j.reserve(l, lookupArgs{RequestID: "changing-owner", Code: "test", ExecutionContext: "server"}, "", nil)
	if err != nil || !created {
		t.Fatal(id, created, err)
	}
	ctx := context.WithValue(t.Context(), operationWaitRouteKey{}, routeStamp{})
	changed := make(chan struct{})
	go func() {
		defer close(changed)
		time.Sleep(45 * time.Millisecond)
		l.mutex.Lock()
		l.parked = true
		l.mutex.Unlock()
	}()
	out, err := l.getOperation(ctx, j, id, 2*time.Second)
	<-changed
	if err != nil || out["error"] != "consumer_changed" || out["operation_id"] != nil {
		t.Fatal(out, err)
	}
	receipt, err := j.snapshot(l.name, id)
	if err != nil || receipt["status"] != "queued" {
		t.Fatal(receipt, err)
	}
}

func TestStatusOptionsOperationWait(t *testing.T) {
	j := admissionJournal(t)
	l := statusLane(t, false)
	index, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	client := catalogClient(t, toolServer(l, j, index, nil))
	id, created, err := j.reserve(l, lookupArgs{RequestID: "wait-test", Code: "test", ExecutionContext: "server"}, "", nil)
	if err != nil || !created || j.running(id) != nil {
		t.Fatal(id, created, err)
	}
	get := func(wait int) object {
		return catalogCall(t, client, "get_operation", object{"operation_id": id, "wait_timeout_ms": wait})
	}
	if out := get(0); out["status"] != "running" || out["wait_result"] != nil {
		t.Fatal(out)
	}
	if out := get(20); out["status"] != "running" || out["wait_result"] != "timeout" || out["result_available"] != false {
		t.Fatal(out)
	}
	if out := get(30001); out["error"] != "invalid_wait_timeout" {
		t.Fatal(out)
	}
	if out := catalogCall(t, client, "get_operation", object{"operation_id": uuid.NewString(), "wait_timeout_ms": 30000}); out["error"] != "operation_not_found" {
		t.Fatal(out)
	}
	finished := make(chan error, 1)
	go func() {
		time.Sleep(45 * time.Millisecond)
		finished <- j.finish(id, object{"success": false, "error": "test_error"})
	}()
	out := get(2000)
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	if out["wait_result"] != "finished" || out["status"] != "failed" || out["result"].(object)["error"] != "test_error" {
		t.Fatal(out)
	}
	if out := catalogCall(t, client, "get_operation_by_request_id", object{"request_id": "wait-test"}); out["wait_result"] != nil || out["status"] != "failed" {
		t.Fatal(out)
	}
	id, created, err = j.reserve(l, lookupArgs{RequestID: "unknown", Code: "test", ExecutionContext: "server"}, "", nil)
	if err != nil || !created || j.abandon(id, "reconciling") != nil {
		t.Fatal(id, created, err)
	}
	if out := get(30000); out["status"] != "unknown" || out["wait_result"] != "unknown" || out["result_available"] != false {
		t.Fatal(out)
	}
	dispatchCount(t, j, "SELECT count(*) FROM operations", 2)
	dispatchCount(t, j, "SELECT count(*) FROM http_delivery", 0)
	dispatchCount(t, j, "SELECT count(*) FROM file_dispatch", 0)
}

func TestStatusOptionsDVC(t *testing.T) {
	h := testDVCHub(t)
	m := testHello()
	w := localDVC(t, h)
	gen := boundDVC(t, h, w, m, nil)
	r := h.routes[m.Channel]
	if syncing := r.invoke(t.Context(), "get_channel_status", object{"wait_timeout_ms": json.Number("20")}); syncing["link"] != "syncing" || syncing["wait_result"] != "timeout" {
		t.Fatal(syncing)
	}
	readyDVC(t, h, w, gen)
	client := clientDVC(t, h, m.Channel)
	get := func(wait int) object {
		return catalogCall(t, client, "get_channel_status", object{"detail": "compact", "wait_timeout_ms": wait})
	}
	if out := get(1000); out["wait_result"] != "ready" || out["instances"] == nil || !freshContact(out["transport_contact"]) ||
		out["form_contact"].(object)["state"] != "unknown" {
		t.Fatal(out)
	}
	func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.active.formSeen = time.Now()
		r.active.monitorFields = object{"epf_version": "26.D20.T41"}
	}()
	if out := get(0); out["detail"] != "compact" || out["instances"] != nil || out["link"] != "online" {
		t.Fatal(out)
	}
	if out := catalogCall(t, client, "list_channels", object{"detail": "compact"}); out["detail"] != "compact" || out["channel_count"] != float64(1) {
		t.Fatal(out)
	}
	r.occupied.Store(true)
	if out := get(20); out["wait_result"] != "timeout" || out["instances"] == nil || out["dispatch_reason"] != "channel_busy" {
		t.Fatal(out)
	}
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		time.Sleep(45 * time.Millisecond)
		r.revoked.Store(true)
	}()
	out := get(2000)
	<-closed
	if out["error"] != "consumer_changed" || out["instances"] != nil {
		t.Fatal(out)
	}
	dispatchCount(t, h.j, "SELECT count(*) FROM operations", 0)
	dispatchCount(t, h.j, "SELECT count(*) FROM dvc_delivery", 0)
}

func TestStatusOptionsDVCOperationWait(t *testing.T) {
	h := testDVCHub(t)
	m := testHello()
	m.Tools = append(m.Tools, "execute_code")
	w := localDVC(t, h)
	gen := boundDVC(t, h, w, m, nil)
	readyDVC(t, h, w, gen)
	r := h.routes[m.Channel]
	client := clientDVC(t, h, m.Channel)
	start := r.invoke(t.Context(), "execute_code_operation", object{"code": "Результат = 1;", "request_id": "dvc-wait", "wait_timeout_ms": json.Number("0")})
	req := receiveDVC(t, w, dRequest)
	id := req["operation_id"]
	if id == nil || start["operation_id"] != id {
		t.Fatal(start, req)
	}
	get := func(wait int) object {
		return catalogCall(t, client, "get_operation", object{"operation_id": id, "wait_timeout_ms": wait})
	}
	if out := get(20); out["wait_result"] != "timeout" || out["status"] != "queued" {
		t.Fatal(out)
	}
	running := keyDVC(req)
	running["generation"], running["state"] = gen, "running"
	sendDVC(t, w, dState, running)
	waited := make(chan object, 1)
	go func() {
		waited <- r.invoke(t.Context(), "get_operation", object{"operation_id": id, "wait_timeout_ms": json.Number("2000")})
	}()
	resultDVC(t, w, gen, req, "observed")
	select {
	case out := <-waited:
		if out["wait_result"] != "finished" || out["status"] != "succeeded" || out["result_available"] != true {
			t.Fatal(out)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("DVC operation wait did not exit")
	}
	dispatchCount(t, h.j, "SELECT count(*) FROM operations", 1)
	dispatchCount(t, h.j, "SELECT count(*) FROM dvc_delivery", 1)
}
