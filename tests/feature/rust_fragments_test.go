package feature_test

import (
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"app/tests"
)

// probe is one request whose answer was captured from the Rust showcase (see
// scripts/capture-rust-fixtures.sh, which lists the same requests under the
// same names): the page or fragment, and its status in testdata/rust/NAME.status.
type probe struct {
	fixture string
	method  string
	path    string
	htmx    bool
	form    []string // name=value pairs of a POST
}

func get(fixture, path string) probe { return probe{fixture: fixture, method: "GET", path: path} }

func hxGet(fixture, path string) probe {
	return probe{fixture: fixture, method: "GET", path: path, htmx: true}
}

func post(fixture, path string, htmx bool, form ...string) probe {
	return probe{fixture: fixture, method: "POST", path: path, htmx: htmx, form: form}
}

var (
	mario = []string{"first_name=Mario", "last_name=Rossi", "birth_date=1985-04-12", "gender=M", "birth_place_code=F205"}
	cf    = "cf=RSSMRA85D12F205O"
)

func with(base []string, more ...string) []string {
	return append(append([]string{}, base...), more...)
}

var probes = []probe{
	get("home", "/"),
	get("people", "/people"),
	get("home-calculator-default", "/?mode=calculate"),
	get("home-decode-valid", "/?mode=decode&cf=RSSMRA85D12F205O"),
	hxGet("home-decode-valid-hx", "/?mode=decode&cf=RSSMRA85D12F205O"),
	get("home-decode-invalid", "/?mode=decode&cf=NOTACODE"),
	get("home-decode-checksum", "/?mode=decode&cf=RSSMRA85D12F205A"),
	get("home-decode-unknown-place", "/?mode=decode&cf=RSSMRA85D12X999N"),
	get("home-decode-not-attributable", "/?mode=decode&cf=RSSMRA85D12Y001Q"),
	get("home-decode-omocodia", "/?mode=decode&cf=RSSMRA85D12F20RJ"),
	get("home-decode-foreign", "/?mode=decode&cf=RSSMRA85D12Z404I"),
	get("home-decode-female", "/?mode=decode&cf=BNCGLI90P63F839R"),
	get("home-decode-lowercase", "/?mode=decode&cf=%20rssmra85d12f205o%20"),
	get("home-decode-match-open", "/?mode=decode&cf=RSSMRA85D12F205O&match=1"),

	post("calculate-hx", "/calculate", true, mario...),
	post("calculate-female-hx", "/calculate", true, "first_name=Giulia", "last_name=Bianchi", "birth_date=1990-09-23", "gender=F", "birth_place_code=F839"),
	post("calculate-empty-hx", "/calculate", true, "first_name=", "last_name=", "birth_date=", "gender=", "birth_place_code="),
	post("calculate-bad-place-hx", "/calculate", true, "first_name=Mario", "last_name=Rossi", "birth_date=1985-04-12", "gender=M", "birth_place_code=xx"),
	post("calculate-bad-date-hx", "/calculate", true, "first_name=Mario", "last_name=Rossi", "birth_date=1985-02-30", "gender=M", "birth_place_code=F205"),
	post("calculate-page", "/calculate", false, mario...),
	post("calculate-empty-page", "/calculate", false, "first_name=", "last_name=", "birth_date=", "gender=M", "birth_place_code="),

	post("match-all-hx", "/decode/match", true, with([]string{cf}, "first_name=Mario", "last_name=Rossi", "birth_date=1985-04-12", "gender=M", "birth_place_code=F205", "q=Milano (F205)")...),
	post("match-mismatch-hx", "/decode/match", true, with([]string{cf}, "first_name=Luigi", "last_name=Rossi", "birth_date=1985-04-12", "gender=F", "birth_place_code=H501")...),
	post("match-blank-hx", "/decode/match", true, with([]string{cf}, "first_name=", "last_name=", "birth_date=", "gender=", "birth_place_code=")...),
	post("match-bad-fields-hx", "/decode/match", true, with([]string{cf}, "birth_date=1985-02-30", "birth_place_code=xx", "q=Nowhere")...),
	post("match-bad-fields-page", "/decode/match", false, with([]string{cf}, "birth_date=1985-02-30", "birth_place_code=xx")...),
	post("match-invalid-code-hx", "/decode/match", true, "cf=NOTACODE", "first_name=Mario"),
	post("match-page", "/decode/match", false, with([]string{cf}, "first_name=Mario", "last_name=Rossi", "birth_date=1985-04-12", "gender=M", "birth_place_code=F205")...),

	hxGet("birthplaces-milano", "/birthplaces?q=milano"),
	hxGet("birthplaces-code", "/birthplaces?q=H501"),
	hxGet("birthplaces-none", "/birthplaces?q=zzzz"),
	hxGet("birthplaces-blank", "/birthplaces?q="),
	hxGet("birthplaces-stati", "/birthplaces?q=stati"),
	hxGet("birthplaces-priverno", "/birthplaces?q=priv"),

	get("explore-omocodia", "/explore/omocodia"),
	get("explore-omocodia-switches", "/explore/omocodia?code=RSSMRA95E05F205Z&switches=1010000"),
	get("explore-omocodia-invalid", "/explore/omocodia?code=nope"),
	get("explore-omocodia-blank", "/explore/omocodia?code="),
	get("explore-repositories", "/explore/repositories"),
	get("explore-repositories-real", "/explore/repositories?repository=real"),
	get("explore-resolver", "/explore/birth-date-resolver"),
	hxGet("explore-resolver-hx", "/explore/birth-date-resolver?month=2&day=30&year=85&max_age=120&birth_place_code=F205"),
	get("explore-resolver-blank", "/explore/birth-date-resolver?month=&day=&year=&max_age=&birth_place_code="),
	get("explore-history", "/explore/birthplace-history"),
	get("explore-history-1930", "/explore/birthplace-history?date=1930-06-01"),
	hxGet("explore-history-1920-hx", "/explore/birthplace-history?date=1920-06-01"),
	get("explore-history-blank", "/explore/birthplace-history?date="),
	get("explore-validation-rule", "/explore/validation-rule"),

	get("person-1", "/people/1"),
	get("person-2", "/people/2"),
	get("person-missing", "/people/999"),
	get("person-create", "/people/create"),
	post("person-create-empty", "/people", false, "first_name=", "last_name=", "birth_date=", "gender=M", "birth_place_code=", "codice_fiscale="),
	post("person-create-mismatch", "/people", false, "first_name=Luigi", "last_name=Rossi", "birth_date=1985-04-12", "gender=M", "birth_place_code=F205", "codice_fiscale=RSSMRA85D12F205O"),
	post("person-create-taken", "/people", false, "first_name=Mario", "last_name=Rossi", "birth_date=1985-04-12", "gender=M", "birth_place_code=F205", "codice_fiscale=RSSMRA85D12F205O"),
}

