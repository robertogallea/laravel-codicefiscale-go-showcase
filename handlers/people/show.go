package people

import (
	"html/template"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/features"
	"app/locale"
	"app/models"
)

// Reparse is what the live re-parse of a stored code shows.
type Reparse struct {
	Code string
	// Gender is M or F.
	Gender string
	// BirthDate is YYYY-MM-DD, empty when the code encodes no plausible date.
	BirthDate string
	// BirthPlace is the birthplace's name, empty when the code has none attributable.
	BirthPlace template.HTML
}

// ShowPage is the data of the person view.
type ShowPage struct {
	Frame   features.Frame
	Person  template.HTML
	Reparse Reparse
}

// Show is `GET /people/{id}`: the person and a live re-parse of the stored
// code with the real repository's Parser; 404 for an unknown id.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(404)
	}
	person, err := model.Find[models.Person](r, id)
	if err != nil {
		return web.Fail(err)
	}

	pkg := laravelcf.From(r)
	resolver := codicefiscale.NewDefaultBirthDateResolver(codicefiscale.Date(date.Today(r)), pkg.Config().MaxAge)
	parser, err := codicefiscale.NewParser(pkg.Repository(), codicefiscale.WithBirthDateResolver(resolver))
	if err != nil {
		return web.Fail(err)
	}
	parsed := parser.Parse(person.CodiceFiscale)

	reparse := Reparse{Code: person.CodiceFiscale.String(), Gender: "M"}
	if parsed.Gender() == codicefiscale.Female {
		reparse.Gender = "F"
	}
	if birthDate, ok := parsed.BirthDate(); ok {
		reparse.BirthDate = birthDate.String()
	}
	if place, ok := parsed.BirthPlace(); ok {
		reparse.BirthPlace = locale.Escape(place.Name())
	}

	return web.View("people.show", ShowPage{
		Frame:   features.FrameOf("people"),
		Person:  locale.Escape(person.FirstName + " " + person.LastName),
		Reparse: reparse,
	})
}
