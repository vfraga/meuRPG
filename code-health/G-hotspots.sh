#!/usr/bin/env bash
# G. Hotspots: commits per file in the last 60 days on the fork's main
# (git log --since=60.days --name-only; merge commits list no file), for the
# hand-written files of measure A (generated Go, generated TS and lockfiles
# left out), beside the file's lines and, for Go, its largest gocyclo and
# gocognit scores from measure B. The clone was deepened first with
# git fetch --shallow-since=2026-09-20 origin main.
#   bash code-health/G-hotspots.sh > code-health/G-hotspots.out
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
echo "main: $(git rev-parse origin/main)  commits in the window: $(git log --since=60.days --format=%h origin/main | wc -l)  oldest: $(git log --since=60.days --format=%ci origin/main | tail -1)"
git log --since=60.days --name-only --format= origin/main | grep -v '^$' | sort | uniq -c | awk '{print $2"\t"$1}' > code-health/G-commits.tsv
cat code-health/B-go-gocyclo-test.txt code-health/B-go-gocyclo-nontest.txt | awk '{f=$NF; sub(/:[0-9]+:[0-9]+$/,"",f); if($1>m["backend/"f]) m["backend/"f]=$1} END{for(k in m) print k"\t"m[k]}' > code-health/G-maxcyclo.tsv
cat code-health/B-go-gocognit-test.txt code-health/B-go-gocognit-nontest.txt | awk '{f=$NF; sub(/:[0-9]+:[0-9]+$/,"",f); if($1>m["backend/"f]) m["backend/"f]=$1} END{for(k in m) print k"\t"m[k]}' > code-health/G-maxcognit.tsv
printf '%7s %7s %6s %6s  %-26s %s\n' commits lines cyclo cognit kind file
awk -F'\t' 'FNR==1{fi++} fi==1{c[$1]=$2;next} fi==2{y[$1]=$2;next} fi==3{g[$1]=$2;next}
  $1!="Go generated" && $1!="web generated TS" && $1!="lockfiles" && ($3 in c) {
    printf "%d\t%7d %7d %6s %6s  %-26s %s\n", c[$3], c[$3], $2, ($3 in y)?y[$3]:"-", ($3 in g)?g[$3]:"-", $1, $3}' \
  code-health/G-commits.tsv code-health/G-maxcyclo.tsv code-health/G-maxcognit.tsv code-health/A-files.tsv | sort -t$'\t' -k1,1 -rn | head -20 | cut -f2-
echo
echo "== the same, code only (Go, web TypeScript and specs, templates, styles, e2e, scripts); '-' for a Go file with no function"
printf '%7s %7s %6s %6s  %-26s %s\n' commits lines cyclo cognit kind file
awk -F'\t' 'FNR==1{fi++} fi==1{c[$1]=$2;next} fi==2{y[$1]=$2;next} fi==3{g[$1]=$2;next}
  $1 ~ /^(Go hand-written non-test|Go tests|web app TypeScript|web specs|templates|styles|e2e|scripts)/ && ($3 in c) {
    printf "%d\t%7d %7d %6s %6s  %-26s %s\n", c[$3], c[$3], $2, ($3 in y)?y[$3]:"-", ($3 in g)?g[$3]:"-", $1, $3}' \
  code-health/G-commits.tsv code-health/G-maxcyclo.tsv code-health/G-maxcognit.tsv code-health/A-files.tsv | sort -t$'\t' -k1,1 -rn | head -20 | cut -f2-
