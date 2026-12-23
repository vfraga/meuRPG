// Keeps the four pages of the table open (master 1280, J1 390 px, J2 1280, J3 390 px) and runs what it is posted.
const http = require('http'); const o = require('./olho.js'); const P = {}; const PORT = 9555;
const size = { M: [1280, 900], J1: [390, 844], J2: [1280, 900], J3: [390, 844] };
const evid = __dirname + '/../evidence/';
const H = {
  go: async (path, ...who) => { await Promise.all((who.length ? who : ['M', 'J1', 'J2', 'J3']).map(async w => { if (P[w]) await P[w].context().close(); P[w] = await o.open(w, path, ...size[w]); })); },
  t: async (w, sel = 'main') => o.text(P[w], sel),
  b: async w => (await o.buttons(P[w])).join(' | '),
  tap: async (w, name, n = 0) => { const p = P[w]; const l = p.getByRole('button', { name }).or(p.getByRole('tab', { name })).or(p.getByRole('radio', { name })).or(p.getByRole('option', { name })).or(p.getByRole('menuitem', { name })).or(p.getByRole('link', { name })).or(p.getByRole('checkbox', { name })); await l.nth(n).click(); await p.waitForTimeout(500); },
  shot: async (w, file, full = false) => { await P[w].screenshot({ path: file.includes('/') ? file : evid + file, fullPage: full }); },
};
http.createServer((q, r) => { let s = ''; q.on('data', d => s += d); q.on('end', async () => {
  try { const f = new (Object.getPrototypeOf(async function () {}).constructor)('P', 'H', 'sleep', s); const v = await f(P, H, ms => new Promise(k => setTimeout(k, ms))); r.end(typeof v === 'string' ? v : JSON.stringify(v, null, 1) || 'ok'); }
  catch (e) { r.end('ERRO ' + String(e).slice(0, 900)); } }); }).listen(PORT);
