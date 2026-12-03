#!/usr/bin/env bash
# Smoke test of the container image: it must answer 200 on /up, / and /people
# with `Host: localhost`, on the port passed in PORT, with the environment the
# benchmark harness gives its variants (bench/variants.py).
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
for path in /up / /people; do
  code="$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: localhost' "http://127.0.0.1:$host_port$path")"
  echo "GET $path -> $code"
  [ "$code" = 200 ] || failed=1
done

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
