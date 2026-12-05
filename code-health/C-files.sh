#!/usr/bin/env bash
# C (files). Tracked files over 1,000 lines, by the kinds of measure A
# (reads code-health/A-files.tsv, which A-lines.sh writes).
#   bash code-health/C-files.sh > code-health/C-files.out
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
echo "== files over 1000 lines, per kind (count, lines in them)"
awk -F'\t' '$2>1000{n[$1]++; l[$1]+=$2} END{for(k in n) printf "%d\t  %-30s %5d %9d\n",l[k],k,n[k],l[k]}' code-health/A-files.tsv | sort -t$'\t' -k1,1 -rn | cut -f2-
echo "== the largest 40 of the hand-written kinds (generated Go, generated TS, lockfiles, fixtures and rules data left out)"
grep -v -E '^(Go generated|web generated TS|lockfiles|Go test fixtures \(testdata\)|rules content data|anything else)	' code-health/A-files.tsv | awk -F'\t' '$2>1000' | sort -t$'\t' -k2,2 -rn | head -40 | awk -F'\t' '{printf "  %6d  %-26s %s\n",$2,$1,$3}'
