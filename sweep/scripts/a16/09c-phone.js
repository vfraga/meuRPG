// Scene 9: Bento's phone falls off the network in his own turn; the laptop goes on; the phone comes back in the same turn. Two undos inside a turn.
await end('J1'); await turns((m) => m.label === 'Bento'); out(await st()); await quiet();
await d.J1.F.context().setOffline(true); await at('J1', 'J1', 'Moleiro', 16); out(await st()); await read('Bento attacks on the laptop, his phone is off', ['J1'], { n: 200 }); out('phone', (await btns(d.J1.F)).slice(0, 300)); await tap(d.J1.F, /Atacar/, { timeout: 1500 }).catch((x) => out('no Atacar on the phone')); await read('he taps Atacar on the phone without network', ['J1'], { n: 200 });
await undo(); out(await st()); await undo(); out(await st()); await read('two undos', ['J1'], { n: 200 });
await d.J1.F.context().setOffline(false); await sleep(1500); await read('phone back', ['J1'], { n: 260 }); out('phone buttons', (await btns(d.J1.F)).slice(0, 700));
