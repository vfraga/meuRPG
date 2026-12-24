#!/bin/bash
# runs the scripts at the same time, each with its own table; the whole output goes to ../../evidence/p8
D=/home/user/meuRPG/sweep/evidence/p8
for x in "$@"; do timeout 100 python3 $x.py > $D/$x.txt 2>&1 & done; wait
for x in "$@"; do echo "=== $x"; grep -E "^##|REFUSED|M log|M ord|zone|window|wait|^[^ #]|Error" $D/$x.txt | grep -v 'MONSTERS_ADDED\|TURN_PART_ENDED\|COMBAT_BEGUN\|byMaster": true}$' | sed -E 's/COMBAT_LOG_EFFECT_CHANGE_//g;s/"sourceKey": "[^"]*", //g' | cut -c1-${W:-420}; done
