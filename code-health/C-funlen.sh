#!/usr/bin/env bash
# C (functions). golangci-lint v2.14.0 (the Makefile's pin) with funlen alone,
# from a temporary config outside the repository: lines over 80, statements
# not counted, over test and non-test Go files (generated files left out, as
# golangci-lint does by default).
#   bash code-health/C-funlen.sh   (writes code-health/C-funlen.json and C-funlen.out)
set -uo pipefail
root=$(git rev-parse --show-toplevel); out=$root/code-health
cat > /tmp/code-health-funlen.yml <<'YML'
version: "2"
run:
  tests: true
  relative-path-mode: wd
linters:
  default: none
  enable: [funlen]
  settings:
    funlen:
      lines: 80
      statements: -1
YML
cd "$root/backend"
timeout 900 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run \
  -c /tmp/code-health-funlen.yml --issues-exit-code=0 --max-issues-per-linter=0 --max-same-issues=0 \
  --show-stats=false --output.text.path=/dev/null --output.json.path="$out/C-funlen.json" ./...
echo "golangci-lint exit $?" >&2
jq -r '[.Issues[] | select(.FromLinter=="funlen") | {f:.Pos.Filename, l:.Pos.Line, fn:(.Text|capture("Function '"'"'(?<n>[^'"'"']+)'"'"'").n), n:(.Text|capture("\\((?<n>[0-9]+) >").n|tonumber), t:(.Pos.Filename|test("_test\\.go$"))}] as $all
  | ($all|map(select(.t))) as $T | ($all|map(select(.t|not))) as $N
  | "test:     over 80: \($T|length)  over 150: \($T|map(select(.n>150))|length)  over 300: \($T|map(select(.n>300))|length)",
    "non-test: over 80: \($N|length)  over 150: \($N|map(select(.n>150))|length)  over 300: \($N|map(select(.n>300))|length)",
    "== top 20, test", ($T|sort_by(-.n)[:20][]|"  \(.n)\t\(.fn)\t\(.f):\(.l)"),
    "== top 20, non-test", ($N|sort_by(-.n)[:20][]|"  \(.n)\t\(.fn)\t\(.f):\(.l)")' "$out/C-funlen.json"
