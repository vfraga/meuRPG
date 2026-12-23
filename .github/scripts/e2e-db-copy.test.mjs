// When the browser tests may use main's copy of the migrated database (e2e-db-copy.sh), and that every go-db group is in
// one matrix (go-db-shard.sh --check-matrix): node --test .github/scripts/
import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const scripts = path.dirname(fileURLToPath(import.meta.url));
const script = path.join(scripts, 'e2e-db-copy.sh');
const image = `registry.example/cockroach:v1.0.0@sha256:${'a'.repeat(64)}`;

const write = (root, file, content) => {
  const full = path.join(root, file);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content);
};

// A checkout with three migrations, and a copy made from it.
function fixture(t) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'e2e-db-copy-'));
  t.after(() => fs.rmSync(root, { recursive: true }));
  write(root, 'deploy/local/compose.ci.yaml', `services:\n  cockroach:\n    image: ${image}\n`);
  for (const file of ['deploy/local/compose.yaml', 'deploy/local/compose.ci-db.yaml', '.github/actions/e2e-database/action.yml']) write(root, file, `# ${file}\n`);
  write(root, 'backend/go.mod', 'require github.com/pressly/goose/v3 v3.0.0\n');
  write(root, 'backend/cmd/migrate/main.go', 'package main\n');
  write(root, 'backend/migrations/migrations.go', 'package migrations\n');
  for (const name of ['00001_a', '00002_b', '00004_c']) write(root, `backend/migrations/${name}.sql`, `-- ${name}\n`);
  const copy = path.join(root, 'copy');
  write(copy, 'backup/e2e/2026/data', 'rows\n');
  write(copy, 'backup/e2e/LATEST', '2026\n');
  run(root, 'manifest', copy);
  return { root, copy };
}

const run = (root, ...args) => execFileSync('bash', [script, ...args], { env: { ...process.env, E2E_DB_COPY_ROOT: root }, encoding: 'utf8' });

const check = ({ root, copy }) => Object.fromEntries(run(root, 'check', copy).trim().split('\n').map((line) => [line.slice(0, line.indexOf('=')), line.slice(line.indexOf('=') + 1)]));

const cases = [
  ['the copy of this checkout fits', () => {}, 'fits', /holds these 3 migrations/],
  ['new migrations after the copy make it older', ({ root }) => write(root, 'backend/migrations/00005_d.sql', 'd\n'), 'older', /first 3 migrations; 1 to run/],
  ['a changed migration', ({ root }) => write(root, 'backend/migrations/00002_b.sql', '-- other\n'), 'scratch', /changed or removed.*00002_b/],
  ['a changed migration beside a new one', ({ root }) => {
    write(root, 'backend/migrations/00001_a.sql', '-- other\n');
    write(root, 'backend/migrations/00005_d.sql', 'd\n');
  }, 'scratch', /changed or removed.*00001_a/],
  ['a new migration that sorts before the copy ends', ({ root }) => write(root, 'backend/migrations/00003_new.sql', 'n\n'), 'scratch', /sorts before it: 00003_new/],
  ['a removed migration', ({ root }) => fs.rmSync(path.join(root, 'backend/migrations/00004_c.sql')), 'scratch', /00004_c/],
  ['a renamed migration', ({ root }) => fs.renameSync(path.join(root, 'backend/migrations/00004_c.sql'), path.join(root, 'backend/migrations/00004_z.sql')), 'scratch', /00004/],
  ['another CockroachDB version', ({ root }) => write(root, 'deploy/local/compose.ci.yaml', `    image: ${image.replace('v1.0.0', 'v1.0.1')}\n`), 'scratch', /another cockroach/],
  ['another goose', ({ root }) => write(root, 'backend/go.mod', 'require github.com/pressly/goose/v3 v3.1.0\n'), 'scratch', /another tool/],
  ['another migrate command', ({ root }) => write(root, 'backend/cmd/migrate/main.go', 'package main // other\n'), 'scratch', /another tool/],
  ...['.github/actions/e2e-database/action.yml', 'deploy/local/compose.yaml', 'deploy/local/compose.ci.yaml', 'deploy/local/compose.ci-db.yaml'].map((file) => [
    `a changed ${file}`,
    ({ root }) => fs.appendFileSync(path.join(root, file), '# other\n'),
    'scratch',
    /another tool/,
  ]),
  ['another Go code of the migrations', ({ root }) => write(root, 'backend/migrations/migrations.go', 'package migrations // other\n'), 'scratch', /another tool/],
  ['another database name', ({ copy }) => edit(copy, /^database meurpg$/m, 'database other'), 'scratch', /another database/],
  ['a damaged file', ({ copy }) => write(copy, 'backup/e2e/2026/data', 'row'), 'scratch', /damaged/],
  ['a missing file', ({ copy }) => fs.rmSync(path.join(copy, 'backup/e2e/LATEST')), 'scratch', /damaged/],
  ['a file the manifest does not name', ({ copy }) => write(copy, 'backup/e2e/more', 'x'), 'scratch', /damaged/],
  ['a half-written manifest', ({ copy }) => fs.truncateSync(path.join(copy, 'manifest'), 200), 'scratch', /half-written/],
  ['no copy', ({ copy }) => fs.rmSync(copy, { recursive: true }), 'scratch', /no copy/],
];

