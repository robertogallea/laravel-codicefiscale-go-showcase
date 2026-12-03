package home

import (
	"html/template"
	"strings"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/birthplace"
	"app/forms"
	"app/locale"
)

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
	submitted, err := r.Bind[forms.Person]()
	if err != nil {
		return web.Fail(err)
	}
	repository := laravelcf.From(r).Repository()

	form := forms.Person{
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

	invalid, err := validation.Validate(r, &form, form.Rules(loc)...)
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
			state.Errors["birth_date"] = locale.Escape(forms.DateMessage(loc))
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
func generate(form forms.Person) (string, bool) {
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
