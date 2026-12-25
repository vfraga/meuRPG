// The A11 table: seats by character.
const L = require('./br.js'); const P = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T4.json'));
const seat = { MESTRE: 'MESTRE', Lia: 'Brasa', Pensa: 'Pensa', Tina: 'Vela', Folha: 'Folha', Sombra: 'Sombra', Rocha: 'Rocha' };
exports.T = T; exports.L = L; exports.w = (x, n = 700) => x.waitForTimeout(n);
exports.go = async (who, f) => { const o = await P.prep(`/campaigns/${T.c}/session`, who.map(n => [seat[n], n === 'MESTRE' ? 1280 : 390, n === 'MESTRE' ? 1000 : 844])); const r = {}; who.forEach(n => { r[n] = o.r[seat[n]]; r[n].who = n; }); await exports.w(r[who[0]], 1800);
  try { await f(r); } catch (e) { console.log('STOP', String(e).split('\n').slice(0, 2).join(' ')); } await o.b.close(); };
exports.py = s => console.log(require('child_process').execSync('python3 -', { cwd: __dirname, input: s }).toString().slice(0, 1800));
exports.top = async (p, n = 1100) => { const s = await L.text(p, 'main'); console.log(`PAGE ${p.who}:`, s.slice(0, n)); };
exports.D = P.D; exports.tab = P.tab; exports.btns = async p => console.log('BTN', p.who, (await L.btns(p)).slice(0, 1200));
exports.click = async (p, name, i = 0) => { const l = p.getByRole('button', { name }); const n = await l.count(); if (!n) { console.log('no button', String(name)); return false; } await l.nth(i < 0 ? n + i : i).click(); await exports.w(p); return true; };
