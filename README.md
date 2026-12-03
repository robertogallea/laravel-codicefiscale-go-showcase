# Codice Fiscale Studio · Go

A Laravel for Go showcase of codice fiscale calculation and decoding. It is the Go twin of the Rust showcase (`laravel-codicefiscale-rs-showcase`, on laravel-rust 0.1.4) and of the PHP one, and it exists so that the three frameworks can be benchmarked on the same app.

Live: <https://laravel-codicefiscale-go-showcase.onrender.com> (Render free tier, so the first request after a pause takes a while). The twins are live too: [PHP](https://laravel-codicefiscale-showcase.onrender.com) [Rust](https://laravel-codicefiscale-rs-showcase.onrender.com). The header of each page links to the same page on the PHP showcase.

This app mirrors the Rust showcase: the same pages, the same markup, the same routes, the same SQLite People directory with the same three seeded people, the same session and CSRF behaviour. It calculates and decodes codici fiscali with the Go library [`laravel-codicefiscale-go`](https://github.com/robertogallea/laravel-codicefiscale-go): the core `codicefiscale` v0.1.0 and the Laravel for Go adapter, which loads the birthplace dataset into memory.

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
| Codice fiscale | `github.com/robertogallea/laravel-codicefiscale-go` **v0.1.0** (the adapter) and `github.com/robertogallea/laravel-codicefiscale-go/codicefiscale` **v0.1.0** (the core), both pinned in `go.mod` with no `replace` |
| Birthplace data | The adapter's `codice-fiscale:update-places` command builds one JSON dataset at image build, and the adapter loads it in memory at boot (see [Birthplace dataset](#birthplace-dataset)) |
| Image | `debian:bookworm-slim` with one static binary, `public/` and the dataset |

## How it was scaffolded

The `laravel new --go` installer was not run, for two reasons: the `laravel` CLI installed on the development machine is 0.3.0 and has no `--go` option, and `install.sh` is a cargo-dist installer that edits the shell profile and `PATH`. The official skeleton is the repository `github.com/laravel/go`, which is what the CLI downloads, and this app was scaffolded by hand from it at commit `37f2331` ("Require go.laravel.com v0.1.1"), then stripped of everything the Rust showcase does not have: Vite, npm, TypeScript, React, the Inertia middleware and root view, session authentication and the `User` model, the users, cache and jobs migrations, the example event, listener and command. `bootstrap/app.go` lists `sqlite.Driver` in place of `postgres.Driver`.

The app is server-rendered `html/template` plus htmx, exactly like the Rust one.

## Layout

```
bootstrap/app.go          wiring: routes, middleware, view functions, SQLite driver, migrations, seeders
routes/web.go             the web routes
handlers/home, people     the page handlers (calculate, decode, matching, directory)
handlers/explore          the five Explore pages
locale/                   the session locale, the `t` view function and its translator
features/                 the nine-feature catalogue
layout/                   shares the twin link and the data date with every view
dataset/                  the birthplace data freshness for the footer, and the dataset's record counts
birthplace/               the birthplace search box's ranking (the Rust `birthplace_search`)
forms/                    the person fields and rules the Calculate and People create forms share
models/, database/        the Person model, its migration and seeder
resources/views           the templates, ported from the Rust MiniJinja ones
resources/lang            en.json and it.json, copied from the Rust showcase
public/                   htmx, Alpine, fonts and scripts (the stylesheet is built into public/css)
tests/                    the production-like boot helper and the feature tests
testdata/places.json      the small dataset the Rust showcase's own tests use, which the tests load
testdata/rust/            the bytes the Rust showcase serves for each captured request, used as fixtures
docker/entrypoint.sh      migrate, seed, serve
scripts/                  build-css.sh, smoke-image.sh, capture-rust-fixtures.sh
```

## Routes

| Route | What it does |
| --- | --- |
| `GET /up` | The framework's health route |
| `GET /` | The home page: the hero tool (Calculate and Decode tabs) and the nine-feature list. `?cf=` decodes a code, `?match=1` opens the person-matching form |
| `POST /calculate` | Validates the form and generates the code. HTMX gets the `calculate_panel` fragment, anything else gets the whole page (422 when the form failed) |
| `POST /decode/match` | Decodes the code again and badges each field of the person against it |
| `GET /birthplaces` | The options of a birthplace search box |
| `GET /locale/{en,it}` | Stores the locale in the session |
| `GET /explore/omocodia`, `/explore/repositories`, `/explore/birth-date-resolver`, `/explore/birthplace-history`, `/explore/validation-rule` | The Explore pages (`POST /explore/validation-rule` checks a code with the validation rule) |
| `GET /people`, `/people/{id}`, `/people/create` | The People directory, a person with a live re-parse of the stored code, and the create form (`POST /people` stores a person, five per client address per 600 s) |

## Running it

```sh
docker build -t go-showcase:dev .
docker run --rm -p 10000:10000 -e APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= go-showcase:dev
```

The image honours `PORT` (the entrypoint maps it to the framework's `SERVER_PORT`, as the Rust entrypoint does), `SERVER_HOST=0.0.0.0` and `Host: localhost` (`APP_URL` defaults to `http://localhost`, which `TrustHosts` trusts). Without `APP_KEY` the entrypoint makes a throwaway key for the run.

`scripts/smoke-image.sh [image] [port]` starts the image with the environment the benchmark harness passes to its variants and checks `/up`, `/` and `/people`. With `BENCH_DIR` set to a checkout of the benchmark it also replays the harness's own `prepare_rust_calculate` request 50 times.

`scripts/smoke-live.sh [base-url]` checks a running site, one request at a time: `/up`, `/`, `/people`, the decode page, and the calculate flow (cookie, CSRF token, `HX-Request`). It defaults to the Render service. `scripts/test-smoke-live.sh` tests it against a local stand-in.

For development without Docker, run `scripts/build-css.sh`, then set `APP_ENV=local`, `APP_KEY` (from `go run . key:generate --show`) and `DATABASE_URL=sqlite:storage/app/database.sqlite`, and run `go run . migrate`, `go run . db:seed people` and `go run .`. `APP_ENV=local` skips `TrustHosts` and the production confirmation prompts.

## Tests

`gofmt`, `go vet ./...` and `go test ./...` are green, and CI runs them plus the image build and its smoke test from `.github/workflows/ci.yml`.

The tests sit at the HTTP seam. `tests.Production` boots the app the way the container does (production environment, the default cookie session driver, a SQLite file migrated and seeded by the app's own `migrate` and `db:seed` commands, the small dataset in `testdata/places.json`) behind a real listener, and `tests.Session` is a visitor with the cookie and the CSRF token of a first `GET /`. The framework's own test client (`go.laravel.com/webtest`) is deliberately not used for CSRF: it adds `Sec-Fetch-Site: same-origin` to every request, which makes `ValidateCSRFToken` skip the token check.

| Test | What it pins |
| --- | --- |
| `TestPagesAndFragmentsHaveTheRustShowcaseMarkup` | 55 requests (pages, HTMX fragments, validation failures, the person pages, the Explore pages): same status and the same bytes as the Rust answer in `testdata/rust`, after the listed differences |
| `TestHomePageHasTheRustShowcaseMarkup`, `TestPeoplePageHasTheRustShowcaseMarkup` | the same for the two pages of ticket 02 |
| `TestCalculateGivesMarioRossisCodeInTheCopyButton`, `TestCalculateWithoutHXRequestReturnsTheWholePage`, `TestCalculateReportsEachMissingFieldAndGivesNoCode` | Mario Rossi, 1985-04-12, F205 gives `RSSMRA85D12F205O` in `writeText('...')`, the whole page without `HX-Request`, an empty form gives errors and no code |
| `TestADecodedCodeShowsGenderBirthDatePlaceAndOmocodia`, `TestMatchingBadgesEachFieldOfTheDecodedCode` | the `data-decoded` fields and the matched, mismatched and skipped badges |
| `TestCalculateWithAWrongTokenIsRejectedWith419`, `TestDecodeMatchWithAWrongTokenIsRejectedWith419`, `TestAWrongTokenIsRejectedWith419`, `TestAMissingCookieIsRejectedWith419` | CSRF rejection with a 419, and the negative controls of the replay |
| `TestCalculateReplayWithTheBenchmarksShapeIsNotRejectedByCSRF`, `TestTheSameCookieAndTokenSurviveFiftyConsecutiveReplays` | the benchmark's calculate replay returns 200 with the code, 50 times with one cookie and token |
| `TestCreatingAPersonRedirectsToTheirPage` and the other people tests | the redirect, the uppercased code, the taken-code rule, the limit of five creations (the sixth is a 429 and is not stored), the 404 |
| `TestAnInvalidCodeRedirectsBackWithTheMessageAndTheInput` and the other validation rule tests | the redirect back, the flash that shows once, the Italian message |
| `TestTheFooterShowsTheDatasetDateInTheVisitorsLocale` | `15 Jan 2026` and `15 gen 2026` from the dataset's header |
| `TestTheGeneratedCodesAreTheOnesTheRustShowcaseSeeds` | the three seeded codes, generated, equal the Rust showcase's literals |
| `TestTheFixtureDatasetHasItsRecords`, `TestTheRealDatasetHasTheSameCountsAsTheOtherApps` | the dataset's record counts; the second needs `SHOWCASE_REAL_DATASET` (a built `places.json`) and gives 19,894 municipalities and 285 foreign countries |
| `TestPeopleListsTheSameThreePeopleInTheSameOrder`, `TestTheSessionDriverIsTheCookieDriverLikeTheRustShowcase` | as in ticket 02 |

`scripts/smoke-image.sh` checks the built image: `/up`, `/`, `/people`, the decode, Explore, person and birthplace pages answer 200; Mario Rossi decodes to Male, 1985-04-12, MILANO and calculates to `RSSMRA85D12F205O`; the dataset file in the image has 19,894 municipalities and 285 foreign countries. With `BENCH_DIR` set it also replays the harness's own calculate request 50 times.

## CSRF and the benchmark's replay

The benchmark prepares one POST: the cookies of a prior `GET /`, `X-CSRF-TOKEN` from the `csrf-token` meta tag, `HX-Request: true`, a form-encoded body, `Host: localhost`, and neither `Sec-Fetch-Site` nor `Origin`. It replays that exact request for 60 seconds.

Laravel Go accepts it with CSRF fully on and no workaround. `ValidateCSRFToken` in the `web` group first looks at `Sec-Fetch-Site` (absent here), then compares the token of the `_token` form field or the `X-CSRF-TOKEN` header with the session's token. The body of the benchmark's request has no `_token` field, so the header decides. The session lives in the encrypted cookie, so the token stays valid for every replay. The token is the 40-character value of `{{csrfToken}}`, and each response carries a refreshed `XSRF-TOKEN` cookie that the replay ignores.

Both `<meta name="csrf-token">` and the `hx-headers` on `<body>` use `{{csrfToken}}`. The forms use `<input type="hidden" name="_token" value="{{csrfToken}}">` instead of `{{csrfField}}`, because `csrfField` adds `autocomplete="off"` and the markup would then differ from the Rust showcase.

## Session store

The Rust showcase keeps its session in an encrypted cookie: `laravel-rust` defaults `SESSION_DRIVER` to `cookie`, and neither its Dockerfile nor the benchmark's `rust` variant changes it. Laravel Go has the same `cookie` driver and the same default, and the skeleton's `.env.example` is the one that says `database`. The image sets `SESSION_DRIVER=cookie` explicitly, and `SESSION_COOKIE=laravel_session` so the cookie has the name the Rust app uses.

With the cookie driver there is no `sessions` table and no database write per request, so the benchmark compares frameworks and a SQLite write lock at 50 connections cannot enter into it. The image also sets `CACHE_STORE=memory` and `QUEUE_CONNECTION=sync`, so nothing in the request path needs a table (Laravel Go defaults the queue to `database` when `DATABASE_URL` is set).

## Markup differences from the Rust showcase

`testdata/rust/*.html` are the bytes the Rust showcase serves (image `bench/rust:7f59eb9`, built from the pinned archive at benchmark commit 7719fc4), one file per request listed in `scripts/capture-rust-fixtures.sh`, with the request's status in the matching `.status` file. The image runs with `testdata/places.json`, the Rust showcase's own test dataset, mounted as its dataset, so the Go tests can load the same data. The requests cover the home page, the Decode tab for valid, invalid, omocodia, foreign, not attributable and lower case codes, the person-matching form open, `POST /calculate` (success, a woman, empty, bad place, bad date, with and without HTMX), `POST /decode/match` (all matched, mismatched, blank, bad fields, invalid code), the birthplace options, the five Explore pages with their fragments, `/people`, two people, an unknown one, the create form and three failed creations.

The Go answers match them byte for byte after two volatile values (the CSRF token, a fresh 40-character value per session, and the card's edition year, `Ed. 2026` in the fixtures) and one named normalization in `tests/feature/rust_markup_test.go`:

| Difference | Where | Reason |
| --- | --- | --- |
| `Codice Fiscale Studio · Rust` becomes `Codice Fiscale Studio · Go` | `<title>`, the header link and, on `/`, the `<h1>` | The Go showcase has its own name (the `appName` constant, overridable with `APP_NAME`) |

The remaining differences are outside the byte comparison:

- `/people/999` is a 404 on both, and the body is each framework's own error page, so only the status is compared.
- The footer date of a built image is the day its dataset was downloaded, so two images built on different days show different dates. Against the same real dataset sources, the birthplace options, the decoded fields, the history page and the person pages of the Go image and of the Rust image were identical on 2026-12-03 apart from that date.
- `POST /people` that succeeds, and `POST /explore/validation-rule`, answer a redirect (302, to `/people/{id}` and back to the page). The tests assert the status and the `Location`, and the Rust answers were checked by hand because a redirect has no body to capture.

Escaping and whitespace match without a normalization. `t` and the `locale.Escape` helper escape with the five-character table the Rust engine uses (`&#039;` and `&quot;`, where `html/template` writes `&#39;` and `&#34;`): every text that comes from a visitor or from data reaches the views as `template.HTML` escaped by `locale.Escape`, which `Stati Uniti d'America` in the fixtures exercises. Every page file ends without a trailing newline as MiniJinja renders it, and the `{{template}}` and `{{define}}` lines are trimmed so they emit no stray whitespace.

The response headers carry the same set as the Rust app's (`Vary: hx-request` on `/`, `X-Request-Id`, `X-Frame-Options`, `X-Content-Type-Options`), and only the cookie values differ.

## Behaviour that follows the Rust showcase

- Calculate and the person form validate with the framework's rules (`required`, `max`, `date`, `in`, `regex`) and report the first message of each field in the visitor's locale. A birth date that passes the rule and that the `Generator` cannot encode gets the date message. A failed Calculate answers 200 with the panel for HTMX and 422 with the whole page otherwise.
- The People create form keeps every message of a field, validates the code with `laravelcf.CodiceFiscale()` and one `laravelcf.Matches` rule per field, and looks the code up in the table only after the field passed every other rule, so a mismatching code never also gets the "already exists" message.
- Decode, the matching form and the hero tool read the birthplace repository the adapter loaded. People/{id} resolves the stored code with the adapter's `CODICEFISCALE_MAX_AGE`, and the other pages use the core's default of 120 years.

## Birthplace dataset

The dataset is the same as the PHP and Rust showcases', built from the same four release assets of `robertogallea/laravel-codicefiscale-showcase` (tag `anpr-sources`): ANPR's comuni archive, ISTAT's suppressed comuni, MAECI's stati esteri and ISTAT's historical countries. The Dockerfile's `dataset` stage runs the adapter's own `codice-fiscale:update-places` command against those assets, through `docker/istat-mirror-shim.py` (the Rust showcase's shim) for the one source the command fetches as pages over POST, and writes `/app/storage/codicefiscale/places.json`. No government endpoint is contacted. The adapter loads the file into memory at boot (`CODICEFISCALE_DATASET_PATH`) and reloads it when it changes, and the footer date comes from the file's header, read through the core's `LoadDataset` and cached against the file's modification time, as the Rust showcase does (the adapter does not expose the header).

The image built on 2026-12-03 has 19,894 municipalities (records, one per era of a comune) and 285 foreign countries, the counts the other two apps report. The file the Go adapter's command built and the one in the Rust image have the same size and the same domestic and foreign record lists, and only the header's download dates differ (compared on 2026-12-03).

## Image

`go-showcase:dev` is 117 MB: Debian slim, a 36 MB static binary, `public/` and the 2.4 MB dataset. The Rust showcase's image is 130 MB. The dataset stage downloads the sources, so the build needs network access, and `--build-arg DATASET_REFRESH=...` makes it download them again.

## Known limits

The tests cover English except for the footer date and the validation rule's Italian message. The library adapter is used at its tagged `v0.1.0`.
