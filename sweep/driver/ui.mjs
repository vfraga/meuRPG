// Browser pages signed in as the driver's people. Screenshots go to the scratch folder unless keep is given.
import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import { BASE } from './lib.mjs';
const require = createRequire(import.meta.url);
const { chromium } = require('playwright');
export const SHOTS = process.env.SHOTS ?? '/tmp/claude-0/s/094894905795/scratchpad/shots';
fs.mkdirSync(SHOTS, { recursive: true });
let browser;
export async function open(p, { phone = false, url = '/', scale = 1, signedOut = false } = {}) {
  browser ??= chromium.launch(); // the promise, so two pages opened at once share it
  const ctx = await (await browser).newContext({ baseURL: BASE, locale: 'pt-BR', timezoneId: 'America/Sao_Paulo', deviceScaleFactor: scale,
    viewport: phone ? { width: 390, height: 844 } : { width: 1366, height: 800 }, isMobile: phone, hasTouch: phone });
  if (!signedOut) await ctx.addCookies(Object.entries(p.jar).map(([name, value]) => ({ name, value, domain: 'localhost', path: '/', secure: true, httpOnly: true, sameSite: 'Lax' })));
  const page = await ctx.newPage();
  page.errors = [];
  page.on('pageerror', (e) => page.errors.push(String(e).slice(0, 200)));
  page.on('console', (m) => m.type() === 'error' && page.errors.push(m.text().slice(0, 200)));
  page.setDefaultTimeout(8000);
  await page.goto(url);
  await settle(page);
  return page;
}
export async function settle(page, ms = 700) {
  await page.waitForLoadState('load');
  await page.waitForTimeout(ms);
}
/** What a person reads: the text of the page, one line per block. */
export async function read(page, max = 1800) {
  const t = await page.locator('body').innerText();
  return t.split('\n').map((l) => l.trim()).filter(Boolean).join(' | ').slice(0, max);
}
export async function shot(page, name, { keep = false, full = false } = {}) {
  const file = keep ? path.join(path.dirname(new URL(import.meta.url).pathname), '..', 'evidence', `${name}.png`) : path.join(SHOTS, `${name}.png`);
  await page.screenshot({ path: file, fullPage: full });
  return file;
}
/** Things a phone cannot use: wider than the screen, and controls under 24 px. */
export const overflow = (page) => page.evaluate(() => ({ wide: document.documentElement.scrollWidth - innerWidth,
  small: [...document.querySelectorAll('button,a,input,[role=button]')].filter((e) => { const r = e.getBoundingClientRect(); return r.width && r.height && (r.width < 24 || r.height < 24); }).map((e) => (e.getAttribute('aria-label') ?? e.innerText).trim().slice(0, 30)).slice(0, 8) }));
export async function close() { await (await browser)?.close(); process.exit(0); }
