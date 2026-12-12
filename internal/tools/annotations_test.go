package tools

import (
	"context"
	"testing"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
)

// Every tool has a title and says what it touches. With no annotations a
// client must assume a tool is destructive and may ask before each call; the
// four lookups are read-only, and set_location replaces saved settings.
func TestToolsAreAnnotated(t *testing.T) {
	cs := sessionFor(t, bunnings.New(1))
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	readOnly := map[string]bool{"search_products": true, "get_product": true, "get_reviews": true, "check_list": true, "set_location": false}
	for _, tool := range res.Tools {
		want, ok := readOnly[tool.Name]
		if !ok {
			continue
		}
		delete(readOnly, tool.Name)
		a := tool.Annotations
		if tool.Title == "" || a == nil {
			t.Errorf("%s: title %q, annotations %+v", tool.Name, tool.Title, a)
			continue
		}
		if a.ReadOnlyHint != want || !a.IdempotentHint || a.OpenWorldHint == nil || !*a.OpenWorldHint {
			t.Errorf("%s: annotations %+v, want readOnly %v, idempotent, open world", tool.Name, a, want)
		}
	}
	if len(readOnly) > 0 {
		t.Errorf("tools not listed: %v", readOnly)
	}
}
