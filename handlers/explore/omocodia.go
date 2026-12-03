// Package explore holds the Explore pages: the playgrounds that show one
// feature of the codice fiscale library each.
package explore

import (
	"html/template"
	"strings"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/web"

	"app/features"
	"app/locale"
)

// The Omocodia playground at `/explore/omocodia`.
//
// Everything lives in the query string, so every state is a linkable GET:
// `code` is the loaded codice fiscale and `switches` is seven `0`/`1`
// characters, one per omocodia-sensitive position in the order of
// codicefiscale.OmocodiaPositionIndexes. Without `switches` the page starts
// from the loaded code's own substitutions.

// sampleCode is the code the page arrives with.
const sampleCode = "RSSMRA95E05F205Z"

// positionKeys is the translation key of each switch's label, in position
// order.
var positionKeys = [7]string{"year_1", "year_2", "day_1", "day_2", "birthplace_1", "birthplace_2", "birthplace_3"}

// Switch is one switch: a link that flips its position.
type Switch struct {
	Key      string
	LabelKey string
	On       bool
	Href     string
}

// Loaded is what a loaded code shows.
type Loaded struct {
	Canonical  string
	Level      int
	Variant    string
	Equivalent bool
	Switches   []Switch
}

// OmocodiaPage is the data of the Omocodia view.
type OmocodiaPage struct {
	Frame  features.Frame
	Code   template.HTML
	Loaded *Loaded
}

// Omocodia is `GET /explore/omocodia`.
func Omocodia(r *web.Request) *web.Response {
	query := r.URL.Query()
	// A submitted blank form is a malformed code (as in PHP); only a missing
	// parameter loads the sample.
	code := strings.TrimSpace(query.Get("code"))
	if code == "" && !query.Has("code") {
		code = sampleCode
	}

	page := OmocodiaPage{Frame: features.FrameOf("omocodia"), Code: locale.Escape(code)}
	// Format only, as in PHP: the check character is not validated.
	if parsed, err := codicefiscale.Parse(code); err == nil {
		page.Loaded = load(parsed, query.Get("switches"))
	}

	return web.View("explore.omocodia", page)
}

func load(code codicefiscale.CodiceFiscale, switches string) *Loaded {
	canonical := code.Canonical()
	chosen, ok := parseSwitches(switches)
	if !ok {
		chosen = code.OmocodiaPositions()
	}
	variant := canonical.OmocodiaVariant(chosen)

	loaded := &Loaded{
		Canonical:  canonical.String(),
		Level:      code.OmocodiaLevel(),
		Variant:    variant.String(),
		Equivalent: variant.IsEquivalentTo(canonical),
	}
	for bit, position := range codicefiscale.OmocodiaPositionIndexes {
		flipped, _ := codicefiscale.OmocodiaPositionsFromBits(chosen.Bits() ^ 1<<bit)
		loaded.Switches = append(loaded.Switches, Switch{
			Key:      positionKeys[bit],
			LabelKey: "messages.omocodia.positions." + positionKeys[bit],
			On:       chosen.Contains(position),
			Href:     "/explore/omocodia?code=" + code.String() + "&switches=" + formatSwitches(flipped),
		})
	}

	return loaded
}

func formatSwitches(positions codicefiscale.OmocodiaPositions) string {
	var text strings.Builder
	for _, position := range codicefiscale.OmocodiaPositionIndexes {
		if positions.Contains(position) {
			text.WriteByte('1')
		} else {
			text.WriteByte('0')
		}
	}

	return text.String()
}

// parseSwitches reads seven `0`/`1` characters; anything else is not a switch
// string.
func parseSwitches(switches string) (codicefiscale.OmocodiaPositions, bool) {
	if len(switches) != len(codicefiscale.OmocodiaPositionIndexes) {
		return 0, false
	}
	var positions []int
	for index, flag := range switches {
		switch flag {
		case '1':
			positions = append(positions, codicefiscale.OmocodiaPositionIndexes[index])
		case '0':
		default:
			return 0, false
		}
	}

	return codicefiscale.OmocodiaPositionsFromIndexes(positions...)
}
