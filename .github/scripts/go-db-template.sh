#!/usr/bin/env bash
# Gives a `go-db` group's CockroachDB the template database the Go tests look for, from main's copy of the migrated
# database (docs/ci.md, "The database main keeps"). backend/internal/platform/dbtest names the template
# meurpg_tpl_<fingerprint of the migrations> and takes it as finished when it has every migration and a backup at
# nodelocal://1/<its name>; a group that finds neither builds them itself. Run it from anywhere.
#
#   go-db-template.sh fingerprint         the fingerprint of the migrations, as migrations.Fingerprint computes it
#   go-db-template.sh take <copy> <name>  restores the copy of folder <copy> as the template, in the server of the
#                                         container <name>. It exits 0 when the group has the template, or has its name free
#                                         and nothing under it, so the tests build it. It exits 1, with the reason, when a
#                                         restore or backup that did not finish still holds the name
#   go-db-template.sh report <name>       says how long the template took, after the tests
#
# Only a copy that fits (e2e-db-copy.sh check) and was made by the server's own image is used.
# E2E_DB_COPY_ROOT names another checkout, as in e2e-db-copy.sh (the tests).
set -euo pipefail
export LC_ALL=C

scripts=$(cd "$(dirname "$0")" && pwd)
root=${E2E_DB_COPY_ROOT:-$(cd "$scripts/../.." && pwd)}
# The name of the trial restore, which no test uses.
trial=meurpg_copy
# What `take` leaves for `report`: the seconds it took, when the template came from the copy.
taken=${RUNNER_TEMP:-/tmp}/go-db-template-seconds

# The name and the length of each file, then its bytes, in name order.
fingerprint() {
  local file
  for file in "$root"/backend/migrations/*.sql; do
    printf '%s\0%d\0' "${file##*/}" "$(wc -c <"$file")"
    cat "$file"
  done | sha256sum | cut -c1-12
}

# Takes the statistics out of the database $1. The server that made the copy collects them; the tests' servers do not
# (start-cockroach.sh), so a template built from the migrations has none, and with them the planner could answer a test's
# query another way. Here and not where the copy is made: the browser tests restore the same copy.
forget_statistics() {
  sql -e "SET allow_unsafe_internals = true" -e "DELETE FROM system.table_statistics WHERE \"tableID\" IN (SELECT id FROM system.namespace WHERE \"parentID\" = (SELECT id FROM system.namespace WHERE name = '$1' AND \"parentID\" = 0))"
}

# Every command on the server has a time limit.
sql() { timeout 30 docker exec "$container" cockroach sql --insecure --host=localhost:26257 "$@"; }

# Restores the copy as the database $1.
restore() {
  timeout 60 docker exec "$container" cockroach sql --insecure --host=localhost:26257 \
    -e "RESTORE DATABASE meurpg FROM LATEST IN 'nodelocal://1/main-copy/e2e' WITH new_db_name = '$1'"
}

today() {
  echo "::notice::go-db template: the tests build it ($1)"
  exit 0
}

# Removes what a restore or a backup that did not finish can leave, and succeeds only when the tests can build the
# template: no job of the template is alive, the name can be created as dbtest creates it, and no backup is under it. A
# restore that was canceled can stay "offline: restoring" for a long time and holds its name then: that is why a trial
# restore comes first, under another name, whose job may stay.
cleared() {
  local alive=0
  sql -e "CANCEL JOBS (SELECT job_id FROM [SHOW JOBS] WHERE job_type IN ('RESTORE', 'BACKUP') AND status IN ('pending', 'running', 'paused'))" || true
  sql -e "DROP DATABASE IF EXISTS $trial CASCADE" || true
  for _ in $(seq 1 30); do
    # Once the trial is over, every live restore or backup is one of the template's: the server has no other.
    if [ "$step" = template ]; then
      alive=$(value "SELECT count(*) FROM [SHOW JOBS] WHERE job_type IN ('RESTORE', 'BACKUP') AND status NOT IN ('succeeded', 'failed', 'canceled', 'revert-failed')") || alive=unknown
    fi
    if [ "$alive" = 0 ] &&
      sql -e "DROP DATABASE IF EXISTS $template CASCADE" &&
      sql -e "CREATE DATABASE $template" &&
      sql -e "DROP DATABASE $template CASCADE" &&
      timeout 30 docker exec "$container" rm -rf "/cockroach-io/$template"; then
      timeout 30 docker exec "$container" rm -rf /cockroach-io/main-copy /tmp/main-copy || true
      return 0
    fi
    sleep 2
  done
  return 1
}

