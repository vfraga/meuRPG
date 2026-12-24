// A01 1,2,3,5,25 on the screen: a new player on a phone, the master at a desk.
import { open, shot, text, btns, tap, login, browser, settle } from './ui.mjs'; import { st, P, show } from './st.mjs';
const M = new P('M', st.ck[0]); const cid = process.argv[2]; M.cid = cid;
const i = await M.c('Campaign/CreateInvite', { maxUses: 2, expiresIn: '3600s', requiresApproval: true });
const m = await open(st.ck[0], { path: '/campaigns/' + cid }); show('M path', new URL(m.url()).pathname); show('M', await text(m)); show('M btns', await btns(m)); await shot(m, '01-m-campaign', true);
if (await tap(m, /convi(dar|te)/i)) { show('M invite', await text(m, 2500)); await shot(m, '02-m-invite'); }
const a = await open(null, { phone: true, path: '/invite#t=' + i.token }); show('A url', new URL(a.url()).pathname); show('A', await text(a)); await shot(a, '03-a-invite');
show('html', (await btns(a)));
await browser.close();
