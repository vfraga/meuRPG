#!/usr/bin/env bash
# B (ESLint). Complexity outside the gates, from the repository's own ESLint
# installs (npm ci --ignore-scripts in web/, e2e/ and e2e/lint/ first).
#   bash code-health/B-eslint.sh   (writes code-health/B-*.json and B-eslint.out)
set -uo pipefail
root=$(git rev-parse --show-toplevel); out=$root/code-health
# Templates: angular-eslint's template cyclomatic-complexity, added from the
# command line over every tracked web/src .html, at 10 and at 20.
cd "$root/web"
mapfile -t html < <(git ls-files 'src/*.html' 'src/**/*.html')
for max in 10 20; do
  timeout 900 npx eslint --rule "{\"@angular-eslint/template/cyclomatic-complexity\":[\"error\",{\"maxComplexity\":$max}]}" \
    -f json "${html[@]}" > "$out/B-templates-$max.json"; echo "templates $max: eslint exit $?" >&2
done
# e2e: the e2e lint config plus complexity 15 and max-depth 4 from the command line.
cd "$root/e2e"
timeout 900 lint/node_modules/.bin/eslint --config lint/eslint.config.js \
  --rule '{"complexity":["error",15]}' --rule '{"max-depth":["error",4]}' -f json . > "$out/B-e2e.json"; echo "e2e: eslint exit $?" >&2
# CI scripts: no config file, complexity 15 only (web/'s ESLint binary).
cd "$root"
timeout 900 web/node_modules/.bin/eslint --no-config-lookup --rule '{"complexity":["error",15]}' \
  -f json .github/scripts/*.mjs > "$out/B-ciscripts.json"; echo "ci scripts: eslint exit $?" >&2

dist='{n:length, d16_20:(map(select(.s>=16 and .s<=20))|length), d21_30:(map(select(.s>=21 and .s<=30))|length), d31_50:(map(select(.s>=31 and .s<=50))|length), over50:(map(select(.s>50))|length)}'
for max in 10 20; do
  echo "== templates, cyclomatic-complexity at $max: one line per template, its score is the highest the rule reports in it"
  jq -r --argjson max "$max" 'length as $all | [.[] | .filePath as $f | [.messages[] | select(.ruleId=="@angular-eslint/template/cyclomatic-complexity") | (.message|capture("complexity (?<s>[0-9]+)").s|tonumber)] | select(length>0) | {f:($f|sub(".*/web/";"web/")), s:max, msgs:length}]
    | "templates over \($max): \(length) of \($all) linted; reports: \(map(.msgs)|add // 0); dist (template max score): 11-15: \(map(select(.s<=15))|length) 16-20: \(map(select(.s>=16 and .s<=20))|length) 21-30: \(map(select(.s>=21 and .s<=30))|length) 31-50: \(map(select(.s>=31 and .s<=50))|length) over 50: \(map(select(.s>50))|length)",
      (sort_by(-.s)[:20][] | "  \(.s)\t\(.f)")' "$out/B-templates-$max.json"
done
echo "== e2e: complexity > 15"
jq -r '[.[] | .filePath as $f | .messages[] | select(.ruleId=="complexity") | {f:($f|sub(".*/e2e/";"e2e/")), l:.line, fn:(.message|capture("^(?<n>.*) has a complexity").n), s:(.message|capture("complexity of (?<s>[0-9]+)").s|tonumber)}]
  | "over 15: \(length)  16-20: \(map(select(.s<=20))|length)  21-30: \(map(select(.s>=21 and .s<=30))|length)  31-50: \(map(select(.s>=31 and .s<=50))|length)  over 50: \(map(select(.s>50))|length)",
    (sort_by(-.s)[:20][] | "  \(.s)\t\(.fn)\t\(.f):\(.l)")' "$out/B-e2e.json"
echo "== e2e: max-depth > 4"
jq -r '[.[] | .filePath as $f | .messages[] | select(.ruleId=="max-depth") | {f:($f|sub(".*/e2e/";"e2e/")), l:.line, s:(.message|capture("deeply \\((?<s>[0-9]+)\\)").s|tonumber)}]
  | "reports: \(length) (depth 5: \(map(select(.s==5))|length), 6: \(map(select(.s==6))|length), 7+: \(map(select(.s>=7))|length))",
    (sort_by(-.s)[:20][] | "  \(.s)\t\(.f):\(.l)")' "$out/B-e2e.json"
echo "== e2e: files linted: $(jq length "$out/B-e2e.json"), other messages (not complexity/max-depth): $(jq '[.[].messages[]|select(.ruleId!="complexity" and .ruleId!="max-depth")]|length' "$out/B-e2e.json")"
echo "== CI scripts (.github/scripts/*.mjs, no config): complexity > 15"
jq -r '[.[] | .filePath as $f | .messages[] | select(.ruleId=="complexity") | {f:($f|sub(".*/\\.github/";".github/")), l:.line, fn:(.message|capture("^(?<n>.*) has a complexity").n), s:(.message|capture("complexity of (?<s>[0-9]+)").s|tonumber)}]
  | "over 15: \(length)  16-20: \(map(select(.s<=20))|length)  21-30: \(map(select(.s>=21 and .s<=30))|length)  31-50: \(map(select(.s>=31 and .s<=50))|length)  over 50: \(map(select(.s>50))|length)",
    (sort_by(-.s)[:20][] | "  \(.s)\t\(.fn)\t\(.f):\(.l)")' "$out/B-ciscripts.json"
echo "== CI scripts: files linted: $(jq length "$out/B-ciscripts.json"), fatal/parse messages: $(jq '[.[].messages[]|select(.ruleId==null)]|length' "$out/B-ciscripts.json")"
