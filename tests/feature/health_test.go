// Seams under test (the ticket names them): the HTTP interface of the running
// application, reached with a plain HTTP client against a production-like
// boot (tests.Production), and the container smoke test in scripts/.
// Nothing here calls handlers or templates directly.
package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHealthRouteAnswers200(t *testing.T) {
	server := tests.Production(t)

	if got := server.Get(t, "/up").Status; got != 200 {
		t.Fatalf("GET /up = %d, want 200", got)
	}
}

func TestTheSessionDriverIsTheCookieDriverLikeTheRustShowcase(t *testing.T) {
	server := tests.Production(t)

	if got := server.App.Config().Session.Driver; got != "cookie" {
		t.Fatalf("the session driver is %q: the Rust showcase keeps sessions in an encrypted cookie, and a database store would write SQLite on every request", got)
	}
}
