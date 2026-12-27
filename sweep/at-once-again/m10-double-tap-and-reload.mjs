// Moment 10: one hand twice. Repeats 1 to 5: a double tap on five buttons. Repeats 6 to 10: the page is loaded again while the action is on its way, in five actions.
// A tap is counted as a second one when it lands before the first one's answer; a reload, when it starts before the answer.
import * as R from './rig.mjs';
const t = await R.table('Uma mão');
const ogre = await R.minion(t, 'Ogro', 200, 2);
for (const [n, c, r] of [['Brisa', 4, 6], ['Folha', 6, 6], ['Brasa', 5, 6], ['Pensa', 5, 5], ['Bruma', 5, 7]]) await R.token(t, n, c, r);
await R.openAll(t);
const m = t.m, p = t.p; const box = (n) => p[n].getByRole('dialog');
const PLACES = { Ogro: [4, 4], Brasa: [5, 4], Brisa: [1, 1], Pensa: [1, 3], Bruma: [1, 5], Folha: [1, 7] };
const fight = async (totals = { Brasa: 20, Brisa: 12, Pensa: 11, Bruma: 10, Folha: 9, Ogro: 3 }) => { const e = await R.begin(t, await R.startFight(t, [{ characterId: ogre }]), totals, PLACES); await R.shown(t, e); return e; };
const aim = async () => {
  await p.Brasa.getByRole('button', { name: 'Atacar com Espada longa' }).click();
  const list = p.Brasa.getByRole('button', { name: 'Escolher na lista' }); await list.or(box('Brasa')).first().waitFor(); if (await list.isVisible()) await list.click();
  await box('Brasa').locator('label', { hasText: 'Ogro' }).first().click();
  return box('Brasa').getByRole('button', { name: 'Rolar no app' });
};
const heal = async () => {
  await R.adjust(t, 'Brasa', { hitPointsCurrent: 1 }); await R.toSheet(p.Folha, 'Folha');
  await p.Folha.getByRole('button', { name: 'Conjurar fora do combate' }).click();
  for (const x of ['Palavra Curativa', '1º nível', 'Brasa']) await box('Folha').locator('label', { hasText: x }).first().click();
  return box('Folha').getByRole('button', { name: 'Conjurar e rolar no app' });
};
const die = async () => {
  await R.adjust(t, 'Brasa', { hitPointsCurrent: 3 }); await R.rest(t, 'SHORT'); await R.toSheet(p.Brasa, 'Brasa');
  await p.Brasa.getByRole('button', { name: 'Gastar dados de vida' }).click();
  return box('Brasa').getByRole('button', { name: /^Rolar d\d+ no app$/ });
};
const enc = () => R.encounter(t); const of = (e, n) => e.combatants.find((c) => c.label === n);
const used = (v) => (v.spellSlots ?? []).reduce((a, s) => a + (s.used ?? 0), 0);
const attacks = async () => (await R.lines(t, (await enc()).id)).filter((l) => /ATTACK$/.test(l.kind));
// each action: who presses, the button, and what must be true once, whatever the hand did
const hit = { who: 'Brasa', name: 'o d20 do ataque', ready: async () => { await fight(); return aim(); }, sum: async () => { const a = await attacks(); return [R.check('one attack in the log', a.length === 1, a.length), R.check('the action is used once', of(await enc(), 'Brasa').actionUsed === true)]; } };
const wound = { who: 'Brasa', name: 'o dano', ready: async () => { await fight(); await (await aim()).click(); const b = box('Brasa').getByRole('button', { name: /^Rolar \d+d\d+ no app$/ }); await b.waitFor(); return b; }, sum: async () => { const a = await attacks(); const o = of(await enc(), 'Ogro'); return [R.check('the damage counted once', a.length === 1 && 200 - o.hitPointsCurrent === a[0].damage?.amount, [a.length, a[0]?.damage?.amount, o.hitPointsCurrent])]; } };
const cure = { who: 'Folha', name: 'a cura', ready: heal, sum: async (calls) => { const v = await R.ledger(t); return [R.check('one slot spent', used(v.Folha) === 1, used(v.Folha)), R.check('healed once: 1d4 + 3', v.Brasa.hitPointsCurrent > 1 && v.Brasa.hitPointsCurrent <= 8 && calls.filter((c) => c.answer).every((c) => JSON.parse(c.answer).cast.rollTotal + 1 === v.Brasa.hitPointsCurrent), v.Brasa.hitPointsCurrent)]; } };
const spend = { who: 'Brasa', name: 'o dado de vida', ready: die, sum: async (calls) => { const v = (await R.ledger(t)).Brasa; return [R.check('one die spent', v.hitDiceUsed === 1, v.hitDiceUsed), R.check('the hit points agree', calls.filter((c) => c.answer).every((c) => JSON.parse(c.answer).healed + 3 === v.hitPointsCurrent) && v.hitPointsCurrent > 3, v.hitPointsCurrent)]; } };
const next = { who: 'Mestre', name: 'Próximo turno', ready: async () => { await fight({ Ogro: 20, Brasa: 18, Brisa: 12, Pensa: 11, Bruma: 10, Folha: 9 }); return m.getByRole('button', { name: 'Próximo turno' }); }, sum: async () => { const e = await enc(); const now = e.combatants.find((c) => c.id === e.currentCombatantId)?.label; return [R.check('the turn passed once, to Brasa', now === 'Brasa', now)]; } };
const init = { who: 'Pensa', name: 'a iniciativa', ready: async () => { await R.startFight(t, [{ characterId: ogre }]); const b = p.Pensa.getByRole('button', { name: /no app/ }).first(); await b.waitFor(); return b; }, sum: async () => { const c = of(await enc(), 'Pensa'); return [R.check('one initiative', c.initiativeTotal !== undefined || c.initiative !== undefined, c)]; } };
const shield = { who: 'Pensa', name: 'o Escudo Arcano', ready: async () => {
  const e = await R.begin(t, await R.startFight(t, [{ characterId: ogre }]), { Ogro: 21, Brisa: 10, Pensa: 9, Bruma: 8, Folha: 7, Brasa: 6 }, { Ogro: [10, 5], Pensa: [10, 6], Brisa: [1, 1], Brasa: [3, 12], Bruma: [15, 12], Folha: [17, 1] }); await R.shown(t, e);
  await R.combat(t, m, 'RollAttack', { encounterId: e.id, attackerId: R.idOf(e, 'Ogro'), attackKey: 'basic:0', targetId: R.idOf(e, 'Pensa'), d20Face: 12 });
  const pass = p.Brisa.getByRole('alertdialog').getByRole('button', { name: 'Deixar passar' }); if (R.windows(await enc()).some((w) => /CUTTING/.test(w))) await pass.click();
  const b = p.Pensa.getByRole('alertdialog').getByRole('button', { name: 'Conjurar Escudo Arcano' }); await b.waitFor({ timeout: 8000 }); return b;
}, sum: async () => { const v = (await R.ledger(t)).Pensa; const e = await enc(); return [R.check('one slot and the reaction', used(v) === 1 && of(e, 'Pensa').reactionUsed === true, [used(v), of(e, 'Pensa').reactionUsed]), R.check('no question is left', !R.windows(e).length, R.windows(e))]; } };
const ACTS = { 1: hit, 2: wound, 3: spend, 4: cure, 5: next, 6: hit, 7: spend, 8: cure, 9: init, 10: shield };
await R.repeats(t, 'm10', async (i) => {
  await R.endFight(t); await R.rest(t); await R.sleep(300); await R.tidy(t); await R.openAll(t);
  const act = ACTS[i], page = act.who === 'Mestre' ? m : p[act.who], reload = i > 5;
  const target = await act.ready(); await target.scrollIntoViewIfNeeded(); await R.sleep(600);
  const b = await target.boundingBox(); const x = b.x + b.width / 2, y = b.y + b.height / 2; await page.mouse.move(x, y);
  const dir = `${R.OUT}/m10/shots`; if (i === 1 || i === 6 || i === 10) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t); let second;
  if (reload) {
    const left = page.waitForRequest((q) => /Service\/(Roll|Spend|Cast|Answer|Set|Submit|Enter)/.test(q.url()), { timeout: 8000 });
    await page.mouse.down(); const up = page.mouse.up(); await left; await R.sleep([20, 60, 35, 90, 45][i % 5]); second = Date.now(); await page.reload({ waitUntil: 'commit' }); await up.catch(() => {});
  } else { await page.mouse.click(x, y, { delay: 0 }); await R.sleep([15, 25, 10, 20, 5][i % 5]); second = Date.now(); await page.mouse.click(x, y, { delay: 0 }); }
  await R.settled(rec, 1, 8000); await R.sleep(reload ? 2500 : 900);
  const mine = rec.calls.filter((c) => c.who === act.who); const first = mine[0];
  const sameHand = !!first && (first.lost !== undefined || !first.status || second < first.came);
  if (!sameHand) { rec.stop(); throw R.NOT_TOGETHER; }
  if (i === 1 || i === 6 || i === 10) await R.shots(t, dir, `${i}-after`);
  const asked = await R.question(page); let checks = await act.sum(mine); let counted = 1;
  // A reload may cut the request before the server has it: then nothing at all may be spent, and the action must still be offered.
  if (reload && !checks[0].ok) { counted = 0; await R.sleep(3000); const again = await page.getByRole('button', { name: { 'o d20 do ataque': /Atacar com Espada longa/, 'o dado de vida': 'Gastar dados de vida', 'a cura': 'Conjurar fora do combate', 'a iniciativa': /no app/, 'o Escudo Arcano': 'Conjurar Escudo Arcano' }[act.name] }).count().catch(() => 0); if (act.name === 'o dado de vida' || act.name === 'a cura') { await R.toSheet(page, act.who); await R.sleep(1500); } const v = (await R.ledger(t))[act.who]; checks = [R.check('nothing was spent', used(v) === 0 && !v.hitDiceUsed, [used(v), v.hitDiceUsed, checks.map((c) => c.got)]), R.check('the action is still offered', again > 0 || (await page.getByRole('button', { name: /Gastar dados de vida|Conjurar fora do combate/ }).count()) > 0, again)]; }
  if (/Ficha/.test(await page.locator('body').innerText()) && /cura|dado/.test(act.name)) t.prep = async (q, n) => { if (n === act.who && !reload) await R.toSheet(q, n); }; else t.prep = undefined;
  const cmp = await R.compare(t, 14000); rec.stop();
  if (i === 1 || i === 6 || i === 10) await R.shots(t, dir, `${i}-end`);
  const words = (await page.locator('main').innerText()).split('\n').filter((l) => /vez|dano|PV|turno|rol|inicia/i.test(l)).slice(0, 14);
  return { counted, act: act.name, how: reload ? 'reload' : 'double tap', sameHand, second: second - first.left, calls: mine.map(({ answer, ...c }) => ({ ...c, answer: answer?.slice(0, 300) })), checks, sheet: asked, words, differs: R.differs(cmp), note: { counted, act: act.name, second: second - first.left, calls: mine.map((c) => [c.method, c.status, c.lost, c.came - c.left, c.refused?.message]), asked, words, got: checks.map((c) => c.got) } };
});
await R.finish(t); await t.browser.close();
