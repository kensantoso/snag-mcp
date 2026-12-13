package shop

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
)

// Treatment values as untidy as Bunnings' own, invented.
var treatments = []string{
	"Un-Treated", "Untreated", "H3", "H4", "CCA H4", "H3 Light Organic Solvent Preservative Treated",
	"Hazard level H2F, for use inside", "H2S", "Tanalith E", "Micropro",
}

func TestMatchAttr(t *testing.T) {
	for want, wantVals := range map[string][]string{
		"untreated":  {"Un-Treated", "Untreated"},
		"Un treated": {"Un-Treated", "Untreated"},
		"H4":         {"H4", "CCA H4"},
		"h3":         {"H3", "H3 Light Organic Solvent Preservative Treated"},
		"H2":         {"Hazard level H2F, for use inside", "H2S"},
		"H2F":        {"Hazard level H2F, for use inside"},
		"tanalith e": {"Tanalith E"},
		"micropro":   {"Micropro"},
		"H5":         nil,
		"":           nil,
		"treated":    {"H3 Light Organic Solvent Preservative Treated"},
	} {
		if got := MatchAttr(want, treatments); !slices.Equal(got, wantVals) {
			t.Errorf("MatchAttr(%q) = %q, want %q", want, got, wantVals)
		}
	}
	grades := []string{"MGP10", "MGP12", "F7", "F17", "GL18"}
	if got := MatchAttr("MGP 10", grades); !slices.Equal(got, []string{"MGP10"}) {
		t.Errorf("MGP 10: %q", got)
	}
	if got := MatchAttr("f7", grades); !slices.Equal(got, []string{"F7"}) {
		t.Errorf("f7: %q", got)
	}
	if got := MatchAttr("spotted gum", []string{"Spotted Gum", "Gum", "Radiata Pine"}); !slices.Equal(got, []string{"Spotted Gum"}) {
		t.Errorf("spotted gum: %q", got)
	}
	if got := AttrQuery("cl_treatment_type", []string{"H4", "CCA H4"}); got != `@cl_treatment_type==("H4","CCA H4")` {
		t.Errorf("AttrQuery = %s", got)
	}
}

func TestTimberOf(t *testing.T) {
	r := bunnings.Raw{"cl_treatment_type": json.RawMessage(`"H3 "`), "cl_structural_grade": json.RawMessage(`"MGP10"`)}
	if got := TimberOf(r); got == nil || *got != (Timber{Treatment: "H3", Grade: "MGP10"}) {
		t.Errorf("TimberOf = %+v", got)
	}
	if TimberOf(bunnings.Raw{}) != nil {
		t.Error("no attributes should be nil")
	}
}
