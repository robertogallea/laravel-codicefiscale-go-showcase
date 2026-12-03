#!/usr/bin/env bash
# Tests scripts/smoke-live.sh against a local stand-in for the showcase: one
# that answers like the Go app (must pass) and one whose calculate answer lacks
# the code (must fail). Usage: scripts/test-smoke-live.sh
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
script="$root/scripts/smoke-live.sh"
work="$(mktemp -d)"
port="${STUB_PORT:-18098}"
server_pid=""
trap '[ -z "$server_pid" ] || kill "$server_pid" 2>/dev/null || true; rm -rf "$work"' EXIT

cat >"$work/stub.py" <<'PY'
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

port, broken = int(sys.argv[1]), sys.argv[2] == "broken"

class App(BaseHTTPRequestHandler):
    def send(self, body, code=200, cookie=False):
        self.send_response(code)
        if cookie:
            self.send_header("Set-Cookie", "laravel_session=abc; Path=/")
        self.end_headers()
        self.wfile.write(body.encode())
    def do_GET(self):
        if self.path.startswith("/?mode=decode"):
            self.send('<dd data-decoded="gender">Male<</dd><dd data-decoded="birth_date">1985-04-12<</dd><dd data-decoded="birth_place">MILANO<</dd>')
        elif self.path == "/":
            self.send('<meta name="csrf-token" content="tok123"><p>Birthplace data as of 3 Dec 2026</p>', cookie=True)
        else:
            self.send("ok")
    def do_POST(self):
        n = int(self.headers.get("Content-Length", 0)); self.rfile.read(n)
        good = self.headers.get("X-CSRF-TOKEN") == "tok123" and self.headers.get("HX-Request") == "true" and "laravel_session=abc" in self.headers.get("Cookie", "")
        self.send("writeText('RSSMRA85D12F205O')" if good and not broken else "nope")
    def log_message(self, *a): pass

HTTPServer(("127.0.0.1", port), App).serve_forever()
PY

run_stub() {
  [ -z "$server_pid" ] || { kill "$server_pid" 2>/dev/null || true; wait "$server_pid" 2>/dev/null || true; }
  python3 "$work/stub.py" "$port" "$1" & server_pid=$!
  for _ in $(seq 50); do curl -sf "http://127.0.0.1:$port/up" -o /dev/null && break; sleep 0.1; done
}

run_stub good
"$script" "http://127.0.0.1:$port" >"$work/good.out" || { cat "$work/good.out"; echo "FAIL: a healthy app must pass"; exit 1; }
grep -q 'footer data date: 3 Dec 2026' "$work/good.out" || { echo "FAIL: footer date not reported"; exit 1; }
grep -q 'ok: http://127.0.0.1' "$work/good.out" || { echo "FAIL: no ok line"; exit 1; }

run_stub broken
if "$script" "http://127.0.0.1:$port" >"$work/bad.out" 2>&1; then echo "FAIL: a broken calculate must fail"; exit 1; fi
grep -q 'calculate lacks the code' "$work/bad.out" || { echo "FAIL: broken run did not name the calculate failure"; exit 1; }

echo "ok: smoke-live.sh passes a healthy app and fails a broken one"
