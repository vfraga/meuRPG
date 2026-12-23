#!/usr/bin/env bash
# Stops the local API without a goodbye and starts it again with the same settings, DOWN seconds later. Only the local native stack.
set -euo pipefail
run=$HOME/.meurpg/run; pid=$(cat "$run/api.pid"); mapfile -d '' -t env <"/proc/$pid/environ"; cwd=$(readlink "/proc/$pid/cwd"); mapfile -d '' -t cmd <"/proc/$pid/cmdline"
kill -"${SIG:-TERM}" "$pid"; sleep "${DOWN:-4}"
cd "$cwd"; env -i "${env[@]}" setsid nohup "${cmd[@]}" >>"$run/api.log" 2>&1 </dev/null & echo $! >"$run/api.pid"
