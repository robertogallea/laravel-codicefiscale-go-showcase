#!/usr/bin/env bash
# Smoke check of a running showcase, one request at a time (it is safe for a
# free instance): /up, /, /people, the decode page, and the calculate flow the
# benchmark replays (GET / for the cookie and csrf-token meta, then POST
# /calculate with X-CSRF-TOKEN and HX-Request).
#
#   scripts/smoke-live.sh [base-url]     # default: the Render service
set -euo pipefail

base="${1:-https://laravel-codicefiscale-go-showcase.onrender.com}"
base="${base%/}"
failed=0
jar="$(mktemp)"
trap 'rm -f "$jar"' EXIT

for path in /up / /people; do
  code="$(curl -s -m 90 -o /dev/null -w '%{http_code}' "$base$path")"
  echo "GET $path -> $code"
  [ "$code" = 200 ] || failed=1
done

decode_path="/?mode=decode&cf=RSSMRA85D12F205O"
decode_code="$(curl -s -m 90 -o "$jar.decode" -w '%{http_code}' "$base$decode_path")"
echo "GET $decode_path -> $decode_code"
[ "$decode_code" = 200 ] || failed=1
decoded="$(cat "$jar.decode")"; rm -f "$jar.decode"
for want in 'data-decoded="gender">Male<' 'data-decoded="birth_date">1985-04-12<' 'data-decoded="birth_place">MILANO<'; do
  case "$decoded" in *"$want"*) echo "decode has $want" ;; *) echo "decode lacks $want"; failed=1 ;; esac
done

home="$(curl -s -m 90 -c "$jar" "$base/")"
token="$(printf '%s' "$home" | sed -n 's/.*name="csrf-token" content="\([^"]*\)".*/\1/p')"
[ -n "$token" ] || { echo "no csrf-token meta on /"; failed=1; }
footer="$(printf '%s' "$home" | sed -n 's/.*Birthplace data as of \([^<]*\)<.*/\1/p' | head -1)"
echo "footer data date: ${footer:-none found}"

response="$(curl -s -m 90 -w '\n%{http_code}' -H "X-CSRF-TOKEN: $token" -H 'HX-Request: true' -b "$jar" \
  --data-urlencode first_name=Mario --data-urlencode last_name=Rossi --data-urlencode birth_date=1985-04-12 \
  --data-urlencode gender=M --data-urlencode birth_place_code=F205 "$base/calculate")"
calc_code="${response##*$'\n'}"
calculated="${response%$'\n'*}"
echo "POST /calculate -> $calc_code"
[ "$calc_code" = 200 ] || failed=1
case "$calculated" in *"writeText('RSSMRA85D12F205O')"*) echo "calculate gives RSSMRA85D12F205O" ;; *) echo "calculate lacks the code"; failed=1 ;; esac

[ "$failed" = 0 ] || { echo "FAILED: $base"; exit 1; }
echo "ok: $base"
