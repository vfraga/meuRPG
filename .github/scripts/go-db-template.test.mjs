// What a go-db group does with main's copy of the migrated database (go-db-template.sh), with a stand-in for docker, and
// the facts its step rests on in the workflows: node --test .github/scripts/
import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const scripts = path.dirname(fileURLToPath(import.meta.url));
const script = path.join(scripts, 'go-db-template.sh');
const repo = path.join(scripts, '..', '..');
const read = (file) => fs.readFileSync(path.join(repo, file), 'utf8');
const pinned = /^ {2}COCKROACH_IMAGE: (\S+)$/m.exec(read('.github/workflows/backend.yml'))[1];

const write = (root, file, content) => {
  const full = path.join(root, file);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content);
};

// A checkout, a copy made from it with the given server image, and a docker that records its calls and fails the ones
// whose arguments match FAIL.
function fixture(t, image = pinned) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'go-db-template-'));
  t.after(() => fs.rmSync(root, { recursive: true }));
  write(root, 'deploy/local/compose.ci.yaml', `services:\n  cockroach:\n    image: ${image}\n`);
  for (const file of ['deploy/local/compose.yaml', 'deploy/local/compose.ci-db.yaml', '.github/actions/e2e-database/action.yml']) write(root, file, `# ${file}\n`);
  write(root, 'backend/go.mod', 'require github.com/pressly/goose/v3 v3.0.0\n');
  write(root, 'backend/cmd/migrate/main.go', 'package main\n');
  write(root, 'backend/migrations/migrations.go', 'package migrations\n');
  write(root, 'backend/migrations/00001_a.sql', '-- a\n');
  const copy = path.join(root, 'copy');
  write(copy, 'backup/e2e/LATEST', '2026\n');
  execFileSync('bash', [path.join(scripts, 'e2e-db-copy.sh'), 'manifest', copy], { env: { ...process.env, E2E_DB_COPY_ROOT: root } });
  // It answers the queries the script reads: the jobs alive on the template ($ALIVE), the databases and goose's first row.
  write(root, 'bin/docker', ['#!/usr/bin/env bash', 'echo "$*" >>"$CALLS"', 'case "$*" in', '*"SELECT count(*) FROM [SHOW JOBS]"*) printf "count\\n%s\\n" "${ALIVE:-0}" ;;', '*"SHOW DATABASES"*) printf "database_name\\towner\\n%s\\troot\\n" "${DATABASE:-defaultdb}" ;;', '*"extract(epoch FROM min(tstamp))"*) printf "extract\\n%s\\n" "${FIRST:-1}" ;;', '*"SHOW BACKUP LATEST"*) printf "round\\n%s\\n" 140 ;;', 'esac', '[[ -z "${FAIL:-}" || ! "$*" =~ $FAIL ]]', ''].join('\n'));
  write(root, 'bin/sleep', '#!/usr/bin/env bash\n');
  write(root, 'bin/timeout', '#!/usr/bin/env bash\nshift\nexec "$@"\n');
  for (const name of ['docker', 'timeout', 'sleep']) fs.chmodSync(path.join(root, 'bin', name), 0o755);
  return { root, copy };
}

const environment = (root, more) => ({ ...process.env, PATH: `${path.join(root, 'bin')}:${process.env.PATH}`, E2E_DB_COPY_ROOT: root, RUNNER_TEMP: root, CALLS: path.join(root, 'calls'), ...more });

function take({ root, copy }, fail = '', alive = '') {
  const calls = path.join(root, 'calls');
  const env = environment(root, { FAIL: fail, ALIVE: alive });
  const run = spawnSync('bash', [script, 'take', copy, 'db'], { env, encoding: 'utf8' });
  return {
    status: run.status,
    out: run.stdout,
    calls: fs.existsSync(calls) ? fs.readFileSync(calls, 'utf8').trim().split('\n') : [],
    taken: fs.existsSync(path.join(root, 'go-db-template-seconds')),
  };
}

const template = (root) => `meurpg_tpl_${execFileSync('bash', [script, 'fingerprint'], { env: { ...process.env, E2E_DB_COPY_ROOT: root }, encoding: 'utf8' }).trim()}`;

