// Package forms holds what the Calculate form and the People create form share:
// a person's fields and the rules that validate them, with the messages in the
// visitor's locale.
package forms

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/locale"
)

// Person is the submitted fields of a person. A missing field is blank, and
// the rules report it. CodiceFiscale is only used by the People create form.
type Person struct {
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	BirthDate      string `json:"birth_date"`
	Gender         string `json:"gender"`
	BirthPlaceCode string `json:"birth_place_code"`
	CodiceFiscale  string `json:"codice_fiscale"`
}

// Label is what a message calls a field: its label in the visitor's locale,
// lower case.
func Label(loc locale.Locale, field string) string {
	return strings.ToLower(locale.Translate(loc, "messages.hero.fields."+field))
}

// Message is the message template of a built-in rule in loc: the framework
// words its rules in English only and has no request locale, so a form builds
// its rules with the visitor's locale.
func Message(loc locale.Locale, name string) string {
	return locale.Translate(loc, "messages.validation."+name)
}

// DateMessage is the message of a date that is not a calendar date, for the
// birth date field.
func DateMessage(loc locale.Locale) string {
	return strings.ReplaceAll(Message(loc, "date"), ":attribute", Label(loc, "birth_date"))
}

// Rules are the rules of the personal fields: the hero tool's, and the first
// ones of the People create form.
func (f *Person) Rules(loc locale.Locale) []validation.FieldRules {
	required := func() rule.Check { return rule.Required.Message(Message(loc, "required")) }
	name := func() []validation.Rule {
		return []validation.Rule{required(), rule.Max(255).Message(Message(loc, "max_length"))}
	}
	place := locale.Translate(loc, "messages.hero.fields.birth_place_unresolved")

	return []validation.FieldRules{
		rule.Field(&f.FirstName, name()...).Label(Label(loc, "first_name")),
		rule.Field(&f.LastName, name()...).Label(Label(loc, "last_name")),
		rule.Field(&f.BirthDate, required(), rule.Date.Message(Message(loc, "date"))).Label(Label(loc, "birth_date")),
		rule.Field(&f.Gender, required(), rule.In("M", "F").Message(Message(loc, "one_of"))).Label(Label(loc, "gender")),
		rule.Field(&f.BirthPlaceCode, rule.Required.Message(place), rule.Regex("^[A-Z][0-9]{3}$").Message(place)),
	}
}
