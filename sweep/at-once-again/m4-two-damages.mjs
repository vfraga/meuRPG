// Moment 4: in a shared turn, two players roll the damage of a hit on the same creature at one instant. Repeats 8 to 10: the first damage already kills it.
import * as R from './rig.mjs';
const t = await R.table('Dois danos');
const big = await R.minion(t, 'Ogro', 200, 8);
const weak = await R.minion(t, 'Goblin', 2, 8);
await R.openAll(t);
const WEAPON = { Pensa: 'equipment:dagger', Brasa: 'equipment:longsword', Brisa: 'equipment:dagger', Bruma: 'equipment:dagger', Folha: 'equipment:quarterstaff' };
const PAIRS = [['Pensa', 'Brasa'], ['Brasa', 'Folha'], ['Brisa', 'Bruma'], ['Folha', 'Pensa'], ['Bruma', 'Brasa']];
await R.repeats(t, 'm4', async (i) => {
  await R.endFight(t); await R.sleep(300); await R.tidy(t);
  const foe = i >= 8 ? 'Goblin' : 'Ogro';
  let enc = await R.startFight(t, [{ characterId: i >= 8 ? weak : big }]);
  enc = await R.begin(t, enc, { Brisa: 12, Pensa: 12, Bruma: 12, Folha: 12, Brasa: 12, [foe]: 3 }, { [foe]: [4, 4], Brisa: [3, 5], Pensa: [4, 5], Bruma: [5, 5], Folha: [3, 4], Brasa: [5, 4] });
  await R.shown(t, enc);
  const who = PAIRS[(i - 1) % 5];
  for (const n of who) await R.combat(t, t.p[n], 'RollAttack', { encounterId: enc.id, attackerId: R.idOf(enc, n), attackKey: WEAPON[n], targetId: R.idOf(enc, foe), d20Face: 15 });
  for (const n of who) await t.p[n].getByRole('button', { name: 'Rolar o dano' }).click();
  const roll = (n) => t.p[n].getByRole('dialog').getByRole('button', { name: /^Rolar .* no app$/ });
  await Promise.all(who.map((n) => roll(n).waitFor({ timeout: 8000 })));
  await R.sleep(500);
  const dir = `${R.OUT}/m4/shots`; const look = i === 1 || i === 8 || i === 10;
  if (look) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t); const first = Math.floor((i - 1) / 2) % 2; const gap = [4, 12, 20, 30, 8][i % 5];
  await R.press(who.map((n, k) => ({ page: t.p[n], target: roll(n), lag: k === first ? 0 : gap })));
  await R.settled(rec, 2); R.mustOverlap(rec); await R.sleep(700);
  if (look) await R.shots(t, dir, `${i}-after`);
  const asked = Object.fromEntries(await Promise.all(who.map(async (n) => [n, await R.question(t.p[n])])));
  const cmp = await R.compare(t, 14000); rec.stop();
  if (look) await R.shots(t, dir, `${i}-end`);
  const now = await R.encounter(t); const log = await R.lines(t, enc.id);
  const c = now.combatants.find((x) => x.label === foe); const had = i >= 8 ? 2 : 200;
  const damage = log.filter((l) => l.damage); const sums = damage.map((l) => l.damage.amount);
  const applied = damage.filter((l) => /APPLIED/.test(l.damage.status)).length;
  return { calls: rec.calls, checks: [
    R.check('both accepted', rec.calls.every((x) => x.status === 200), rec.calls.map((x) => [x.who, x.refused?.message])),
    R.check('one damage for each', damage.length === 2 && applied === 2, damage.map((l) => [l.actorLabel, l.damage.status, l.damage.amount])),
    R.check('the hit points left are right', typeof sums[0] === 'number' && (c?.hitPointsCurrent ?? 0) === Math.max(0, had - sums.reduce((a, b) => a + b, 0)), [had, c?.hitPointsCurrent, sums]),
  ], differs: R.differs(cmp), left: await R.leftAsking(t), sheets: asked, pending: now.pendingDamages, log: log.map((l) => JSON.stringify(l).slice(0, 600)), note: { asked: Object.values(asked).map((a) => a?.slice(-8)), hp: c?.hitPointsCurrent, sums } };
});
await R.finish(t); await t.browser.close();
