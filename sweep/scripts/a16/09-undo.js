// Scene 8: the fireball should have spared Ilmar. Two actions later the master undoes back to it, and it is played again.
out(await st()); const e0 = await enc(); out('step in', R(await S.t.J6.raw('Combat/MoveCombatant', { ...c(), encounterId: e0.id, combatantId: who(e0, 'J6').id, idempotencyKey: key(), col: 2, row: 10 }), 0)); await at('J6', 'J6', 'Moleiro', 17); await at('J6', 'J6', 'Moleiro', 12); out(await st()); await quiet();
for (let i = 0; i < 12; i++) { const r = await undo(); if (!r.ok) break; const s = await st(); out('   ', s); if (/used 1$/.test(s) === false && /turn Ilmar/.test(s)) break; }
await read('undone', ['M', 'J5', 'J6', 'J2'], { n: 300 }); await vits('undone');
const e = await enc(); await cast('J5', 'J5', 'fireball', ['Moleiro', 'Lobo 1', 'Lobo 2', 'Lobo 3', 'Lobo 4'], { level: 3 }, { origin: { col: 5, row: 6 }, sculptedIds: [who(e, 'J5').id] }); await dmg({ by: 'J5' }); await react(); out(await st()); await quiet();
