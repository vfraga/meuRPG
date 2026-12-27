// Moment 3: one area (Entangle, cast by the master's druid) asks the five players a saving throw, and the five roll at one instant.
import * as R from './rig.mjs';
const t = await R.table('Cinco testes');
const ogre = await R.minion(t, 'Ogro', 200, 8);
const druid = await R.character(t, t.m, { name: 'Druida', kind: 'BOSS', race: 'race:human', cls: 'class:druid', level: 5, s: [10, 12, 14, 10, 16, 12], skills: ['skill:nature', 'skill:perception'], weapons: [], spells: ['spell:entangle', 'spell:moonbeam'], cantrips: [] });
await R.openAll(t);
await R.repeats(t, 'm3', async (i) => {
  await R.endFight(t); await R.rest(t); await R.sleep(300); await R.tidy(t);
  let enc = await R.startFight(t, [{ characterId: druid }, { characterId: ogre }]);
  enc = await R.begin(t, enc, { Druida: 22, Brisa: 12, Pensa: 11, Bruma: 10, Folha: 9, Brasa: 8, Ogro: 3 }, { Druida: [19, 5], Ogro: [1, 1], Brisa: [4, 6], Pensa: [5, 6], Bruma: [6, 6], Folha: [5, 7], Brasa: [6, 7] });
  await R.shown(t, enc);
  await R.combat(t, t.m, 'CastSpell', { encounterId: enc.id, casterId: R.idOf(enc, 'Druida'), spellKey: 'spell:entangle', slot: { level: 1 }, origin: { col: 5, row: 6 } });
  const roll = (n) => t.p[n].getByRole('button', { name: 'Rolar no app' });
  await Promise.all(R.NAMES.map((n) => roll(n).waitFor({ timeout: 8000 })));
  const open = R.windows(await R.encounter(t));
  await R.sleep(400);
  const dir = `${R.OUT}/m3/shots`;
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t); const lag = R.lags(5, i, 10);
  await R.press(R.NAMES.map((n, k) => ({ page: t.p[n], target: roll(n), lag: lag[k] })));
  await R.settled(rec, 5); R.mustOverlap(rec); await R.sleep(700);
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-after`);
  const asked = Object.fromEntries(await Promise.all(R.NAMES.map(async (n) => [n, await R.question(t.p[n])])));
  const cmp = await R.compare(t, 14000); rec.stop();
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-end`);
  const now = await R.encounter(t); const log = await R.lines(t, enc.id);
  const checks = [R.check('five calls accepted', rec.calls.length === 5 && rec.calls.every((c) => c.status === 200), rec.calls.map((c) => [c.who, c.status, c.refused?.message])), R.check('no question is left', R.windows(now).length === 0, R.windows(now))];
  for (const n of R.NAMES) {
    const c = now.combatants.find((x) => x.label === n); const held = JSON.stringify(c).match(/RESTRAINED|restrained|Impedid/) !== null;
    const says = (asked[n] ?? []).join(' ');
    const saves = log.filter((l) => l.targetLabel === n && /SAVED|SAVE_FAILED/.test(l.effect?.change ?? ''));
    checks.push(R.check(`${n}: one line for the save`, saves.length === 1, saves.map((l) => l.kind)));
    checks.push(R.check(`${n}: the sheet and the state agree`, saves[0] && /SAVED$/.test(saves[0].effect.change) === /Passou/.test(says) && /Passou/.test(says) === !held, [says, c.conditionNamesPt]));
  }
  checks.push(R.check('the master can pass the turn', await t.m.getByRole('button', { name: 'Próximo turno' }).isEnabled()));
  return { calls: rec.calls, checks, differs: R.differs(cmp), left: await R.leftAsking(t), open, sheets: asked, log: log.map((l) => JSON.stringify(l).slice(0, 500)), note: undefined };
});
await R.finish(t); await t.browser.close();
