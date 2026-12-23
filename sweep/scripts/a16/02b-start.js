await d.M.L.goto(`/campaigns/${S.t.cid}`); await sleep(1200); await tap(d.M.L, 'Iniciar sessão'); await sleep(500); out('warned', (await words(d.M.L)).filter((l) => /falta|mesmo assim|Iniciar/i.test(l)));
await lat('the waiting pages open the session by themselves', () => tap(d.M.L, /^Iniciar/, { i: 0 }), /Ao vivo[^]*Dados/, W.slice(1));
await d.M.L.goto(`/campaigns/${S.t.cid}/session`); await read('in the session', W, { wait: 1500, n: 170 }); await vits('start');
