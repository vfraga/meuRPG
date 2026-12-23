// A01-15, 21: the pages left open when the session ended, and the next session. A01-13: another player stands in.
import { people, FOUR, key } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', F = 'play.v1.CombatService/';
const ppl = await people(FOUR); const { M, P1, P2, P3 } = ppl;
const { id, ch } = await party(ppl, 'A01 Volta', { who: ['P1', 'P2'] }); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
const [p1, p2, camp] = await Promise.all([open(P1, { phone: true, url }), open(P2, { phone: true, url }), open(P2, { phone: true, url: `/campaigns/${id}` })]);
await Promise.all([p1, p2].map((p) => p.getByText('Ao vivo').last().waitFor())); await p1.waitForTimeout(1500);
const s = (await M.must(P + 'GetLiveSession', { campaignId: id })).gameSession; await M.must(P + 'EndGameSession', { campaignId: id, gameSessionId: s.id }); await p1.waitForTimeout(1200);
console.log('[P1 just after the end]', (await read(p1, 700)).slice(60)); const fe = p1.getByRole('button', { name: /Fechar/ }).or(p1.getByRole('link', { name: /Fechar/ })); if (await fe.count()) await fe.last().click(); await p1.waitForTimeout(400); console.log('[P1 closed the card]', (await read(p1, 600)).slice(60)); console.log('[P2 on the campaign page]', (await read(camp, 400)).slice(60));
await M.must(P + 'StartGameSession', g({})); const t0 = Date.now(); const live = async (p) => /Sessão 2/.test(await read(p, 4000)); const seen = {};
while (Date.now() - t0 < 66000 && Object.keys(seen).length < 3) { for (const [n, p] of Object.entries({ closed: p1, card: p2, campaign: camp })) if (!seen[n] && (await live(p))) seen[n] = Math.round((Date.now() - t0) / 1000); await p1.waitForTimeout(500); }
console.log('seconds until "Sessão 2" shows by itself (nothing = not in 66 s)', seen); console.log('[P1]', (await read(p1, 500)).slice(60)); console.log('[P2 card]', (await read(p2, 500)).slice(60)); await shot(p1, 'ended-page-stays', { keep: true }); await p1.evaluate(() => { document.dispatchEvent(new Event('visibilitychange')); window.dispatchEvent(new Event('focus')); }); await p1.waitForTimeout(2500); console.log('[P1 after coming back to the tab]', (await read(p1, 300)).slice(60)); await p1.reload(); await p1.waitForTimeout(1000); console.log('[P1 reload]', (await read(p1, 300)).slice(60));
const e = (await M.must(F + 'StartEncounter', g({ name: 'X', participants: [{ characterId: ch.P1, count: 1 }], monsters: [{ creatureKey: 'monster:goblin', count: 1 }], mode: 'ENCOUNTER_MODE_THEATRE' }))).encounter;
const r = await P2.call(F + 'SubmitInitiative', g({ encounterId: e.id, combatantId: e.combatants.find((c) => c.label === 'Pensantus').id, rollInApp: true })); console.log('P2 rolls for Pensantus:', r.status, r.why);
await close();
