const l = await S.t.M.do('Character/ListCharacters', c()); out(l.characters.map((x) => [x.name, x.state, x.level]));
const g = await S.t.M.do('Progression/GetProgression', c()).catch((e) => out(e.message.slice(0, 120))); out(g);
for (const w of Object.keys(S.t.ch)) out(w, R(await S.t.M.raw('Character/ApproveCharacter', { ...c(), characterId: S.t.ch[w] }), 0));
await Promise.all(['M', 'J2'].flatMap((w) => ['L', 'F'].map((k) => d[w][k].reload()))); await read('reloaded', ['M', 'J2'], { wait: 2500 });