test('a copy that fits is tried under another name, restored as the template, loses the lock table and the statistics and is backed up, in that order', (t) => {
  const made = fixture(t);
  const run = take(made);
  const name = template(made.root);
  assert.equal(run.status, 0);
  assert.match(run.out, /from main's copy in \d+ s/);
  assert.ok(run.taken);
  const steps = [
    `RESTORE DATABASE meurpg FROM LATEST IN 'nodelocal://1/main-copy/e2e' WITH new_db_name = 'meurpg_copy'`,
    'DROP DATABASE meurpg_copy CASCADE',
    `RESTORE DATABASE meurpg FROM LATEST IN 'nodelocal://1/main-copy/e2e' WITH new_db_name = '${name}'`,
    `DROP TABLE IF EXISTS ${name}.public.migration_lock`,
    `DELETE FROM system.table_statistics WHERE "tableID" IN (SELECT id FROM system.namespace WHERE "parentID" = (SELECT id FROM system.namespace WHERE name = '${name}' AND "parentID" = 0))`,
    `BACKUP DATABASE ${name} INTO 'nodelocal://1/${name}'`,
  ].map((step) => run.calls.findIndex((call) => call.includes(step)));
  assert.ok(steps.every((at, i) => at > (steps[i - 1] ?? -1)), run.calls.join('\n'));
  assert.ok(!run.calls.some((call) => call.includes('DROP DATABASE IF EXISTS')));
  assert.match(fs.readFileSync(path.join(made.root, 'go-db-template-seconds'), 'utf8'), /^\d+ \d+\n$/);
});

const unused = [
  ['no copy', ({ copy }) => fs.rmSync(copy, { recursive: true }), /no copy/],
  ['a copy with fewer migrations', ({ root }) => write(root, 'backend/migrations/00002_b.sql', '-- b\n'), /1 to run/],
  ['a changed migration', ({ root }) => write(root, 'backend/migrations/00001_a.sql', '-- other\n'), /changed or removed/],
  ['a damaged copy', ({ copy }) => write(copy, 'backup/e2e/LATEST', 'x'), /damaged/],
];

for (const [name, change, reason] of unused) {
  test(`${name}: the server is not touched`, (t) => {
    const made = fixture(t);
    change(made);
    const run = take(made);
    assert.equal(run.status, 0);
    assert.match(run.out, /the tests build it/);
    assert.match(run.out, reason);
    assert.deepEqual(run.calls, []);
    assert.ok(!run.taken);
  });
}

test("a copy made by another server than the group's is not used, though it fits the browser tests", (t) => {
  const run = take(fixture(t, `registry.example/cockroach:v1.0.0@sha256:${'a'.repeat(64)}`));
  assert.equal(run.status, 0);
  assert.match(run.out, /made by another server/);
  assert.deepEqual(run.calls, []);
});

for (const [name, fail] of [['the trial restore', 'RESTORE DATABASE'], ['the restore of the template', "new_db_name = 'meurpg_tpl_"], ['the drop of the lock table', 'DROP TABLE'], ['the removal of the statistics', 'table_statistics'], ['the backup', 'BACKUP DATABASE']]) {
  test(`${name} fails and the template's name can be freed: the tests build it, and the step passes`, (t) => {
    const made = fixture(t);
    const run = take(made, fail);
    const database = template(made.root);
    assert.equal(run.status, 0);
    assert.match(run.out, /does not restore/);
    for (const dropped of ['meurpg_copy', database]) assert.ok(run.calls.some((call) => call.includes(`DROP DATABASE IF EXISTS ${dropped} CASCADE`)));
    assert.ok(run.calls.some((call) => call.includes(`CREATE DATABASE ${database}`)), 'the name is tried as dbtest takes it');
    assert.ok(run.calls.some((call) => call.endsWith(`rm -rf /cockroach-io/${database}`)));
    assert.ok(!run.taken);
  });
}

const held = [
  ['the name cannot be created', `new_db_name = 'meurpg_tpl_|CREATE DATABASE meurpg_tpl_`, ''],
  ['the name cannot be dropped', `new_db_name = 'meurpg_tpl_|DROP DATABASE IF EXISTS meurpg_tpl_`, ''],
  ['a job on the template stays alive', `new_db_name = 'meurpg_tpl_`, '1'],
  ['the backup cannot be removed', `BACKUP DATABASE|rm -rf /cockroach-io/meurpg_tpl_`, ''],
];

for (const [name, fail, alive] of held) {
  test(`a step that did not finish and ${name}: the step is red, and does not say the tests build it`, (t) => {
    const run = take(fixture(t), fail, alive);
    assert.equal(run.status, 1);
    assert.match(run.out, /::error::go-db template: .*still holds meurpg_tpl_/);
    assert.doesNotMatch(run.out, /the tests build it/);
  });
}

function report({ root }, more, took) {
  if (took) fs.writeFileSync(path.join(root, 'go-db-template-seconds'), `${took}\n`);
  return spawnSync('bash', [script, 'report', 'db'], { env: environment(root, more), encoding: 'utf8' }).stdout;
}

test('report names the road the tests used, and says when it cannot read', (t) => {
  const made = fixture(t);
  const database = template(made.root);
  assert.match(report(made, { FAIL: 'SHOW DATABASES' }), /could not be read/);
  assert.match(report(made, {}), /none \(no test/);
  assert.match(report(made, { DATABASE: database }), /took 140 s, built by the tests/);
  assert.match(report(made, { DATABASE: database, FAIL: 'SHOW BACKUP' }), /could not be read/);
  assert.match(report(made, { DATABASE: database, FIRST: '1000' }, '7 2000'), /took 7 s, from main's copy/);
  assert.match(report(made, { DATABASE: database, FIRST: '3000' }, '7 2000'), /built by the tests/);
  assert.match(report(made, { DATABASE: database, FAIL: 'min\\(tstamp\\)\\)::INT' }, '7 2000'), /could not be read/);
});

test('every command on the server has a time limit', () => {
  const lines = read('.github/scripts/go-db-template.sh').split('\n').filter((line) => /docker (exec|cp)/.test(line) && !line.trim().startsWith('#'));
  assert.ok(lines.length > 0);
  for (const line of lines) assert.match(line, /timeout \d+ docker/, line);
});

test("a trial that fails leaves the template's name free: its own job may stay alive, and the step passes", (t) => {
  const run = take(fixture(t), 'RESTORE DATABASE', '1');
  assert.equal(run.status, 0);
  assert.match(run.out, /the tests build it/);
});

test('the files that do not reach the server: the step passes and nothing is restored', (t) => {
  const run = take(fixture(t), '^cp ');
  assert.equal(run.status, 0);
  assert.match(run.out, /did not reach the server/);
  assert.ok(!run.calls.some((call) => call.includes('RESTORE')));
});

test('a trial restore that fails never takes the template\'s name', (t) => {
  const made = fixture(t);
  const run = take(made, 'RESTORE DATABASE');
  const name = template(made.root);
  assert.ok(!run.calls.some((call) => call.includes('RESTORE DATABASE') && call.includes(name)));
});

test('the tables the script takes out of the copy are the ones the migrate command makes beside the migrations', () => {
  const made = [...read('backend/migrations/lock.go').matchAll(/CREATE TABLE IF NOT EXISTS (\w+)/g)].map((m) => m[1]);
  const dropped = [...read('.github/scripts/go-db-template.sh').matchAll(/DROP TABLE IF EXISTS \$template\.public\.(\w+)/g)].map((m) => m[1]);
  assert.deepEqual(dropped, made);
});

test("the tests' server collects no statistics, which is why the copy's are taken out", () => {
  assert.match(read('.github/scripts/start-cockroach.sh'), /SET CLUSTER SETTING sql\.stats\.automatic_collection\.enabled = false/);
});

test("the go-db groups' server and the browser tests' server are the same image", () => {
  const image = /^ {4}image: (\S+cockroach\S+)$/m.exec(read('deploy/local/compose.ci.yaml'))[1];
  assert.equal(pinned, image);
});

test('one group, which the matrix has, builds its template from the migrations', () => {
  const text = read('.github/workflows/backend.yml');
  const excluded = [...text.matchAll(/matrix\.group != '([^']+)'/g)].map((m) => m[1]);
  assert.deepEqual(excluded, ['rest']);
  assert.match(text, /group: \[[^\]]*\brest\b[^\]]*\]/);
});

test('the backend workflow reads the copy and never writes it', () => {
  for (const file of ['.github/actions/go-test-template/action.yml', '.github/actions/find-database-copy/action.yml']) {
    assert.doesNotMatch(read(file), /actions\/cache(\/save)?@/, file);
  }
  // The one save of backend.yml itself is the Go module cache.
  const saves = [...read('.github/workflows/backend.yml').matchAll(/uses: actions\/cache(?:\/save)?@[^\n]+\n {8}with:\n {10}path: ([^\n]+)/g)].map((m) => m[1]);
  assert.deepEqual(saves, ['${{ steps.modules.outputs.path }}']);
});
