// Scene 7: the fireball of the wizard among wolves and friends; the saves; the damage for the master.
for (const w of ['M', 'J5', 'J4']) for (const k of ['L', 'F']) S.last[w + k] = await words(d[w][k]);
const e = await enc(); const r = await cast('J5', 'J5', 'fireball', ['Lobo 1', 'Lobo 2', 'Lobo 3', 'Lobo 4', 'Moleiro'], { level: 3 }, { origin: { col: 5, row: 6 } }); out(JSON.stringify(r.err ?? '')); await read('fireball', ['M', 'J5', 'J4'], { n: 420 });
const q = await pend(); out('pending', q.length, q.map((x) => [x.status, x.targetLabel ?? x.targetId?.slice(0, 4), x.half ?? x.saveSuccess ?? null]).slice(0, 9)); await dmg({ by: 'J5' }); await react(); await order(); await read('damage applied', ['M', 'J5', 'J1'], { n: 330 });
