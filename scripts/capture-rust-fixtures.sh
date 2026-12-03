#!/usr/bin/env bash
# Captures testdata/rust/*.html from a running Rust showcase image: the bytes
# its pages and fragments serve. The checked-in fixtures come from the image
# built from the pinned archive (benchmark commit 7719fc4), tagged
# bench/rust:7f59eb9, started with the small dataset in testdata/places.json
# (the Rust showcase's own tests/fixtures/places.json), so that the Go tests
# can load the same data. Every fixture is named after what it requests.
#
#   scripts/capture-rust-fixtures.sh [image]
set -euo pipefail

image="${1:-bench/rust:7f59eb9}"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
name="rust-showcase-capture-$$"
base=http://127.0.0.1:18201
out="$root/testdata/rust"
jar="$(mktemp)"

cleanup() { docker rm -f "$name" >/dev/null 2>&1 || true; rm -f "$jar"; }
trap cleanup EXIT

docker run -d --name "$name" -p 18201:10000 \
  -v "$root/testdata/places.json:/fixture/places.json:ro" \
  -e CODICEFISCALE_DATASET_PATH=/fixture/places.json \
  -e APP_ENV=production -e APP_DEBUG=false \
  -e APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= \
  -e APP_URL=http://localhost -e SERVER_HOST=0.0.0.0 -e PORT=10000 \
  "$image" >/dev/null

for _ in $(seq 100); do
  curl -sf -H 'Host: localhost' $base/up -o /dev/null && break
  sleep 0.2
done

