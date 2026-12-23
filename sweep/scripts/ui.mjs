// Browser helpers: the master on a laptop, a player on a phone of 390 px, another on a laptop.
import * as L from './lib.mjs';
export const DIR = '/home/user/meuRPG/sweep/evidence/';
export async function open(who, url, { phone = false, browser } = {}) {
  const b = browser ?? (await L.chromium.launch());
  const c = await b.newContext({ baseURL: L.BASE, storageState: L.statePath(who), locale: 'pt-BR', viewport: phone ? { width: 390, height: 844 } : { width: 1366, height: 860 }, hasTouch: phone, isMobile: phone });
  const p = await c.newPage(); p.errs = []; p.on('pageerror', (e) => p.errs.push(String(e))); p.setDefaultTimeout(8000);
  await p.goto(url); await p.waitForLoadState('networkidle').catch(() => {});
  return { b, c, p };
}
export const shot = async (p, name, full = false) => { await p.screenshot({ path: DIR + name + '.jpg', type: 'jpeg', quality: 55, fullPage: full }); };
export const text = async (p, n = 1800) => (await p.locator('body').innerText()).replace(/\n+/g, ' ¦ ').slice(0, n);
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
