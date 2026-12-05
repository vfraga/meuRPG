#!/usr/bin/env bash
# A. What the lines are: every tracked file (git ls-files) classified by the
# first rule that matches, with its line count (wc -l). Run from the repo root.
#   bash code-health/A-lines.sh > code-health/A-lines.out
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
git ls-files -z -- . ':!code-health' | while IFS= read -r -d '' f; do
  [ -f "$f" ] || continue
  case "$f" in
    */package-lock.json|*/go.sum|*.lock) k="lockfiles";;
    *.go)
      if grep -q -m1 -E '^// Code generated .* DO NOT EDIT\.$' "$f"; then k="Go generated"
      elif [[ $f == *_test.go ]]; then k="Go tests"
      else k="Go hand-written non-test"; fi;;
    backend/migrations/*.sql) k="SQL migrations";;
    *.sql) k="SQL queries (sqlc input)";;
    *.proto) k=".proto";;
    *.md) k="docs (.md)";;
    */testdata/*) k="Go test fixtures (testdata)";;
    backend/internal/rules/*) k="rules content data";;
    web/src/gen/*) k="web generated TS";;
    web/src/*.spec.ts) k="web specs";;
    web/src/*.ts) k="web app TypeScript";;
    web/src/*.html) k="templates (.html)";;
    *.scss) k="styles (.scss)";;
    e2e/*) k="e2e";;
    *.sh|*.py|*.mjs|*.js|*.cjs) k="scripts";;
    *) k="anything else";;
  esac
  printf '%s\t%s\t%s\n' "$k" "$(wc -l < "$f")" "$f"
done > code-health/A-files.tsv
printf '%-30s %8s %9s %6s\n' kind files lines share
awk -F'\t' '{l[$1]+=$2; n[$1]++; T+=$2; N++}
  END {for (k in l) printf "%d\t%-30s %8d %9d %5.1f%%\n", l[k], k, n[k], l[k], 100*l[k]/T;
       printf "-1\t%-30s %8d %9d %5.1f%%\n","TOTAL",N,T,100}' code-health/A-files.tsv | sort -t$'\t' -k1,1 -rn | sed 's/^-\?[0-9]*\t//' | { grep -v '^TOTAL' ; } ; awk -F'\t' '{T+=$2; N++} END {printf "%-30s %8d %9d %5.1f%%\n","TOTAL",N,T,100}' code-health/A-files.tsv
