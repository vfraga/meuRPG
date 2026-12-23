#!/usr/bin/env bash
# Proof only: how many statistics the tables of the database $1 have, in system.table_statistics. $SQL is the client.
set -euo pipefail
client=${SQL:-docker exec cockroach cockroach sql --insecure --host=localhost:26257}
query="SELECT count(*) FROM system.table_statistics WHERE \"tableID\" IN (SELECT id FROM system.namespace WHERE \"parentID\" = (SELECT id FROM system.namespace WHERE name = '$1' AND \"parentID\" = 0))"
# shellcheck disable=SC2086
rows=$($client --format=tsv -e "SET allow_unsafe_internals = true" -e "$query" | tail -n 1)
echo "statistics of $1: $rows rows of system.table_statistics"
