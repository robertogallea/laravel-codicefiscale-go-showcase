package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/tests"
)

// replay builds the request the benchmark's `prepare_rust_calculate` builds
// (bench/workloads.py): a cookie jar from a prior GET /, X-CSRF-TOKEN from the
// meta tag, HX-Request: true, a form-encoded body, Host: localhost, and
// neither Sec-Fetch-Site nor Origin.
func replay(t *testing.T, server *tests.Server, token string) func() tests.Response {
	t.Helper()

	home := server.Get(t, "/")
	headers := map[string]string{
		"Cookie":       tests.CookieHeader(home.Cookies),
		"X-CSRF-TOKEN": token,
		"HX-Request":   "true",
		"Content-Type": "application/x-www-form-urlencoded",
	}
	if token == "" {
		headers["X-CSRF-TOKEN"] = tests.CSRFToken(t, home.Body)
	}
	form := url.Values{
		"first_name":       {"Mario"},
		"last_name":        {"Rossi"},
		"birth_date":       {"1985-04-12"},
		"gender":           {"M"},
		"birth_place_code": {"F205"},
	}

	return func() tests.Response { return server.Do(t, "POST", "/calculate", headers, form) }
}

func TestCalculateReplayWithTheBenchmarksShapeIsNotRejectedByCSRF(t *testing.T) {
	server := tests.Production(t)

	response := replay(t, server, "")()

	if response.Status == 419 {
		t.Fatalf("POST /calculate was rejected with 419: %s", response.Body)
	}
	if response.Status != 200 {
		t.Fatalf("POST /calculate = %d, want 200: %s", response.Status, response.Body)
	}
	if !strings.Contains(response.Body, "writeText('RSSMRA85D12F205O')") {
		t.Fatalf("the replay's answer holds no code: %s", response.Body)
	}
}

func TestTheSameCookieAndTokenSurviveFiftyConsecutiveReplays(t *testing.T) {
	server := tests.Production(t)
	send := replay(t, server, "")

	for i := 1; i <= 50; i++ {
		response := send()
		if response.Status != 200 || !strings.Contains(response.Body, "writeText('RSSMRA85D12F205O')") {
			t.Fatalf("replay %d = %d without the code, want 200 with RSSMRA85D12F205O", i, response.Status)
		}
	}
}

func TestAWrongTokenIsRejectedWith419(t *testing.T) {
	// The negative control: without it, a green replay could mean "CSRF is not
	// wired" as well as "the token was accepted".
	server := tests.Production(t)

	response := replay(t, server, "not-the-sessions-token")()

	if response.Status != 419 {
		t.Fatalf("POST /calculate with a wrong token = %d, want 419", response.Status)
	}
}

func TestAMissingCookieIsRejectedWith419(t *testing.T) {
	server := tests.Production(t)
	home := server.Get(t, "/")

	response := server.Do(t, "POST", "/calculate", map[string]string{
		"X-CSRF-TOKEN": tests.CSRFToken(t, home.Body),
		"HX-Request":   "true",
		"Content-Type": "application/x-www-form-urlencoded",
	}, url.Values{"first_name": {"Mario"}})

	if response.Status != 419 {
		t.Fatalf("POST /calculate without the session cookie = %d, want 419", response.Status)
	}
}
