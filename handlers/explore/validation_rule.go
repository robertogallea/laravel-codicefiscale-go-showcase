package explore

import (
	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/features"
	"app/locale"
)

// The validation rule page at `/explore/validation-rule`: the one page that
// validates a codice fiscale through the framework's input validation with
// laravelcf.CodiceFiscale, rather than calling the domain Validator.
//
// The rule's messages follow the visitor's locale, not CODICEFISCALE_LOCALE.
// The locale is part of an input type's rules, so the rules are built per
// request.

// flashKey is the session key of the success flash: the code that passed.
const flashKey = "validated_code"

// validationForm is the submitted form; the rules carry the visitor's locale.
type validationForm struct {
	CodiceFiscale string `json:"codice_fiscale"`

	locale locale.Locale
}

// Rules implements the framework's form contract.
func (f *validationForm) Rules() validation.Rules {
	if f.locale == locale.It {
		return validation.For(f, rule.Field(&f.CodiceFiscale,
			rule.Required.Message("Il campo :attribute è obbligatorio."),
			laravelcf.CodiceFiscale().Locale(laravelcf.Italian)))
	}

	return validation.For(f, rule.Field(&f.CodiceFiscale,
		rule.Required,
		laravelcf.CodiceFiscale().Locale(laravelcf.English)))
}

// ValidationRule is `GET /explore/validation-rule`.
func ValidationRule(r *web.Request) *web.Response {
	return web.View("explore.validation_rule", struct{ Frame features.Frame }{features.FrameOf("validation_rule")})
}

// StoreValidationRule is `POST /explore/validation-rule`: an invalid code
// redirects back with the rule's message and the input; a valid one
// redirects back with a flash.
func StoreValidationRule(r *web.Request) *web.Response {
	form := validationForm{locale: locale.Of(r)}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	r.Session().Flash(flashKey, form.CodiceFiscale)

	return web.Back()
}
