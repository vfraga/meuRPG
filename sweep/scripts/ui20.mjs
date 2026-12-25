// A05 5, 10-12 on the screens: the player's page at 390 px and the master's, on the dark map with traps.
import { open, shot, text, tap, btns, browser } from './ui.mjs'; import { st, show, cid } from './st.mjs';
const path = `/campaigns/${cid}/session`; const [d, m, a] = await Promise.all([open(st.ck[4], { path, phone: true }), open(st.ck[0], { path }), open(st.ck[1], { path, phone: true })]);
for (const [n, p] of [['D', d], ['A', a], ['M', m]]) { show(n, await text(p, 1800)); show(n + ' btns', (await btns(p)).slice(0, 1500)); await shot(p, '100-' + n, true); }
await browser.close();
