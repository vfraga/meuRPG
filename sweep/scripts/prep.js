const L = require('./br.js');
exports.prep = async (u, who) => { const o = await L.open(); const r = {}; await Promise.all(who.map(async ([n, w, h]) => { r[n] = await o.page(n, w, h, u); }));
  if (r.MESTRE && await r.MESTRE.getByRole('button', { name: 'Voltar à sessão' }).count()) await L.tap(r.MESTRE, 'Voltar à sessão');
  for (const n in r) if (n !== 'MESTRE' && await r[n].getByRole('button', { name: 'Fechar' }).count()) await L.tap(r[n], 'Fechar'); return { ...o, r }; };
exports.pg = async (p, n = 1500, sel = 'main') => { console.log(`PAGE ${p.who}:`, (await L.text(p, sel)).replace(/\| (chevron_left|expand_more|close|edit|more_vert) /g, '').slice(0, n), '\n  BTN', (await L.btns(p)).slice(0, 900)); };
exports.tab = async (p, name) => { const t = p.getByRole('tab', { name }); if (await t.count()) await t.first().click(); else await p.getByRole('button', { name }).last().click(); await p.waitForTimeout(600); };
exports.D = async (p, t, n = 1300) => { const d = p.locator('mat-dialog-container, mat-bottom-sheet-container, [role=dialog], .cdk-overlay-pane'); console.log('DLG', p.who, t, (await d.count()) ? (await d.last().innerText()).replace(/\n+/g, ' | ').slice(0, n) : '-'); };
exports.py = (f, ev, s) => console.log(require('child_process').execSync('python3 -', { cwd: __dirname, input: `from tab import *\nt = Tab('${f}', '${ev}'); C = t.T['ch']; T = t.T; U = T['u']\n` + s }).toString().slice(0, 1500));
