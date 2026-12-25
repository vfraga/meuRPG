const { table, open, shot, text, btns, close } = require('./ui');
(async () => { const tb = table('t'); const [d, w, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'W', 0), open(tb, 'M', 0)]);
 for (const p of [d, w, m]) { await shot(p, 'ui-' + p.who + '-start'); console.log(p.who, p.url(), (await text(p)).slice(0, 1500)); console.log(JSON.stringify(await btns(p)).slice(0, 2500)); }
 await close(); })();