# One session for every request: its cookie, and the token of its meta tag.
token="$(curl -sf -H 'Host: localhost' -c "$jar" $base/ | sed -n 's/.*name="csrf-token" content="\([^"]*\)".*/\1/p')"

# get NAME PATH [HEADER]: the status line is kept in NAME.status.
get() {
  local file="$1" path="$2"; shift 2
  curl -s -H 'Host: localhost' -b "$jar" -c "$jar" "$@" -o "$out/$file.html" -w '%{http_code}\n' "$base$path" >"$out/$file.status"
}
# post NAME PATH [HEADER] -- FIELD...: form fields are urlencoded by curl.
post() {
  local file="$1" path="$2"; shift 2
  local headers=() fields=()
  while [ "$#" -gt 0 ] && [ "$1" != -- ]; do headers+=("$1"); shift; done
  shift
  for f in "$@"; do fields+=(--data-urlencode "$f"); done
  curl -s -H 'Host: localhost' -H "X-CSRF-TOKEN: $token" -b "$jar" -c "$jar" "${headers[@]}" "${fields[@]}" \
    -o "$out/$file.html" -w '%{http_code}\n' "$base$path" >"$out/$file.status"
}

HX=(-H 'HX-Request: true')
mario=(first_name=Mario last_name=Rossi birth_date=1985-04-12 gender=M birth_place_code=F205)

get home /
get people /people
get home-calculator-default /?mode=calculate
get home-decode-valid "/?mode=decode&cf=RSSMRA85D12F205O"
get home-decode-valid-hx "/?mode=decode&cf=RSSMRA85D12F205O" "${HX[@]}"
get home-decode-invalid "/?mode=decode&cf=NOTACODE"
get home-decode-checksum "/?mode=decode&cf=RSSMRA85D12F205A"
get home-decode-unknown-place "/?mode=decode&cf=RSSMRA85D12X999N"
get home-decode-omocodia "/?mode=decode&cf=RSSMRA85D12F20RJ"
get home-decode-foreign "/?mode=decode&cf=RSSMRA85D12Z404I"
get home-decode-not-attributable "/?mode=decode&cf=RSSMRA85D12Y001Q"
get home-decode-female "/?mode=decode&cf=BNCGLI90P63F839R"
get home-decode-lowercase "/?mode=decode&cf=%20rssmra85d12f205o%20"
get home-decode-match-open "/?mode=decode&cf=RSSMRA85D12F205O&match=1"

post calculate-hx /calculate "${HX[@]}" -- "${mario[@]}"
post calculate-female-hx /calculate "${HX[@]}" -- first_name=Giulia last_name=Bianchi birth_date=1990-09-23 gender=F birth_place_code=F839
post calculate-empty-hx /calculate "${HX[@]}" -- first_name= last_name= birth_date= gender= birth_place_code=
post calculate-bad-place-hx /calculate "${HX[@]}" -- first_name=Mario last_name=Rossi birth_date=1985-04-12 gender=M birth_place_code=xx
post calculate-bad-date-hx /calculate "${HX[@]}" -- first_name=Mario last_name=Rossi birth_date=1985-02-30 gender=M birth_place_code=F205
post calculate-page /calculate -- "${mario[@]}"
post calculate-empty-page /calculate -- first_name= last_name= birth_date= gender=M birth_place_code=

mario_match=(cf=RSSMRA85D12F205O)
post match-all-hx /decode/match "${HX[@]}" -- "${mario_match[@]}" first_name=Mario last_name=Rossi birth_date=1985-04-12 gender=M birth_place_code=F205 "q=Milano (F205)"
post match-mismatch-hx /decode/match "${HX[@]}" -- "${mario_match[@]}" first_name=Luigi last_name=Rossi birth_date=1985-04-12 gender=F birth_place_code=H501
post match-blank-hx /decode/match "${HX[@]}" -- "${mario_match[@]}" first_name= last_name= birth_date= gender= birth_place_code=
post match-bad-fields-hx /decode/match "${HX[@]}" -- "${mario_match[@]}" birth_date=1985-02-30 birth_place_code=xx "q=Nowhere"
post match-bad-fields-page /decode/match -- "${mario_match[@]}" birth_date=1985-02-30 birth_place_code=xx
post match-invalid-code-hx /decode/match "${HX[@]}" -- cf=NOTACODE first_name=Mario
post match-page /decode/match -- "${mario_match[@]}" first_name=Mario last_name=Rossi birth_date=1985-04-12 gender=M birth_place_code=F205

get birthplaces-milano "/birthplaces?q=milano" "${HX[@]}"
get birthplaces-code "/birthplaces?q=H501" "${HX[@]}"
get birthplaces-none "/birthplaces?q=zzzz" "${HX[@]}"
get birthplaces-blank "/birthplaces?q=" "${HX[@]}"
get birthplaces-stati "/birthplaces?q=stati" "${HX[@]}"
get birthplaces-priverno "/birthplaces?q=priv" "${HX[@]}"

get explore-omocodia /explore/omocodia
get explore-omocodia-switches "/explore/omocodia?code=RSSMRA95E05F205Z&switches=1010000"
get explore-omocodia-invalid "/explore/omocodia?code=nope"
get explore-omocodia-blank "/explore/omocodia?code="
get explore-repositories /explore/repositories
get explore-repositories-real "/explore/repositories?repository=real"
get explore-resolver /explore/birth-date-resolver
get explore-resolver-hx "/explore/birth-date-resolver?month=2&day=30&year=85&max_age=120&birth_place_code=F205" "${HX[@]}"
get explore-resolver-blank "/explore/birth-date-resolver?month=&day=&year=&max_age=&birth_place_code="
get explore-history /explore/birthplace-history
get explore-history-1930 "/explore/birthplace-history?date=1930-06-01"
get explore-history-1920-hx "/explore/birthplace-history?date=1920-06-01" "${HX[@]}"
get explore-history-blank "/explore/birthplace-history?date="
get explore-validation-rule /explore/validation-rule

get person-1 /people/1
get person-2 /people/2
get person-missing /people/999
get person-create /people/create
post person-create-empty /people -- first_name= last_name= birth_date= gender=M birth_place_code= codice_fiscale=
post person-create-mismatch /people -- first_name=Luigi last_name=Rossi birth_date=1985-04-12 gender=M birth_place_code=F205 codice_fiscale=RSSMRA85D12F205O
post person-create-taken /people -- first_name=Mario last_name=Rossi birth_date=1985-04-12 gender=M birth_place_code=F205 codice_fiscale=RSSMRA85D12F205O

echo "captured $(ls "$out"/*.html | wc -l) fixtures from $image"
