#!/usr/bin/env bash
# Runs the named scripts at the same time, each with a time limit, and prints each one's output (cut to WIDTH).
cd "$(dirname "$0")" || exit 1
out=$(mktemp -d)
for s in "$@"; do (timeout -k 5 "${LIMIT:-90}" node "$s.mjs" >"$out/$s" 2>&1 || echo "[exit $?]" >>"$out/$s") & done
wait
for s in "$@"; do echo "===== $s"; cut -c1-"${WIDTH:-700}" "$out/$s"; done
