// A06-12, 15, 23 on a phone: the asked check, the typed dice with wrong numbers, the double tap, what is said about poison.
import { people, FOUR, key } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { party } from './party.mjs';
const K = 'play.v1.ContestService/', L = 'play.v1.LastingEffectService/', V = 'play.v1.FavorService/';
const ppl = await people(FOUR); const { M, P1, P2 } = ppl;
const { id, ch } = await party(ppl, 'A06 Dados'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
await M.must(L + 'AddCharacterEffect', g({ characterIds: [ch.P1], catalogKey: 'condition:poisoned' })); await M.must(V + 'GrantFavor', g({ characterId: ch.P2 }));
const [m, p1, p2] = await Promise.all([open(M, { url }), open(P1, { phone: true, url, scale: 2 }), open(P2, { phone: true, url })]);
await M.must(K + 'RequestGroupCheck', g({ skillKey: 'skill:stealth', dc: 12, group: true }));
await m.waitForTimeout(1200); await shot(m, 'group-failed-before-anybody-rolled', { keep: true });
const dlg = (p) => p.getByRole('dialog').innerText().then((t) => t.replace(/\s+/g, ' ').slice(0, 700)).catch(() => 'no dialog');
await p1.waitForTimeout(700); console.log('[P1 sheet]', await dlg(p1));
await p1.getByRole('button', { name: /Digitar o resultado/ }).click(); await p1.waitForTimeout(500); console.log('[P1 typing]', await dlg(p1));
const f = p1.getByRole('dialog').locator('input'); console.log('fields', await f.count());
for (const v of ['21', '0', '12,5', '']) { await f.first().fill(v).catch((e) => console.log('fill', v, String(e).slice(0, 80))); if (await f.count() > 1) await f.nth(1).fill('14'); await f.first().blur(); await p1.waitForTimeout(250); console.log(`[P1 types "${v}"]`, (await dlg(p1)).slice(-260), '| button enabled:', await p1.getByRole('dialog').getByRole('button').last().isEnabled()); }
await f.first().fill('18'); if (await f.count() > 1) await f.nth(1).fill('5'); await p1.waitForTimeout(200); await p1.getByRole('dialog').getByRole('button').last().dblclick(); await p1.waitForTimeout(1200);
console.log('[P1 result]', await dlg(p1)); await shot(p1, 'asked-check-raw-key', { keep: true });
const mm = p1.getByRole('dialog').getByRole('button', { name: /detalh|como|ver/i }); if (await mm.count()) { await mm.first().click(); await p1.waitForTimeout(300); console.log('[P1 details]', await dlg(p1)); }
console.log('[P2 sheet]', await dlg(p2)); await p2.getByText('Usar a Inspiração').click(); await p2.waitForTimeout(200); await p2.getByRole('button', { name: /Rolar .* no app/ }).dblclick(); await p2.waitForTimeout(1500); console.log('[P2 result]', await dlg(p2)); await shot(p2, 'insp-p2');
await m.waitForTimeout(800); console.log(`\n[M] ${(await read(m, 2400)).slice(700)}`); await shot(m, 'after-rolls-m', { keep: true });
console.log('M favor', JSON.stringify((await M.call(V + 'GetFavor', { campaignId: id })).b)); console.log('errors', m.errors, p1.errors, p2.errors); await close();
