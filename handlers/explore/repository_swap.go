package explore

import (
	"iter"
	"slices"
	"strings"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/features"
	"app/handlers/home"
)

// referenceDate is today on the framework's clock, as the core's Date.
func referenceDate(r *web.Request) codicefiscale.Date {
	return codicefiscale.Date(date.Today(r))
}

// The Repository swap Explore page at `/explore/repositories`.
//
// One fixed code is resolved through two implementations of
// BirthPlaceRepository: the real repository (the adapter's, which the hero tool
// always uses) and the Demo repository defined here. The choice is the
// `?repository=` query, so each state is a linkable GET. The Demo repository
// is never registered with the application.

// DemoRepository is the Demo repository: three fictional foreign places, each
// valid from 0001-01-01 with no end. Their `X` codes never occur in real data,
// so they cannot collide with it.
type DemoRepository struct {
	places []codicefiscale.BirthPlace
}

// NewDemoRepository is the three places: Atlantis, Narnia and Wakanda.
func NewDemoRepository() *DemoRepository {
	epoch := codicefiscale.Date{Year: 1, Month: 1, Day: 1}
	place := func(code, name, country string) codicefiscale.BirthPlace {
		placeCode, err := codicefiscale.ParseBirthPlaceCode(code)
		if err != nil {
			panic(err)
		}
		countryCode, err := codicefiscale.ParseCountryCode(country)
		if err != nil {
			panic(err)
		}
		built, err := codicefiscale.NewForeignBirthPlace(placeCode, name, countryCode, epoch, nil)
		if err != nil {
			panic(err)
		}

		return built
	}

	return &DemoRepository{places: []codicefiscale.BirthPlace{
		place("X001", "Atlantis", "ATL"),
		place("X002", "Narnia", "NAR"),
		place("X003", "Wakanda", "WKD"),
	}}
}

// Eras implements codicefiscale.BirthPlaceRepository.
func (d *DemoRepository) Eras(code codicefiscale.BirthPlaceCode) []codicefiscale.BirthPlace {
	var eras []codicefiscale.BirthPlace
	for _, place := range d.places {
		if place.Code() == code {
			eras = append(eras, place)
		}
	}
	slices.SortStableFunc(eras, func(a, b codicefiscale.BirthPlace) int { return a.ValidFrom().Compare(b.ValidFrom()) })

	return eras
}

// Find implements codicefiscale.BirthPlaceRepository.
func (d *DemoRepository) Find(code codicefiscale.BirthPlaceCode, on codicefiscale.Date) (codicefiscale.BirthPlace, bool) {
	for _, place := range d.places {
		if place.Code() == code && place.WasValidOn(on) {
			return place, true
		}
	}

	return nil, false
}

// Search implements codicefiscale.BirthPlaceRepository.
func (d *DemoRepository) Search(name string, opts codicefiscale.SearchOptions) iter.Seq[codicefiscale.BirthPlace] {
	needle := codicefiscale.NormalizePlaceName(name)

	return func(yield func(codicefiscale.BirthPlace) bool) {
		yielded := 0
		for _, place := range d.places {
			if opts.On != nil && !place.WasValidOn(*opts.On) {
				continue
			}
			if !strings.Contains(codicefiscale.NormalizePlaceName(place.Name()), needle) {
				continue
			}
			if opts.Limit != nil && yielded >= *opts.Limit {
				return
			}
			yielded++
			if !yield(place) {
				return
			}
		}
	}
}

// demonstrationBirthPlace is the birthplace of the demonstration code: it
// exists only in the Demo repository, which is what makes the swap visible.
const demonstrationBirthPlace = "X001"

// demonstrationCode is the code every repository resolves: Mario Rossi,
// 1995-05-05, male, born in Atlantis. Generated per request, as in PHP.
func demonstrationCode() string {
	code, err := codicefiscale.NewGenerator(nil).GenerateFromParts("Mario", "Rossi",
		codicefiscale.Date{Year: 1995, Month: 5, Day: 5}, codicefiscale.Male, demonstrationBirthPlace)
	if err != nil {
		panic("the demonstration person is encodable: " + err.Error())
	}

	return code.String()
}

// SwapPage is the data of the Repository swap view.
type SwapPage struct {
	Frame      features.Frame
	Repository string
	Code       string
	Resolved   home.DecodeState
}

// RepositorySwap is `GET /explore/repositories`: the demonstration code
// resolved through the chosen repository, Demo unless `repository=real`.
func RepositorySwap(r *web.Request) *web.Response {
	chosen := "demo"
	var repository codicefiscale.BirthPlaceRepository = NewDemoRepository()
	if r.URL.Query().Get("repository") == "real" {
		chosen = "real"
		repository = laravelcf.From(r).Repository()
	}
	code := demonstrationCode()

	return web.View("explore.repository_swap", SwapPage{
		Frame:      features.FrameOf("repository_swap"),
		Repository: chosen,
		Code:       code,
		Resolved:   home.Decode(r, repository, code),
	})
}
