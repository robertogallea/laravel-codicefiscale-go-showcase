package home

import "app/features"

// CalculateState is what the Calculate form shows: the values in its fields,
// the error of each field that failed and the code generated from them.
type CalculateState struct {
	FirstName       string
	LastName        string
	BirthDate       string
	Gender          string
	BirthPlaceCode  string
	BirthPlaceLabel string // what the search box displays for the chosen place
	Errors          map[string]string
	Code            string // empty when no code was generated
}

// NewCalculateState is the form as the page first shows it.
func NewCalculateState() CalculateState {
	return CalculateState{Gender: "M"}
}

// Value is the value in the first_name or last_name field.
func (s CalculateState) Value(field string) string {
	if field == "first_name" {
		return s.FirstName
	}

	return s.LastName
}

// DecodeResult is a decoded code.
type DecodeResult struct {
	Code       string
	Gender     string // M or F
	BirthDate  string
	BirthPlace string // empty when the code has no attributable birthplace
	Omocodia   bool
}

// Badge is the status of one field of a person-matching result.
type Badge struct {
	Field  string
	Status string // matched, mismatched or skipped
}

// Matching is the person-matching form beside a decoded code.
type Matching struct {
	FirstName       string
	LastName        string
	BirthDate       string
	Gender          string
	BirthPlaceCode  string
	BirthPlaceLabel string
	Errors          map[string]string
	Badges          []Badge
}

// Value is the value in the first_name or last_name field.
func (m *Matching) Value(field string) string {
	if field == "first_name" {
		return m.FirstName
	}

	return m.LastName
}

// DecodeState is what the Decode tab shows.
type DecodeState struct {
	Input    string
	Error    string
	Result   *DecodeResult
	Matching *Matching
}

// Page is the data of the home page.
type Page struct {
	Year      int
	Features  []features.Feature
	Mode      string
	Calculate CalculateState
	Decode    DecodeState
}
