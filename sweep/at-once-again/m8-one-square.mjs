// Moment 8: outside a fight, two players send their tokens to one square at one instant.
import * as R from './rig.mjs';
const t = await R.table('Um quadrado');
const PAIRS = [['Brisa', 'Pensa'], ['Bruma', 'Brisa'], ['Pensa', 'Bruma']];
const away = { Brisa: [2, 2], Pensa: [2, 4], Bruma: [2, 8], Folha: [16, 11], Brasa: [18, 11] };
for (const [n, [c, r]] of Object.entries(away)) await R.token(t, n, c, r);
await R.rpc(t.m, 'meurpg.maps.v1.MapService/SetMapPlayersMove', { campaignId: t.id, mapId: t.mapId, enabled: true });
await R.openAll(t); t.tokens = true;
await t.m.goto(R.sessionUrl(t, 'mapa')); // the master looks at the map
for (const n of ['Folha', 'Brasa']) await t.p[n].getByText('Ver mapa').first().click({ timeout: 4000 }).catch(() => {}); // so do the phones
const where = async () => { const { tokens } = await R.rpc(t.m, 'meurpg.maps.v1.MapService/GetMap', { campaignId: t.id, mapId: t.mapId }); return Object.fromEntries(R.NAMES.map((n) => { const k = tokens.find((x) => x.characterId === t.chars[n]); return [n, k && [Math.floor(((k.xBp ?? 0) * 20) / 10000), Math.floor(((k.yBp ?? 0) * 14) / 10000)]]; })); };
await R.repeats(t, 'm8', async (i) => {
  await R.tidy(t); const [a, b] = PAIRS[i % 3]; const col = 6 + (i % 4), row = 5 + (i % 3);
  for (const [n, [c, r]] of Object.entries(away)) await R.token(t, n, c, r);
  await R.token(t, a, col - 1, row); await R.token(t, b, col + 1, row); await R.sleep(700);
  for (const [n, way] of [[a, 'Ir para a direita'], [b, 'Ir para a esquerda']]) {
    const p = t.p[n]; const pad = p.getByRole('button', { name: way, exact: true });
    if (!(await pad.count())) await p.getByRole('button', { name: `Mover ${n}`, exact: true }).click();
    await pad.click();
    await p.getByText(`${n} vai 1 quadrado`).waitFor({ timeout: 5000 });
  }
  const dir = `${R.OUT}/m8/shots`; if (i === 1 || i === 10) await R.shots(t, dir, `${i}-before`);
  const rec = R.record(t); const first = i % 2 ? 0 : 1; const gap = [2, 5, 10, 15, 3][i % 5];
  await R.press([a, b].map((n, k) => ({ page: t.p[n], target: t.p[n].getByRole('button', { name: `Mover ${n}`, exact: true }), lag: k === first ? 0 : gap })));
  await R.settled(rec, 2); R.mustOverlap(rec); await R.sleep(700);
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-after`);
  const said = {}; for (const n of [a, b]) said[n] = (await t.p[n].locator('main').innerText()).split('\n').map((l) => l.trim()).filter((l) => /parou|vai \d|andou|quadrado|chegou|ocupad/i.test(l));
  for (const n of [a, b]) { const x = t.p[n].getByRole('button', { name: 'Fechar', exact: true }).last(); if (await x.count()) await x.click().catch(() => {}); }
  const cmp = await R.compare(t, 14000); rec.stop();
  if (i === 1 || i === 10) await R.shots(t, dir, `${i}-end`);
  const at = await where();
  const seen = Object.fromEntries(await Promise.all(Object.entries(R.six(t)).map(async ([n, p]) => [n, (await R.tokens(p)).join(' | ')])));
  return { calls: rec.calls, checks: [R.check('both accepted', rec.calls.every((c) => c.status === 200), rec.calls.map((c) => [c.who, c.refused?.message])), R.check('each token is where its player sent it', at[a].join() === `${col},${row}` && at[b].join() === `${col},${row}`, at)], square: [col, row], at, said, seen, differs: R.differs(cmp), note: { square: [col, row], at: { [a]: at[a], [b]: at[b] }, said, seen: i < 2 ? seen : undefined } };
});
await R.finish(t); await t.browser.close();
