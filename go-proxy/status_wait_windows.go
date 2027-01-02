package main

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"sync"
	"time"
)

const (
	maxStatusWaitMS    = 30000
	statusPollInterval = 200 * time.Millisecond
)

func statusWaitSchema() object {
	return object{"type": "integer", "minimum": 0, "maximum": maxStatusWaitMS,
		"description": "Maximum time to observe the current state in milliseconds. 0 reads it immediately."}
}

func statusWait(args object) (time.Duration, bool) {
	raw, present := args["wait_timeout_ms"]
	if !present {
		return 0, true
	}
	number, ok := raw.(json.Number)
	if !ok {
		return 0, false
	}
	ms, err := number.Float64()
	if err != nil || ms < 0 || ms > maxStatusWaitMS || ms != math.Trunc(ms) {
		return 0, false
	}
	return time.Duration(ms) * time.Millisecond, true
}

// An immediate status request keeps the existing snapshot behavior.
func lockStatusSnapshot(mu *sync.Mutex, wait time.Duration) bool {
	if wait > 0 {
		return mu.TryLock()
	}
	mu.Lock()
	return true
}

// Each read takes its own snapshot. No route lock or journal transaction is
// held while waiting for the next sample. Journal reads share the wait deadline.
// A busy guard or an empty read defers sampling to the next tick.
func waitForStatus(ctx context.Context, wait time.Duration, guard func() (reason string, checked bool),
	read func(context.Context) (object, error), signal func(object) string) (object, error) {
	if wait == 0 {
		return read(ctx)
	}
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	poll := time.NewTicker(min(statusPollInterval, max(10*time.Millisecond, wait/4)))
	defer poll.Stop()
	var last object
	for next := false; ; next = true {
		if next {
			select {
			case <-poll.C:
			case <-waitCtx.Done():
			}
		}
		if waitCtx.Err() != nil {
			break
		}
		reason, checked := guard()
		if reason != "" {
			return failure(reason), nil
		}
		if !checked || waitCtx.Err() != nil {
			continue
		}
		out, err := read(waitCtx)
		reason, checked = guard()
		if reason != "" {
			return failure(reason), nil
		}
		if !checked {
			continue
		}
		if err == nil && out["success"] == true {
			last = out
		}
		if waitCtx.Err() != nil {
			break
		}
		if err != nil || out != nil && out["success"] != true {
			return out, err
		}
		if out == nil {
			continue
		}
		if result := signal(out); result != "" {
			out["wait_result"] = result
			return out, nil
		}
	}
	reason, checked := guard()
	if reason != "" {
		return failure(reason), nil
	}
	// If we cannot check the route at expiry, do not return a previous
	// snapshot that could belong to an owner which has since been replaced.
	if !checked || last == nil {
		return failure("timeout"), nil
	}
	last["wait_result"] = "timeout"
	if ctx.Err() == context.Canceled {
		last["wait_result"] = "cancelled"
	}
	return last, nil
}

func operationWaitSignal(receipt object) string {
	switch receipt["status"] {
	case "queued", "awaiting_approval", "running":
		return ""
	case "unknown":
		return "unknown"
	default:
		return "finished"
	}
}

type operationWaitRouteKey struct{}

func (l *lane) newStatusWaitGuard(ctx context.Context, stamp routeStamp, attached bool) func() (string, bool) {
	route, _ := ctx.Value(protectedReader{}).(*dvcRoute)
	return func() (string, bool) {
		if route != nil && route.revoked.Load() {
			return "consumer_changed", true
		}
		if !l.mutex.TryLock() {
			return "", false
		}
		defer l.mutex.Unlock()
		if !attached {
			stamp, attached = l.registration.route, true
		}
		if l.retired || l.parked || l.host != nil || l.hostReleased ||
			l.ctx != nil && l.ctx.Err() != nil || stamp != l.registration.route {
			return "consumer_changed", true
		}
		c := stamp.owner
		if c == nil {
			return "", true
		}
		if !c.mu.TryLock() {
			return "", false
		}
		defer c.mu.Unlock()
		if c.generation != stamp.generation || c.transport != stamp.transport || c.draining || len(c.forms) == 0 {
			return "consumer_changed", true
		}
		return "", true
	}
}

