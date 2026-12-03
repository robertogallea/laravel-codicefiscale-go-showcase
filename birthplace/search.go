// Package birthplace is the birthplace search box's options: a
// BirthPlaceRepository.Search call turned into combobox-ready options, ranked
// and deduplicated by BirthPlaceCode. Every page with a birthplace search box
// uses it. It ports the Rust showcase's birthplace_search module.
//
// Options are ranked by match quality rather than by the repository's
// most-recent-era order: an exact name first, then a name starting with the
// query, then any other substring match. A code-shaped query also looks that
// BirthPlaceCode up, and counts as an exact match. Dedupe keeps the first
// occurrence of a code, so a place with several eras becomes one option, under
// its latest name. Within each tier the options end up alphabetical.
package birthplace

import (
	"cmp"
	"slices"
	"strings"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// limit is how many options a search offers.
const limit = 10

// pool is how many raw name matches are fetched before ranking: headroom for
// exact and prefix matches to surface even when they are not the most recent
// era.
const pool = limit * 5

// Option is one option of the search box.
type Option struct {
	// Code is the BirthPlaceCode the option stands for.
	Code string
	// Label is what the visitor reads: `NAME (CODE)`.
	Label string
}

type ranked struct {
	tier  int
	name  string
	place codicefiscale.BirthPlace
}

// Search is the options for query over repository; none for a blank query.
func Search(repository codicefiscale.BirthPlaceRepository, query string) []Option {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	normalized := codicefiscale.NormalizePlaceName(query)

	var found []ranked
	if place, ok := latestEra(repository, query); ok {
		found = append(found, ranked{tier: 0, place: place})
	}
	max := pool
	for place := range repository.Search(query, codicefiscale.SearchOptions{Limit: &max}) {
		found = append(found, ranked{tier: tier(place, normalized), place: place})
	}
	// Stable, so the repository's recency order decides which era wins a code.
	slices.SortStableFunc(found, func(a, b ranked) int { return cmp.Compare(a.tier, b.tier) })

	seen := map[codicefiscale.BirthPlaceCode]bool{}
	var selected []ranked
	for _, entry := range found {
		if seen[entry.place.Code()] {
			continue
		}
		seen[entry.place.Code()] = true
		entry.name = codicefiscale.NormalizePlaceName(entry.place.Name())
		selected = append(selected, entry)
		if len(selected) == limit {
			break
		}
	}
	slices.SortStableFunc(selected, func(a, b ranked) int {
		return cmp.Or(cmp.Compare(a.tier, b.tier), strings.Compare(a.name, b.name))
	})

	options := make([]Option, 0, len(selected))
	for _, entry := range selected {
		options = append(options, Option{Code: entry.place.Code().String(), Label: label(entry.place)})
	}

	return options
}

// LabelOf is the label of the place a BirthPlaceCode stands for today, as the
// search box shows it; ok is false for a code the repository does not know.
func LabelOf(repository codicefiscale.BirthPlaceRepository, code string) (string, bool) {
	place, ok := latestEra(repository, code)
	if !ok {
		return "", false
	}

	return label(place), true
}

func latestEra(repository codicefiscale.BirthPlaceRepository, text string) (codicefiscale.BirthPlace, bool) {
	code, err := codicefiscale.ParseBirthPlaceCode(text)
	if err != nil {
		return nil, false
	}
	eras := repository.Eras(code)
	if len(eras) == 0 {
		return nil, false
	}

	return eras[len(eras)-1], true
}

func tier(place codicefiscale.BirthPlace, normalizedQuery string) int {
	name := codicefiscale.NormalizePlaceName(place.Name())
	switch {
	case name == normalizedQuery:
		return 0
	case strings.HasPrefix(name, normalizedQuery):
		return 1
	}

	return 2
}

func label(place codicefiscale.BirthPlace) string {
	return place.Name() + " (" + place.Code().String() + ")"
}
