#!/usr/bin/env bash
# Proof only: the template on the server came from a copy. Dump it and count the statistics, also of a database cloned from
# it as dbtest clones; then build the template from nothing on the same server, the same again, and compare.
set -euo pipefail
sql() { docker exec cockroach cockroach sql --insecure --host=localhost:26257 "$@"; }
template=meurpg_tpl_$(.github/scripts/go-db-template.sh fingerprint)
measure() {
  .github/scripts/proof-dump.sh "$template" > "$1.txt"
  .github/scripts/proof-stats.sh "$template"
  sql -e "RESTORE DATABASE $template FROM LATEST IN 'nodelocal://1/$template' WITH new_db_name = 'clone'"
  .github/scripts/proof-stats.sh clone
  sql -e "DROP DATABASE clone CASCADE"
}
echo "### from the copy"
measure copy
sql -e "DROP DATABASE $template CASCADE"
docker exec cockroach rm -rf "/cockroach-io/$template"
(cd backend && MEURPG_TEST_DATABASE_URL="postgresql://root@localhost:26257/defaultdb?sslmode=disable" MEURPG_REQUIRE_DB=1 go test -count=1 ./internal/platform/dbtest)
sql -e "SHOW DATABASES" | grep "$template"
echo "### from nothing"
measure nothing
wc -l copy.txt nothing.txt
echo "tables: $(grep -c 'CREATE TABLE' nothing.txt)"
echo "functions: $(grep -c 'CREATE FUNCTION' nothing.txt), triggers: $(grep -c 'CREATE TRIGGER' nothing.txt)"
echo "rows: $(sed -n '/^== rows/,/^== statistics/p' nothing.txt | wc -l)"
echo "statistics lines: copy $(sed -n '/^== statistics/,$p' copy.txt | wc -l), nothing $(sed -n '/^== statistics/,$p' nothing.txt | wc -l)"
[ "$(grep -c 'CREATE FUNCTION' nothing.txt)" -ge 4 ]
[ "$(grep -c 'CREATE TRIGGER' nothing.txt)" -ge 1 ]
diff copy.txt nothing.txt
echo "EQUAL: the template from the copy is the one made from nothing"
