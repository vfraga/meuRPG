#!/usr/bin/env bash
# Proof only: the schema, the functions, the triggers and the rows of the database $1 of the container `cockroach`.
set -euo pipefail
db=$1
q() { docker exec cockroach cockroach sql --insecure --host=localhost:26257 --database="$db" --format=tsv -e "$1" | tail -n +2; }
tables=$(q "SELECT table_name FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE' ORDER BY 1")
echo "== schemas"
q "SHOW CREATE ALL SCHEMAS"
echo "== types"
q "SHOW CREATE ALL TYPES"
echo "== tables"
q "SHOW CREATE ALL TABLES"
echo "== functions"
functions=$(q "SELECT DISTINCT p.proname FROM pg_catalog.pg_proc p JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname='public' ORDER BY 1")
for f in $functions; do q "SHOW CREATE FUNCTION public.$f"; done
echo "== triggers"
for t in $tables; do
  for g in $(q "SELECT trigger_name FROM [SHOW TRIGGERS FROM public.\"$t\"] ORDER BY 1"); do q "SHOW CREATE TRIGGER $g ON public.\"$t\""; done
done
echo "== rows"
for t in $tables; do
  if [ "$t" = goose_db_version ]; then
    q "SELECT version_id, is_applied FROM goose_db_version ORDER BY 1" | sed "s/^/$t /"
  else
    q "SELECT * FROM public.\"$t\"" | sort | sed "s/^/$t /"
  fi
done
echo "== statistics"
for t in $tables; do
  q "SELECT DISTINCT column_names, row_count, distinct_count FROM [SHOW STATISTICS FOR TABLE public.\"$t\"] ORDER BY 1, 2" | sed "s/^/$t /"
done
