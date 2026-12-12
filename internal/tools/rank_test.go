package tools

import (
	"strings"
	"testing"

	"github.com/kensantoso/snag-mcp/internal/shop"
)

// The ranking's text gives each store's count of every line, with the status
// where it is not plain in stock.
func TestRankSummaryGivesCounts(t *testing.T) {
	n, few := 5907, 5
	rs := []shop.Ranked{{Store: shop.Store{ID: "0101", Name: "Northfield"}, Fillable: 1, Of: 3, Stock: []shop.ItemStock{
		{ItemNumber: "9100004", Status: shop.InStock, Stock: &n},
		{ItemNumber: "9100002", Status: shop.Short, Stock: &few},
		{ItemNumber: "9100001", Status: shop.NotSoldHere},
	}}}
	got := rankSummary(rs, 3, Coverage{StoresCovered: 1, StoresInRadius: 1}, shop.Load{})
	if want := "stock 9100004 5907, 9100002 5 short, 9100001 not_sold_here"; !strings.Contains(got, want) {
		t.Errorf("summary lacks %q:\n%s", want, got)
	}
}
