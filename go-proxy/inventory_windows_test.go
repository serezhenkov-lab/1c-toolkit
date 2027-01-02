package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// Export the two client-visible input catalogs without opening a channel.
// A session can see fewer tools when a capability is unavailable.
func TestToolkitInventory(t *testing.T) {
	defs, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	l := newLane("audit")
	l.fileChannel = true
	l.directory = "demo"
	f := formObservation{seen: time.Now()}
	f.Version = 1
	for n, d := range defs {
		if d.Scope == "diagnostic" {
			f.Capabilities = append(f.Capabilities, "diag_"+n)
		}
	}
	l.presence = presenceSnapshot{session: "demo", forms: map[string]formObservation{"x": f}}
	c := catalogClient(t, toolServerWithDebugger(l, nil, defs, nil, &fileDebugger{lane: l}))
	got, err := c.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tools) != 44 || len(agentTools) != 24 {
		t.Fatalf("review inventory and evaluation cases: got %d Toolkit + %d Agent tools", len(got.Tools), len(agentTools))
	}
	inventory := map[string]object{}
	add := func(name, description string, schema any) {
		if inventory[name] != nil || name == "" || strings.TrimSpace(description) == "" || schema == nil {
			t.Fatalf("duplicate or incomplete definition: %q", name)
		}
		inventory[name] = object{"name": name, "description": description, "inputSchema": schema}
	}
	for _, v := range got.Tools {
		add(v.Name, v.Description, v.InputSchema)
	}
	for _, a := range agentTools {
		add(a.name, a.description, a.schema())
	}
	if path := os.Getenv("TEST_TOOLKIT_CATALOG"); path != "" {
		b, err := json.Marshal(inventory)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
