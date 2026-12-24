// A01 2,8,10: what the open pages do by themselves: master's campaign page, the pending player's page, the start of the session, the approval.
import { open, shot, text, btns, tap, login, browser, settle } from './ui.mjs'; import { st, P, show, makeChar, PARTY, signIn } from './st.mjs';
const M = new P('M', st.ck[0]); const ck = await signIn(process.argv[2]); const A = new P('A', ck);
const cid = (await M.c('Campaign/CreateCampaign', { name: 'Página aberta ' + process.argv[3], xpMode: 'XP_MODE_ENEMIES', key: true })).campaign.id; M.cid = A.cid = cid;
const m = await open(st.ck[0], { path: '/campaigns/' + cid });
const i = await M.c('Campaign/CreateInvite', { maxUses: 2, expiresIn: '3600s', requiresApproval: true }); await A.c('Campaign/AcceptInvite', { campaignId: undefined, token: i.token });
const ch = await makeChar(A, cid, PARTY.mago, 4); const a = await open(ck, { phone: true, path: '/campaigns/' + cid });
await m.waitForTimeout(12000); show('M sees the pending character after 12 s, no reload', /Esperando aprova/.test(await text(m, 9000)));
await m.reload(); await settle(m); show('M after reload', /Esperando aprova/.test(await text(m, 9000))); await shot(m, '10-m-pending', true); const t = await text(m, 9000); show('M', t.slice(t.indexOf('Personagens dos'), t.indexOf('Experi')));
show('A waiting', await text(a, 700));
await M.c('Character/ApproveCharacter', { characterId: ch.id }); await a.waitForTimeout(12000); show('A page 12 s after the approval, no reload', await text(a, 400)); await shot(a, '11-a-approved-stale');
await M.c('Play/StartGameSession', { key: true }); await a.waitForTimeout(32000); show('A 32 s after the start, no reload', await text(a, 400)); await shot(a, '12-a-approved-started');
await a.reload(); await settle(a); show('A reload', await text(a, 700)); await tap(a, 'Entrar na sessão'); await settle(a); show('A live', await text(a, 1500)); await shot(a, '13-a-live', true);
show('errs', [a.errs, m.errs]); await browser.close();
