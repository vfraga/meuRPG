// A06-26 on screens: a druid at 0 hit points outside a fight; what the page offers; healed. A01-13: what a player at the table reads when the master acts for someone.
import { people, FOUR, key } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', V = 'play.v1.FavorService/', Z = 'play.v1.CastingService/';
const ppl = await people(FOUR); const { M, P1, P2, P3 } = ppl;
const { id, ch } = await party(ppl, 'A06 Zero'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
const [m, p1, p2] = await Promise.all([open(M, { url }), open(P1, { phone: true, url }), open(P2, { phone: true, url })]);
await m.getByRole('tab', { name: /Grupo/ }).or(m.getByRole('button', { name: /Grupo$/ })).first().click(); await m.waitForTimeout(400);
await m.getByRole('button', { name: /Ajustar/ }).last().click(); await m.waitForTimeout(500); console.log('[M adjusts]', await m.getByRole('dialog').innerText().then((t) => t.replace(/\s+/g, ' ').slice(0, 700)).catch(async () => (await read(m, 2200)).slice(200))); await shot(m, 'adjust-m');
const v = async (c) => (await M.must(P + 'GetLiveSession', { campaignId: id })).vitals.find((x) => x.characterId === ch[c]);
await M.must(P + 'AdjustCharacterVitals', g({ characterId: ch.P1, hitPointsCurrent: 0, expectedRevision: (await v('P1')).revision ?? 0 })); await p1.waitForTimeout(1200);
console.log('[P1 at 0]', (await read(p1, 1000)).slice(60)); await p1.getByRole('tab', { name: /Ficha/ }).or(p1.getByRole('button', { name: /Ficha/ })).or(p1.getByRole('link', { name: /Ficha/ })).last().click(); await p1.waitForTimeout(500); console.log('[P1 sheet tab at 0]', (await read(p1, 1500)).slice(60)); await shot(p1, 'zero-outside-fight', { keep: true });
await P2.must(Z + 'CastSpellOutsideCombat', g({ casterCharacterId: ch.P2, spellKey: 'spell:cure-wounds', slot: { level: 1 }, targetIds: [ch.P1], rollInApp: true })); await p1.waitForTimeout(1200); console.log('[P1 healed]', (await read(p1, 800)).slice(60));
await M.must(V + 'GrantFavor', g({ characterId: ch.P1 })); await p1.waitForTimeout(700); const all = (await p1.getByRole('button').allInnerTexts()).map((x) => x.replace(/\s+/g, ' ')); console.log('[P1 controls with Inspiration]', all.join(' ; ')); await shot(p1, 'inspired-sheet-tab');
console.log('errors', m.errors, p1.errors, p2.errors); await close();
