#!/usr/bin/env bash
# `make load-table`: the full table against a native stack of its own, with the
# memory and the limits of the deployed instance (docs/performance.md).
#
# Usage: deploy/local/load-table.sh   (DURATION and SEED from the environment)
#
# Its stack has its own ports, database, run folder and images, so it runs
# beside `make up`. It is stopped whatever happens; the driver's exit code is
# kept. Never run by CI.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
DURATION=${DURATION:-30m}
SEED=${SEED:-1}

if ! cockroach sql --insecure --host=localhost:26257 -e 'SELECT 1' >/dev/null 2>&1; then
  echo "load-table needs the native CockroachDB on localhost:26257: run \`make db-native-start\` first." >&2
  exit 1
fi

export API_PORT=8280 IDP_PORT=9290 DB_NAME=meurpg_load
export MEURPG_RUN_DIR=$HOME/.meurpg/run-load
export BLOB_DIR=$HOME/.meurpg/images-load
unset DATABASE_URL PUBLIC_ORIGIN

BIN=$MEURPG_RUN_DIR/bin/tableload
mkdir -p "$MEURPG_RUN_DIR/bin"
echo "go: building tableload"
(cd "$ROOT/backend" && go build -o "$BIN" ./cmd/tableload)

trap 'bash "$ROOT/deploy/local/native.sh" down' EXIT
trap 'exit 130' INT TERM

# An empty database each time, so every run starts on the same data.
# meurpg_load and its images are this script's alone. The stack of an
# earlier run that was killed is stopped first.
bash "$ROOT/deploy/local/native.sh" down
cockroach sql --insecure --host=localhost:26257 -e "DROP DATABASE IF EXISTS $DB_NAME CASCADE" >/dev/null
rm -rf "$BLOB_DIR"
GOMEMLIMIT=400MiB GOMAXPROCS=2 LOG_LEVEL=info RATE_LIMIT_MULTIPLIER=1 MAX_CAMPAIGNS_PER_USER=10 DEVIDP_EXTRA_USERS=7 MEURPG_OWN_GROUP=1 \
  bash "$ROOT/deploy/local/native.sh" up

"$BIN" -base-url "http://localhost:$API_PORT" -log "$MEURPG_RUN_DIR/api.log" -pid "$MEURPG_RUN_DIR/api.pid" \
  -duration "$DURATION" -seed "$SEED"
