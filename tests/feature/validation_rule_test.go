package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/tests"
)

// The validation rule page redirects back after a POST, with the rule's
// message and the typed code for an invalid code, and with a flash for a
// valid one. The Rust showcase answers the same (302 back to the page).

func submitCode(t *testing.T, session *tests.Session, code string) tests.Response {
	t.Helper()

	return session.Post(t, "/explore/validation-rule", false, url.Values{"codice_fiscale": {code}})
}

func TestAnInvalidCodeRedirectsBackWithTheMessageAndTheInput(t *testing.T) {
	session := tests.Production(t).Session(t)

	posted := submitCode(t, session, "RSSMRA85D12F205A")
	page := session.Get(t, "/explore/validation-rule", false).Body

	if posted.Status != 302 {
		t.Fatalf("POST = %d, want 302", posted.Status)
	}
	if !strings.Contains(page, "The codice fiscale has an invalid check character.") {
		t.Error("the page lacks the rule's message")
	}
	if !strings.Contains(page, `value="RSSMRA85D12F205A"`) {
		t.Error("the page lacks the typed code")
	}
}

func TestAValidCodeRedirectsBackWithAFlashThatShowsOnce(t *testing.T) {
	session := tests.Production(t).Session(t)

	posted := submitCode(t, session, "RSSMRA85D12F205O")
	first := session.Get(t, "/explore/validation-rule", false).Body
	second := session.Get(t, "/explore/validation-rule", false).Body

	if posted.Status != 302 {
		t.Fatalf("POST = %d, want 302", posted.Status)
	}
	if !strings.Contains(first, "Valid — RSSMRA85D12F205O passed validation.") {
		t.Error("the page lacks the success flash")
	}
	if strings.Contains(second, "passed validation") {
		t.Error("the flash showed twice")
	}
}

func TestABlankCodeIsRequired(t *testing.T) {
	session := tests.Production(t).Session(t)

	submitCode(t, session, "")

	if page := session.Get(t, "/explore/validation-rule", false).Body; !strings.Contains(page, "The codice fiscale field is required.") {
		t.Error("the page lacks the required message")
	}
}

func TestTheRuleSpeaksTheVisitorsLocale(t *testing.T) {
	session := tests.Production(t).Session(t)
	session.Get(t, "/locale/it", false)

	submitCode(t, session, "")
	page := session.Get(t, "/explore/validation-rule", false).Body

	if !strings.Contains(page, "Il campo codice fiscale è obbligatorio.") {
		t.Errorf("the Italian required message is missing:\n%s", page[strings.Index(page, `role="alert"`)-50:][:300])
	}
}