take() {
  local copy=$1 verdict image made reason started=$SECONDS
  verdict=$("$scripts/e2e-db-copy.sh" check "$copy") || today "the copy cannot be checked"
  reason=$(sed -n 's/^reason=//p' <<<"$verdict")
  [ "$(sed -n 's/^road=//p' <<<"$verdict")" = fits ] || today "$reason"
  # The check compared the copy with the image of the browser tests' server; this server's is backend.yml's.
  image=$("$scripts/database-image.sh" ref cockroach) || today "the server's image cannot be read"
  made=$(sed -n 's/^cockroach //p' "$copy/manifest")
  [ "$made" = "$image" ] || today "the copy was made by another server: '$made', not '$image'"

  template=meurpg_tpl_$(fingerprint)
  # Through /tmp: `docker cp` does not reach into the tmpfs that holds the server's external-io-dir.
  if ! { timeout 60 docker cp "$copy/backup/." "$container:/tmp/main-copy" &&
    timeout 60 docker exec "$container" cp -r /tmp/main-copy /cockroach-io/main-copy; }; then
    today "the copy's files did not reach the server"
  fi
  # The trial restore shows that the copy restores whole before the template's name is taken: CockroachDB does not
  # rename a database whose functions read its tables. The lock table is the migrate command's (backend/migrations/lock.go):
  # a template built from the migrations has none. The backup the tests ask for comes last.
  step=trial
  if ! { restore "$trial" &&
    sql -e "DROP DATABASE $trial CASCADE" &&
    step=template &&
    restore "$template" &&
    sql -e "DROP TABLE IF EXISTS $template.public.migration_lock" &&
    forget_statistics "$template" &&
    timeout 60 docker exec "$container" cockroach sql --insecure --host=localhost:26257 \
      -e "BACKUP DATABASE $template INTO 'nodelocal://1/$template'"; }; then
    if ! cleared; then
      echo "::error::go-db template: the restore of main's copy stopped half-way and still holds $template on this server, so the tests cannot build their template"
      exit 1
    fi
    echo "::warning::go-db template: the copy does not restore"
    today "the copy does not restore"
  fi
  timeout 30 docker exec "$container" rm -rf /cockroach-io/main-copy /tmp/main-copy || true
  echo "$((SECONDS - started)) $(date +%s)" >"$taken"
  echo "::notice::go-db template: from main's copy in $((SECONDS - started)) s ($reason)"
}

# One value of the server, or a failure: an answer that did not come is not "none".
value() { sql --format=tsv -e "$1" | tail -n 1; }

# The road the tests used. A template that has goose's first row after `take` ended was built by the tests (they drop a
# stalled one); one they built took from that row to the end of its backup, both by the server's clock.
report() {
  local databases seconds at first
  template=meurpg_tpl_$(fingerprint)
  if ! databases=$(sql --format=tsv -e "SHOW DATABASES"); then
    echo "go-db template: could not be read"
    return
  fi
  if ! grep -qx "$template" <<<"$(cut -f1 <<<"$databases")"; then
    echo "go-db template: none (no test of this group asked for one)"
    return
  fi
  if [ -f "$taken" ]; then
    read -r seconds at <"$taken"
    if ! first=$(value "SELECT extract(epoch FROM min(tstamp))::INT FROM $template.public.goose_db_version") || ! [[ "$first" =~ ^[0-9]+$ ]]; then
      echo "go-db template: could not be read"
      return
    fi
    if [ "$first" -le "$at" ]; then
      echo "::notice::go-db template: took $seconds s, from main's copy"
      return
    fi
  fi
  if ! seconds=$(value "SELECT round(extract(epoch FROM (b.done::TIMESTAMP - g.first::TIMESTAMP)))::INT FROM (SELECT min(tstamp) AS first FROM $template.public.goose_db_version) AS g, (SELECT max(end_time) AS done FROM [SHOW BACKUP LATEST IN 'nodelocal://1/$template']) AS b") || ! [[ "$seconds" =~ ^[0-9]+$ ]]; then
    echo "go-db template: could not be read"
    return
  fi
  echo "::notice::go-db template: took $seconds s, built by the tests"
}

case "${1:-}" in
  fingerprint) fingerprint ;;
  take)
    copy=${2:?the folder of the copy}
    container=${3:?the container of the server}
    take "$copy"
    ;;
  report)
    container=${2:?the container of the server}
    report
    ;;
  *)
    echo "usage: go-db-template.sh fingerprint | take <copy> <container> | report <container>" >&2
    exit 2
    ;;
esac
