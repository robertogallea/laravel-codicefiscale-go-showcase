#!/bin/sh
# Container entrypoint: migrate, seed, serve. Every step is idempotent, so a
# restarted container (its SQLite database is ephemeral) starts cleanly.
set -eu

app=codice-fiscale-studio

# The harness and Render pass PORT (10000); the framework reads SERVER_PORT.
export SERVER_PORT="${PORT:-10000}"
export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"

# A bare base64 key (what Render generates) gets the `base64:` prefix the
# framework expects. Without any key, make a throwaway one: the cookie sessions
# are encrypted with it, so they end when the container does.
case "${APP_KEY:-}" in
  "") APP_KEY="$($app key:generate --show)"; export APP_KEY
      echo "warning: APP_KEY is not set; using a key made for this run" >&2 ;;
  base64:*) ;;
  *) export APP_KEY="base64:$APP_KEY" ;;
esac

# TrustHosts answers 400 to every Host but APP_URL's outside local/testing
# (APP_URL defaults to http://localhost). Warn, do not stop: a container behind
# no proxy may be fine.
if [ "${APP_ENV:-}" = production ] && [ -z "${APP_URL:-}" ]; then
  echo "warning: APP_URL is not set; the app will answer 400 to any Host but localhost" >&2
fi

$app migrate --force
$app db:seed people --force

exec $app
