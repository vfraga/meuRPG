// A06-12, 23, 10 on screens: two typed dice under poison, the double tap on "Confirmar", what the master reads with no scene open, and the "Grupo" tab.
import { people, FOUR, key } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { party } from './party.mjs';
const K = 'play.v1.ContestService/', L = 'play.v1.LastingEffectService/';
const ppl = await people(FOUR); const { M, P1 } = ppl;
const { id, ch } = await party(ppl, 'A06 Digitados'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
await M.must(L + 'AddCharacterEffect', g({ characterIds: [ch.P1], catalogKey: 'condition:poisoned' }));
await M.must(K + 'RequestGroupCheck', g({ skillKey: 'skill:stealth', dc: 12, group: true }));
const [m, p1] = await Promise.all([open(M, { url }), open(P1, { phone: true, url })]); await m.waitForTimeout(700);
console.log('[M, no scene, a check waiting]', (await read(m, 1500)).slice(90)); await shot(m, 'no-scene-check-m', { keep: true });
const d = p1.getByRole('dialog'), dlg = () => d.innerText().then((t) => t.replace(/\s+/g, ' ').slice(0, 700)).catch(() => 'no dialog');
if (!(await d.count())) await p1.getByRole('button', { name: /Rolar o teste/ }).click();
await shot(p1, 'disadvantage-no-reason', { keep: true });
await d.getByRole('button', { name: /Digitar o resultado/ }).click(); await d.locator('input').nth(0).fill('18'); await d.locator('input').nth(1).fill('5');
await d.getByRole('button', { name: 'Confirmar' }).dblclick(); await p1.waitForTimeout(1200); console.log('[P1 result]', await dlg()); await shot(p1, 'asked-check-raw-key', { keep: true });
await m.waitForTimeout(500); console.log('[M]', (await read(m, 1500)).slice(90));
for (const t of ['Grupo', 'Mapa']) { await m.getByRole('tab', { name: new RegExp(t) }).or(m.getByRole('button', { name: new RegExp(`${t}$`) })).first().click(); await m.waitForTimeout(600); console.log(`[M tab ${t}]`, (await read(m, 2600)).slice(200)); await shot(m, `tab-${t}`); }
await close();
