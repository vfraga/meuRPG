// Scenes 2 to 5: the session starts by hand on the master's laptop; scene, picture, map; talk; a check for one and one for all, the question open on both devices.
await tap(d.M.L, 'Iniciar sessão'); await sleep(500); const sure = d.M.L.locator('[role=dialog]').getByRole('button'); out('asks first', await sure.allInnerTexts());
S.dlg = async () => {}; await lat('session started, seen on the campaign page', () => (async () => { if (await sure.count()) await sure.last().click(); })(), /Ao vivo|em andamento desde|Entrar na sessão/, W);
await read('campaign page, live', ['M', 'J5'], { n: 260 });
await Promise.all(W.flatMap((w) => ['L', 'F'].map((k) => d[w][k].goto(`/campaigns/${S.t.cid}/session`)))); await read('in the session', W, { wait: 1800, n: 160 });
out('sheets', (await S.t.M.do('Character/ListCharacters', c())).characters.map((x) => [x.name, x.state])); await vits('start'); await S.t.M.do('Combat/ListEncounters', c()).catch(() => {});
