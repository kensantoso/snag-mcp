package tools

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
	"github.com/kensantoso/snag-mcp/internal/shop"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// With a preferred store saved, search results give the price there and the
// text names it as the user's store. In the agent benchmark the results named
// only the nearest stores, and the agent sent the user to the nearest one.
func TestSearchNamesThePreferredStore(t *testing.T) {
	f := newFakeBunnings(t)
	raws := referenceRaws(t)
	f.search = func(q, aq string) []bunnings.Raw { return []bunnings.Raw{raws["9100002"]} }
	api := bunnings.New(2)
	api.AuthURL, api.BaseURL = f.URL+"/connect/authorize", f.URL+"/_apis"
	srv := mcp.NewServer(&mcp.Implementation{Name: "t", Version: "1"}, nil)
	Register(srv, &Deps{API: api, ConfigPath: filepath.Join(t.TempDir(), "config.json")})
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
	if res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "set_location", Arguments: map[string]any{"postcode_or_suburb": "3194", "preferred_store": "0101"}}); err != nil || res.IsError {
		t.Fatalf("set_location: %v %+v", err, res)
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "search_products", Arguments: map[string]any{"query": "drill bit set"}})
	if err != nil || res.IsError {
		t.Fatalf("search: %v %+v", err, res)
	}
	var out searchOut
	b, _ := json.Marshal(res.StructuredContent)
	json.Unmarshal(b, &out)
	if out.PreferredStore == nil || out.PreferredStore.ID != "0101" || len(out.Products) != 1 || out.Products[0].PreferredStore == nil || out.Products[0].PreferredStore.Price != 89 {
		t.Fatalf("out %+v", out)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "The user's store is Northfield.") || !strings.Contains(text, "$89.00 at Northfield") {
		t.Errorf("text does not name the user's store:\n%s", text)
	}
}

// get_product's availability gives the preferred store's price even when
// another store is nearer.
func TestAvailabilityGivesThePreferredStore(t *testing.T) {
	raws := referenceRaws(t)
	res := &bunnings.SearchResult{Results: []bunnings.Raw{raws["9100002"]}}
	stores := []shop.Store{{ID: "0101", Name: "Northfield", DistanceKM: 2}, {ID: "0102", Name: "Southvale", DistanceKM: 6}}
	av := availability(res, "9100002", stores, &getProductOut{}, &StoreRef{ID: "0102", Name: "Southvale"})
	if av.Nearest == nil || av.Nearest.StoreID != "0101" || av.Preferred == nil || av.Preferred.StoreID != "0102" {
		t.Fatalf("availability %+v", av)
	}
}

// The ranking's text marks the user's store, and shows it even when it ranks
// below the first five.
func TestRankSummaryShowsThePreferredStore(t *testing.T) {
	var rs []shop.Ranked
	for i, n := range []string{"A", "B", "C", "D", "E", "F", "Home"} {
		rs = append(rs, shop.Ranked{Store: shop.Store{ID: n, Name: n, DistanceKM: float64(i)}, Of: 1, Preferred: n == "Home"})
	}
	got := rankSummary(rs, 1, Coverage{}, shop.Load{})
	if !strings.Contains(got, "Home, the user's store,") || strings.Contains(got, "- F ") {
		t.Errorf("summary:\n%s", got)
	}
}