function edit(copy, from, to) {
  const file = path.join(copy, 'manifest');
  fs.writeFileSync(file, fs.readFileSync(file, 'utf8').replace(from, to));
}

for (const [name, change, road, reason] of cases) {
  test(name, (t) => {
    const made = fixture(t);
    change(made);
    const got = check(made);
    assert.equal(got.road, road, got.reason);
    assert.match(got.reason, reason);
  });
}

test('a copy made by another copy script does not fit', (t) => {
  const made = fixture(t);
  const other = path.join(made.root, 'e2e-db-copy.sh');
  fs.writeFileSync(other, `${fs.readFileSync(script, 'utf8')}# other\n`);
  const out = execFileSync('bash', [other, 'check', made.copy], { env: { ...process.env, E2E_DB_COPY_ROOT: made.root }, encoding: 'utf8' });
  assert.match(out, /road=scratch\nreason=the copy was made with another tool/);
});

test('the id changes with the tool and with the migrations, each on its own', (t) => {
  const { root } = fixture(t);
  const id = () => run(root, 'id').trim().split('\n');
  const [tool, migrations] = id();
  write(root, 'backend/migrations/00005_d.sql', 'd\n');
  assert.equal(id()[0], tool);
  assert.notEqual(id()[1], migrations);
  write(root, 'backend/go.mod', 'require github.com/pressly/goose/v3 v3.1.0\n');
  assert.notEqual(id()[0], tool);
});

for (const [name, line] of [
  ['quoted', `    image: "${image}"`],
  ['followed by a comment', `    image: ${image} # pinned`],
  ['without a digest', '    image: registry.example/cockroach:v1.0.0'],
]) {
  test(`an image line that is ${name} fails every command, with no output`, (t) => {
    const made = fixture(t);
    write(made.root, 'deploy/local/compose.ci.yaml', `services:\n  cockroach:\n${line}\n`);
    const manifest = fs.readFileSync(path.join(made.copy, 'manifest'), 'utf8');
    for (const args of [['id'], ['manifest', made.copy], ['check', made.copy], ['check', path.join(made.root, 'none')]]) {
      const result = spawnSync('bash', [script, ...args], { env: { ...process.env, E2E_DB_COPY_ROOT: made.root }, encoding: 'utf8' });
      assert.notEqual(result.status, 0, args[0]);
      assert.equal(result.stdout, '', args[0]);
      assert.match(result.stderr, /no one CockroachDB image pinned by digest/, args[0]);
    }
    assert.equal(fs.readFileSync(path.join(made.copy, 'manifest'), 'utf8'), manifest);
  });
}

test('the real compose.ci.yaml has a line the script reads', () => {
  execFileSync('bash', [script, 'id'], { encoding: 'utf8' });
});

const shard = path.join(scripts, 'go-db-shard.sh');
const backend = path.join(scripts, '..', 'workflows', 'backend.yml');
const matrixCheck = (...files) => spawnSync('bash', [shard, '--check-matrix', ...files], { encoding: 'utf8' });

test('the matrices of backend.yml and nightly-hunt.yml name every go-db group once', () => {
  const result = matrixCheck();
  assert.equal(result.status, 0, result.stderr);
});

test('a group in no matrix, or in two, fails', (t) => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'go-db-matrix-'));
  t.after(() => fs.rmSync(dir, { recursive: true }));
  const text = fs.readFileSync(backend, 'utf8');
  for (const [name, changed, want] of [
    ['none', text.replace('dungeon, ', ''), /< dungeon/],
    ['two', text.replace('group: [play-1,', 'group: [dungeon, play-1,'), /> dungeon/],
  ]) {
    assert.notEqual(changed, text, name);
    const file = path.join(dir, `${name}.yml`);
    fs.writeFileSync(file, changed);
    const result = matrixCheck(file);
    assert.equal(result.status, 1, name);
    assert.match(result.stderr, want, name);
  }
});
