// Moment 9: in one short rest the five spend a hit die at one instant.
import * as R from './rig.mjs';
const t = await R.table('Cinco dados de vida');
await R.openAll(t); t.prep = R.toSheet;
for (const n of R.NAMES) await R.toSheet(t.p[n], n);
await R.repeats(t, 'm9', async (i) => {
  await R.rest(t); for (const n of R.NAMES) await R.adjust(t, n, { hitPointsCurrent: i === 10 ? 28 : 3 });
  await R.rest(t, 'SHORT'); await R.sleep(500); await R.tidy(t);
  const before = await R.ledger(t); const sheet = (n) => t.p[n].getByRole('dialog');
  for (const n of R.NAMES) await t.p[n].getByRole('button', { name: 'Gastar dados de vida' }).click();
  const roll = (n) => sheet(n).getByRole('button', { name: /^Rolar d\d+ no app$/ });
  await Promise.all(R.NAMES.map((n) => roll(n).waitFor({ timeout: 8000 }))); await R.sleep(400);
  const dir = `${R.OUT}/m9/shots`; if (i === 1 || i === 10) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t); const lag = R.lags(5, i, 10);
  await R.press(R.NAMES.map((n, k) => ({ page: t.p[n], target: roll(n), lag: lag[k] })));
  await R.settled(rec, 5); R.mustOverlap(rec); await R.sleep(700);
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-after`);
  const asked = Object.fromEntries(await Promise.all(R.NAMES.map(async (n) => [n, await R.question(t.p[n])])));
  const cmp = await R.compare(t, 14000); rec.stop();
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-end`);
  const after = await R.ledger(t); const dice = (v) => JSON.stringify(v.hitDiceUsed ?? 0);
  const checks = [R.check('five accepted', rec.calls.length === 5 && rec.calls.every((c) => c.status === 200), rec.calls.map((c) => [c.who, c.status, c.refused?.message]))];
  for (const n of R.NAMES) {
    const c = rec.calls.find((x) => x.who === n); const a = c?.answer ? JSON.parse(c.answer) : {}; const up = after[n].hitPointsCurrent - before[n].hitPointsCurrent;
    checks.push(R.check(`${n}: the hit points agree with the die`, up === (a.healed ?? 0), [before[n].hitPointsCurrent, after[n].hitPointsCurrent, a.face, a.constitutionModifier, a.songOfRestFace, a.healed]));
    checks.push(R.check(`${n}: one die spent`, dice(before[n]) === "0" && dice(after[n]) === "1", [dice(before[n]), dice(after[n])]));
    checks.push(R.check(`${n}: the page says what came back`, (asked[n] ?? []).some((l) => l.includes(`recuperou ${a.healed ?? 0} PV`)), asked[n]?.filter((l) => /PV|Restam/.test(l))));
  }
  return { calls: rec.calls.map(({ answer, ...c }) => c), checks, differs: R.differs(cmp), sheets: asked, ledger: checks.filter((c) => /agree|spent/.test(c.what)).map((c) => [c.what, c.got]), note: i === 1 ? checks.map((c) => c.got) : undefined };
});
await R.finish(t); await t.browser.close();
