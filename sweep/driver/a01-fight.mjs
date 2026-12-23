// A01-14, 16, 18, 20, 22: late join in a fight, the phone that slept, two tabs, the session ended in a fight and opened again, one device signed out.
import { people, FOUR, key, evidence, note, sleep, character, join, state } from './lib.mjs';
import { party, SHEETS } from './party.mjs';
const P = 'play.v1.PlayService/', F = 'play.v1.CombatService/', I = 'identity.v1.IdentityService/';
evidence('A01-fight');
const ppl = await people({ ...FOUR, P1b: 'Jogador Teste' }); const { M, P1, P2, P3, P1b } = ppl;
const show = (t, r, n = 260) => console.log(`  ${t}: ${r.status} ${r.ok ? JSON.stringify(r.b).slice(0, n) : r.why}`);
const { id, ch } = await party(ppl, 'A01 Combate', { who: ['P1', 'P2'] });
const enc = async (p) => (await p.call(F + 'GetEncounter', { campaignId: id }, { quiet: true })).b.encounter;
const order = (e) => e && `round ${e.round} rev ${e.revision} now ${e.combatants?.find((c) => c.id === e.currentCombatantId)?.label ?? (e.masterTurn ? 'master' : '?')} :: ` + e.combatants.map((c) => `${c.label}${c.hidden ? '(hidden)' : ''} ${c.initiative ?? '-'} ${c.hitPointsCurrent ?? c.state?.replace('COMBATANT_STATE_', '')} ${(c.conditions ?? []).join('/')}`).join('; ');
const three = async (t, o = { M, P1, P2 }) => { note(t); for (const [n, p] of Object.entries(o)) console.log(`  ${n}: ${order(await enc(p))}`); };
let e = (await M.must(F + 'StartEncounter', { campaignId: id, idempotencyKey: key(), name: 'Emboscada', participants: [{ characterId: ch.P1, count: 1 }, { characterId: ch.P2, count: 1 }], monsters: [{ creatureKey: 'monster:goblin', count: 2 }], monstersHidden: false, mode: 'ENCOUNTER_MODE_THEATRE' })).encounter;
const by = (l) => e.combatants.find((c) => c.label.startsWith(l));
const [w, s] = [by('Pensantus').id, by('Sálvia').id];
await P1.must(F + 'SubmitInitiative', { campaignId: id, encounterId: e.id, combatantId: w, idempotencyKey: key(), d20Face: 20 });
show('initiative again with another number', await P1b.call(F + 'SubmitInitiative', { campaignId: id, encounterId: e.id, combatantId: w, idempotencyKey: key(), d20Face: 3 }), 60);
await P2.must(F + 'SubmitInitiative', { campaignId: id, encounterId: e.id, combatantId: s, idempotencyKey: key(), d20Face: 2 });
e = (await M.must(F + 'BeginCombat', { campaignId: id, encounterId: e.id, idempotencyKey: key() })).encounter;
await three('the fight begins');
const goblin = e.combatants.find((c) => c.label.startsWith('Goblin')).id;

note('18 two tabs: the same attack, two keys, at the same moment');
const cast = (p) => p.call(F + 'CastSpell', { campaignId: id, encounterId: e.id, casterId: w, spellKey: 'spell:magic-missile', slot: { level: 1 }, targets: [{ combatantId: goblin, darts: 3 }], idempotencyKey: key(), rollInApp: true });
(await Promise.all([cast(P1), cast(P1b)])).forEach((r, i) => show(`cast ${i ? 'tab 2' : 'tab 1'}`, r, 80));
console.log('  slots', JSON.stringify((await P1.must(P + 'GetLiveSession', { campaignId: id })).vitals[0].spellSlots));
await three('after the two tabs');
note('two taps on "end the turn"');
(await Promise.all([P1, P1b].map((p) => p.call(F + 'EndTurn', { campaignId: id, encounterId: e.id, idempotencyKey: key(), expectedCombatantId: w, expectedRound: 1 })))).forEach((r) => show('end turn', r, 60));
await three('after the double end');

note('16 the phone of P1 sleeps; the master hurts and poisons Pensantus');
show('damage', await M.call(F + 'AdjustCombatantHitPoints', { campaignId: id, encounterId: e.id, combatantId: w, idempotencyKey: key(), damage: 7 }), 40);
show('poison', await M.call(F + 'SetCombatantConditions', { campaignId: id, encounterId: e.id, combatantId: w, idempotencyKey: key(), conditions: { conditions: ['condition:poisoned'] } }), 40);
const st = P1.watch(id); await sleep(400); console.log('  P1 wakes, stream', st.kinds().join(',')); st.stop();
await three('16 after waking');

note('14 P3 arrives late: invite, character, into the fight');
await join(M, P3, id); const c3 = await character(P3, id, SHEETS.P3); show('P3 character', { ...c3, b: c3.b.character?.state });
await three('P3 before being added', { P3 });
show('M adds P3', await M.call(F + 'AddCombatants', { campaignId: id, encounterId: e.id, idempotencyKey: key(), participants: [{ characterId: c3.b.character?.id, count: 1 }] }), 60);
const e3 = await enc(P3); const c = e3?.combatants?.find((x) => x.label === 'Toren'); console.log('  P3 combatant', JSON.stringify(c)?.slice(0, 200));
if (c) show('P3 initiative', await P3.call(F + 'SubmitInitiative', { campaignId: id, encounterId: e.id, combatantId: c.id, idempotencyKey: key(), rollInApp: true }), 60);
await three('14 after the arrival', { M, P1, P2, P3 });
show('P3 session', await P3.call(P + 'GetLiveSession', { campaignId: id }), 200);

note('20 the master ends the session in the fight');
const g = (await M.must(P + 'GetLiveSession', { campaignId: id })).gameSession;
const w2 = P2.watch(id); await sleep(300);
show('end', await M.call(P + 'EndGameSession', { campaignId: id, gameSessionId: g.id }), 300); await sleep(400);
console.log('  P2 stream', w2.kinds().join(',')); w2.stop();
show('P2 ends the turn on the open page', await P2.call(F + 'EndTurn', { campaignId: id, encounterId: e.id, idempotencyKey: key(), expectedCombatantId: s, expectedRound: 1 }));
show('M encounter after the end', await M.call(F + 'GetEncounter', { campaignId: id }));
show('M opens again', await M.call(P + 'StartGameSession', { campaignId: id, idempotencyKey: key() }));
await three('20 the fight in the new session', { M, P1, P2, P3 });
show('P1 vitals', { ...(await P1.call(P + 'GetLiveSession', { campaignId: id })) }, 700);

note('22 one device signs out'); show('P1b out', await P1b.call(I + 'SignOut')); show('P1b', await P1b.call(P + 'GetLiveSession', { campaignId: id })); show('P1', await P1.call(P + 'GetLiveSession', { campaignId: id }), 60);
state.set({ fight: { id, ch } }); process.exit(0);
