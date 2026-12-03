// Package models holds the persisted models.
package models

import "time"

// Person is the People directory's row.
type Person struct {
	ID            int64     `json:"id"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	CodiceFiscale string    `json:"codice_fiscale"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName is the table the model reads and writes.
func (Person) TableName() string {
	return "people"
}
