#!/bin/bash
# go.sh <file> <width> <names...>: runs the situations side by side, one minute each, and prints what each said.
f=$1; w=$2; shift 2; mkdir -p /tmp/o
for s in "$@"; do timeout 80 python3 $f.py $s > /tmp/o/$f-$s.txt 2>&1 & done; wait
for s in "$@"; do cut -c1-$w /tmp/o/$f-$s.txt; done
