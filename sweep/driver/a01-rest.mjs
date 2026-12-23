// A01-5 (expired), 13, 19, 23, over the API and on a phone. Tokens are read from the state file outside the repository.
import { people, FOUR, key, evidence, note, state } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', F = 'play.v1.CombatService/', K = 'play.v1.ContestService/', C = 'campaigns.v1.CampaignService/', S = 'characters.v1.CharacterService/';
evidence('A01-away-and-gone');
const ppl = await people(FOUR); const { M, P1, P2, P3 } = ppl;
const { id, ch } = await party(ppl, 'A01 Ausente'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
const exp = state.get().expiring; if (exp) { const x = await open(P3, { phone: true, url: `/invite#t=${typeof exp === 'string' ? exp : exp.token}` }); await x.waitForTimeout(1200); console.log('[expired invite]', (await read(x, 600)).slice(40)); await shot(x, 'invite-expired', { keep: true }); }
note('19: a request waits; the phone reloads, then two taps');
const q = (await M.must(K + 'RequestGroupCheck', g({ skillKey: 'save:dex', dc: 12, characterIds: [ch.P1], group: false }))).groupCheck.id;
const p1 = await open(P1, { phone: true, url }); await p1.waitForTimeout(900); const dlg = () => p1.getByRole('dialog').innerText().then((t) => t.replace(/\s+/g, ' ').slice(0, 400)).catch(() => 'no dialog');
console.log('[P1 asked for a save]', await dlg()); await p1.reload(); await p1.waitForTimeout(1500); console.log('[after the reload]', await dlg(), '|', (await read(p1, 500)).slice(60));
if (!(await p1.getByRole('dialog').count())) await p1.getByRole('button', { name: /Rolar o teste/ }).click();
await p1.getByRole('dialog').getByRole('button', { name: /no app/ }).dblclick(); await p1.waitForTimeout(1000); console.log('[rolled]', await dlg());
const r0 = (await M.must(K + 'GetGroupCheck', { campaignId: id })).groupCheck.members.map((x) => [x.roll?.total, x.passed]); note(`19: master reads ${JSON.stringify(r0)}`); await M.must(K + 'CloseGroupCheck', g({ groupCheckId: q }));
note('13: Jogador stays at home; the master plays Pensantus in a fight');
let e = (await M.must(F + 'StartEncounter', g({ name: 'Adega', participants: ['P1', 'P2', 'P3'].map((k) => ({ characterId: ch[k], count: 1 })), monsters: [{ creatureKey: 'monster:goblin', count: 1 }], monstersHidden: false, mode: 'ENCOUNTER_MODE_THEATRE' }))).encounter;
const c = (l) => e.combatants.find((x) => x.label.startsWith(l)).id; const init = { Pensantus: 20, 'Sálvia': 12, Toren: 5 };
for (const [l, d] of Object.entries(init)) { const r = await M.call(F + 'SubmitInitiative', g({ encounterId: e.id, combatantId: c(l), d20Face: d })); note(`13: master rolls initiative for ${l}: ${r.status} ${r.why}`); }
e = (await M.must(F + 'BeginCombat', g({ encounterId: e.id }))).encounter; note(`turn of ${e.combatants.find((x) => x.id === e.currentCombatantId)?.label}`);
const m = await open(M, { url }); const act = m.getByRole('button', { name: /Agir por/ }); console.log('[M] "Agir por" buttons', await act.count(), await act.allInnerTexts());
if (await act.count()) { await act.first().click(); await m.waitForTimeout(900); console.log('[M acts]', (await read(m, 2600)).slice(200)); await shot(m, 'master-acts-for'); }
note('23: the player whose turn it is leaves the group: what can the master do?');
const ms = (await M.must(C + 'ListMembers', { campaignId: id })).members ?? []; const u1 = ms.find((x) => x.userId && x.role !== 'MEMBER_ROLE_MASTER')?.userId; note(`members ${ms.map((x) => `${x.displayName || '(no name)'} ${x.role} ${x.status ?? ''}`).join('; ')}`);
const rm = await M.call(C + 'RemovePendingMember', { campaignId: id, userId: u1 }); note(`RemovePendingMember on an active member: ${rm.status} ${rm.why}`);
const cp = await open(M, { url: `/campaigns/${id}` }); await cp.waitForTimeout(900); const all = (await cp.getByRole('button').allInnerTexts()).concat(await cp.getByRole('link').allInnerTexts()).map((x) => x.replace(/\s+/g, ' ')); console.log('[M campaign controls]', all.join(' ; ').slice(0, 2500)); await shot(cp, 'campaign-m', { full: true });
const ret = await M.call(S + 'ReturnCharacterToReserve', { campaignId: id, characterId: ch.P1 }); note(`return Pensantus to the reserve in the fight: ${ret.status} ${ret.why}`);
const t = await P1.call(P + 'GetLiveSession', { campaignId: id }); note(`Jogador still reads the session: ${t.status}`);
await close();
