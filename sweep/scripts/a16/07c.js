await react({ J4: { slot: { level: 3, pact: true } } }); await dmg({ by: 'J4' }); await react(); await put();
const near = (l) => async () => { for (const n of [18]) await at('M', l, 'J4', n, l === 'Moleiro' ? 9 : 10); };
await turns((m) => m.label === 'Ilmar', { Moleiro: async () => { await at('M', 'Moleiro', 'J4', 19, 9); }, 'Lobo 1': near('Lobo 1'), 'Lobo 3': near('Lobo 3'), 'Lobo 4': near('Lobo 4'), J1: async () => at('J1', 'J1', 'Lobo 1', 5), J3: async () => cast('J3', 'J3', 'entangle', []), J4: async (m) => { await read('Nerissa on her turn', ['J4', 'J1', 'M'], { n: 420 }); } });
await order(); await vits('before Ilmar'); await read('Ilmar is on turn', ['J4', 'J5', 'M'], { n: 250 });
