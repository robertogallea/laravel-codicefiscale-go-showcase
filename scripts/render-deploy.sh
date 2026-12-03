#!/usr/bin/env bash
# Redeploys the Render service with a pushed image, through its deploy hook.
#
#   scripts/render-deploy.sh --check
#   scripts/render-deploy.sh ghcr.io/<owner>/<repo>@sha256:<digest>
#
# RENDER_DEPLOY_HOOK_URL (the repository secret) is the service's deploy hook.
# Image-backed Render services do not auto-deploy, and Render re-pulls a tag
# only when the reference changes, so the image is passed as `imgURL` by digest.
set -euo pipefail

require_hook() {
  if [ -z "${RENDER_DEPLOY_HOOK_URL:-}" ]; then
    echo "RENDER_DEPLOY_HOOK_URL is not set: save the Render service's deploy hook" >&2
    echo "as the RENDER_DEPLOY_HOOK_URL repository secret." >&2
    exit 1
  fi
}

if [ "${1:-}" = "--check" ]; then
  require_hook
  exit 0
fi

image="${1:?usage: scripts/render-deploy.sh --check | <image>@sha256:<digest>}"

# The image is already on GHCR at this point. Until the Render service exists
# and its hook is saved as a secret there is nothing to deploy to, so the step
# skips with a notice instead of failing every push to main.
if [ -z "${RENDER_DEPLOY_HOOK_URL:-}" ]; then
  echo "::notice title=Render deploy skipped::RENDER_DEPLOY_HOOK_URL is not set, so $image was pushed to GHCR but not deployed. Save the Render service's deploy hook as that repository secret."
  exit 0
fi

case "$image" in
  *@sha256:*) ;;
  *) echo "the image must be referenced by digest (<image>@sha256:...), got: $image" >&2; exit 1 ;;
esac

encoded="$(jq -rn --arg v "$image" '$v | @uri')"
case "$RENDER_DEPLOY_HOOK_URL" in
  *\?*) url="$RENDER_DEPLOY_HOOK_URL&imgURL=$encoded" ;;
  *) url="$RENDER_DEPLOY_HOOK_URL?imgURL=$encoded" ;;
esac

# The URL carries the hook's key, so it is never echoed.
curl --fail-with-body --show-error --silent \
  --retry 3 --retry-all-errors --connect-timeout 30 \
  --request POST "$url"
echo
echo "Render deploy triggered for $image"
