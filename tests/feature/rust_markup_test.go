package feature_test

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"app/tests"
)

// The fixtures in testdata/rust are the bytes the Rust showcase serves
// (image bench/rust:7f59eb9, built from the pinned archive at commit
// 7719fc4). Each page of the Go app must match them after the normalizations
// below, and every normalization is a difference that the README lists with its
// reason. A difference that is not listed here fails the test.

var (
	// The CSRF token changes with every session.
	csrfToken = regexp.MustCompile(`[A-Za-z0-9]{40}`)

	// The card's edition is the current year, so the fixture's 2026 is a
	// volatile input like the token. Only the edition span is rewritten.
	edition = regexp.MustCompile(`(>Ed\. )\d{4}(<)`)

	// The footer's freshness line reads the birthplace dataset, which the Go
	// showcase does not have until the calculate and decode library exists. The
	// Rust template then renders nothing between its `if` and `endif` lines.
	footerFreshness = regexp.MustCompile(`\n {12}<p class="text-sm text-salvia dark:text-salvia-bright">Birthplace data as of [^<]*</p>\n {8}`)
)

type difference struct {
	name   string
	reason string
	apply  func(rust string) string
}

var differences = []difference{
	{
		name:   "application name",
		reason: "the Go showcase is called Codice Fiscale Studio · Go",
		apply: func(s string) string {
			return strings.ReplaceAll(s, "Codice Fiscale Studio · Rust", "Codice Fiscale Studio · Go")
		},
	},
	{
		name:   "footer freshness line",
		reason: "no birthplace dataset yet, so there is no date to show (ticket 03)",
		apply:  func(s string) string { return footerFreshness.ReplaceAllString(s, "") },
	},
}

func expectedFromRust(t *testing.T, fixture string) string {
	t.Helper()

	bytes, err := os.ReadFile("../../testdata/rust/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	text := string(bytes)
	for _, d := range differences {
		text = d.apply(text)
	}

	return text
}

// volatile replaces the values that change from one request or year to the next.
func volatile(page string) string {
	return edition.ReplaceAllString(csrfToken.ReplaceAllString(page, "TOKEN"), "${1}YEAR${2}")
}

func assertSameMarkup(t *testing.T, fixture, path string) {
	t.Helper()

	server := tests.Production(t)
	page := server.Get(t, path)
	if page.Status != 200 {
		t.Fatalf("GET %s = %d, want 200", path, page.Status)
	}

	got := volatile(page.Body)
	want := volatile(expectedFromRust(t, fixture))
	if got != want {
		t.Fatalf("GET %s differs from the Rust showcase's markup at %s", path, firstDifference(got, want))
	}
}

// firstDifference describes where two texts first differ, with some context.
func firstDifference(got, want string) string {
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	context := func(s string) string {
		from, to := max(i-60, 0), min(i+60, len(s))
		return strconv.Quote(s[from:to])
	}

	return fmt.Sprintf("byte %d (got %d bytes, want %d)\n got: %s\nwant: %s", i, len(got), len(want), context(got), context(want))
}

func TestPeoplePageHasTheRustShowcaseMarkup(t *testing.T) {
	assertSameMarkup(t, "people.html", "/people")
}

func TestHomePageHasTheRustShowcaseMarkup(t *testing.T) {
	assertSameMarkup(t, "home.html", "/")
}

func TestPeopleListsTheSameThreePeopleInTheSameOrder(t *testing.T) {
	server := tests.Production(t)
	page := server.Get(t, "/people").Body

	row := regexp.MustCompile(`<a href="/people/(\d+)"[^>]*>([^<]+)</a></td>\s*<td class="py-2 font-mono">([A-Z0-9]{16})</td>`)
	var got []string
	for _, m := range row.FindAllStringSubmatch(page, -1) {
		got = append(got, m[1]+" "+m[2]+" "+m[3])
	}
	// Ordered by last name, then first name; the ids are the insertion order.
	want := []string{
		"2 Giulia Bianchi BNCGLI90P63F839R",
		"1 Mario Rossi RSSMRA85D12F205O",
		"3 Luca Verdi VRDLCU78T01L219R",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("rows = %q, want %q", got, want)
	}
}
