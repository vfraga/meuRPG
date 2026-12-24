import { createRequire } from 'node:module'; import { execSync } from 'node:child_process'; import { mkdirSync } from 'node:fs';
const require = createRequire(import.meta.url); let pw; try { pw = require('playwright'); } catch { pw = require(execSync('npm root -g').toString().trim() + '/playwright'); }
export const DIR = process.env.SHOTS ?? process.env.HOME + '/p1-notes/shots'; mkdirSync(DIR, { recursive: true });
export const browser = await pw.chromium.launch({ args: ['--host-resolver-rules=MAP idp.localhost 127.0.0.1'] });
export async function open(cookie, { phone = false, path = '/', dark = false, h } = {}) {
  const ctx = await browser.newContext({ viewport: phone ? { width: 390, height: h ?? 844 } : { width: 1366, height: h ?? 850 }, locale: 'pt-BR', timezoneId: 'America/Sao_Paulo', hasTouch: phone, isMobile: phone, colorScheme: dark ? 'dark' : 'light' });
  if (cookie) { const i = cookie.indexOf('='); await ctx.addCookies([{ name: cookie.slice(0, i), value: cookie.slice(i + 1), url: 'https://localhost', secure: true, httpOnly: true, sameSite: 'Lax' }]).catch(() => {}); }
  const p = await ctx.newPage(); p.errs = []; p.on('console', m => m.type() === 'error' && p.errs.push(m.text().slice(0, 200))); p.on('pageerror', e => p.errs.push('PAGEERR ' + e.message));
  p.on('response', r => r.status() >= 400 && p.errs.push(r.status() + ' ' + r.url().split('/').pop().slice(0, 60)));
  p.setDefaultTimeout(6000); if (path) { await p.goto('http://localhost:8080' + path); await settle(p); } return p;
}
export const settle = async p => { await p.waitForLoadState('domcontentloaded'); await p.waitForTimeout(1300); };
export const shot = async (p, n, full = false) => { await p.screenshot({ path: `${DIR}/${n}.png`, fullPage: full }); };
export const text = async (p, max = 1800) => (await p.evaluate(() => document.body.innerText)).replace(/\n+/g, ' ¦ ').replace("Pular para o conteúdo ¦ MeuRPG ¦ ","").slice(0, max);
export const btns = async p => (await p.locator('button:visible,a:visible,[role=menuitem]:visible,[role=tab]:visible,[role=switch]:visible').evaluateAll(e => e.map(x => (x.getAttribute('aria-label') || x.innerText || '').replace(/\s+/g, ' ').trim()).filter(Boolean))).join(' | ');
export const tap = async (p, name, o = {}) => { const re = typeof name === 'string' ? new RegExp('^\\s*' + name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), 'i') : name; for (const role of ['button', 'link', 'menuitem', 'tab', 'switch', 'radio', 'checkbox', 'option']) { const l = p.getByRole(role, { name: re }).locator('visible=true'); if (await l.count()) { await l.nth(o.n ?? 0).click(); await p.waitForTimeout(o.w ?? 700); return true; } } console.log('   (no control ' + re + ')'); return false; };
export const login = async (p, sub) => { await p.waitForURL(/idp\.localhost/); await p.locator(`button[value="${sub}"], input[value="${sub}"]`).first().click(); await p.waitForURL(/localhost:8080/); await settle(p); };
// A device of its own behind a wire that can be cut: dead() swallows everything in silence, cut() resets, on() heals.
import net from 'node:net';
export async function device(port) {
  let mode = 'on'; const socks = new Set();
  const srv = net.createServer(c => { if (mode === 'cut') return c.destroy(); socks.add(c); const u = net.connect(8080, '127.0.0.1'); c.on('data', d => { if (mode === 'on') u.write(d); }); u.on('data', d => { if (mode === 'on') c.write(d); }); const end = () => { c.destroy(); u.destroy(); socks.delete(c); }; for (const s of [c, u]) { s.on('error', end); s.on('close', end); } }).listen(port, '127.0.0.1');
  const br = await pw.chromium.launch({ args: ['--host-resolver-rules=MAP localhost:8080 127.0.0.1:' + port + ', MAP idp.localhost 127.0.0.1'] });
  return { br, dead: () => { mode = 'dead'; }, cut: () => { mode = 'cut'; for (const s of socks) s.destroy(); }, on: () => { mode = 'on'; }, drop: () => { for (const s of socks) s.destroy(); }, close: async () => { await br.close(); srv.close(); for (const s of socks) s.destroy(); } };
}
export async function openIn(br, cookie, { path = '/', phone = true } = {}) {
  const ctx = await br.newContext({ viewport: phone ? { width: 390, height: 844 } : { width: 1366, height: 850 }, locale: 'pt-BR', timezoneId: 'America/Sao_Paulo', hasTouch: phone, isMobile: phone }); const i = cookie.indexOf('=');
  await ctx.addCookies([{ name: cookie.slice(0, i), value: cookie.slice(i + 1), url: 'https://localhost', secure: true, httpOnly: true, sameSite: 'Lax' }]); const p = await ctx.newPage(); p.errs = []; p.setDefaultTimeout(6000); await p.goto('http://localhost:8080' + path); await settle(p); return p;
}
