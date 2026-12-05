#!/usr/bin/env bash
# D. golangci-lint v2.14.0 with dupl alone (its default threshold, 150 tokens),
# from a temporary config outside the repository, over Go non-test code
# (generated files left out, as golangci-lint does by default).
#   bash code-health/D-dupl.sh   (writes code-health/D-dupl.json and D-dupl.out)
set -uo pipefail
root=$(git rev-parse --show-toplevel); out=$root/code-health
cat > /tmp/code-health-dupl.yml <<'YML'
version: "2"
run:
  tests: false
  relative-path-mode: wd
linters:
  default: none
  enable: [dupl]
YML
cd "$root/backend"
timeout 900 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run \
  -c /tmp/code-health-dupl.yml --issues-exit-code=0 --max-issues-per-linter=0 --max-same-issues=0 \
  --show-stats=false --output.text.path=/dev/null --output.json.path="$out/D-dupl.json" ./...
echo "golangci-lint exit $?" >&2
# Clone groups: each issue links one instance to another; a group is a
# connected set of instances. Size = lines of one instance.
jq -r '.Issues[] | select(.FromLinter=="dupl") | "\(.Pos.Filename):\(.LineRange.From)-\(.LineRange.To)\t\(.Text|capture("`(?<o>[^`]+)`").o)"' "$out/D-dupl.json" \
| awk -F'\t' 'function find(x){while(p[x]!=x)x=p[x];return x}
  {for(i=1;i<=2;i++) if(!($i in p)) p[$i]=$i; a=find($1); b=find($2); if(a!=b) p[a]=b}
  END{for(x in p){r=find(x); g[r]=g[r] " " x; n[r]++; split(x,q,":"); split(q[2],s,"-"); sz=s[2]-s[1]+1; if(sz>m[r]) m[r]=sz}
      G=0; for(r in g){G++; I+=n[r]}
      printf "instances (dupl reports): %d   clone groups: %d\n", NR, G > "/dev/stderr"
      for(r in g) printf "%d\t%d\t%s\n", m[r], n[r], g[r]}' 2> "$out/D-dupl.summary" | sort -t$'\t' -k1,1 -rn > "$out/D-dupl.groups"
cat "$out/D-dupl.summary"
echo "== clone groups by size (lines of the largest instance, instances, where)"
head -20 "$out/D-dupl.groups" | awk -F'\t' '{printf "  %4d lines x%d:%s\n",$1,$2,$3}'
echo "== web: no duplication tool is installed in web/ or e2e/ (no jscpd or similar in their lockfiles): not measured."
