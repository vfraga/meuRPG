// A16-6 to 8: round 1 with each player's own action; the master's undo.
import { evidence, note, key } from './lib.mjs';
import { table, load, F, g as G, fight, attack, cast, settle, end, sameFight, agree, show, entries } from './evening.mjs';
evidence('A16-2-round-one'); const ppl = await table(); const { M } = ppl; const { id, enc } = load(); const g = G(id);
let e = await fight(M, id); console.log('keys', Object.keys(e), JSON.stringify(e.combatants[0]).slice(0, 500));
const o = {}; (await ppl.Z.must(F + 'GetTurnOptions', { campaignId: id, encounterId: enc, combatantId: e.combatants.find((c) => c.label === 'Pensantus').id })); 
let r; if (!(await fight(M, id)).combatants.some((c) => c.actionUsed)) { r = await cast(ppl, id, e, 'Z', 'Pensantus', 'spell:magic-missile', [['Goblin 1', 3]], { slot: { level: 1 } }); note(`Magic Missile: ${r.status} ${r.why}`); }
await settle(ppl, id, ppl.Z, 'Magic Missile damage:'); await sameFight(ppl, id, 'after Magic Missile'); await agree(ppl, id, 'slots');
r = await end(ppl, id, 'Z2'); note(`end from the second device: ${r.status} ${r.why}`);
e = await fight(M, id); note(`now ${show(e)}`);
await attack(ppl, id, e, 'B', 'Quira', 'Bugbear', { name: 'besta', d20: 15 }); await sameFight(ppl, id, 'after Quira'); r = await end(ppl, id, 'B'); note(`end Quira ${r.status} ${r.why}`);
await attack(ppl, id, e, 'A', 'Dorn', 'Goblin 2', { name: 'besta', d20: 18 }); await sameFight(ppl, id, 'after Dorn, meant for Goblin 3');

note('20:25: that hit was meant for Goblin 3: the master undoes, step by step, until Dorn has his action again');
for (let i = 0; i < 4; i++) { const l = await M.must(F + 'ListCombatLog', { campaignId: id, encounterId: enc }); const d = (await fight(M, id)).combatants.find((c) => c.label === 'Dorn'); if (!d.actionUsed || !l.undoableEventId) break; const u = await M.call(F + 'UndoLastAction', g({ encounterId: enc, expectedEventId: l.undoableEventId })); note(`undo: ${u.status} ${u.why}`); }
await sameFight(ppl, id, 'after the undo'); e = await fight(M, id); await attack(ppl, id, e, 'A', 'Dorn', 'Goblin 3', { name: 'besta', d20: 18 }); await sameFight(ppl, id, 'after Dorn again');
const log = await entries(M, id, enc), plog = await entries(ppl.W, id, enc); note(`log lines: master ${log.length}, a player ${plog.length}: ${plog.map((x) => `${x.actorLabel ?? ''}>${x.targetLabel ?? ''} ${x.kind.replace('COMBAT_LOG_KIND_', '')}`).join('; ')}`);
r = await end(ppl, id, 'A'); note(`end Dorn ${r.status} ${r.why}`);
note('Sálvia: Entangle on the two goblins that act next'); e = await fight(M, id); r = await cast(ppl, id, e, 'D', 'Sálvia', 'spell:entangle', [['Goblin 1'], ['Goblin 2']], { slot: { level: 1 } }); note(`Entangle: ${r.status} ${r.why}`); await settle(ppl, id, ppl.D, 'waiting damage:'); e = await sameFight(ppl, id, 'after Entangle'); r = await end(ppl, id, 'D'); note(`end Sálvia ${r.status} ${r.why}`); await agree(ppl, id, 'sheets'); await sameFight(ppl, id, 'the goblins act');
process.exit(0);
