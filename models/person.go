// Package models holds the persisted models.
package models

import (
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// Person is the People directory's row. Its codice fiscale is the core type,
// which the database stores in the normalized form (it is the counterpart of
// the Rust showcase's CodiceFiscaleColumn).
type Person struct {
	ID            int64                       `json:"id"`
	FirstName     string                      `json:"first_name"`
	LastName      string                      `json:"last_name"`
	CodiceFiscale codicefiscale.CodiceFiscale `json:"codice_fiscale"`
	CreatedAt     time.Time                   `json:"created_at"`
	UpdatedAt     time.Time                   `json:"updated_at"`
}

// TableName is the table the model reads and writes.
func (Person) TableName() string {
	return "people"
}
