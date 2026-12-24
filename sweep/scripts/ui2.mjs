import { open, shot, text, btns, tap, login, browser, settle } from './ui.mjs'; import { st, P, show } from './st.mjs';
const M = new P('M', st.ck[0]); const cid = process.argv[2]; M.cid = cid;
const i = await M.c('Campaign/CreateInvite', { maxUses: 2, expiresIn: '3600s', requiresApproval: true });
const m = await open(st.ck[0], { path: '/campaigns/' + cid });
const a = await open(null, { phone: true, path: '/invite#t=' + i.token });
await tap(a, 'Entrar para aceitar'); await login(a, 'devidp-nao-verificado'); show('A after sign-in', new URL(a.url()).pathname + ' ' + await text(a)); await shot(a, '04-a-after');
if (/invite/.test(a.url())) { show('b', await btns(a)); await tap(a, /aceitar|entrar na/i); await settle(a); show('A accepted', new URL(a.url()).pathname + ' ' + await text(a, 1200)); }
await shot(a, '05-a-new-char'); 
await m.waitForTimeout(1500); show('M without reload: pending?', /aprova/i.test(await text(m, 9000).then(t => t.split('Convites')[0]))); await m.reload(); await settle(m); const t = await text(m, 9000); show('M reload', t.slice(t.indexOf('Membros') - 10, t.indexOf('Convites')));
await a.goto('http://localhost:8080/campaigns/' + cid); await settle(a); show('A campaign', await text(a, 900)); await shot(a, '06-a-pending');
const l = await M.c('Campaign/ListPendingMembers'); const uid = l.members?.at(-1)?.userId; show('pending', l.members?.length);
// the plain invite as approval while A looks at the page
const c = await a.context().cookies(); const A = new P('A', c.filter(x => /session/.test(x.name)).map(x => x.name + '=' + x.value)[0], cid);
const i2 = await M.c('Campaign/CreateInvite', { maxUses: 1, expiresIn: '3600s' }); await A.c('Campaign/AcceptInvite', { campaignId: undefined, token: i2.token }); await a.waitForTimeout(4000); show('A page after becoming a member', await text(a, 500));
await a.reload(); await settle(a); show('A reloaded', await text(a, 900)); show('A btns', await btns(a)); await shot(a, '07-a-member', true);
// session starts while A looks
const s = await M.c('Play/StartGameSession', { key: true }); await a.waitForTimeout(3500); show('A strip 3.5 s after the start', /Entrar na sess/.test(await text(a, 4000))); if (!/Entrar na sess/.test(await text(a, 4000))) { await a.waitForTimeout(29000); show('A strip after 33 s', /Entrar na sess/.test(await text(a, 4000))); }
await tap(a, 'Entrar na sessão'); await settle(a); show('A live without character', await text(a, 1500)); await shot(a, '08-a-live-nochar', true);
await m.goto('http://localhost:8080/campaigns/' + cid + '/session'); await settle(m); show('M live', await text(m, 3000)); show('M btns', await btns(m)); await shot(m, '09-m-live', true);
show('errs', [a.errs, m.errs]); await browser.close();
