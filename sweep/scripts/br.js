// Opens pages as each person, with the cookie kept outside the repository.
const { chromium } = require('playwright'); const fs = require('fs'); const os = require('os');
const jar = JSON.parse(fs.readFileSync(os.homedir() + '/cookies.json'));
exports.open = async () => {
  const b = await chromium.launch(); const pages = [];
  const page = async (who, w = 1280, h = 800, url = null) => {
    const c = await b.newContext({ viewport: { width: w, height: h }, baseURL: 'http://localhost:8080', locale: 'pt-BR', timezoneId: 'America/Sao_Paulo', isMobile: w < 500, hasTouch: w < 500 });
    const [n, ...v] = jar[who].split('='); await c.addCookies([{ name: n, value: v.join('='), domain: 'localhost', path: '/', secure: true, httpOnly: true, sameSite: 'Lax' }]);
    const p = await c.newPage(); p.who = who; p.setDefaultTimeout(6000); if (url) { await p.goto(url); await p.waitForTimeout(1800); } return p; };
  return { b, page };
};
exports.shot = (p, n, full = false) => p.screenshot({ path: `${__dirname}/../evidence/${n}.png`, fullPage: full });
exports.text = async (p, sel = 'body') => (await p.locator(sel).first().innerText()).replace(/\n+/g, ' | ');
exports.btns = async (p) => (await p.locator('button:visible, a[role=button]:visible, [role=tab]:visible').evaluateAll(x => x.map(e => (e.getAttribute('aria-label') || e.innerText).trim().replace(/\s+/g, ' ') + (e.disabled ? ' (off)' : '')))).join(' · ');
exports.tap = async (p, name, i = 0) => { const l = p.getByRole('button', { name }); try { await l.nth(i).click(); await p.waitForTimeout(700); return true; } catch (e) { console.log(p.who, 'cannot tap', String(name), String(e).split('\n')[0]); return false; } };