func (l *lane) getOperation(ctx context.Context, j *journal, id string, wait time.Duration) (object, error) {
	if j == nil || j.db == nil {
		return failure("operation_store_unavailable"), nil
	}
	r, _ := ctx.Value(protectedReader{}).(*dvcRoute)
	stamp, attached := ctx.Value(operationWaitRouteKey{}).(routeStamp)
	return waitForStatus(ctx, wait, l.newStatusWaitGuard(ctx, stamp, attached), func(ctx context.Context) (object, error) {
		out, err := j.snapshotContext(ctx, l.name, id)
		if err == nil && out["error"] == "operation_not_found" && r != nil && r.name == l.name {
			return r.snapshotContext(ctx, id), nil
		}
		return out, err
	}, operationWaitSignal)
}

func (r *dvcRoute) statusWaitGuard(generation string) (string, bool) {
	if !r.mu.TryLock() {
		return "", false
	}
	defer r.mu.Unlock()
	s := r.active
	if r.revoked.Load() || generation != s.generation() {
		return "consumer_changed", true
	}
	if s != nil && s.lease != nil {
		f := s.lease
		if !f.owner.mu.TryLock() {
			return "", false
		}
		owned := f.owner.forms[f.instance] == f || r.reason == "syncing" && f.owner.pending == f
		f.owner.mu.Unlock()
		if !owned {
			return "consumer_changed", true
		}
	}
	return "", true
}

func tryStatusAdapterStamp(owners *channelOwners, name string) (adapterStamp, bool) {
	if !owners.mu.TryLock() {
		return adapterStamp{}, false
	}
	c := owners.channels[strings.ToLower(name)]
	owners.mu.Unlock()
	if c == nil {
		return adapterStamp{}, true
	}
	if !c.mu.TryLock() {
		return adapterStamp{}, false
	}
	defer c.mu.Unlock()
	if c.binding.name != name {
		return adapterStamp{}, true
	}
	local := len(c.forms) > 0 && (c.transport == routeHTTP || c.transport == routeFile)
	return adapterStamp{owner: c, lastLocal: c.lastLocal, local: local}, true
}

func (r *dvcRoute) newStatusWaitGuard(generation string) func() (string, bool) {
	var owners *channelOwners
	if r.h != nil && r.h.registry != nil {
		owners = r.h.owners
	}
	var stamp adapterStamp
	var sampled bool
	return func() (string, bool) {
		if r.revoked.Load() {
			return "consumer_changed", true
		}
		if owners != nil {
			current, checked := tryStatusAdapterStamp(owners, r.name)
			if !checked {
				return "", false
			}
			if current.local || sampled && current != stamp {
				return "consumer_changed", true
			}
			stamp, sampled = current, true
		}
		return r.statusWaitGuard(generation)
	}
}

func (r *dvcRoute) getOperation(ctx context.Context, id string, wait time.Duration, generation string) object {
	read := func(ctx context.Context) (object, error) {
		out := r.snapshotContext(ctx, id)
		if out["error"] != "operation_not_found" {
			return out, nil
		}
		var j *journal
		if wait == 0 {
			j = r.linkedLocalJournalContext(ctx)
		} else {
			var err error
			j, err = r.lookupLocalJournal(ctx)
			if err != nil {
				return operationStoreFailure(err)
			}
		}
		if j == nil {
			return out, nil
		}
		return j.snapshotContext(ctx, r.name, id)
	}
	out, err := waitForStatus(ctx, wait, r.newStatusWaitGuard(generation), read, operationWaitSignal)
	if err != nil {
		return failure("operation_store_unavailable")
	}
	return out
}
