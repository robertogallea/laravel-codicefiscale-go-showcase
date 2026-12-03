package people

import (
	"html/template"
	"strconv"
	"strings"
	"time"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/birthplace"
	"app/features"
	"app/forms"
	"app/locale"
	"app/models"
)

// The People directory's write side at `/people/create` (form) and
// `POST /people` (create).
//
// The codice fiscale is validated against its siblings with one
// laravelcf.Matches rule per field, and the rules carry the visitor's locale
// (the rule's locale is part of the rules, so they are built per request).
// Creation is limited to five per client address per 600 s, counting only the
// creations that succeed.

const (
	attempts = 5
	window   = 600 * time.Second
)

var fields = []string{"first_name", "last_name", "birth_date", "gender", "birth_place_code", "codice_fiscale"}

// FormState is what the create form shows: the values in its fields, the
// messages of each field that failed and, when the address is over its limit,
// the notice.
type FormState struct {
	Values map[string]template.HTML
	// BirthPlaceLabel is what the search box displays for the chosen place.
	BirthPlaceLabel template.HTML
	Errors          map[string][]template.HTML
	RateLimited     bool
}

// FirstError is the first message of a field, or nothing.
func (s FormState) FirstError(field string) template.HTML {
	if messages := s.Errors[field]; len(messages) > 0 {
		return messages[0]
	}

	return ""
}

func newFormState() FormState {
	values := map[string]template.HTML{"gender": "M"}
	for _, field := range fields {
		if _, ok := values[field]; !ok {
			values[field] = ""
		}
	}

	return FormState{Values: values, Errors: map[string][]template.HTML{}}
}

// CreatePage is the data of the create view.
type CreatePage struct {
	Frame features.Frame
	Form  FormState
}

func createPage(state FormState) *web.Response {
	return web.View("people.create", CreatePage{Frame: features.FrameOf("people"), Form: state})
}

// Create is `GET /people/create`.
func Create(r *web.Request) *web.Response {
	return createPage(newFormState())
}

func ruleLocale(loc locale.Locale) laravelcf.Locale {
	if loc == locale.It {
		return laravelcf.Italian
	}

	return laravelcf.English
}

// rules are Calculate's rules for the personal fields, plus the codice
// fiscale's: it is required, well formed, matches each sibling field and is
// not stored yet. The last check is separate (see Store), because the Rust
// showcase only looks the code up once the field has passed every other rule.
func rules(loc locale.Locale, f *forms.Person) []validation.FieldRules {
	ruleLocale := ruleLocale(loc)

	return append(f.Rules(loc),
		rule.Field(&f.CodiceFiscale,
			rule.Required.Message(forms.Message(loc, "required")),
			laravelcf.CodiceFiscale().Locale(ruleLocale),
			laravelcf.Matches(laravelcf.FirstName, "first_name").Locale(ruleLocale),
			laravelcf.Matches(laravelcf.LastName, "last_name").Locale(ruleLocale),
			laravelcf.Matches(laravelcf.BirthDate, "birth_date").Locale(ruleLocale),
			laravelcf.Matches(laravelcf.BirthPlace, "birth_place_code").Locale(ruleLocale),
			laravelcf.Matches(laravelcf.Gender, "gender").Locale(ruleLocale),
		).Label(codiceFiscaleLabel(loc)),
	)
}

func codiceFiscaleLabel(loc locale.Locale) string {
	return strings.ToLower(locale.Translate(loc, "messages.people.fields.codice_fiscale"))
}

func limit() rate.Limit { return rate.Per(attempts, window) }

// Store is `POST /people`: it validates, checks the rate limit, stores the
// person and redirects to their page. An invalid form is shown again with its
// messages (422); a creation over the limit is not stored (429).
func Store(r *web.Request) *web.Response {
	loc := locale.Of(r)
	submitted, err := r.Bind[forms.Person]()
	if err != nil {
		return web.Fail(err)
	}

	// The code is compared, stored and checked for uniqueness in its canonical
	// form (trimmed, uppercased).
	form := forms.Person{
		FirstName:      strings.TrimSpace(submitted.FirstName),
		LastName:       strings.TrimSpace(submitted.LastName),
		BirthDate:      strings.TrimSpace(submitted.BirthDate),
		Gender:         strings.TrimSpace(submitted.Gender),
		BirthPlaceCode: strings.TrimSpace(submitted.BirthPlaceCode),
		CodiceFiscale:  strings.ToUpper(strings.TrimSpace(submitted.CodiceFiscale)),
	}
	state := newFormState()
	for field, value := range map[string]string{
		"first_name": form.FirstName, "last_name": form.LastName, "birth_date": form.BirthDate,
		"gender": form.Gender, "birth_place_code": form.BirthPlaceCode, "codice_fiscale": form.CodiceFiscale,
	} {
		state.Values[field] = locale.Escape(value)
	}
	label, _ := birthplace.LabelOf(laravelcf.From(r).Repository(), form.BirthPlaceCode)
	state.BirthPlaceLabel = locale.Escape(label)

	invalid, err := validation.Validate(r, &form, rules(loc, &form)...)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid.Messages("codice_fiscale")) == 0 {
		taken := locale.Translate(loc, "messages.people.fields.codice_fiscale_taken")
		stored, err := validation.Validate(r, &form, rule.Field(&form.CodiceFiscale,
			rule.Unique("people", "codice_fiscale").Message(taken)).Label(codiceFiscaleLabel(loc)))
		if err != nil {
			return web.Fail(err)
		}
		for _, field := range stored {
			for _, message := range field.Messages {
				invalid.Add(field.Field, message)
			}
		}
	}
	if len(invalid) > 0 {
		for _, field := range invalid {
			for _, message := range field.Messages {
				state.Errors[field.Field] = append(state.Errors[field.Field], locale.Escape(message))
			}
		}

		return createPage(state).WithStatus(422)
	}

	// Only a creation that succeeds counts, so the limit is checked here and
	// hit after the row is stored.
	key := "people-create:" + r.IP()
	if _, err := rate.Check(r, key, limit()); err != nil {
		if _, over := err.(*rate.TooManyAttemptsError); !over {
			return web.Fail(err)
		}
		state.RateLimited = true

		return createPage(state).WithStatus(429)
	}

	code, err := codicefiscale.Parse(form.CodiceFiscale)
	if err != nil {
		return web.Fail(err)
	}
	person := models.Person{FirstName: form.FirstName, LastName: form.LastName, CodiceFiscale: code}
	if err := model.Create(r, &person); err != nil {
		return web.Fail(err)
	}
	if err := rate.Hit(r, key, limit()); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/people/" + strconv.FormatInt(person.ID, 10))
}
