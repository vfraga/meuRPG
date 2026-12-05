#!/usr/bin/env bash
# B (Go). gocyclo v0.6.0 and gocognit v1.2.0 as .github/scripts/go-complexity.sh
# runs them (same file selection: no testdata, no generated file), over the
# hand-written _test.go files and, as a sanity line, the non-test files.
#   bash code-health/B-go.sh   (writes code-health/B-go-*.txt and B-go.out)
set -euo pipefail
root=$(git rev-parse --show-toplevel); out=$root/code-health
cd "$root/backend"
gocyclo_pkg=github.com/fzipp/gocyclo/cmd/gocyclo@v0.6.0
gocognit_pkg=github.com/uudashr/gocognit/cmd/gocognit@v1.2.0
find . -name testdata -prune -o -name '*_test.go' -print | sed 's|^\./||' | LC_ALL=C sort | xargs grep -L -E '^// Code generated .* DO NOT EDIT\.$' > "$out/B-go-testfiles.txt" || true
find . -name testdata -prune -o -name '*.go' ! -name '*_test.go' -print | sed 's|^\./||' | LC_ALL=C sort | xargs grep -L -E '^// Code generated .* DO NOT EDIT\.$' > "$out/B-go-nontestfiles.txt" || true
for set in test nontest; do
  mapfile -t files < "$out/B-go-${set}files.txt"
  timeout 900 go run "$gocyclo_pkg" "${files[@]}" > "$out/B-go-gocyclo-$set.txt"
  timeout 900 go run "$gocognit_pkg" "${files[@]}" > "$out/B-go-gocognit-$set.txt"
done
set +o pipefail
# Summary: count over 15, distribution, top 20 ("<score> <pkg> <func> <file:line:col>").
for f in gocyclo-test gocognit-test gocyclo-nontest gocognit-nontest; do
  echo "== $f (files: $(wc -l < "$out/B-go-${f#*-}files.txt"), functions: $(wc -l < "$out/B-go-$f.txt"))"
  awk '$1>15{n++} $1>15&&$1<=20{a++} $1>20&&$1<=30{b++} $1>30&&$1<=50{c++} $1>50{d++}
       END{printf "over 15: %d   16-20: %d   21-30: %d   31-50: %d   over 50: %d\n",n,a,b,c,d}' "$out/B-go-$f.txt"
  sort -rn "$out/B-go-$f.txt" | awk '$1>15' | head -20 | awk '{fn=$3; for(i=4;i<NF;i++) fn=fn" "$i; printf "  %4d  %-60s %s\n",$1,fn,$NF}'
done
