// A01 8,9,13: the sheet tab without a character; what coming back to the page (visibility) refreshes; the live group after it.
import { open, shot, text, btns, tap, browser, settle } from './ui.mjs'; import { st, P, show, makeChar, PARTY, signIn } from './st.mjs';
const M = new P('M', st.ck[0]); const cks = await Promise.all(['devidp-jogador', 'devidp-sessoes'].map(signIn)); const A = new P('A', cks[0]), B = new P('B', cks[1]);
const cid = (await M.c('Campaign/CreateCampaign', { name: 'Volta ao app', xpMode: 'XP_MODE_ENEMIES', key: true })).campaign.id; M.cid = A.cid = B.cid = cid;
const i = await M.c('Campaign/CreateInvite', { maxUses: 4, expiresIn: '3600s', requiresApproval: true }); for (const p of [A, B]) await p.c('Campaign/AcceptInvite', { campaignId: undefined, token: i.token });
const cb = await makeChar(B, cid, PARTY.druida, 4); const b = await open(cks[1], { phone: true, path: `/campaigns/${cid}` });
const back = async p => { await p.evaluate(() => { for (const v of ['hidden', 'visible']) { Object.defineProperty(document, 'visibilityState', { value: v, configurable: true }); Object.defineProperty(document, 'hidden', { value: v === 'hidden', configurable: true }); document.dispatchEvent(new Event('visibilitychange')); } window.dispatchEvent(new Event('focus')); window.dispatchEvent(new Event('pageshow')); }); await p.waitForTimeout(2500); };
await M.c('Character/ApproveCharacter', { characterId: cb.id }); await back(b); show('B back on the page after the approval', await text(b, 300));
const i2 = await M.c('Campaign/CreateInvite', { maxUses: 1, expiresIn: '3600s' }); await A.c('Campaign/AcceptInvite', { campaignId: undefined, token: i2.token }); await M.c('Play/StartGameSession', { key: true });
const m = await open(st.ck[0], { path: `/campaigns/${cid}/session` }), a = await open(cks[0], { phone: true, path: `/campaigns/${cid}/session` }); await tap(m, 'Grupo');
await tap(a, 'Ficha'); show('A Ficha, no character', await text(a, 700)); await shot(a, '20-a-ficha-none'); show('b', await btns(a)); await tap(a, 'Cena'); show('A Cena', await text(a, 500)); 
await makeChar(A, cid, PARTY.mago, 4); await back(m); show('M group has Orfeu after coming back to the tab', (await text(m, 3000)).includes('Orfeu')); await back(a); await tap(a, 'Ficha'); show('A Ficha after', await text(a, 500)); await shot(a, '21-a-ficha-after');
await tap(m, 'Iniciar combate'); await settle(m); show('M start combat knows Orfeu', (await text(m, 5000)).includes('Orfeu')); await shot(m, '22-m-startcombat');
await browser.close();
