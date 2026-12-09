#!/usr/bin/env bash
# Compare `agp statusline` against the legacy shell implementation on a set of
# JSON fixtures. Run this after touching the layout logic to prove the Go port
# still renders byte-identical status lines.
#
# Usage:
#   ./scripts/statusline-parity.sh <fixtures-dir> [reference-script]
#
# The reference defaults to ~/.gemini/antigravity-cli/statusline.sh and must
# still exist on this machine (it needs bash and jq).
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."

FIXTURES="${1:?usage: statusline-parity.sh <fixtures-dir> [reference-script]}"
REF="${2:-$HOME/.gemini/antigravity-cli/statusline.sh}"
COLS="${COLUMNS_OVERRIDE:-100}"

[[ -d "$FIXTURES" ]] || { echo "ERROR: no fixtures at $FIXTURES" >&2; exit 1; }
[[ -f "$REF" ]] || { echo "ERROR: no reference script at $REF" >&2; exit 1; }

BIN="$(mktemp -d)/agp"
trap 'rm -rf "$(dirname "$BIN")"' EXIT
go build -trimpath -o "$BIN" .

pass=0
fail=0
for fixture in "$FIXTURES"/*.json; do
  name="$(basename "$fixture")"
  want="$(COLUMNS="$COLS" bash "$REF" < "$fixture" 2>/dev/null || true)"
  got="$(COLUMNS="$COLS" "$BIN" statusline < "$fixture" 2>/dev/null || true)"
  if [[ "$want" == "$got" ]]; then
    printf 'OK   %s\n' "$name"
    pass=$((pass + 1))
  else
    printf 'DIFF %s\n  ref: %q\n  go : %q\n' "$name" "$want" "$got"
    fail=$((fail + 1))
  fi
done

printf '\npass=%d fail=%d\n' "$pass" "$fail"
[[ "$fail" -eq 0 ]]
