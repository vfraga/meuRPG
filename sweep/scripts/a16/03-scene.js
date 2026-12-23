// Scenes 3 to 5.
S.t.map = await L.map(S.t, { name: 'Moinho, térreo' }); const pt = (await S.t.M.do('Map/CreateMapPoint', { ...c(), mapId: S.t.map, kind: 'MAP_POINT_KIND_SCENE', name: 'O portão do moinho', description: 'As pás rangem sem vento.', hooks: 'O moleiro mente.' })).point; S.t.point = pt.id;
for (const [k, dc] of [['skill:perception', 13], ['skill:investigation', 12]]) await S.t.M.do('Map/AddSceneAction', { ...c(), mapId: S.t.map, pointId: pt.id, key: k, dc });
await lat('scene opened', () => S.t.M.do('Play/OpenScene', { ...c(), pointId: pt.id, audience: { everyone: true } }), /Cena: O portão/);
const im = (await L.upload(S.t.M, S.t.cid, 'moinho.png')).id; await lat('picture shown', () => S.t.M.do('Play/SetShownImage', { ...c(), imageId: im, audience: { kind: 'IMAGE_AUDIENCE_KIND_WHOLE_TABLE' } }), /mostrando/i);
for (const [i, w] of W.slice(1).entries()) await S.t.M.do('Map/PlaceMapToken', { ...c(), mapId: S.t.map, characterId: S.t.ch[w], ...L.sq(3 + i, 10), idempotencyKey: key() }).catch((e) => out('token', w, e.message.slice(0, 200)));
await read('scene, picture, map', W, { n: 200 });
const say = (w, text, o = {}) => S.t[w].raw('Play/SendSessionMessage', { ...c(), text, idempotencyKey: key(), ...(w === 'M' ? { speakerKind: 'SESSION_MESSAGE_SPEAKER_KIND_NARRATOR' } : { speakerKind: 'SESSION_MESSAGE_SPEAKER_KIND_CHARACTER', speakerId: S.t.ch[w] }), ...o }); S.say = say;
const rs = await Promise.all(W.map((w) => say(w, 'Fala de ' + w))); out('seven at once', rs.map((r) => (r.ok ? 'ok' : r.err)).join());
const g = await S.t.M.raw('Contest/RequestGroupCheck', { ...c(), skillKey: 'skill:perception', dc: 12, group: true, idempotencyKey: key() }); out('check', R(g, 60)); S.g = g.v?.groupCheck?.id; await read('check asked', ['J5', 'J6'], { n: 200 });
