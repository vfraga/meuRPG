await quiet(); let taps = 0; const T = async (n, o) => { taps++; await tap(d.M.L, n, o); await sleep(350); };
await T(/^I Ilmar|Ilmar.*Inic/); out('row', (await btns(d.M.L)).split('I Ilmar')[1]?.slice(0, 400)); await read('row of Ilmar open', ['M'], { n: 400, dev: ['L'] });
await U.shot(d.M.L, 'a16-corrigir-mestre');
