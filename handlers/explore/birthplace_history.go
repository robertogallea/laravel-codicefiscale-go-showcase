package explore

import (
	"html/template"
	"strings"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/web"

	"app/features"
	"app/locale"
)

// The Birthplace history page at `/explore/birthplace-history`.
//
// Two codes are resolved on one birth date against the real repository: G698,
// a comune with two genuine identity changes (Piperno renamed Priverno in
// 1928, reprovinced RM to LT in 1934), and X999, a code the dataset has never
// had. The date lives in the query string; an HX-Request gets only the results
// block.

const (
	defaultDate         = "1990-01-01"
	renamedComuneCode   = "G698"
	neverExistedCode    = "X999"
	statusValid         = "valid"
	statusNotValid      = "not_valid_on_date"
	statusNeverExisted  = "never_existed"
	statusNoDate        = "no_date"
	historyResultsBlock = "results"
)

// Resolution is what one code shows on the date.
type Resolution struct {
	Code string
	// Status is valid, not_valid_on_date, never_existed or no_date.
	Status   string
	Name     template.HTML
	Province template.HTML
}

// HistoryPage is the data of the Birthplace history view.
type HistoryPage struct {
	Frame        features.Frame
	Date         template.HTML
	History      Resolution
	NeverExisted Resolution
}

// BirthplaceHistory is `GET /explore/birthplace-history`.
func BirthplaceHistory(r *web.Request) *web.Response {
	query := r.URL.Query()
	// A submitted blank field means "no date"; only a missing parameter loads
	// the default.
	text := strings.TrimSpace(query.Get("date"))
	if text == "" && !query.Has("date") {
		text = defaultDate
	}
	date, parsed := codicefiscale.ParseDate(text)

	repository := laravelcf.From(r).Repository()
	page := web.View("explore.birthplace_history", HistoryPage{
		Frame:        features.FrameOf("birthplace_history"),
		Date:         locale.Escape(text),
		History:      resolve(repository, renamedComuneCode, date, parsed == nil),
		NeverExisted: resolve(repository, neverExistedCode, date, parsed == nil),
	})
	if r.Header.Get("HX-Request") != "" {
		return page.Fragment(historyResultsBlock)
	}

	return page
}

// resolve is what code shows on date; hasDate is false for a blank or
// unparseable date.
func resolve(repository codicefiscale.BirthPlaceRepository, code string, date codicefiscale.Date, hasDate bool) Resolution {
	if !hasDate {
		return Resolution{Code: code, Status: statusNoDate}
	}
	placeCode, err := codicefiscale.ParseBirthPlaceCode(code)
	if err != nil {
		panic(err)
	}
	if len(repository.Eras(placeCode)) == 0 {
		return Resolution{Code: code, Status: statusNeverExisted}
	}
	place, ok := repository.Find(placeCode, date)
	if !ok {
		return Resolution{Code: code, Status: statusNotValid}
	}
	resolution := Resolution{Code: code, Status: statusValid, Name: locale.Escape(place.Name())}
	if domestic, ok := place.(codicefiscale.DomesticBirthPlace); ok {
		resolution.Province = locale.Escape(domestic.Province())
	}

	return resolution
}
