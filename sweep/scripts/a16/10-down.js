// Scene 10: the captain drops Nerissa; she rolls death saves on her phone; Salvia heals her; she acts again.
await tap(d.J1.F, 'Cancelar').catch(() => {}); await adj('J4', 6); await turns((m) => m.label === 'Nerissa', { Moleiro: async () => { await at('M', 'Moleiro', 'J4', 19); } }); out(await st()); if ((await vit()).J4.hitPointsCurrent) { await adj('J4', 1); }
await quiet();
