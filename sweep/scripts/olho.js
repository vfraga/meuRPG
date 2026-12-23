// Opens the running app as M, J1, J2 or J3 with the session mesa.py saved outside the repository.
const { chromium } = require('playwright'); const fs = require('fs'), os = require('os');
const STATE = os.homedir() + '/sweep-2-notes/state';
let b;
async function open(who, path, w = 1280, h = 800) {
  b = b || await chromium.launch();
  const jar = JSON.parse(fs.readFileSync(`${STATE}/${who}.json`)).c;
  const ctx = await b.newContext({ viewport: { width: w, height: h }, locale: 'pt-BR', timezoneId: 'America/Sao_Paulo', hasTouch: w < 500, isMobile: w < 500 });
  await ctx.addCookies(Object.entries(jar).map(([name, value]) => ({ name, value, domain: 'localhost', path: '/', secure: true })));
  const p = await ctx.newPage(); p.erros = [];
  p.on('pageerror', e => p.erros.push(String(e))); p.setDefaultTimeout(3000);
  await p.goto('http://localhost:8080' + path); await p.waitForLoadState('load'); await p.waitForTimeout(1800);
  return p;
}
const text = async (p, sel = 'body') => (await p.locator(sel).first().innerText()).replace(/\n{2,}/g, '\n');
const buttons = p => p.evaluate(() => [...document.querySelectorAll('button,a,input,select,[role=tab]')].filter(e => e.offsetParent).map(e => (e.getAttribute('aria-label') || e.innerText || e.name || e.placeholder || '').trim().replace(/\n/g, ' ')).filter(Boolean));
const close = () => b && b.close();
module.exports = { open, text, buttons, close };
