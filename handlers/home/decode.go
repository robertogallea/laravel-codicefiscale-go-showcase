package home

import (
	"html/template"
	"strings"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"go.laravel.com/web"

	"app/birthplace"
	"app/locale"
)

// decode is what the Decode tab shows for input: either the translated errors
// of an invalid code or the fields of a valid one. A blank input is nothing to
// show. It validates against repository and, for a valid code, parses it with
// the reference date resolved as of today.
func decode(r *web.Request, repository codicefiscale.BirthPlaceRepository, input string) DecodeState {
	loc := locale.Of(r)
	input = strings.TrimSpace(input)
	state := DecodeState{Input: locale.Escape(input)}
	if input == "" {
		return state
	}

	validator, err := codicefiscale.NewValidator(repository, codicefiscale.WithReferenceDate(referenceDate(r)))
	if err != nil {
		panic(err)
	}
	result := validator.Validate(input)
	if !result.IsValid() {
		var messages []string
		for _, failure := range result.Errors() {
			messages = append(messages, locale.Translate(loc, "messages.decode.errors."+string(failure)))
		}
		state.Error = locale.Escape(strings.Join(messages, " "))

		return state
	}

	code, err := codicefiscale.Parse(input)
	if err != nil {
		panic("a code the Validator accepts is well-formed: " + err.Error())
	}
	parsed := validator.Parser().Parse(code)
	decoded := &DecodeResult{Code: code.String(), Gender: "male", Omocodia: parsed.IsOmocodia()}
	if parsed.Gender() == codicefiscale.Female {
		decoded.Gender = "female"
	}
	if birthDate, ok := parsed.BirthDate(); ok {
		decoded.BirthDate = birthDate.String()
	}
	if place, ok := parsed.BirthPlace(); ok {
		decoded.BirthPlace = locale.Escape(place.Name())
	}
	state.Result = decoded

	return state
}

// matchFields is the order the badges are listed in.
var matchFields = []codicefiscale.PersonField{
	codicefiscale.PersonFieldFirstName,
	codicefiscale.PersonFieldLastName,
	codicefiscale.PersonFieldBirthDate,
	codicefiscale.PersonFieldBirthPlace,
	codicefiscale.PersonFieldGender,
}

func statusOf(field codicefiscale.PersonField, result codicefiscale.MatchResult) string {
	switch {
	case slicesContains(result.Matched(), field):
		return "matched"
	case slicesContains(result.Mismatched(), field):
		return "mismatched"
	}

	return "skipped"
}

func slicesContains(fields []codicefiscale.PersonField, field codicefiscale.PersonField) bool {
	for _, candidate := range fields {
		if candidate == field {
			return true
		}
	}

	return false
}

// matchForm is the submitted person-matching form: the decoded code and the
// person's fields, each optional because a blank field is skipped.
type matchForm struct {
	Code           string `json:"cf"`
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	BirthDate      string `json:"birth_date"`
	Gender         string `json:"gender"`
	BirthPlaceCode string `json:"birth_place_code"`
	// Q is what the search box showed, kept when the chosen place is malformed.
	Q string `json:"q"`
}

// MatchPerson is `POST /decode/match`: it decodes the submitted code again and
// compares it with the person the form describes. The match state is built
// here and nowhere else, so decoding another code (a GET) never carries
// badges over.
func MatchPerson(r *web.Request) *web.Response {
	loc := locale.Of(r)
	htmx := r.Header.Get("HX-Request") != ""
	submitted, err := r.Bind[matchForm]()
	if err != nil {
		return web.Fail(err)
	}
	repository := laravelcf.From(r).Repository()

	state := decode(r, repository, submitted.Code)
	failed := false
	if state.Result != nil {
		firstName, lastName := strings.TrimSpace(submitted.FirstName), strings.TrimSpace(submitted.LastName)
		birthDate, gender := strings.TrimSpace(submitted.BirthDate), strings.TrimSpace(submitted.Gender)
		placeCode := strings.TrimSpace(submitted.BirthPlaceCode)
		label, ok := birthplace.LabelOf(repository, placeCode)
		if !ok {
			label = strings.TrimSpace(submitted.Q)
		}
		matching := &Matching{
			FirstName:       locale.Escape(firstName),
			LastName:        locale.Escape(lastName),
			BirthDate:       locale.Escape(birthDate),
			Gender:          gender,
			BirthPlaceCode:  locale.Escape(placeCode),
			BirthPlaceLabel: locale.Escape(label),
			Errors:          map[string]template.HTML{},
		}

		person := codicefiscale.PartialPerson{}
		if firstName != "" {
			person = person.WithFirstName(firstName)
		}
		if lastName != "" {
			person = person.WithLastName(lastName)
		}
		// A blank date is skipped, never today.
		if birthDate != "" {
			if date, err := codicefiscale.ParseDate(birthDate); err == nil {
				person = person.WithBirthDate(date)
			} else {
				matching.Errors["birth_date"] = locale.Escape(strings.ReplaceAll(
					validationMessage(loc, "date"), ":attribute", fieldLabel(loc, "birth_date")))
			}
		}
		if placeCode != "" {
			if code, err := codicefiscale.ParseBirthPlaceCode(placeCode); err == nil {
				person = person.WithBirthPlaceCode(code)
			} else {
				matching.Errors["birth_place_code"] = locale.Escape(
					locale.Translate(loc, "messages.hero.fields.birth_place_unresolved"))
			}
		}
		switch gender {
		case "M":
			person = person.WithGender(codicefiscale.Male)
		case "F":
			person = person.WithGender(codicefiscale.Female)
		}

		if len(matching.Errors) == 0 {
			code, err := codicefiscale.Parse(state.Result.Code)
			if err != nil {
				panic("a code the Validator accepts is well-formed: " + err.Error())
			}
			matcher, err := codicefiscale.NewMatcher(repository, codicefiscale.WithReferenceDate(referenceDate(r)))
			if err != nil {
				return web.Fail(err)
			}
			result := matcher.Match(code, person)
			for _, field := range matchFields {
				matching.Badges = append(matching.Badges, Badge{Field: field.String(), Status: statusOf(field, result)})
			}
		}
		failed = len(matching.Errors) > 0
		state.Matching = matching
	}

	response := page(r, "decode", NewCalculateState(), state)
	switch {
	case htmx:
		return response.Fragment("decode_panel")
	case failed:
		return response.WithStatus(422)
	}

	return response
}
