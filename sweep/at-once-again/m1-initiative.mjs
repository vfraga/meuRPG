// Moment 1: the five players roll their initiative at one instant.
import * as R from './rig.mjs';
const t = await R.table('Iniciativa');
const goblin = await R.minion(t, 'Goblin', 60);
await R.openAll(t);
await R.repeats(t, 'm1', async (i) => {
  const enc = await R.startFight(t, [{ characterId: goblin }]);
  const buttons = R.NAMES.map((n) => t.p[n].getByRole('button', { name: 'Rolar no app' }));
  await Promise.all(buttons.map((b) => b.waitFor()));
  await R.sleep(500);
  const dir = `${R.OUT}/m1/shots`;
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t);
  const lag = R.lags(5, i, 10);
  await R.press(R.NAMES.map((n, k) => ({ page: t.p[n], target: buttons[k], lag: lag[k] })));
  await R.settled(rec, 5);
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-after`);
  const cmp = await R.compare(t);
  rec.stop();
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-end`);
  const now = await R.encounter(t);
  const checks = [R.check('five calls, all accepted', rec.calls.length === 5 && rec.calls.every((c) => c.status === 200), rec.calls.map((c) => c.status))];
  for (const n of R.NAMES) {
    const c = now.combatants.find((x) => x.label === n);
    const master = cmp.Mestre.words.filter((l) => l.includes(n)).length;
    checks.push(R.check(`${n} has one total`, c.initiative >= 1 + c.initiativeBonus && c.initiative <= 20 + c.initiativeBonus, c.initiative));
    const mine = cmp[n].words.join(' ');
    checks.push(R.check(`${n} reads the own total`, new RegExp(`(^|\\D)${c.initiative}(\\D|$)`).test(mine), [c.initiative, mine.slice(0, 600)]));
    checks.push(R.check('the master reads it', master > 0));
  }
  checks.push(R.check('the master can begin', await t.m.getByRole('button', { name: 'Começar o combate' }).isEnabled()));
  const lines = (await R.log(t, t.m, enc.id)).events ?? [];
  await R.combat(t, t.m, 'EndEncounter', { encounterId: enc.id });
  return { calls: rec.calls, checks, differs: R.differs(cmp), lines: lines.length };
});
await R.finish(t);
await t.browser.close();
