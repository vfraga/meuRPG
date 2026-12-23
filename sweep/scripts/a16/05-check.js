// Scene 5: the question is open on both devices of three players; one answers on the phone, one taps both at once, one types on the laptop.
for (const w of ['J5', 'J6', 'J4', 'M']) for (const k of ['L', 'F']) S.last[w + k] = await words(d[w][k]);
await tap(d.J5.F, /Rolar no app/); await read('J5 answered on the phone', ['J5'], { n: 300 });
await Promise.all([tap(d.J6.F, /Rolar no app/), (async () => { if (!(await d.J6.L.getByRole('button', { name: /Rolar no app/ }).count())) await tap(d.J6.L, /Rolar o teste/).catch(() => {}); await tap(d.J6.L, /Rolar no app/); })()].map((q) => q.catch((e) => out('one tap did not land', e.message.split('\n')[0])))); await read('J6 tapped on both', ['J6', 'M'], { n: 300 });
for (const w of ['J1', 'J2', 'J3', 'J4']) out(w, R(await S.t[w].raw('Contest/RollGroupCheck', { ...c(), groupCheckId: S.g, characterId: S.t.ch[w], roll: { d20Faces: { faces: [11] } }, idempotencyKey: key() }), 0));
await lat('group check closed', () => S.t.M.do('Contest/CloseGroupCheck', { ...c(), groupCheckId: S.g, idempotencyKey: key() }), /encerrou o teste|encerrado/i); const g = await S.t.M.do('Contest/GetGroupCheck', c()); out('members', (g.groupCheck?.members ?? []).map((m) => [m.name, m.total ?? m.roll?.total]));
for (const w of W) for (const k of ['L', 'F']) await tap(d[w][k], 'Fechar', { exact: true, timeout: 400 }).catch(() => {});
await S.t.M.do('Play/SetShownImage', { ...c(), imageId: '' }).catch(() => {}); await S.t.M.do('Play/CloseScene', c());
