// What the master's own page offers for two friends who come running; then Nerissa is healed and on her feet or not.
await d.M.L.getByRole('button', { name: /Adicionar|Colocar|entrar/i }).allInnerTexts().then((x) => out('master add buttons', x)); out((await btns(d.M.L)).slice(0, 1500));
const v = await say('J1', 'Descemos correndo!'); await U.shot(d.M.L, 'a16-reforco-mestre');
await S.end('M'); await turns((m) => m.label === 'Salvia'); await order(); await cast('J3', 'J3', 'healing-word', ['J4'], { level: 1 }); await sleep(600); out('after the heal', await cond('Nerissa')); await read('healed', ['J4'], { n: 330 });
