// Tests of how deploy/local/native.sh stops a stack: node --test .github/scripts/
import assert from 'node:assert/strict';
import { execFile, spawn } from 'node:child_process';
import { once } from 'node:events';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';

const script = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', '..', 'deploy', 'local', 'native.sh');

// A run folder of its own, so `down` sees only what the test puts there.
function runFolder(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'native-stop-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  fs.mkdirSync(path.join(dir, 'bin'));
  return dir;
}

// A process of the test's own, killed at the end whatever happens.
async function start(t, command, args, options) {
  const child = spawn(command, args, options);
  t.after(() => child.kill('SIGKILL'));
  await once(child, 'spawn');
  return child;
}

// Not spawnSync: node has to reap the process the script stops, or it stays listed.
async function down(dir) {
  const { stdout } = await promisify(execFile)('bash', [script, 'down'], {
    env: { ...process.env, MEURPG_RUN_DIR: dir },
    timeout: 30_000,
  });
  return stdout;
}

test('down leaves alone a PID that is somebody else\'s, and removes the file', async (t) => {
  const dir = runFolder(t);
  const other = await start(t, 'sleep', ['60'], { stdio: 'ignore' });
  const pidFile = path.join(dir, 'api.pid');
  fs.writeFileSync(pidFile, `${other.pid}\n`);

  const out = await down(dir);

  assert.match(out, new RegExp(`PID ${other.pid} is not this stack's api`));
  assert.equal(fs.existsSync(pidFile), false);
  // A signal from the script would have ended it before this one.
  const exit = once(other, 'exit');
  other.kill('SIGKILL');
  assert.deepEqual(await exit, [null, 'SIGKILL']);
});

test('down stops the process that runs the stack\'s own binary', async (t) => {
  const dir = runFolder(t);
  // Started as the scripts start it, by its path and with no argument: a shell waits for commands on the open pipe.
  // A link to a binary, not a script, whose arguments would show its interpreter.
  const api = path.join(dir, 'bin', 'api');
  fs.symlinkSync('/bin/bash', api);
  const ours = await start(t, api, [], { stdio: ['pipe', 'ignore', 'ignore'] });
  const exit = once(ours, 'exit');
  const pidFile = path.join(dir, 'api.pid');
  fs.writeFileSync(pidFile, `${ours.pid}\n`);

  const out = await down(dir);

  assert.match(out, /api stopped/);
  assert.deepEqual(await exit, [null, 'SIGTERM']);
  assert.equal(fs.existsSync(pidFile), false);
});

test('down removes the file of a process that is gone', async (t) => {
  const dir = runFolder(t);
  const gone = await start(t, 'true', [], { stdio: 'ignore' });
  await once(gone, 'exit');
  const pidFile = path.join(dir, 'api.pid');
  fs.writeFileSync(pidFile, `${gone.pid}\n`);

  assert.equal(await down(dir), '');
  assert.equal(fs.existsSync(pidFile), false);
});
