await quiet(); await tap(d.J6.F, /Rolar 1d6 no app/); await sleep(900); await read('rolled after the crash', ['J6', 'M'], { n: 260 }); out('pending', (await pend()).map((x) => x.status), await st());
