#!/usr/bin/env bash
# Captures testdata/rust/*.html from a running Rust showcase image: the bytes
# its `/` and `/people` serve. The checked-in fixtures come from the image
# built from the pinned archive (benchmark commit 7719fc4), tagged
# bench/rust:7f59eb9.
#
#   scripts/capture-rust-fixtures.sh [image]
set -euo pipefail

image="${1:-bench/rust:7f59eb9}"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
name="rust-showcase-capture-$$"

cleanup() { docker rm -f "$name" >/dev/null 2>&1 || true; }
trap cleanup EXIT

docker run -d --name "$name" -p 18201:10000 \
  -e APP_ENV=production -e APP_DEBUG=false \
  -e APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= \
  -e APP_URL=http://localhost -e SERVER_HOST=0.0.0.0 -e PORT=10000 \
  "$image" >/dev/null

for _ in $(seq 100); do
  curl -sf -H 'Host: localhost' http://127.0.0.1:18201/up -o /dev/null && break
  sleep 0.2
done

curl -sf -H 'Host: localhost' http://127.0.0.1:18201/ -o "$root/testdata/rust/home.html"
curl -sf -H 'Host: localhost' http://127.0.0.1:18201/people -o "$root/testdata/rust/people.html"
echo "captured testdata/rust/home.html and people.html from $image"
