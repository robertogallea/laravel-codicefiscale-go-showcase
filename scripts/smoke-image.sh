#!/usr/bin/env bash
# Smoke test of the container image: it must answer 200 on /up, /, /people and
# the decode and Explore pages with `Host: localhost`, on the port passed in
# PORT, with the environment the benchmark harness gives its variants
# (bench/variants.py); it must calculate and decode Mario Rossi's code; and its
# birthplace dataset must have the 19,894 municipalities and 285 foreign
# countries of the benchmark's other two apps.
#
#   scripts/smoke-image.sh [image] [port]     # defaults: go-showcase:dev 10000
#
# With BENCH_DIR set to a checkout of the benchmark, it also replays the
# harness's own calculate request (prepare_rust_calculate) 50 times.
set -euo pipefail

image="${1:-go-showcase:dev}"
port="${2:-10000}"
host_port="${HOST_PORT:-18200}"
name="go-showcase-smoke-$$"

cleanup() { docker rm -f "$name" >/dev/null 2>&1 || true; }
trap cleanup EXIT

docker run -d --name "$name" -p "$host_port:$port" \
  -e APP_ENV=production -e APP_DEBUG=false \
  -e APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= \
  -e APP_URL=http://localhost -e SERVER_HOST=0.0.0.0 -e PORT="$port" \
  "$image" >/dev/null

for _ in $(seq 100); do
  curl -sf -H 'Host: localhost' "http://127.0.0.1:$host_port/up" -o /dev/null && break
  sleep 0.2
done

failed=0
for path in /up / /people "/?mode=decode&cf=RSSMRA85D12F205O" /explore/omocodia /explore/repositories /explore/birth-date-resolver /explore/birthplace-history /explore/validation-rule /people/1 /people/create "/birthplaces?q=milano"; do
  code="$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: localhost' "http://127.0.0.1:$host_port$path")"
  echo "GET $path -> $code"
  [ "$code" = 200 ] || failed=1
done

# Decode: Male, 1985-04-12, MILANO (the real dataset names it in capitals).
decoded="$(curl -s -H 'Host: localhost' "http://127.0.0.1:$host_port/?mode=decode&cf=RSSMRA85D12F205O")"
for want in 'data-decoded="gender">Male<' 'data-decoded="birth_date">1985-04-12<' 'data-decoded="birth_place">MILANO<'; do
  case "$decoded" in *"$want"*) echo "decode has $want" ;; *) echo "decode lacks $want"; failed=1 ;; esac
done

# Calculate: a session, its CSRF token, then the HTMX form post.
jar="$(mktemp)"
token="$(curl -s -H 'Host: localhost' -c "$jar" "http://127.0.0.1:$host_port/" | sed -n 's/.*name="csrf-token" content="\([^"]*\)".*/\1/p')"
calculated="$(curl -s -H 'Host: localhost' -H "X-CSRF-TOKEN: $token" -H 'HX-Request: true' -b "$jar" \
  --data-urlencode first_name=Mario --data-urlencode last_name=Rossi --data-urlencode birth_date=1985-04-12 \
  --data-urlencode gender=M --data-urlencode birth_place_code=F205 "http://127.0.0.1:$host_port/calculate")"
rm -f "$jar"
case "$calculated" in *"writeText('RSSMRA85D12F205O')"*) echo "calculate gives RSSMRA85D12F205O" ;; *) echo "calculate lacks the code"; failed=1 ;; esac

# The dataset the image loaded, counted from its file.
dataset="$(mktemp)"
docker cp "$name:/app/storage/codicefiscale/places.json" "$dataset"
counts="$(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print(len(d["domestic"]), len(d["foreign"]))' "$dataset")"
echo "dataset: $counts (municipalities, countries); expected ${EXPECT_COUNTS:-19894 285}"
[ "$counts" = "${EXPECT_COUNTS:-19894 285}" ] || failed=1
rm -f "$dataset"

if [ -n "${BENCH_DIR:-}" ]; then
  python3 -B - "$BENCH_DIR" "http://127.0.0.1:$host_port" <<'PY' || failed=1
import sys
sys.dont_write_bytecode = True
sys.path.insert(0, sys.argv[1])
from bench.http import Client
from bench.workloads import prepare_rust_calculate

client = Client(sys.argv[2])
request = prepare_rust_calculate(client)
statuses = [client.send(request).status for _ in range(50)]
print("POST /calculate replayed 50 times ->", sorted(set(statuses)))
sys.exit(0 if set(statuses) == {200} else 1)
PY
fi

[ "$failed" = 0 ] || { docker logs "$name" >&2; exit 1; }
echo "ok: $image answers on port $port"
