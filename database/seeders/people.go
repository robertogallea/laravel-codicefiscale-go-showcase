package seeders

import (
	"context"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// profile is one of the production seeder's people.
type profile struct {
	first, last string
	birthDate   codicefiscale.Date
	place       string
	gender      codicefiscale.Gender
}

// profiles are the three people of the Rust showcase's production seeder, in
// its insertion order, so the ids are 1, 2 and 3. Their codes are computed
// with the Generator.
var profiles = []profile{
	{"Mario", "Rossi", codicefiscale.Date{Year: 1985, Month: time.April, Day: 12}, "F205", codicefiscale.Male},
	{"Giulia", "Bianchi", codicefiscale.Date{Year: 1990, Month: time.September, Day: 23}, "F839", codicefiscale.Female},
	{"Luca", "Verdi", codicefiscale.Date{Year: 1978, Month: time.December, Day: 1}, "L219", codicefiscale.Male},
}

// code is the profile's codice fiscale, generated from its details.
func (p profile) code() (codicefiscale.CodiceFiscale, error) {
	return codicefiscale.NewGenerator(nil).GenerateFromParts(p.first, p.last, p.birthDate, p.gender, p.place)
}

// people creates the three profiles, keyed on the code, so running it again
// leaves exactly the same three rows.
func people(ctx context.Context) error {
	for _, profile := range profiles {
		code, err := profile.code()
		if err != nil {
			return err
		}
		_, _, err = model.FirstOrCreate[models.Person](ctx,
			db.Values{"codice_fiscale": code.String()},
			db.Values{"first_name": profile.first, "last_name": profile.last},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
