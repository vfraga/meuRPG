#!/usr/bin/env bash
# F. Suppressions and markers per area, from tracked files (git grep).
# Generated files (Go's "Code generated" line; web/src/gen) are left out unless said.
#   bash code-health/F-markers.sh > code-health/F-markers.out
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
gen=$(git grep -l -E '^// Code generated .* DO NOT EDIT\.$' -- '*.go' | sed 's|^|:!|')
cnt() { git grep -n "$@" -- "${paths[@]}" | wc -l; }
echo "== //nolint directives (as nolint-cap.sh counts: hand-written .go under backend/, no testdata)"
paths=(backend ':!**/testdata/**' $gen); echo "  backend: $(git grep -n -o -E '//nolint([:[:space:]]|$)' -- "${paths[@]}" | grep '\.go:' | wc -l)   cap in .github/nolint-cap: $(cat .github/nolint-cap)"
paths=(backend ':!**/testdata/**' $gen)
echo "  backend, of which in _test.go: $(git grep -n -o -E '//nolint([:[:space:]]|$)' -- "${paths[@]}" | grep '_test\.go:' | wc -l)"
echo "  backend, by linter named (top 10):"
git grep -h -o -E '//nolint:[a-z0-9,]+' -- "${paths[@]}" | sed 's|//nolint:||' | tr ',' '\n' | sort | uniq -c | sort -rn | head -10 | sed 's/^/   /'
echo "== eslint-disable lines (eslint-disable, eslint-disable-line, eslint-disable-next-line)"
paths=(web ':!web/src/gen/**'); echo "  web (src/gen left out): $(cnt -E 'eslint-disable')"
paths=(web/src/gen); echo "  web/src/gen (generated, one per file): $(cnt -E 'eslint-disable')"
paths=(e2e); echo "  e2e: $(cnt -E 'eslint-disable')"
paths=(.github/scripts); echo "  .github/scripts: $(cnt -E 'eslint-disable')"
echo "== ESLint suppressions files (the ratchet; sum of counts, files, top rules)"
for f in web/eslint-suppressions.json e2e/eslint-suppressions.json; do
  echo "  $f: $(jq '[.[][]|.count]|add' $f) suppressed reports in $(jq 'length' $f) files"
  jq -r '[to_entries[]|.value|to_entries[]|{r:.key,c:.value.count}]|group_by(.r)|map({r:.[0].r,c:(map(.c)|add)})|sort_by(-.c)[:6][]|"     \(.c)\t\(.r)"' $f
done
echo "== skipped tests"
paths=(backend $gen); echo "  backend t.Skip / t.Skipf / t.SkipNow (all _test.go): $(git grep -n -E '\bt\.Skip(f|Now)?\(' -- 'backend/*_test.go' 'backend/**/*_test.go' | wc -l)"
echo "  backend t.Skip, by reason text (top 8):"
git grep -h -E '\bt\.Skip(f|Now)?\(' -- 'backend/**/*_test.go' | sed -E 's/^[[:space:]]+//' | cut -c1-90 | sort | uniq -c | sort -rn | head -8 | sed 's/^/   /'
echo "  web specs .skip( : $(git grep -n -E '\.skip\(' -- 'web/src/**/*.spec.ts' | wc -l)   fixme: $(git grep -n -i -E '\bfixme\b' -- 'web/src/**/*.spec.ts' | wc -l)   xit/xdescribe: $(git grep -n -E '\b(xit|xdescribe)\(' -- 'web/src/**/*.spec.ts' | wc -l)"
echo "  e2e .skip( : $(git grep -n -E '\.skip\(' -- e2e | wc -l)   fixme: $(git grep -n -i -E '\bfixme\b' -- e2e | wc -l)"
echo "  test skips proper (it|describe|test[.describe].skip|fixme calls): web $(git grep -n -E '\b(it|describe|test)(\.describe)?\.(skip|fixme)\(' -- 'web/src/**/*.spec.ts' | wc -l), e2e $(git grep -n -E '\b(it|describe|test)(\.describe)?\.(skip|fixme)\(' -- e2e | wc -l)"
echo '  (the web .skip( hits are calls of a client method named skip; the e2e fixme hit is a lint-config comment)'
echo "== TODO / FIXME / XXX / HACK (whole word, case-sensitive)"
for a in backend web e2e proto .github docs; do
  case $a in backend) paths=(backend $gen);; web) paths=(web ':!web/src/gen/**' ':!web/package-lock.json');; e2e) paths=(e2e ':!e2e/package-lock.json' ':!e2e/lint/package-lock.json');; *) paths=($a);; esac
  printf '  %-9s TODO %4d  FIXME %4d  XXX %4d  HACK %4d\n' "$a" "$(cnt -w TODO)" "$(cnt -w FIXME)" "$(cnt -w XXX)" "$(cnt -w HACK)"
done
