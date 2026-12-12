package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
	"github.com/kensantoso/snag-mcp/internal/shop"
)

// A store whose stock lookup fails gives a lookup_failed line that says why,
// not stock_unknown, and the pick list's text says the check failed rather
// than sending the user to the desk. This is what a run of 429s produced in
// the agent benchmark: every line "stock unknown".
func TestFailedLookupIsReportedAsFailed(t *testing.T) {
	f := newFakeBunnings(t)
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/fulfillment"):
			w.WriteHeader(http.StatusBadGateway)
			w.Write([]byte(`{"statusDetails":{"state":"FAILURE","errorCode":"SYS-5002","description":"upstream timeout"}}`))
		case strings.HasPrefix(r.URL.Path, "/_apis/v1/item-api/locations"):
			w.Write([]byte(`{"statusDetails":{"state":"SUCCESS"},"data":[{"inStoreLocations":[{"aisle":"7","bay":"3"}]}]}`))
		default:
			f.Config.Handler.ServeHTTP(w, r)
		}
	}))
	defer gw.Close()
	api := bunnings.New(2)
	api.AuthURL, api.BaseURL = f.URL+"/connect/authorize", gw.URL+"/_apis"
	d := &Deps{API: api}

	raws := referenceRaws(t)
	st := shop.Store{ID: "0101", Name: "Northfield"}
	lines := d.storeLines(context.Background(), st, []listItem{{"9100002", 1}}, raws)
	l := lines[0]
	if l.Status != shop.LookupFailed || !strings.Contains(l.Problem, "upstream timeout") {
		t.Fatalf("line %+v, want lookup_failed with the reason", l)
	}
	if l.Aisle != "7" || l.Bay != "3" {
		t.Errorf("the aisle lookup worked, so the line keeps its place: %+v", l)
	}
	pl := &pickList{Store: st, Lines: lines, Total: shop.Total(lines)}
	text := pickSummary(pl, shop.Load{}, nil, nil, "", false)
	if !strings.Contains(text, "could not be checked just now (9100002)") || !strings.Contains(text, "not the store's answer") {
		t.Errorf("summary does not say the check failed:\n%s", text)
	}
}

// Details that could not be read are listed as not read, with why, and are
// kept out of weight unknown, which means the listing publishes none.
func TestDetailsNotReadAreNotUnknown(t *testing.T) {
	l := load([]listItem{{"9100002", 2}}, referenceRaws(t), nil, map[string]error{"9100002": &bunnings.RateLimitedError{Host: "gw"}})
	if len(l.WeightUnknown) != 0 || len(l.SizeUnknown) != 0 || len(l.DetailsNotRead) != 1 || !strings.Contains(l.DetailsProblem, "limiting requests") {
		t.Fatalf("load %+v", l)
	}
	if s := loadLine(l); !strings.Contains(s, "details could not be read just now for 1 item(s)") {
		t.Errorf("load line %q", s)
	}
}
