package shop

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
)

// TimberAttrs are the timber attributes search can filter on: the argument
// name and the Coveo field holding it.
var TimberAttrs = []struct{ Arg, Field string }{
	{"treatment", "cl_treatment_type"},
	{"grade", "cl_structural_grade"},
	{"species", "cl_timber_species"},
}

// Timber is a hit's timber attributes, as published, without the stray spaces
// some values carry.
type Timber struct {
	Treatment string `json:"treatment,omitempty"`
	Grade     string `json:"grade,omitempty"`
	Species   string `json:"species,omitempty"`
	Uses      string `json:"common_uses,omitempty"`
}

// TimberFields are the raw fields TimberOf reads.
var TimberFields = []string{"cl_treatment_type", "cl_structural_grade", "cl_timber_species", "cl_common_uses"}

// TimberOf is a hit's timber attributes, or nil when it publishes none.
func TimberOf(r bunnings.Raw) *Timber {
	s := func(k string) string { return strings.TrimSpace(r.Str(k)) }
	t := Timber{s("cl_treatment_type"), s("cl_structural_grade"), s("cl_timber_species"), s("cl_common_uses")}
	if t == (Timber{}) {
		return nil
	}
	return &t
}

var hazardRE = regexp.MustCompile(`^h[1-6][fs]?$`)

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// MatchAttr picks the published values of an attribute that the user's word
// names. The values are Bunnings' own and untidy ("Un-Treated" and
// "Untreated"; "H3", "CCA H4" and "H3 Light Organic Solvent Preservative
// Treated"), so the match is by word, not by equality:
//   - "untreated" matches any spelling of untreated;
//   - a hazard level, "H3", matches values naming that level, and "H2" its
//     F and S variants (H2F, H2S); a value naming only a preservative
//     ("Tanalith E") names no level and is not matched by one;
//   - anything else matches values holding each of its words ("spotted gum"),
//     or the words run together ("MGP 10" is MGP10), but never an untreated
//     value, which "treated" would otherwise find.
func MatchAttr(want string, values []string) []string {
	ws := words(want)
	compact := strings.Join(ws, "")
	if compact == "" {
		return nil
	}
	var out []string
	for _, v := range values {
		vs := words(v)
		has := func(w string) bool {
			for _, x := range vs {
				if x == w {
					return true
				}
			}
			return false
		}
		var ok bool
		switch {
		case compact == "untreated":
			ok = strings.Contains(strings.Join(vs, ""), "untreated")
		case hazardRE.MatchString(compact):
			ok = has(compact) || (len(compact) == 2 && (has(compact+"f") || has(compact+"s")))
		case strings.Contains(strings.Join(vs, ""), "untreated"):
			// "treated" is not a word of "Un-Treated".
		default:
			ok = has(compact)
			if !ok {
				ok = true
				for _, w := range ws {
					ok = ok && has(w)
				}
			}
		}
		if ok && !strings.Contains(v, "\"") {
			out = append(out, v)
		}
	}
	return out
}

// AttrQuery restricts a search to items whose field holds one of the values.
func AttrQuery(field string, values []string) string {
	q := make([]string, len(values))
	for i, v := range values {
		q[i] = fmt.Sprintf("%q", v)
	}
	return "@" + field + "==(" + strings.Join(q, ",") + ")"
}
