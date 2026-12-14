#!/usr/bin/env bash
# Run the UI module's tests against the SDK of the PiG checkout in use. The
# throwaway go.work lives outside the checkout, so no go.work or go.sum is
# written into the module.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
if [ -n "${PIG_SDK_DIR:-}" ]; then
  SDK="$PIG_SDK_DIR"
elif [ -n "${PIG_SOURCE_ROOT:-}" ] && [ -d "$PIG_SOURCE_ROOT/extensions/sdk" ]; then
  SDK="$PIG_SOURCE_ROOT/extensions/sdk"
else
  SDK="$(pig reload --sdk-path)"
fi
GO="${GO:-go}"

mapfile -t MODS < <(find "$ROOT/extensions" -maxdepth 2 -name '*_test.go' -printf '%h\n' | sort -u)
if [ ${#MODS[@]} -eq 0 ]; then
  echo "no extension tests found" >&2
  exit 0
fi

W="$(mktemp -d)"
trap 'rm -rf "$W"' EXIT INT TERM HUP
(cd "$W" && GOWORK=off GOTOOLCHAIN=local "$GO" work init "${MODS[@]}" "$SDK")

for M in "${MODS[@]}"; do
  echo "== $(basename "$M")"
  (cd "$M" && GOWORK="$W/go.work" GOTOOLCHAIN=local "$GO" test ./...)
done
