#!/usr/bin/env bash
# The copy of the migrated database that main keeps for the browser tests and the Go tests (docs/ci.md, "The database
# main keeps"). The action .github/actions/e2e-database makes, keeps and reads it; go-db-template.sh reads it for the
# Go tests' groups, which use it only when it fits. A copy is a folder: `backup/` (CockroachDB's BACKUP)
# and `manifest`, which says what the backup was made from and holds the hash of each of its files.
#
#   e2e-db-copy.sh id              `tool=<hash>` and `migrations=<hash>` of this checkout, the parts of the cache's key
#   e2e-db-copy.sh manifest <dir>  writes <dir>/manifest for <dir>/backup, made from this checkout
#   e2e-db-copy.sh check <dir>     `road=<fits|older|scratch>` and `reason=<why>`: what this checkout can do with the copy
#
# fits: the copy is this checkout's database. older: every migration of the copy is in the checkout, unchanged and before
# all the others, which `migrate up` adds on top. scratch: the copy is not used.
# E2E_DB_COPY_ROOT names another checkout (the tests).
set -euo pipefail
export LC_ALL=C

root=${E2E_DB_COPY_ROOT:-$(cd "$(dirname "$0")/../.." && pwd)}
database=meurpg
format=1

hash_of() { sha256sum <"$1" | cut -d' ' -f1; }

# The CockroachDB image of the CI stack, by digest: compose.ci.yaml is the one place the browser tests take it from.
# The line is `image: <name>@sha256:<digest>` and nothing else (no quotes, no comment). Every command reads it first, in
# the script's own shell, so a line it cannot read fails the command: a failure inside `echo "$(...)"` would be lost.
cockroach_image() {
  local image
  image=$(sed -nE 's/^ +image: +([^ ]*cockroach[^ ]*@sha256:[0-9a-f]+) *$/\1/p' "$root/deploy/local/compose.ci.yaml")
  if [ -z "$image" ] || [ "$(wc -l <<<"$image")" -ne 1 ]; then
    echo "::error::no one CockroachDB image pinned by digest in deploy/local/compose.ci.yaml" >&2
    return 1
  fi
  echo "$image"
}

# What turns the migration files into a database: this script, the action that restores, migrates and backs up, the
# compose files of its server, the command that runs the migrations, its Go code and goose.
tool_hash() {
  local file
  {
    echo "$image"
    echo "$database $format"
    hash_of "$0"
    for file in .github/actions/e2e-database/action.yml deploy/local/compose.yaml deploy/local/compose.ci.yaml deploy/local/compose.ci-db.yaml; do
      echo "$file $(hash_of "$root/$file")"
    done
    for file in "$root"/backend/cmd/migrate/*.go "$root"/backend/migrations/*.go; do
      case "$file" in *_test.go) ;; *) echo "${file##*/} $(hash_of "$file")" ;; esac
    done
    grep -F 'github.com/pressly/goose/' "$root/backend/go.mod"
  } | sha256sum | cut -c1-16
}

# "<hash> <name>" per migration, in the order goose applies them (the numbers have a fixed width).
migrations() {
  local file
  for file in "$root"/backend/migrations/*.sql; do
    echo "$(hash_of "$file") ${file##*/}"
  done
}

# "<hash> <path>" per file of the backup.
backup_files() {
  local file
  (cd "$1/backup" && find . -type f | sort | while IFS= read -r file; do echo "$(hash_of "$file") $file"; done)
}

# The values of the manifest lines of one kind.
lines_of() { sed -n "s/^$1 //p" "$2"; }

write_manifest() {
  local dir=$1 files
  files=$(backup_files "$dir")
  if [ -z "$files" ]; then
    echo "::error::$dir/backup holds no file" >&2
    return 1
  fi
  {
    echo "format $format"
    echo "cockroach $image"
    echo "database $database"
    echo "tool $(tool_hash)"
    migrations | sed 's/^/migration /'
    sed 's/^/file /' <<<"$files"
    echo end
  } >"$dir/manifest.part"
  mv "$dir/manifest.part" "$dir/manifest"
}

verdict() {
  echo "road=$1"
  echo "reason=$2"
}

check() {
  local dir=$1 manifest=$1/manifest kind want got cached current count new
  if [ ! -f "$manifest" ]; then verdict scratch "no copy yet: the normal case where main has saved none, as on a fork"; return; fi
  if [ "$(tail -n 1 "$manifest")" != end ]; then verdict scratch "the copy's manifest is half-written"; return; fi
  for kind in format cockroach database tool; do
    case "$kind" in
      format) want=$format ;;
      cockroach) want=$image ;;
      database) want=$database ;;
      tool) want=$(tool_hash) ;;
    esac
    got=$(lines_of "$kind" "$manifest")
    if [ "$got" != "$want" ]; then verdict scratch "the copy was made with another $kind: '$got', not '$want'"; return; fi
  done
  cached=$(lines_of file "$manifest")
  if [ -z "$cached" ] || [ ! -d "$dir/backup" ] || [ "$cached" != "$(backup_files "$dir")" ]; then
    verdict scratch "the copy's files are damaged: they are not the ones its manifest names"
    return
  fi
  cached=$(lines_of migration "$manifest")
  current=$(migrations)
  if [ -z "$cached" ]; then verdict scratch "the copy names no migration"; return; fi
  count=$(wc -l <<<"$cached" | tr -d ' ')
  if [ "$cached" != "$(head -n "$count" <<<"$current")" ]; then
    # The first of the copy's migrations that is not where this checkout has it, for the log.
    got=$(diff <(echo "$cached") <(echo "$current") | sed -nE 's/^[<>] [0-9a-f]+ //p' | head -n 1) || true
    verdict scratch "a migration of the copy was changed or removed, or a new one sorts before it: $got"
    return
  fi
  new=$(($(wc -l <<<"$current") - count))
  if [ "$new" -eq 0 ]; then
    verdict fits "the copy holds these $count migrations"
  else
    verdict older "the copy holds the first $count migrations; $new to run"
  fi
}

case "${1:-}" in
  id | manifest | check) image=$(cockroach_image) ;;
esac

case "${1:-}" in
  id)
    echo "tool=$(tool_hash)"
    echo "migrations=$(migrations | sha256sum | cut -c1-16)"
    ;;
  manifest) write_manifest "${2:?the folder of the copy}" ;;
  check) check "${2:?the folder of the copy}" ;;
  *)
    echo "usage: e2e-db-copy.sh id | manifest <dir> | check <dir>" >&2
    exit 2
    ;;
esac
