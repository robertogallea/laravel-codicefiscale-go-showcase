package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"

	"app/tests"
)

// newPerson is a form for a person born in Milano whose code the Generator
// computes from the person's details; day (1 to 28) tells people apart.
func newPerson(t *testing.T, first string, day int) url.Values {
	t.Helper()

	date := codicefiscale.Date{Year: 1990, Month: time.January, Day: day}
	code, err := codicefiscale.NewGenerator(nil).GenerateFromParts(first, "Neri", date, codicefiscale.Female, "F205")
	if err != nil {
		t.Fatal(err)
	}

	return url.Values{
		"first_name": {first}, "last_name": {"Neri"}, "birth_date": {date.String()},
		"gender": {"F"}, "birth_place_code": {"F205"}, "codice_fiscale": {code.String()},
	}
}

func TestCreatingAPersonRedirectsToTheirPage(t *testing.T) {
	session := tests.Production(t).Session(t)

	created := session.Post(t, "/people", false, newPerson(t, "Anna", 5))

	if created.Status != 302 || created.Header.Get("Location") != "/people/4" {
		t.Fatalf("POST /people = %d to %q, want 302 to /people/4", created.Status, created.Header.Get("Location"))
	}
	page := session.Get(t, "/people/4", false)
	if page.Status != 200 || !strings.Contains(page.Body, "Anna Neri") {
		t.Fatalf("GET /people/4 = %d, want the page of Anna Neri", page.Status)
	}
}

func TestCreatingAPersonStoresTheCodeUppercased(t *testing.T) {
	session := tests.Production(t).Session(t)
	form := newPerson(t, "Anna", 5)
	form.Set("codice_fiscale", " "+strings.ToLower(form.Get("codice_fiscale"))+" ")

	if got := session.Post(t, "/people", false, form).Status; got != 302 {
		t.Fatalf("POST /people = %d, want 302", got)
	}
	if list := session.Get(t, "/people", false).Body; !strings.Contains(list, strings.ToUpper(strings.TrimSpace(form.Get("codice_fiscale")))) {
		t.Fatal("the directory does not list the uppercased code")
	}
}

func TestAStoredCodeIsNotLookedUpWhileAnotherRuleOfTheFieldFails(t *testing.T) {
	// As in the Rust showcase: the taken message only follows a code that
	// passed every other rule, and then it is the only one.
	session := tests.Production(t).Session(t)
	mismatching := url.Values{
		"first_name": {"Luigi"}, "last_name": {"Rossi"}, "birth_date": {"1985-04-12"},
		"gender": {"M"}, "birth_place_code": {"F205"}, "codice_fiscale": {"RSSMRA85D12F205O"},
	}

	body := session.Post(t, "/people", false, mismatching).Body

	if strings.Contains(body, "already exists") {
		t.Fatal("the code was looked up although it did not match the first name")
	}
}

func TestOnlyFiveCreationsPerAddressAreAllowedAndTheSixthIsNotStored(t *testing.T) {
	session := tests.Production(t).Session(t)

	for day := 1; day <= 5; day++ {
		if got := session.Post(t, "/people", false, newPerson(t, fmt.Sprintf("Anna%c", 'a'+day), day)).Status; got != 302 {
			t.Fatalf("creation %d = %d, want 302", day, got)
		}
	}
	// An invalid form does not count; the sixth valid one is refused.
	if got := session.Post(t, "/people", false, url.Values{"first_name": {""}}).Status; got != 422 {
		t.Fatalf("an invalid form = %d, want 422", got)
	}
	sixth := session.Post(t, "/people", false, newPerson(t, "Annag", 6))

	if sixth.Status != 429 {
		t.Fatalf("the sixth creation = %d, want 429", sixth.Status)
	}
	if list := session.Get(t, "/people", false).Body; strings.Contains(list, "Annag") {
		t.Fatal("the refused creation was stored")
	}
}

func TestAnUnknownPersonIs404(t *testing.T) {
	if got := tests.Production(t).Get(t, "/people/999").Status; got != 404 {
		t.Fatalf("GET /people/999 = %d, want 404", got)
	}
}
