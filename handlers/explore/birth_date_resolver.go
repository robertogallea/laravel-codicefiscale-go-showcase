package explore

import (
	"html/template"
	"strconv"
	"strings"
	"time"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/web"

	"app/birthplace"
	"app/features"
	"app/locale"
)

// The Birth-year resolution playground at `/explore/birth-date-resolver`.
//
// Everything lives in the query string, so every state is a linkable GET; the
// debounced HTMX form asks for the `result` fragment of the same URL. A field
// missing from the query takes its default, a field present but blank is blank
// (and gives "No plausible date"), as the PHP twin's cleared inputs do.
//
// The page builds a BirthDateResolutionContext by hand over the
// calendar-valid candidates and runs the DefaultBirthDateResolver with the
// chosen maximum age, today as the reference date and the real repository.

// What the form arrives with: 20 May, year 26, a maximum age of 120, Milan.
const (
	defaultMonth      = "5"
	defaultDay        = "20"
	defaultYear       = "26"
	defaultMaxAge     = "120"
	defaultBirthPlace = "F205"
)

// Playground is what the form shows and what it resolved to.
type Playground struct {
	Month           template.HTML
	Day             template.HTML
	Year            template.HTML
	MaxAge          template.HTML
	BirthPlaceCode  template.HTML
	BirthPlaceLabel template.HTML
	// PossibleYears is the two candidate years, `1926, 2026`, empty when the year is blank.
	PossibleYears string
	Resolved      string
}

// ResolverPage is the data of the Birth-year resolution view.
type ResolverPage struct {
	Frame      features.Frame
	Playground Playground
}

// BirthDateResolver is `GET /explore/birth-date-resolver`.
func BirthDateResolver(r *web.Request) *web.Response {
	query := r.URL.Query()
	field := func(name, fallback string) string {
		if query.Has(name) {
			return strings.TrimSpace(query.Get(name))
		}

		return fallback
	}
	month := field("month", defaultMonth)
	day := field("day", defaultDay)
	year := field("year", defaultYear)
	maxAge := field("max_age", defaultMaxAge)
	placeCode := field("birth_place_code", defaultBirthPlace)

	repository := laravelcf.From(r).Repository()
	label, _ := birthplace.LabelOf(repository, placeCode)

	playground := Playground{
		Month:           locale.Escape(month),
		Day:             locale.Escape(day),
		MaxAge:          locale.Escape(maxAge),
		BirthPlaceCode:  locale.Escape(placeCode),
		BirthPlaceLabel: locale.Escape(label),
		Year:            locale.Escape(year),
	}
	// The year is clamped to 0-99; a non-numeric one counts as blank.
	if number, err := strconv.ParseInt(year, 10, 64); err == nil {
		twoDigits := int(min(max(number, 0), 99))
		playground.Year = locale.Escape(twoDigit(twoDigits))
		years := [2]int{1900 + twoDigits, 2000 + twoDigits}
		playground.PossibleYears = fourDigit(years[0]) + ", " + fourDigit(years[1])
		if resolved, ok := resolveYear(repository, r, years, month, day, maxAge, placeCode); ok {
			playground.Resolved = resolved.String()
		}
	}

	page := web.View("explore.birth_date_resolver", ResolverPage{
		Frame:      features.FrameOf("birth_date_resolver"),
		Playground: playground,
	})
	if r.Header.Get("HX-Request") != "" {
		return page.Fragment("result")
	}

	return page
}

func twoDigit(year int) string  { return pad(year, 2) }
func fourDigit(year int) string { return pad(year, 4) }

func pad(number, width int) string {
	text := strconv.Itoa(number)
	if len(text) < width {
		text = strings.Repeat("0", width-len(text)) + text
	}

	return text
}

func resolveYear(repository codicefiscale.BirthPlaceRepository, r *web.Request, years [2]int, month, day, maxAge, placeCode string) (codicefiscale.Date, bool) {
	monthNumber, err := strconv.ParseInt(month, 10, 8)
	if err != nil {
		return codicefiscale.Date{}, false
	}
	dayNumber, err := strconv.ParseInt(day, 10, 8)
	if err != nil {
		return codicefiscale.Date{}, false
	}
	age, err := strconv.ParseUint(maxAge, 10, 32)
	if err != nil {
		return codicefiscale.Date{}, false
	}
	code, err := codicefiscale.ParseBirthPlaceCode(placeCode)
	if err != nil {
		return codicefiscale.Date{}, false
	}

	var candidates []codicefiscale.Date
	for _, year := range years {
		candidate := codicefiscale.Date{Year: year, Month: time.Month(monthNumber), Day: int(dayNumber)}
		if candidate.IsValid() {
			candidates = append(candidates, candidate)
		}
	}

	return codicefiscale.NewDefaultBirthDateResolver(referenceDate(r), int(age)).Resolve(codicefiscale.BirthDateResolutionContext{
		Candidates:     candidates,
		BirthPlaceCode: code,
		Repository:     repository,
	})
}
