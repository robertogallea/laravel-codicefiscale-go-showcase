package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// profile is one of the production seeder's people.
type profile struct {
	first, last, codiceFiscale string
}

// profiles are the three people of the Rust showcase's production seeder, in
// its insertion order, so the ids are 1, 2 and 3.
//
// PLACEHOLDER (ticket 03): the Rust seeder computes each code with the
// `Generator` from the person's birth date, birthplace and gender (Mario Rossi,
// 1985-04-12, F205, male; Giulia Bianchi, 1990-09-23, F839, female; Luca Verdi,
// 1978-12-01, L219, male). The codice fiscale library the Go showcase will use
// does not exist yet, so the codes below are the literals that the Rust
// showcase produced (testdata/rust/people.html). Ticket 03 replaces them with
// generated codes and keeps these literals as the expected values of its test.
var profiles = []profile{
	{"Mario", "Rossi", "RSSMRA85D12F205O"},
	{"Giulia", "Bianchi", "BNCGLI90P63F839R"},
	{"Luca", "Verdi", "VRDLCU78T01L219R"},
}

// people creates the three profiles, keyed on the code, so running it again
// leaves exactly the same three rows.
func people(ctx context.Context) error {
	for _, profile := range profiles {
		_, _, err := model.FirstOrCreate[models.Person](ctx,
			db.Values{"codice_fiscale": profile.codiceFiscale},
			db.Values{"first_name": profile.first, "last_name": profile.last},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