func (p probe) values(t *testing.T) url.Values {
	t.Helper()

	if p.form == nil {
		return nil
	}
	values := url.Values{}
	for _, pair := range p.form {
		name, value, _ := strings.Cut(pair, "=")
		values.Add(name, value)
	}

	return values
}

func rustStatus(t *testing.T, fixture string) int {
	t.Helper()

	text, err := os.ReadFile("../../testdata/rust/" + fixture + ".status")
	if err != nil {
		t.Fatal(err)
	}
	status, err := strconv.Atoi(strings.TrimSpace(string(text)))
	if err != nil {
		t.Fatal(err)
	}

	return status
}

// TestPagesAndFragmentsHaveTheRustShowcaseMarkup replays each captured request
// against the Go app, in a fresh session, and compares status and bytes with
// the Rust answer after the listed differences.
func TestPagesAndFragmentsHaveTheRustShowcaseMarkup(t *testing.T) {
	for _, p := range probes {
		t.Run(p.fixture, func(t *testing.T) {
			server := tests.Production(t)
			session := server.Session(t)

			var response tests.Response
			if p.method == "POST" {
				response = session.Post(t, p.path, p.htmx, p.values(t))
			} else {
				response = session.Get(t, p.path, p.htmx)
			}

			if want := rustStatus(t, p.fixture); response.Status != want {
				t.Fatalf("%s %s = %d, Rust answers %d", p.method, p.path, response.Status, want)
			}
			if p.fixture == "person-missing" {
				// The body is the framework's own 404 page, which differs by
				// framework; the status is what the app decides.
				return
			}
			got := volatile(response.Body)
			want := volatile(expectedFromRust(t, p.fixture+".html"))
			if got != want {
				t.Fatalf("%s %s differs from the Rust showcase's markup at %s", p.method, p.path, firstDifference(got, want))
			}
		})
	}
}
