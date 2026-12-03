package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"app/tests"
)

// The benchmark's parity observer reads the code from `writeText('...')` and
// the decoded fields from the dt/dd pairs labelled Gender, Birth date, Birth
// place and Omocodia variant.
var copyCode = regexp.MustCompile(`writeText\('([A-Z0-9]{16})'\)`)

func marioRossi() url.Values {
	return url.Values{
		"first_name":       {"Mario"},
		"last_name":        {"Rossi"},
		"birth_date":       {"1985-04-12"},
		"gender":           {"M"},
		"birth_place_code": {"F205"},
	}
}

func TestCalculateGivesMarioRossisCodeInTheCopyButton(t *testing.T) {
	session := tests.Production(t).Session(t)

	response := session.Post(t, "/calculate", true, marioRossi())

	if response.Status != 200 {
		t.Fatalf("POST /calculate = %d, want 200", response.Status)
	}
	match := copyCode.FindStringSubmatch(response.Body)
	if match == nil || match[1] != "RSSMRA85D12F205O" {
		t.Fatalf("the copy button holds %v, want RSSMRA85D12F205O", match)
	}
	if strings.Contains(response.Body, "<html") {
		t.Fatal("an HX-Request got the whole page, want the panel")
	}
}

func TestCalculateWithoutHXRequestReturnsTheWholePage(t *testing.T) {
	session := tests.Production(t).Session(t)

	response := session.Post(t, "/calculate", false, marioRossi())

	if response.Status != 200 || !strings.Contains(response.Body, "<html") || !strings.Contains(response.Body, "RSSMRA85D12F205O") {
		t.Fatalf("POST /calculate without HX-Request = %d, want 200 and the whole page with the code", response.Status)
	}
}

func TestCalculateReportsEachMissingFieldAndGivesNoCode(t *testing.T) {
	session := tests.Production(t).Session(t)

	response := session.Post(t, "/calculate", true, url.Values{"first_name": {""}})

	for _, want := range []string{"The first name field is required.", "The last name field is required.", "The birth date field is required.", "Select a birthplace from the suggestions."} {
		if !strings.Contains(response.Body, want) {
			t.Errorf("the panel lacks %q", want)
		}
	}
	if copyCode.MatchString(response.Body) {
		t.Fatal("a code was generated from an empty form")
	}
}

func TestADecodedCodeShowsGenderBirthDatePlaceAndOmocodia(t *testing.T) {
	session := tests.Production(t).Session(t)

	page := session.Get(t, "/?mode=decode&cf=RSSMRA85D12F205O", false).Body

	for _, want := range []string{
		`data-decoded="gender">Male<`,
		`data-decoded="birth_date">1985-04-12<`,
		`data-decoded="birth_place">Milano<`,
		`data-decoded="omocodia" data-omocodia="false">No<`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the decode page lacks %s", want)
		}
	}
}

func TestMatchingBadgesEachFieldOfTheDecodedCode(t *testing.T) {
	session := tests.Production(t).Session(t)

	response := session.Post(t, "/decode/match", true, url.Values{
		"cf":               {"RSSMRA85D12F205O"},
		"first_name":       {"Luigi"},
		"last_name":        {"Rossi"},
		"gender":           {"F"},
		"birth_place_code": {"F205"},
	})

	for field, status := range map[string]string{
		"first_name": "mismatched", "last_name": "matched", "birth_date": "skipped", "birth_place": "matched", "gender": "mismatched",
	} {
		want := `data-match-field="` + field + `">`
		at := strings.Index(response.Body, want)
		if at < 0 || !strings.Contains(response.Body[at:at+400], `data-match-status="`+status+`"`) {
			t.Errorf("%s is not %s", field, status)
		}
	}
}

func TestCalculateWithAWrongTokenIsRejectedWith419(t *testing.T) {
	session := tests.Production(t).Session(t)
	session.Token = "not-the-sessions-token"

	if got := session.Post(t, "/calculate", true, marioRossi()).Status; got != 419 {
		t.Fatalf("POST /calculate with a wrong token = %d, want 419", got)
	}
}

func TestDecodeMatchWithAWrongTokenIsRejectedWith419(t *testing.T) {
	session := tests.Production(t).Session(t)
	session.Token = "not-the-sessions-token"

	if got := session.Post(t, "/decode/match", true, url.Values{"cf": {"RSSMRA85D12F205O"}}).Status; got != 419 {
		t.Fatalf("POST /decode/match with a wrong token = %d, want 419", got)
	}
}
