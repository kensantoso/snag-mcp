package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// check_list goes to the store it is given, else to the saved preferred
// store, but ranks every store when asked for "any" or when the call is for
// somewhere other than the saved location.
func TestListStore(t *testing.T) {
	saved := &StoreRef{ID: "0101", Name: "Northfield"}
	for _, c := range []struct {
		arg, location, want string
		preferred           bool
		saved               *StoreRef
	}{
		{"", "", "0101", true, saved},
		{"  ", "", "0101", true, saved},
		{"any", "", "", false, saved},
		{"ANY", "", "", false, saved},
		{"0202", "", "0202", false, saved},
		{"", "6000", "", false, saved},
		{"", "", "", false, nil},
	} {
		got, preferred := listStore(c.arg, c.location, c.saved)
		if got != c.want || preferred != c.preferred {
			t.Errorf("listStore(%q, %q, %v) = %q, %v; want %q, %v", c.arg, c.location, c.saved, got, preferred, c.want, c.preferred)
		}
	}
}

// set_location saves the store the user names, by name, as the fake's one
// store's id; a later location change keeps it, and "none" forgets it.
func TestPreferredStoreSaved(t *testing.T) {
	f := newFakeBunnings(t)
	api := bunnings.New(2)
	api.AuthURL, api.BaseURL = f.URL+"/connect/authorize", f.URL+"/_apis"
	cfg := filepath.Join(t.TempDir(), "config.json")
	srv := mcp.NewServer(&mcp.Implementation{Name: "t", Version: "1"}, nil)
	Register(srv, &Deps{API: api, ConfigPath: cfg})
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	call := func(args map[string]any) setLocationOut {
		t.Helper()
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "set_location", Arguments: args})
		if err != nil || res.IsError {
			t.Fatalf("set_location %v: %v %+v", args, err, res)
		}
		var out setLocationOut
		b, _ := json.Marshal(res.StructuredContent)
		json.Unmarshal(b, &out)
		return out
	}
	saved := func() config {
		t.Helper()
		b, err := os.ReadFile(cfg)
		if err != nil {
			t.Fatal(err)
		}
		var c config
		json.Unmarshal(b, &c)
		return c
	}

	out := call(map[string]any{"postcode_or_suburb": "3194", "preferred_store": "northfield"})
	if out.PreferredStore == nil || *out.PreferredStore != (StoreRef{"0101", "Northfield"}) {
		t.Fatalf("preferred store %+v", out.PreferredStore)
	}
	if c := saved(); c.Store == nil || c.Store.ID != "0101" || c.Location == nil || c.Location.Postcode != "3194" {
		t.Fatalf("config %+v", c)
	}
	call(map[string]any{"postcode_or_suburb": "3192"})
	if c := saved(); c.Store == nil || c.Store.ID != "0101" || c.Location.Postcode != "3192" {
		t.Fatalf("after a new location, config %+v", c)
	}
	if out := call(map[string]any{"postcode_or_suburb": "3192", "preferred_store": "none"}); out.PreferredStore != nil {
		t.Fatalf("after none, preferred store %+v", out.PreferredStore)
	}
	if c := saved(); c.Store != nil {
		t.Fatalf("after none, config %+v", c)
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "set_location", Arguments: map[string]any{"postcode_or_suburb": "3192", "preferred_store": "Nowhere Special"}})
	if err != nil || !res.IsError {
		t.Fatalf("an unknown store: %v %+v", err, res)
	}
}
