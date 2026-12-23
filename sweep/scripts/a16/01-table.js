// Scene 1: the table is made; every invite, every sheet, every device.
S.t = await L.table('A cripta do moinho', { J3: L.CAST.druida(), J4: L.CAST.bruxo(), J5: L.CAST.mago(), J6: L.CAST.pequeno() }, { session: false });
await L.signInAll(['J1', 'J2']); const tk = (await S.t.M.do('Campaign/CreateInvite', { campaignId: S.t.cid, maxUses: 5, expiresIn: '86400s' })).token;
for (const w of ['J1', 'J2']) { S.t[w] = new L.User(w); await S.t[w].do('Campaign/AcceptInvite', { token: tk }); }
const a = await artificer(S.t, 'J1', 'Bento'); const b = structuredClone(a.body); b.name = 'Faísca'; const r = await S.t.J2.raw('Character/CreateCharacter', { ...c(), ...b, idempotencyKey: key() }); out('second artificer', R(r, 60)); S.t.ch.J2 = r.v.character.id; out('state', r.v.character.state);
await openAll(W, `/campaigns/${S.t.cid}`); await read('campaign page, before the approval', ['M', 'J2', 'J5'], { n: 700 });
out('approve', R(await S.t.M.raw('Character/ApproveCharacter', { ...c(), characterId: S.t.ch.J2 }), 60)); await read('approved', ['M', 'J2', 'J5']); save();
