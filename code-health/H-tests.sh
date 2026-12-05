#!/usr/bin/env bash
# H. Tests beside code.
# Go: per package directory, lines of hand-written _test.go against lines of
# hand-written non-test .go (from measure A's code-health/A-files.tsv), and the
# packages with no test file.
# Web: per area (src/app/pages/<page>, src/app/shared, src/app/core, src/app/shell),
# the components (.ts files with @Component) with no spec: neither a spec of the
# same name beside them nor any spec that imports them.
#   bash code-health/H-tests.sh > code-health/H-tests.out
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
awk -F'\t' '($1=="Go tests"||$1=="Go hand-written non-test") && $3 !~ /\/testdata\// {
    d=$3; sub(/\/[^\/]+$/,"",d); if($1=="Go tests"){t[d]+=$2; tf[d]++} else {c[d]+=$2; cf[d]++}; all[d]=1}
  END{for(d in all) printf "%s\t%d\t%d\t%d\t%d\n", d, c[d], t[d], cf[d], tf[d]}' code-health/A-files.tsv | sort > code-health/H-go-packages.tsv
echo "== Go: packages (directories) $(wc -l < code-health/H-go-packages.tsv); code lines $(awk -F'\t' '{s+=$2}END{print s}' code-health/H-go-packages.tsv); test lines $(awk -F'\t' '{s+=$3}END{print s}' code-health/H-go-packages.tsv)"
echo "== Go: test:code ratio, per package, sorted by code lines (packages with code only)"
printf '  %8s %8s %6s  %s\n' code test ratio package
awk -F'\t' '$2>0 {printf "%d\t  %8d %8d %6.2f  %s\n",$2,$2,$3,$3/$2,$1}' code-health/H-go-packages.tsv | sort -t$'\t' -k1,1 -rn | cut -f2-
echo "== Go: packages with code and no test file"
awk -F'\t' '$2>0 && $5==0 {printf "  %6d lines in %d files  %s\n",$2,$4,$1}' code-health/H-go-packages.tsv | sort -rn
echo "== Go: ratio buckets (packages with code): no test $(awk -F'\t' '$2>0&&$3==0' code-health/H-go-packages.tsv | wc -l), <0.5 $(awk -F'\t' '$2>0&&$3>0&&$3/$2<0.5' code-health/H-go-packages.tsv | wc -l), 0.5-1 $(awk -F'\t' '$2>0&&$3/$2>=0.5&&$3/$2<1' code-health/H-go-packages.tsv | wc -l), 1-2 $(awk -F'\t' '$2>0&&$3/$2>=1&&$3/$2<2' code-health/H-go-packages.tsv | wc -l), >=2 $(awk -F'\t' '$2>0&&$3/$2>=2' code-health/H-go-packages.tsv | wc -l)"
echo
echo "== Web: components without a spec, per area"
git ls-files 'web/src/app/**/*.ts' | grep -v '\.spec\.ts$' | xargs grep -l '@Component(' > code-health/H-web-components.txt
git ls-files 'web/src/**/*.spec.ts' > code-health/H-web-specs.txt
: > code-health/H-web-nospec.txt
while read -r f; do
  s=${f%.ts}.spec.ts; b=$(basename "$f" .ts)
  if [ -f "$s" ]; then continue; fi
  if xargs grep -l -E "from '[^']*/$b'" < code-health/H-web-specs.txt >/dev/null 2>&1; then echo "imported-only	$f" >> code-health/H-web-nospec.txt; else echo "none	$f" >> code-health/H-web-nospec.txt; fi
done < code-health/H-web-components.txt
area() { sed -E 's#^web/src/app/(pages/[^/]+|shared|core|shell)/.*#\1#; s#^web/src/app/[^/]+$#app root#'; }
printf '  %-36s %6s %10s %12s %8s\n' area comps "same-name" "other-spec" "no-spec"
paste <(area < code-health/H-web-components.txt) code-health/H-web-components.txt | while IFS=$'\t' read -r a f; do
  st=same; grep -q -F "	$f" code-health/H-web-nospec.txt && st=$(grep -F "	$f" code-health/H-web-nospec.txt | cut -f1); echo "$a	$st"; done \
 | awk -F'\t' '{n[$1]++; s[$1"|"$2]++} END{for(a in n) printf "  %-36s %6d %10d %12d %8d\n",a,n[a],s[a"|same"],s[a"|imported-only"],s[a"|none"]}' | sort -k5,5 -rn
echo "  total components: $(wc -l < code-health/H-web-components.txt); with a same-name spec: $(( $(wc -l < code-health/H-web-components.txt) - $(wc -l < code-health/H-web-nospec.txt) )); only imported by another spec: $(grep -c '^imported-only' code-health/H-web-nospec.txt); no spec at all: $(grep -c '^none' code-health/H-web-nospec.txt)"
echo "== Web: components with no spec at all"
grep '^none' code-health/H-web-nospec.txt | cut -f2 | sed 's/^/  /'
