package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A 429 reaches the model as a tool error that says when to try again and how
// to avoid it, not a bare HTTP status.
func TestRateLimitedToolError(t *testing.T) {
	f := newFakeBunnings(t)
	limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_apis/v1/coveo/search" {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		f.Config.Handler.ServeHTTP(w, r)
	}))
	defer limited.Close()
	f.search = func(q, aq string) []bunnings.Raw { return nil }
	api := bunnings.New(2)
	api.AuthURL, api.BaseURL = f.URL+"/connect/authorize", limited.URL+"/_apis"
	cs := sessionFor(t, api)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "search_products", Arguments: map[string]any{"query": "drill bit", "location": "3194"}})
	if err != nil || !res.IsError {
		t.Fatalf("want a tool error: %v %+v", err, res)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	for _, want := range []string{"limiting requests", "until", "repeat only the call that failed", "store \"any\""} {
		if !strings.Contains(text, want) {
			t.Errorf("error %q lacks %q", text, want)
		}
	}
}
