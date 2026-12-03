# Codice Fiscale Studio · Go

A Laravel for Go showcase of codice fiscale calculation and decoding. It is the Go twin of the Rust showcase (`laravel-codicefiscale-rs-showcase`, on laravel-rust 0.1.4) and of the PHP one, and it exists so that the three frameworks can be benchmarked on the same app.

This app mirrors the Rust showcase: the same pages, the same markup, the same routes, the same SQLite People directory with the same three seeded people, the same session and CSRF behaviour. The app is a tracer bullet at this stage. The calculate and decode logic needs a codice fiscale library that is still being written, so those parts are marked placeholders (see [Placeholders for ticket 03](#placeholders-for-ticket-03)).

## Stack

| Piece | Choice |
| --- | --- |
| Framework | Laravel for Go, `go.laravel.com` **v0.1.1**, pinned in `go.mod` |
| Language | Go 1.27 (`go 1.27` in `go.mod`, `golang:1.27.1-bookworm` in the image) |
| Module name | `app`, as the framework's docs prescribe |
| Views | Go `html/template` embedded in the binary, with layouts, components and `web.View(...).Fragment(...)` |
| Interactivity | htmx and Alpine.js, the same vendored files as the Rust showcase (`public/js`) |
| Styles | Tailwind CSS standalone CLI 4.1.18, built by `scripts/build-css.sh` (no Node), the same script as the Rust showcase |
| Database | SQLite through `sqlite.Driver` (`modernc.org/sqlite`, pure Go), migrated and seeded when the container starts |
| Sessions | The `cookie` driver, see [Session store](#session-store) |
| Image | `debian:bookworm-slim` with one static binary and `public/` |

## How it was scaffolded

The `laravel new --go` installer was not run, for two reasons: the `laravel` CLI installed on the development machine is 0.3.0 and has no `--go` option, and `install.sh` is a cargo-dist installer that edits the shell profile and `PATH`. The official skeleton is the repository `github.com/laravel/go`, which is what the CLI downloads, and this app was scaffolded by hand from it at commit `37f2331` ("Require go.laravel.com v0.1.1"), then stripped of everything the Rust showcase does not have: Vite, npm, TypeScript, React, the Inertia middleware and root view, session authentication and the `User` model, the users, cache and jobs migrations, the example event, listener and command. `bootstrap/app.go` lists `sqlite.Driver` in place of `postgres.Driver`.

The app is server-rendered `html/template` plus htmx, exactly like the Rust one.

## Layout

```
bootstrap/app.go          wiring: routes, middleware, view functions, SQLite driver, migrations, seeders
routes/web.go             the web routes
handlers/home, people     the page handlers
locale/                   the session locale, the `t` view function and its translator
features/                 the nine-feature catalogue
layout/                   shares the twin link and the data date with every view
dataset/                  the birthplace data freshness (placeholder)
models/, database/        the Person model, its migration and seeder
resources/views           the templates, ported from the Rust MiniJinja ones
resources/lang            en.json and it.json, copied from the Rust showcase
public/                   htmx, Alpine, fonts and scripts (the stylesheet is built into public/css)
tests/                    the production-like boot helper and the feature tests
testdata/rust/            the bytes the Rust showcase serves, used as fixtures
docker/entrypoint.sh      migrate, seed, serve
scripts/                  build-css.sh, smoke-image.sh, capture-rust-fixtures.sh
```

## Routes

| Route | What it does |
| --- | --- |
| `GET /up` | The framework's health route |
| `GET /` | The home page: the hero tool (Calculate and Decode tabs) and the nine-feature list |
| `GET /people` | The People directory, ten per page, ordered by last name, first name and id |
| `GET /locale/{en,it}` | Stores the locale in the session |
| `POST /calculate` | Placeholder, see below |
| `GET /birthplaces` | Placeholder, see below |

The Explore pages and `/people/{id}` and `/people/create` of the Rust showcase are outside this ticket and answer 404.

## Running it

```sh
docker build -t go-showcase:dev .
docker run --rm -p 10000:10000 -e APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= go-showcase:dev
```

The image honours `PORT` (the entrypoint maps it to the framework's `SERVER_PORT`, as the Rust entrypoint does), `SERVER_HOST=0.0.0.0` and `Host: localhost` (`APP_URL` defaults to `http://localhost`, which `TrustHosts` trusts). Without `APP_KEY` the entrypoint makes a throwaway key for the run.

`scripts/smoke-image.sh [image] [port]` starts the image with the environment the benchmark harness passes to its variants and checks `/up`, `/` and `/people`. With `BENCH_DIR` set to a checkout of the benchmark it also replays the harness's own `prepare_rust_calculate` request 50 times.

For development without Docker, run `scripts/build-css.sh`, then set `APP_ENV=local`, `APP_KEY` (from `go run . key:generate --show`) and `DATABASE_URL=sqlite:storage/app/database.sqlite`, and run `go run . migrate`, `go run . db:seed people` and `go run .`. `APP_ENV=local` skips `TrustHosts` and the production confirmation prompts.

## Tests

`go vet ./...` and `go test ./...` are green, and CI runs both (plus a `gofmt` check and the image smoke test) from `.github/workflows/ci.yml` once the repository is on GitHub.

The tests sit at the HTTP seam. `tests.Production` boots the app the way the container does (production environment, the default cookie session driver, a SQLite file migrated and seeded by the app's own `migrate` and `db:seed` commands) behind a real listener, and the tests use a plain `net/http` client with `Host: localhost`. The framework's own test client (`go.laravel.com/webtest`) is deliberately not used for CSRF: it adds `Sec-Fetch-Site: same-origin` to every request, which makes `ValidateCSRFToken` skip the token check.

| Test | What it pins |
| --- | --- |
| `TestPeoplePageHasTheRustShowcaseMarkup`, `TestHomePageHasTheRustShowcaseMarkup` | byte equality with the Rust fixtures after the listed differences |
| `TestPeopleListsTheSameThreePeopleInTheSameOrder` | Giulia Bianchi (id 2), Mario Rossi (id 1), Luca Verdi (id 3) |
| `TestCalculateReplayWithTheBenchmarksShapeIsNotRejectedByCSRF` | a POST shaped like the benchmark's replay is not rejected with 419 |
| `TestTheSameCookieAndTokenSurviveFiftyConsecutiveReplays` | the same cookie and token work for 50 consecutive replays |
| `TestAWrongTokenIsRejectedWith419`, `TestAMissingCookieIsRejectedWith419` | negative controls: a green replay means CSRF is wired and the token was accepted |
| `TestTheSessionDriverIsTheCookieDriverLikeTheRustShowcase` | the framework's default session driver is still `cookie` |

## CSRF and the benchmark's replay

The benchmark prepares one POST: the cookies of a prior `GET /`, `X-CSRF-TOKEN` from the `csrf-token` meta tag, `HX-Request: true`, a form-encoded body, `Host: localhost`, and neither `Sec-Fetch-Site` nor `Origin`. It replays that exact request for 60 seconds.

Laravel Go accepts it with CSRF fully on and no workaround. `ValidateCSRFToken` in the `web` group first looks at `Sec-Fetch-Site` (absent here), then compares the token of the `_token` form field or the `X-CSRF-TOKEN` header with the session's token. The body of the benchmark's request has no `_token` field, so the header decides. The session lives in the encrypted cookie, so the token stays valid for every replay. The token is the 40-character value of `{{csrfToken}}`, and each response carries a refreshed `XSRF-TOKEN` cookie that the replay ignores.

Both `<meta name="csrf-token">` and the `hx-headers` on `<body>` use `{{csrfToken}}`. The forms use `<input type="hidden" name="_token" value="{{csrfToken}}">` instead of `{{csrfField}}`, because `csrfField` adds `autocomplete="off"` and the markup would then differ from the Rust showcase.

## Session store

The Rust showcase keeps its session in an encrypted cookie: `laravel-rust` defaults `SESSION_DRIVER` to `cookie`, and neither its Dockerfile nor the benchmark's `rust` variant changes it. Laravel Go has the same `cookie` driver and the same default, and the skeleton's `.env.example` is the one that says `database`. The image sets `SESSION_DRIVER=cookie` explicitly, and `SESSION_COOKIE=laravel_session` so the cookie has the name the Rust app uses.

With the cookie driver there is no `sessions` table and no database write per request, so the benchmark compares frameworks and a SQLite write lock at 50 connections cannot enter into it. The image also sets `CACHE_STORE=memory` and `QUEUE_CONNECTION=sync`, so nothing in the request path needs a table (Laravel Go defaults the queue to `database` when `DATABASE_URL` is set).

## Markup differences from the Rust showcase

`testdata/rust/home.html` and `people.html` are the bytes the Rust showcase serves (image `bench/rust:7f59eb9`, built from the pinned archive at benchmark commit 7719fc4). The Go pages match them byte for byte after two volatile values (the CSRF token, a fresh 40-character value per session, and the card's edition year, `Ed. 2026` in the fixture, which is the current year) and these differences, each of which is a named normalization in `tests/feature/rust_markup_test.go`:

| Difference | Where | Reason |
| --- | --- | --- |
| `Codice Fiscale Studio · Rust` becomes `Codice Fiscale Studio · Go` | `<title>`, the header link and, on `/`, the `<h1>` | The Go showcase has its own name (the `appName` constant, overridable with `APP_NAME`) |
| The footer line `Birthplace data as of 2 Dec 2026` is absent | `<footer>` of every page | The date comes from the birthplace dataset, which needs the codice fiscale library of ticket 03. With no dataset the Rust template renders nothing there, and so does this one |

Escaping and whitespace match without a normalization: `t` returns its message as `template.HTML` escaped with the five-character table the Rust engine uses (`&#039;` and `&quot;`, where `html/template` writes `&#39;` and `&#34;`), every page file ends without a trailing newline as MiniJinja renders it, and the `{{template}}` and `{{define}}` lines are trimmed so they emit no stray whitespace.

Two caveats apply to text that the pages do not show today. A value that comes from data (a person's name, the code in an `href`) is escaped by `html/template`, which writes an apostrophe as `&#39;` where the Rust engine writes `&#039;`. None of the seeded rows contains one. The `breakdown`, `birthplaces` and decode and match parts of the templates are ported but are not exercised until ticket 03 gives them data, so their bytes are unverified: ticket 03 should capture those Rust fragments as fixtures.

The response headers carry the same set as the Rust app's (`Vary: hx-request` on `/`, `X-Request-Id`, `X-Frame-Options`, `X-Content-Type-Options`), and only the cookie values differ.

## Image

`go-showcase:dev` is 111 MB: Debian slim, a 36 MB static binary and `public/`. The Rust showcase's image is 130 MB and also carries the birthplace dataset, which the Go image will carry once ticket 03 adds it.

## Placeholders for ticket 03

Everything that needs the codice fiscale library is a placeholder, marked `PLACEHOLDER (ticket 03)` in the code, with no third-party codice fiscale package used as a stand-in:

| Where | Placeholder | Ticket 03 replaces it with |
| --- | --- | --- |
| `handlers/home/home.go` `Calculate` | Answers 200 with the `calculate_panel` fragment holding the submitted values, validates nothing and never returns a code | Validation, the `Generator`, the code in the panel (`CalculateState.Code`) and the errors (`CalculateState.Errors`) |
| `handlers/home/home.go` `Show` | The Decode tab echoes `?cf=` into the input and decodes nothing | `DecodeState.Result`, `Error` and `Matching`, and the match handler `POST /decode/match` (its route does not exist yet) |
| `handlers/home/home.go` `Birthplaces` | An empty options list | The birthplace search (`BirthplaceOption`) |
| `dataset/dataset.go` `LatestSourceDate` | Returns `""`, so the footer shows no freshness line | The dataset header's most recent source date, formatted with `messages.date.*` |
| `database/seeders/people.go` `profiles` | The three codes are literals copied from the Rust showcase | Codes generated from each person's birth date, birthplace and gender, keeping the literals as the expected values |
| Dockerfile | No dataset stage | The dataset stage and `CODICEFISCALE_DATASET_PATH` |

The state types, the templates for the breakdown and the match form, and the `t` strings for them are already in place.

## Known limits

The Explore pages, `/people/{id}` and `/people/create` are not ported. The tests cover English only. The CI workflow has not run: it runs once the repository is pushed.
