// Moment 5: a hit on Pensa asks him for Shield, and the master answers for him while he answers.
// Repeats 1 to 5: about 11 s after the question came. Repeats 6 to 10: at about 30 s, when the master's page passes it by itself.
// In 6 to 10 both pages' counts are read at 12, 20 and 28 s; Pensa's page is loaded again at 15 s in repeat 7, the master's in repeat 8.
import * as R from './rig.mjs';
const t = await R.table('O mestre responde');
const goblin = await R.minion(t, 'Goblin', 60);
await R.openAll(t);
const m = t.m, p = t.p.Pensa;
let passAt = 30300; // when the automatic pass left, after the opening (learnt from the repeats before)
const counts = (page) => page.evaluate(() => { const s = document.body.innerText; const n = [...s.matchAll(/passa(?:rá)? sozinh[oa] em ([^\n.]*?\d+ s)/gi)].map((x) => x[1]); return n.length ? [...new Set(n)] : s.split('\n').filter((l) => /reação|sem resposta|respond|esper/i.test(l)).slice(0, 5); });
await R.repeats(t, 'm5', async (i) => {
  const late = i > 5;
  await R.endFight(t); await R.rest(t); await R.sleep(300); await R.tidy(t);
  let enc = await R.startFight(t, [{ characterId: goblin }]);
  enc = await R.begin(t, enc, { Goblin: 21, Brisa: 10, Pensa: 9, Bruma: 8, Folha: 7, Brasa: 6 }, { Goblin: [10, 5], Pensa: [10, 6], Brisa: [1, 1], Brasa: [3, 12], Bruma: [15, 12], Folha: [17, 1] });
  // Brisa could answer the same attack with Cutting Words: she reacts no more this round.
  await R.shown(t, enc);
  const rolled = R.combat(t, m, 'RollAttack', { encounterId: enc.id, attackerId: R.idOf(enc, 'Goblin'), attackKey: 'basic:0', targetId: R.idOf(enc, 'Pensa'), d20Face: 12 });
  const sheet = p.getByRole('alertdialog');
  const brisa = t.p.Brisa.getByRole('alertdialog').getByRole('button', { name: 'Deixar passar' });
  await rolled;
  if (R.windows(await R.encounter(t)).some((w) => /CUTTING/.test(w))) await brisa.click();
  await sheet.getByRole('button', { name: 'Conjurar Escudo Arcano' }).waitFor({ timeout: 8000 });
  const came = Date.now();
  const w = (await R.encounter(t)).reactionWindows.find((x) => /SHIELD/.test(x.kind)); const opened = Date.now() - Number(w.openMs ?? 0);
  const at = (ms) => R.sleep(came + ms - Date.now());
  const dir = `${R.OUT}/m5/shots`; const look = i === 1 || i === 6 || i === 10;
  if (look) await R.shots(t, dir, `${i}-before`);
  const clock = [];
  const read = async (sec) => { await at(sec * 1000); const mine = Date.now() - came; const [mestre, pensa] = await Promise.all([counts(m), counts(p)]); clock.push({ sec, mine, mestre, pensa, server: Date.now() - opened }); if (look) await R.shots(t, dir, `${i}-at${sec}s`); };
  let rec; const player = (name) => sheet.getByRole('button', { name });
  if (!late) {
    await at(10300);
    const seen = await counts(m); // which question the master's page shows once the 10 s are over
    const use = i % 2 === 1; const mine = i === 5 ? 'Deixar passar' : 'Conjurar Escudo Arcano';
    const master = m.getByRole('button', { name: use ? /^(shield )?Usar( Escudo Arcano)?( pel[oa] .*)?$/ : /^(close )?(Não usar|Deixar passar)( pel[oa] .*)?$/ }).first();
    clock.push({ buttons: (await m.getByRole('button').allInnerTexts()).filter((x) => /usar|passar/i.test(x)), seen });
    rec = R.record(t); const first = i % 2; const gap = [10, 20, 30, 15, 5][i - 1];
    await R.press([{ page: m, target: master, lag: first === 1 ? 0 : gap }, { page: p, target: player(mine), lag: first === 0 ? 0 : gap }]);
  } else {
    await read(12);
    if (i === 7 || i === 8) { await at(15000); const pg = i === 7 ? p : m; await pg.reload(); await R.sleep(100); }
    await read(20); await read(28);
    rec = R.record(t);
    const target = player('Conjurar Escudo Arcano'); const still = await target.count();
    if (still) {
      const b = await target.boundingBox(); await p.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
      const tap = () => Promise.all([p.mouse.down(), p.mouse.up()]);
      if (i % 2 === 0) await new Promise((done) => { const on = (q) => { if (/AnswerReaction$/.test(q.url())) { m.off('request', on); tap().then(done); } }; m.on('request', on); setTimeout(() => { m.off('request', on); done(); }, 12000); });
else { // the player first: the master's pass is held on its way (a slow network) until the player's answer has left
        await m.route(/AnswerReaction$/, async (r) => { const left = p.waitForRequest(/AnswerReaction$/, { timeout: 5000 }).catch(() => {}); await Promise.all([tap(), left]); await R.sleep(25); await r.continue(); }, { times: 1 }); await m.waitForRequest(/AnswerReaction$/, { timeout: 12000 }).catch(() => {}); }
    }
  }
  await R.settled(rec, 2, late ? 6000 : 20000); await R.sleep(700);
  const auto = rec.calls.find((c) => c.who === 'Mestre'); if (late && auto) passAt = auto.left - opened;
  if (!R.together(rec.calls).length) { if (late) console.log('   not together:', JSON.stringify(rec.calls.map((c) => [c.who, c.left - opened, c.came - opened])), JSON.stringify(clock.map((c) => [c.sec, c.mine, c.mestre, c.pensa]))); R.mustOverlap(rec); }
  if (look) await R.shots(t, dir, `${i}-after`);
  const asked = { Pensa: await R.question(p), Mestre: await R.question(m) };
  const masterReads = (await m.locator('main').innerText()).split('\n').filter((l) => /respond|Escudo|passou/i.test(l)).slice(0, 8);
  const cmp = await R.compare(t, 14000); rec.stop();
  if (look) await R.shots(t, dir, `${i}-end`);
  const now = await R.encounter(t); const v = (await R.ledger(t)).Pensa; const log = await R.lines(t, enc.id);
  const slots = (v.spellSlots ?? []).reduce((a, s) => a + (s.used ?? 0), 0); const spent = !!now.combatants.find((c) => c.label === 'Pensa').reactionUsed;
  const winner = rec.calls.find((c) => c.status === 200); const used = /"answer":"REACTION_CHOICE_USE"|CHOICE_USE/.test(winner?.body ?? '') || undefined;
  const hit = log.find((l) => /ATTACK$/.test(l.kind));
  return { calls: rec.calls, clock, cameAfterOpen: came - opened, passAt: late ? auto && auto.left - opened : undefined, checks: [
    R.check('one answer counts, the other is refused', rec.calls.filter((c) => c.status === 200).length === 1, rec.calls.map((c) => [c.who, c.status, c.refused?.message])),
    R.check('slot and reaction agree: both spent or neither', slots <= 1 && (slots === 1) === spent, [slots, spent]),
    R.check('the attack agrees with it', (hit?.outcome === 'ATTACK_OUTCOME_MISS') === spent, [hit?.outcome, spent]),
    R.check('no question is left', !R.windows(now).length, R.windows(now)),
  ], differs: R.differs(cmp), sheets: asked, masterReads, winner: winner?.who, left: await R.leftAsking(t), log: log.map((l) => l.reactionTextPt || `${l.kind.slice(16)} ${l.outcome ?? ''}`), note: { clock: clock.map((c) => c.sec ? [c.sec, c.mine, c.mestre, c.pensa] : c), pass: auto && auto.left - opened, winner: winner?.who, spent, slots, pensa: asked.Pensa, masterReads } };
});
await R.finish(t); await t.browser.close();
