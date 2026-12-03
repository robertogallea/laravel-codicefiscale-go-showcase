// Package features is the showcase's fixed catalogue of nine features, in tour
// order: the hero tool's three modes, then the Explore playgrounds, then the
// People directory. The home list and every feature page's Previous/Next rail
// read this one list, so they always agree on what "next" means.
package features

import "fmt"

// Feature is one feature of the catalogue.
type Feature struct {
	// Key is a stable identifier, also the middle of the translation keys.
	Key string
	// Quadro is the short code echoing a tax-form section, such as `CF·1` or `OM`.
	Quadro string
	// Path is the page's path and query string.
	Path string
	// HeadingKey is the translation key of the heading.
	HeadingKey string
	// DescriptionKey is the translation key of the one-line description.
	DescriptionKey string
}

func feature(key, quadro, path string) Feature {
	return Feature{
		Key:            key,
		Quadro:         quadro,
		Path:           path,
		HeadingKey:     "messages.home.features." + key + ".heading",
		DescriptionKey: "messages.home.features." + key + ".description",
	}
}

// All is the nine features, in order.
var All = []Feature{
	feature("calculate", "CF·1", "/"),
	feature("decode", "CF·2", "/?mode=decode"),
	feature("person_matching", "CF·3", "/?mode=decode&match=1"),
	feature("omocodia", "OM", "/explore/omocodia"),
	feature("repository_swap", "RS", "/explore/repositories"),
	feature("birth_date_resolver", "BD", "/explore/birth-date-resolver"),
	feature("birthplace_history", "BH", "/explore/birthplace-history"),
	feature("validation_rule", "VR", "/explore/validation-rule"),
	feature("people", "PD", "/people"),
}

// Frame is what a feature page's frame needs: where the page sits in the
// catalogue and its neighbours, which wrap around at both ends.
type Frame struct {
	// Feature is the page's own feature.
	Feature Feature
	// Position is the page's 1-based position in the catalogue.
	Position int
	// Total is the size of the catalogue.
	Total int
	// Prev is the feature before this one; the last feature for the first.
	Prev Feature
	// Next is the feature after this one; the first feature for the last.
	Next Feature
}

// FrameOf returns the frame of the feature with this key. It panics when no
// feature has the key, because pages are written against the catalogue.
func FrameOf(key string) Frame {
	for index, feature := range All {
		if feature.Key != key {
			continue
		}
		total := len(All)

		return Frame{
			Feature:  feature,
			Position: index + 1,
			Total:    total,
			Prev:     All[(index+total-1)%total],
			Next:     All[(index+1)%total],
		}
	}

	panic(fmt.Sprintf("no feature %q in the catalogue", key))
}
