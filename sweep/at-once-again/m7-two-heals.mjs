// Moment 7: Brisa and Folha heal one character at one instant, outside a fight. Repeats 9 and 10: the hurt one is almost whole, so the second heal finds little to give back.
import * as R from './rig.mjs';
const t = await R.table('Duas curas');
for (const [n, c, r] of [['Brisa', 4, 6], ['Folha', 6, 6], ['Brasa', 5, 6], ['Pensa', 5, 5], ['Bruma', 5, 7]]) await R.token(t, n, c, r);
await R.openAll(t); t.prep = R.toSheet;
for (const n of R.NAMES) await R.toSheet(t.p[n], n);
const WHO = ['Brasa', 'Pensa', 'Bruma'];
await R.repeats(t, 'm7', async (i) => {
  await R.rest(t); await R.sleep(500); await R.tidy(t);
  const hurt = WHO[i % 3]; const spell = i % 4 < 2 ? 'Curar Ferimentos' : 'Palavra Curativa';
  const max = (await R.vitalsOf(t, hurt)).hitPointsMax ?? (await R.vitalsOf(t, hurt)).hitPointsCurrent;
  const start = i >= 9 ? max - 5 : 1; await R.adjust(t, hurt, { hitPointsCurrent: start });
  const before = await R.ledger(t);
  const sheet = (n) => t.p[n].getByRole('dialog');
  for (const n of ['Brisa', 'Folha']) {
    await t.p[n].getByRole('button', { name: 'Conjurar fora do combate' }).click();
    await sheet(n).locator('label', { hasText: spell }).first().click();
    await sheet(n).locator('label', { hasText: '1º nível' }).first().click();
    await sheet(n).locator('label', { hasText: hurt }).first().click();
  }
  await R.sleep(500);
  const dir = `${R.OUT}/m7/shots`; if (i === 1 || i === 10) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t); const first = i % 2 ? 0 : 1; const gap = [5, 10, 20, 30, 15][i % 5];
  await R.press(['Brisa', 'Folha'].map((n, k) => ({ page: t.p[n], target: sheet(n).getByRole('button', { name: 'Conjurar e rolar no app' }), lag: k === first ? 0 : gap })));
  await R.settled(rec, 2); R.mustOverlap(rec); await R.sleep(700);
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-after`);
  const asked = { Brisa: await R.question(t.p.Brisa), Folha: await R.question(t.p.Folha) };
  const cmp = await R.compare(t, 14000); rec.stop();
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-end`);
  const after = await R.ledger(t);
const healed = rec.calls.map((c) => (c.answer ? JSON.parse(c.answer).cast.rollTotal : 0)); const due = Math.min(max, start + healed.reduce((x, y) => x + y, 0));
  const used = (v) => (v.spellSlots ?? []).reduce((a, s) => a + (s.used ?? 0), 0);
    return { calls: rec.calls.map(({ answer, ...c }) => ({ ...c, answer: answer?.slice(0, 1500) })), checks: [
    R.check('both accepted', rec.calls.every((c) => c.status === 200), rec.calls.map((c) => [c.who, c.refused?.message])),
    R.check('one slot spent by each', ['Brisa', 'Folha'].every((n) => used(after[n]) - used(before[n]) === 1), ['Brisa', 'Folha'].map((n) => [n, used(before[n]), used(after[n])])),
    R.check('the hit points are the sum of the two heals, cut to the maximum', after[hurt].hitPointsCurrent === due, [start, ...healed, max, after[hurt].hitPointsCurrent]),
  ], hurt, start, max, end: after[hurt].hitPointsCurrent, healed, differs: R.differs(cmp), sheets: asked, note: { hurt, start, max, end: after[hurt].hitPointsCurrent, healed } };
});
await R.finish(t); await t.browser.close();
