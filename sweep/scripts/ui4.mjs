// A01 8,9: a member without a character in a live session; then the sheet is made during it.
import { open, shot, text, btns, tap, login, browser, settle } from './ui.mjs'; import { st, P, show, makeChar, PARTY, signIn, at, ids } from './st.mjs';
const M = new P('M', st.ck[0]); const cks = await Promise.all(['devidp-jogador', 'devidp-sessoes'].map(signIn)); const A = new P('A', cks[0]), B = new P('B', cks[1]);
const cid = (await M.c('Campaign/CreateCampaign', { name: 'Chegou tarde', xpMode: 'XP_MODE_ENEMIES', key: true })).campaign.id; M.cid = A.cid = B.cid = cid;
const i = await M.c('Campaign/CreateInvite', { maxUses: 4, expiresIn: '3600s' }); for (const p of [A, B]) await p.c('Campaign/AcceptInvite', { campaignId: undefined, token: i.token });
await makeChar(B, cid, PARTY.druida, 4); await M.c('Play/StartGameSession', { key: true });
const m = await open(st.ck[0], { path: `/campaigns/${cid}/session` }), a = await open(cks[0], { phone: true, path: `/campaigns/${cid}/session` }), b = await open(cks[1], { path: `/campaigns/${cid}/session` });
show('A no character', await text(a, 1200)); show('A btns', await btns(a)); await shot(a, '14-a-nochar', true);
await tap(m, 'Grupo'); show('M group', await text(m, 1500)); await shot(m, '15-m-group', true);
const ca = await makeChar(A, cid, PARTY.mago, 4); show('made', ca.state); await m.waitForTimeout(3000); show('M group 3 s later', await text(m, 1500)); show('A live 3 s later', await text(a, 900)); 
await m.waitForTimeout(8000); show('M 11 s', (await text(m, 1500)).includes('Orfeu')); show('A 11 s', (await text(a, 1500)).includes('Orfeu')); await m.reload(); await settle(m); await tap(m, 'Grupo'); show('M reload', (await text(m, 1500))); await a.reload(); await settle(a); show('A reload', await text(a, 900)); await shot(a, '16-a-late', true); show('B', await text(b, 900)); await shot(b, '17-b', true);
show('state', (await A.c('Character/GetCharacter', { characterId: ca.id })).character.state); show('errs', [a.errs, b.errs, m.errs]); await browser.close();
