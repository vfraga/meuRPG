#!/usr/bin/env bash
# E. Dead code.
# Go: deadcode (golang.org/x/tools/cmd/deadcode) only if `go run` resolves it from
# the module's own dependencies without a download (GOPROXY=off, GOFLAGS=-mod=mod).
# Web: dependency-cruiser over src with the repository's config, JSON output;
# a module is an orphan when it has no dependency and no dependent (the config
# excludes specs and src/gen, so a helper only specs import shows as orphan).
#   bash code-health/E-deadcode.sh > code-health/E-deadcode.out 2>&1
set -uo pipefail
root=$(git rev-parse --show-toplevel); out=$root/code-health
cd "$root/backend"
echo "== Go: golang.org/x/tools in the module graph: $(go list -m golang.org/x/tools 2>&1)"
echo "== Go: go run golang.org/x/tools/cmd/deadcode, no download allowed:"
GOPROXY=off GOFLAGS=-mod=mod timeout 900 go run golang.org/x/tools/cmd/deadcode -test=false ./... > "$out/E-deadcode-go.txt" 2>&1
echo "exit $?"; head -5 "$out/E-deadcode-go.txt"
cd "$root/web"
timeout 900 npx depcruise src --config .dependency-cruiser.cjs --output-type json > "$out/E-depcruise.json"
echo "== web: depcruise exit $?, modules cruised: $(jq '.modules|length' "$out/E-depcruise.json")"
echo "== web: orphan modules (no dependency, no dependent), with the spec files that import each"
jq -r '.modules[]|select(.orphan)|.source' "$out/E-depcruise.json" | while read -r m; do
  b=$(basename "$m" .ts); n=$(git grep -l -E "from '[^']*/$b'" -- 'src/**/*.spec.ts' 'src/*.spec.ts' | wc -l)
  printf '  %-70s imported by %d specs\n' "$m" "$n"
done
echo "== web: modules no other app module imports (dependents = 0), *-testing.ts helpers and test-*.ts left out"
jq -r '.modules[]|select((.dependents|length)==0)|.source' "$out/E-depcruise.json" | grep -v -E '(-testing[^/]*|/test-[^/]*)\.ts$' | while read -r m; do
  b=$(basename "$m" .ts); n=$(git grep -l -E "from '[^']*/$b'" -- 'src/**/*.spec.ts' 'src/*.spec.ts' | wc -l)
  printf '  %-70s imported by %d specs\n' "$m" "$n"
done
