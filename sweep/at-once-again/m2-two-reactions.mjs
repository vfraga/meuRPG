// Moment 2: two players answer the same thing, a reaction each. Odd repeats an attack (Protection and Cutting Words), even ones a spell (two Counterspells).
import * as R from './rig.mjs';
const t = await R.table('Duas reações');
const goblin = await R.minion(t, 'Goblin', 60);
await R.openAll(t);
const AT = { Goblin: [5, 5], Mago: [6, 3], Brisa: [4, 6], Folha: [5, 6], Brasa: [6, 6], Bruma: [8, 6], Pensa: [9, 7] };
await R.repeats(t, 'm2', async (i) => {
  const attack = i % 2 === 1;
  await R.endFight(t); await R.rest(t); await R.sleep(300); await R.tidy(t);
  let enc = await R.startFight(t, [{ characterId: goblin }], ['monster:mage']);
  enc = await R.begin(t, enc, { [attack ? 'Goblin' : 'Mago']: 21, [attack ? 'Mago' : 'Goblin']: 17, Brisa: 10, Pensa: 9, Bruma: 8, Folha: 7, Brasa: 6 }, AT);
  await R.shown(t, enc);
  const before = await R.ledger(t);
  if (attack) await R.combat(t, t.m, 'RollAttack', { encounterId: enc.id, attackerId: R.idOf(enc, 'Goblin'), attackKey: 'basic:0', targetId: R.idOf(enc, 'Folha'), d20Face: 18 });
  else await R.combat(t, t.m, 'CastSpell', { encounterId: enc.id, casterId: R.idOf(enc, 'Mago'), spellKey: 'spell:fireball', slot: { level: 3 }, origin: { col: 8, row: 8 } });
  const open = R.windows(await R.encounter(t));
  const who = attack ? ['Brisa', 'Brasa'] : ['Pensa', 'Bruma'];
  const target = (n) => t.p[n].getByRole('alertdialog').getByRole('button', { name: /^Usar / });
  await Promise.all(who.map((n) => target(n).waitFor({ timeout: 8000 })));
  await R.sleep(400);
  const dir = `${R.OUT}/m2/shots`;
  if (i <= 2 || i >= 9) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t);
  // each order: who presses first swaps, 0 to 40 ms
  const first = Math.floor((i - 1) / 2) % 2; const gap = (first === 0 ? [5, 15, 25] : [2, 4, 6])[Math.floor(Math.random() * 3)]; // the queued one is answered in about 15 ms
  await R.press(who.map((n, k) => ({ page: t.p[n], target: target(n), lag: k === first ? 0 : gap })));
  await R.settled(rec, 2);
  R.mustOverlap(rec);
  await R.sleep(700);
  if (i <= 2 || i >= 9) await R.shots(t, dir, `${i}-after`);
  const asked = Object.fromEntries(await Promise.all(who.map(async (n) => [n, await R.question(t.p[n])])));
  const cmp = await R.compare(t, 14000);
  rec.stop();
  if (i <= 2 || i >= 9) await R.shots(t, dir, `${i}-end`);
  const now = await R.encounter(t); const after = await R.ledger(t);
  const spent = Object.fromEntries(who.map((n) => [n, { reaction: !!now.combatants.find((c) => c.label === n).reactionUsed, before: before[n], after: after[n] }]));
  const slotsUsed = (v) => (v.spellSlots ?? []).reduce((a, s) => a + (s.used ?? 0), 0) + (v.pactSlots?.used ?? 0);
  const dice = (v) => v.resources?.find((r) => /bardic/.test(r.key))?.used ?? 0;
  const log = (await R.lines(t, enc.id)).map((l) => l.reactionTextPt || `${l.kind.slice(16)} ${l.actorLabel ?? ''} ${l.key ?? ''}`);
  const checks = [R.check('every press was accepted', rec.calls.every((c) => c.status === 200), rec.calls.map((c) => [c.who, c.refused?.message]))];
  if (attack) {
    checks.push(R.check('both reactions are spent', who.every((n) => spent[n].reaction), who.map((n) => spent[n].reaction)));
    checks.push(R.check('one die of Inspiration is spent', dice(after.Brisa) === 1, dice(after.Brisa)));
    checks.push(R.check('the attack was rolled once', log.filter((l) => /^ATTACK/.test(l)).length === 1, log));
  } else checks.push(R.check('one Counterspell stopped it, one slot and one reaction are spent', slotsUsed(after.Pensa) + slotsUsed(after.Bruma) === 1 && who.filter((n) => spent[n].reaction).length === 1, [slotsUsed(after.Pensa), slotsUsed(after.Bruma), who.map((n) => spent[n].reaction)]));
  const left = {}; let again;
  for (const n of R.NAMES) left[n] = await R.question(t.p[n]);
  const refused = rec.calls.find((c) => c.refused);
  if (refused && await target(refused.who).count()) { const r2 = R.record(t); await target(refused.who).click(); await R.settled(r2, 1); r2.stop(); again = { who: refused.who, status: r2.calls[0]?.status, message: r2.calls[0]?.refused?.message, reads: await R.question(t.p[refused.who]) }; }
  return { calls: rec.calls, checks, sheets: asked, differs: R.differs(cmp), kind: attack ? 'attack' : 'spell', open, asked, left, again, windowsAtEnd: R.windows(now), log, note: { again: again && [again.who, again.status, again.reads?.[1]], heard: asked.Brisa?.[3], end: R.windows(now), log } };
});
await R.finish(t); await t.browser.close();
