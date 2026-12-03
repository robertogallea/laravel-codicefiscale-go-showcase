// Package tests holds the helpers of the test suite.
//
// Production boots the application the way the container does (production
// environment, the default cookie session driver, a SQLite file migrated and
// seeded by the application's own commands) and serves it on a real listener.
// The tests then talk to it with a plain net/http client. The framework's
// own test client (go.laravel.com/webtest) is not used for the CSRF and
// replay tests: it adds `Sec-Fetch-Site: same-origin` to every request, which
// would make the CSRF middleware skip the token check those tests exist to
// exercise.
package tests

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/bootstrap"
)

// Key is the APP_KEY the benchmark harness passes to every variant.
const Key = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

// Server is the application behind a real HTTP listener.
type Server struct {
	// URL is the listener's base URL.
	URL string
	// App is the application, for reading its configuration.
	App *laravel.App

	client *http.Client
}

// Production boots the application with the environment of the container
// (see the Dockerfile) and migrates and seeds its SQLite database. It must
// not run in parallel with another test, because it sets environment variables.
func Production(t testing.TB) *Server {
	t.Helper()

	// The small dataset the Rust showcase's own tests use (testdata/places.json):
	// the Go app and the Rust image the fixtures were captured from read the
	// same birthplaces.
	dataset, err := filepath.Abs("../../testdata/places.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dataset); err != nil {
		t.Fatal(err)
	}

	env := map[string]string{
		"CODICEFISCALE_DATASET_PATH": dataset,
		"APP_ENV":                    "production",
		"APP_DEBUG":                  "false",
		"APP_KEY":                    Key,
		"APP_URL":                    "http://localhost",
		"APP_NAME":                   "",
		"DATABASE_URL":               "sqlite://" + filepath.Join(t.TempDir(), "database.sqlite") + "?mode=rwc",
		"CACHE_STORE":                "memory",
		"QUEUE_CONNECTION":           "sync",
		"LOG_CHANNEL":                "stderr",
		"LOG_LEVEL":                  "error",
	}
	for name, value := range env {
		if value == "" {
			continue
		}
		t.Setenv(name, value)
	}

	app, err := laravel.New(bootstrap.Options())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	for _, args := range [][]string{{"migrate", "--force"}, {"db:seed", "people", "--force"}} {
		var stdout, stderr bytes.Buffer
		if err := app.Call(context.Background(), console.New(nil, &stdout, &stderr), args...); err != nil {
			t.Fatalf("%v: %v\n%s%s", args, err, stdout.String(), stderr.String())
		}
	}

	server := httptest.NewServer(app)
	t.Cleanup(server.Close)

	return &Server{
		URL: server.URL,
		App: app,
		client: &http.Client{
			// A replayed request must not be followed anywhere.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Response is what a request got back.
type Response struct {
	Status  int
	Header  http.Header
	Body    string
	Cookies map[string]string
}

// Do sends a request with Host: localhost, as the benchmark harness does. It
// adds no header besides the ones given: no cookie jar, no Origin and no
// Sec-Fetch-Site.
func (s *Server) Do(t testing.TB, method, path string, headers map[string]string, form url.Values) Response {
	t.Helper()

	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request, err := http.NewRequest(method, s.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	request.Host = "localhost"
	for name, value := range headers {
		request.Header.Set(name, value)
	}

	response, err := s.client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	cookies := map[string]string{}
	for _, cookie := range response.Cookies() {
		cookies[cookie.Name] = cookie.Value
	}

	return Response{Status: response.StatusCode, Header: response.Header, Body: string(text), Cookies: cookies}
}

// Get sends a GET request.
func (s *Server) Get(t testing.TB, path string, headers ...map[string]string) Response {
	t.Helper()

	merged := map[string]string{}
	for _, extra := range headers {
		for name, value := range extra {
			merged[name] = value
		}
	}

	return s.Do(t, http.MethodGet, path, merged, nil)
}

var csrfMeta = regexp.MustCompile(`name="csrf-token" content="([^"]+)"`)

// CSRFToken is the token of the page's `csrf-token` meta tag, which is where
// the benchmark harness reads it.
func CSRFToken(t testing.TB, page string) string {
	t.Helper()

	match := csrfMeta.FindStringSubmatch(page)
	if match == nil {
		t.Fatal("the page has no csrf-token meta tag")
	}

	return match[1]
}

// CookieHeader joins cookies into one header, as the harness does.
func CookieHeader(cookies map[string]string) string {
	pairs := make([]string, 0, len(cookies))
	for name, value := range cookies {
		pairs = append(pairs, name+"="+value)
	}

	return strings.Join(pairs, "; ")
}

// Session is a visitor: the cookies of a first `GET /` and its CSRF token, as
// the benchmark's calculate replay and a browser hold them. The cookies follow
// the server's refreshes.
type Session struct {
	server  *Server
	cookies map[string]string
	// Token is the `csrf-token` meta tag of the first page.
	Token string
}

// Session starts a visitor with `GET /`.
func (s *Server) Session(t testing.TB) *Session {
	t.Helper()

	home := s.Get(t, "/")

	return &Session{server: s, cookies: home.Cookies, Token: CSRFToken(t, home.Body)}
}

func (v *Session) send(t testing.TB, method, path string, htmx bool, form url.Values) Response {
	t.Helper()

	headers := map[string]string{"Cookie": CookieHeader(v.cookies)}
	if htmx {
		headers["HX-Request"] = "true"
	}
	if form != nil {
		headers["X-CSRF-TOKEN"] = v.Token
		headers["Content-Type"] = "application/x-www-form-urlencoded"
	}
	response := v.server.Do(t, method, path, headers, form)
	for name, value := range response.Cookies {
		v.cookies[name] = value
	}

	return response
}

// Get sends a GET request; htmx adds `HX-Request: true`.
func (v *Session) Get(t testing.TB, path string, htmx bool) Response {
	t.Helper()

	return v.send(t, http.MethodGet, path, htmx, nil)
}

// Post sends a form with the session's token in `X-CSRF-TOKEN`.
func (v *Session) Post(t testing.TB, path string, htmx bool, form url.Values) Response {
	t.Helper()

	return v.send(t, http.MethodPost, path, htmx, form)
}
