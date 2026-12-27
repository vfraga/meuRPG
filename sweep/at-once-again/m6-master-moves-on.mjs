// Moment 6: it is Brasa's turn and Brasa rolls, while the master ends the turn (odd repeats) or undoes the last action (even repeats).
// 1, 3, 5, 7, 9: the attack's d20 against "Passar a vez". 2, 6, 10: the damage against undoing that attack. 4, 8: the d20 against undoing the move before it.
import * as R from './rig.mjs';
const t = await R.table('O mestre segue');
const ogre = await R.minion(t, 'Ogro', 200, 2); await R.openAll(t);
const m = t.m, p = t.p.Brasa; const sheet = p.getByRole('dialog');
t.prep = async (q, n) => { if (n === 'Mestre' && (await m.getByRole('heading', { name: 'Registro do combate' }).or(m.getByText('Registro do combate', { exact: true })).count())) await q.getByRole('button', { name: /Registro/ }).first().click(); }; // the log is open on the fresh page too
const fold = m.getByRole('button', { name: /Registro/ });
await R.repeats(t, 'm6', async (i) => {
  await R.endFight(t); await R.rest(t); await R.sleep(300); await R.tidy(t);
  const turn = i % 2 === 1; const damage = [2, 6, 10].includes(i);
  let enc = await R.startFight(t, [{ characterId: ogre }]);
  enc = await R.begin(t, enc, { Brasa: 20, Brisa: 12, Pensa: 11, Bruma: 10, Folha: 9, Ogro: 3 }, { Ogro: [4, 4], Brasa: turn ? [5, 4] : [6, 4], Brisa: [1, 1], Pensa: [1, 3], Bruma: [1, 5], Folha: [1, 7] });
  await R.shown(t, enc); const moves = !turn;
  if (moves) { const moved = await R.combat(t, p, 'MoveCombatant', { encounterId: enc.id, combatantId: R.idOf(enc, 'Brasa'), col: 5, row: 4 }, true); if (!moved.ok) throw new Error(JSON.stringify(moved.json).slice(0, 300)); }
  await R.sleep(1200); // a move reaches the pages as a new square, not as a new revision
  await p.getByRole('button', { name: 'Atacar com Espada longa' }).click();
  const list = p.getByRole('button', { name: 'Escolher na lista' }); await list.or(sheet).first().waitFor(); if (await list.isVisible()) await list.click();
  await sheet.locator('label', { hasText: 'Ogro' }).first().click();
  if (damage) { await sheet.getByRole('button', { name: 'Rolar no app' }).click(); await sheet.getByRole('button', { name: /^Rolar \d+d\d+ no app$/ }).waitFor({ timeout: 8000 }); }
  if (turn) await m.getByRole('button', { name: 'Próximo turno' }).click();
  else { if (!(await m.getByRole('button', { name: 'Desfazer última ação' }).count())) await fold.first().click(); await m.getByRole('button', { name: 'Desfazer última ação' }).click(); }
  await R.sleep(500);
  const master = m.getByRole('button', { name: turn ? /^Passar a vez$/ : /^Desfazer$/ });
  const asked0 = (await m.locator('main').innerText()).split('\n').filter((l) => /Passar a vez|Desfazer o|dano|falta/i.test(l));
  const dir = `${R.OUT}/m6/shots`; const look = i <= 4 || i >= 9; if (look) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t); const first = process.env.FIRST ? Number(process.env.FIRST) : Math.floor((i - 1) / 2) % 2; const gap = [6, 3, 10, 4, 15][i % 5];
  await R.press([{ page: m, target: master, lag: first === 0 ? 0 : gap }, { page: p, target: sheet.getByRole('button', { name: damage ? /^Rolar \d+d\d+ no app$/ : 'Rolar no app' }), lag: first === 1 ? 0 : gap }]);
  await R.settled(rec, 2); R.mustOverlap(rec); await R.sleep(900);
  if (look) await R.shots(t, dir, `${i}-after`);
  const asked = { Brasa: await R.question(p), Mestre: (await m.locator('main').innerText()).split('\n').filter((l) => /Passar|Desfa|desfeit|dano|falta|ataca|turno|vez/i.test(l)).slice(0, 14) };
  const cmp = await R.compare(t, 14000); rec.stop();
  if (look) await R.shots(t, dir, `${i}-end`);
  const now = await R.encounter(t); const log = await R.lines(t, enc.id); const b = now.combatants.find((c) => c.label === 'Brasa'), o = now.combatants.find((c) => c.label === 'Ogro');
  const state = { turnOf: now.combatants.find((c) => c.id === now.currentCombatantId)?.label ?? now.turnCombatantId, round: now.round, brasa: { actionUsed: b.actionUsed, moved: b.movementUsedDft }, ogro: o.hitPointsCurrent, pending: (now.pendingDamages ?? []).map((d) => [d.status, d.amount]) };
  const page = (await p.locator('main').innerText()).split('\n').filter((l) => /vez|Ação|dano|turno/i.test(l)).slice(0, 8);
  return { calls: rec.calls, kind: [turn ? 'turn' : 'undo', damage ? 'damage' : 'd20'], checks: [R.check('at least one accepted', rec.calls.some((c) => c.status === 200))], state, page, asked0, sheets: asked, left: await R.leftAsking(t), differs: R.differs(cmp), log: log.map((l) => JSON.stringify(l).slice(0, 700)), note: { kind: [turn, damage], state, asked0, asked, page, log: log.map((l) => [l.kind.slice(16), l.outcome, l.damage?.status, l.damage?.amount, l.undone]) } };
});
await R.finish(t); await t.browser.close();
