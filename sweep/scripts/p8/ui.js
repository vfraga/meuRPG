// opens the session screen of one person of a table in a browser, at a laptop's or a phone's size
const { chromium } = require('playwright'); const { execSync } = require('child_process');
const EV = '/home/user/meuRPG/sweep/evidence/p8/';
let br;
exports.table = n => JSON.parse(execSync(`python3 ck.py ${n}`, { cwd: __dirname }).toString());
exports.open = async (tb, who, phone, path = 'session') => {
  br = br || await chromium.launch();
  const cx = await br.newContext(phone ? { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true, locale: 'pt-BR' } : { viewport: { width: 1366, height: 900 }, deviceScaleFactor: 1, locale: 'pt-BR' });
  const [name, value] = tb[who].split(/=(.*)/s);
  await cx.addCookies([{ name, value, url: 'https://localhost', secure: true, httpOnly: true }]).catch(e => console.log(String(e).slice(0, 200)));
  const p = await cx.newPage(); p.setDefaultTimeout(6000); p.who = who; p.errs = [];
  p.on('console', m => m.type() === 'error' && p.errs.push(m.text().slice(0, 200)));
  await p.goto(`http://localhost:8080/campaigns/${tb.camp}/${path}`); await p.waitForTimeout(2500); return p;
};
exports.shot = (p, n, full) => p.screenshot({ path: EV + n + '.png', fullPage: !!full });
exports.text = async (p, sel = 'body') => (await p.locator(sel).first().innerText().catch(e => 'NO ' + sel)).replace(/\n+/g, ' | ');
exports.btns = async (p, sel = 'body') => p.locator(sel).first().locator('button:visible, [role=button]:visible, [role=radio]:visible, [role=option]:visible, input:visible, select:visible').evaluateAll(l => l.map(e => (e.getAttribute('aria-label') || e.innerText || e.id || e.name || '').trim().replace(/\n+/g, ' / ').slice(0, 70) + (e.disabled ? ' (off)' : '')));
exports.close = () => process.exit(0);
setTimeout(() => { console.log('TIME'); process.exit(1); }, 85000);
const DLG = '[role=dialog], [role=alertdialog], dialog[open], mat-dialog-container';
exports.dlg = async p => (await p.locator(DLG).last().innerText().catch(() => 'no dialog')).replace(/\n+/g, ' | ').slice(0, 1800);
exports.dbtn = async p => p.locator(DLG).last().locator('button:visible, [role=radio]:visible, [role=checkbox]:visible, input:visible').evaluateAll(l => l.map(e => (e.getAttribute('aria-label') || e.innerText || e.id || '').trim().replace(/\n+/g, '/').slice(0, 60) + (e.disabled || e.getAttribute('aria-disabled') === 'true' ? ' (off)' : '')));
exports.tab = async (p, re) => { await p.getByRole('button', { name: re }).or(p.getByRole('tab', { name: re })).first().click(); await p.waitForTimeout(300); };
exports.shut = async p => { for (let i = 0; i < 3; i++) { const b = p.locator(DLG).last().getByRole('button', { name: /^(close\s*)?(Fechar|Voltar à sua vez|Cancelar)$/ }); if (!(await b.count())) return; await b.last().click({ timeout: 2500 }).catch(() => 0); await p.waitForTimeout(400); } };
exports.cast = async (p, name) => { await exports.shut(p); await p.waitForTimeout(300); await exports.tab(p, /^Magias \d+/); await p.getByRole('button', { name: 'Conjurar ' + name, exact: true }).first().click(); await p.waitForTimeout(600); };
exports.tap = async (p, re, last) => { const l = p.locator(DLG).last().getByRole('button', { name: re }).or(p.locator(DLG).last().getByRole('radio', { name: re })).or(p.locator(DLG).last().getByRole('checkbox', { name: re })).or(p.locator(DLG).last().getByText(re)); await (last ? l.last() : l.first()).click(); await p.waitForTimeout(700); };
exports.api = (n, code) => { try { return execSync(`python3 -c "$CODE"`, { cwd: __dirname, env: { ...process.env, CODE: `from table import *\nt=load('${n}')\n` + code } }).toString(); } catch (e) { return 'APIERR ' + e.message.slice(-300); } };
exports.pick = async (p, re) => { await p.getByRole('button', { name: /Escolher na lista/ }).click(); await p.waitForTimeout(500); await exports.tap(p, re); };
// the point on the map of the cast dialog: a click in the middle of a square (col,row counted from 0)
exports.point = async (p, col, row) => { const e = p.locator(DLG).last().locator('svg:has(image), svg:has(pattern), canvas, .map, [class*=map]').first(); const b = await e.boundingBox(); return b; };
exports.tap = async (p, re, last) => { const D = p.locator(DLG).last(); const b = D.getByRole('button', { name: re }), lb = D.locator('label', { hasText: re }); let l = (await b.count()) ? b : (await lb.count()) ? lb : D.getByText(re); await (last ? l.last() : l.first()).click({ timeout: 5000 }); await p.waitForTimeout(700); };
exports.square = async (p, col, row) => { for (let i = 0; i < 2; i++) { const b = await p.locator(DLG).last().locator('svg.cm__grid').boundingBox(); await p.mouse.click(b.x + (col + .5) * b.width / 30, b.y + (row + .5) * b.height / 20); await p.waitForTimeout(700); if (/quadrado por toque|Ponto a/.test(await exports.dlg(p))) break; } };
// what stands over the log: the last lines the person reads
exports.logs = async (p, n = 700) => { const b = p.getByRole('button', { name: /registro do combate|^history|Registro/i }).first(); if (await b.count()) { const x = await b.getAttribute('aria-expanded'); if (x !== 'true') await b.click().catch(() => 0); } await p.waitForTimeout(500); return (await exports.text(p, 'body')).split('Registro do combate').pop().slice(0, n); };
exports.run = f => f().catch(e => console.log('ERR', String(e).slice(0, 500))).finally(() => process.exit(0));
exports.nt = (n, k) => exports.api(n, `t.nt('${k}'); print('turn of', t.cur())`);
