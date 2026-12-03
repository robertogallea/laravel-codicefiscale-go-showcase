package home

import (
	"html/template"
	"strings"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/birthplace"
	"app/locale"
)

// calculateForm is the submitted Calculate form. A missing field is blank, and
// the rules report it in the visitor's locale.
type calculateForm struct {
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	BirthDate      string `json:"birth_date"`
	Gender         string `json:"gender"`
	BirthPlaceCode string `json:"birth_place_code"`
}

// fieldLabel is what a message calls a field: its label in the visitor's
// locale, lower case.
func fieldLabel(loc locale.Locale, field string) string {
	return strings.ToLower(locale.Translate(loc, "messages.hero.fields."+field))
}

// validationMessage is the message template of a built-in rule in loc: the
// framework words its rules in English only and has no request locale.
func validationMessage(loc locale.Locale, name string) string {
	return locale.Translate(loc, "messages.validation."+name)
}

// Rules is the hero tool's rules for a person's fields, with the messages in
// loc. People/create uses the same ones.
func (f *calculateForm) rules(loc locale.Locale) []validation.FieldRules {
	required := func() rule.Check { return rule.Required.Message(validationMessage(loc, "required")) }
	name := func() []validation.Rule {
		return []validation.Rule{required(), rule.Max(255).Message(validationMessage(loc, "max_length"))}
	}
	place := locale.Translate(loc, "messages.hero.fields.birth_place_unresolved")

	return []validation.FieldRules{
		rule.Field(&f.FirstName, name()...).Label(fieldLabel(loc, "first_name")),
		rule.Field(&f.LastName, name()...).Label(fieldLabel(loc, "last_name")),
		rule.Field(&f.BirthDate, required(), rule.Date.Message(validationMessage(loc, "date"))).Label(fieldLabel(loc, "birth_date")),
		rule.Field(&f.Gender, required(), rule.In("M", "F").Message(validationMessage(loc, "one_of"))).Label(fieldLabel(loc, "gender")),
		rule.Field(&f.BirthPlaceCode, rule.Required.Message(place), rule.Regex("^[A-Z][0-9]{3}$").Message(place)),
	}
}

// firstMessages is the first message of each failed field.
func firstMessages(errors validation.Errors) map[string]template.HTML {
	messages := map[string]template.HTML{}
	for _, field := range errors {
		if len(field.Messages) > 0 {
			messages[field.Field] = locale.Escape(field.Messages[0])
		}
	}

	return messages
}

// referenceDate is today on the framework's clock, as the core's Date.
func referenceDate(r *web.Request) codicefiscale.Date {
	return codicefiscale.Date(date.Today(r))
}

// Calculate is `POST /calculate`: it validates the form and generates the
// code, replacing any previous result. HTMX gets the panel; anything else gets
// the whole page, with status 422 when the form failed.
func Calculate(r *web.Request) *web.Response {
	loc := locale.Of(r)
	htmx := r.Header.Get("HX-Request") != ""
	submitted, err := r.Bind[calculateForm]()
	if err != nil {
		return web.Fail(err)
	}
	repository := laravelcf.From(r).Repository()

	form := calculateForm{
		FirstName:      strings.TrimSpace(submitted.FirstName),
		LastName:       strings.TrimSpace(submitted.LastName),
		BirthDate:      strings.TrimSpace(submitted.BirthDate),
		Gender:         strings.TrimSpace(submitted.Gender),
		BirthPlaceCode: strings.TrimSpace(submitted.BirthPlaceCode),
	}
	label, _ := birthplace.LabelOf(repository, form.BirthPlaceCode)
	state := CalculateState{
		FirstName:       locale.Escape(form.FirstName),
		LastName:        locale.Escape(form.LastName),
		BirthDate:       locale.Escape(form.BirthDate),
		Gender:          form.Gender,
		BirthPlaceCode:  locale.Escape(form.BirthPlaceCode),
		BirthPlaceLabel: locale.Escape(label),
		Errors:          map[string]template.HTML{},
	}

	invalid, err := validation.Validate(r, &form, form.rules(loc)...)
	if err != nil {
		return web.Fail(err)
	}
	for field, message := range firstMessages(invalid) {
		state.Errors[field] = message
	}

	if len(state.Errors) == 0 {
		if code, ok := generate(form); ok {
			state.Code = code
		} else {
			state.Errors["birth_date"] = locale.Escape(strings.ReplaceAll(
				validationMessage(loc, "date"), ":attribute", fieldLabel(loc, "birth_date")))
		}
	}

	failed := len(state.Errors) > 0
	response := page(r, "calculate", state, DecodeState{})
	switch {
	case htmx:
		return response.Fragment("calculate_panel")
	case failed:
		return response.WithStatus(422)
	}

	return response
}

// generate is the code of the person the form describes; ok is false when the
// date is not one the Generator can encode.
func generate(form calculateForm) (string, bool) {
	birthDate, err := codicefiscale.ParseDate(form.BirthDate)
	if err != nil {
		return "", false
	}
	birthPlace, err := codicefiscale.ParseBirthPlaceCode(form.BirthPlaceCode)
	if err != nil {
		return "", false
	}
	gender := codicefiscale.Male
	if form.Gender == "F" {
		gender = codicefiscale.Female
	}

	code, err := codicefiscale.NewGenerator(nil).Generate(codicefiscale.Person{
		FirstName:      form.FirstName,
		LastName:       form.LastName,
		BirthDate:      birthDate,
		BirthPlaceCode: birthPlace,
		Gender:         gender,
	})
	if err != nil {
		return "", false
	}

	return code.String(), true
}
