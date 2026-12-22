#!/usr/bin/env bash
# Proof only: the schema and every row of one database of the running CockroachDB, in an order of its own.
# goose_db_version keeps the version and the flag: its id and time of application are not part of the database's content.
set -euo pipefail
db=$1
sql() { docker compose exec -T cockroach cockroach sql --insecure --host=localhost:26257 --database="$db" --format=tsv "$@"; }
for what in SCHEMAS TYPES TABLES; do
  echo "== $what"
  sql -e "SHOW CREATE ALL $what" | sed "s/$db/DB/g"
done
tables=$(sql -e "SELECT schema_name || '.' || table_name FROM [SHOW TABLES] WHERE type = 'table' ORDER BY 1" | tail -n +2)
for table in $tables; do
  columns='*'
  if [ "$table" = public.goose_db_version ]; then columns='version_id, is_applied'; fi
  echo "== ROWS $table"
  sql -e "SELECT $columns FROM $table" | LC_ALL=C sort
done
