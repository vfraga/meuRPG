const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => {
  py('~/T1.json', 'a12-27-undo-late.txt', `t.setv('Pensa',hitPointsCurrent=30); t.fight([('ogre',1)],inits=dict(Pensa=20,Vela=15,Folha=2,Brasa=3,Sombra=4,Rocha=5)); t.cast('Pensa','fly',['Pensa'],3); t.hp('Pensa',hitPoints=6); t.until('Ogro'); t.put('Ogro',4,5); t.hit('Ogro','Pensa','basic:0',15,9); t.show('Pensa')\nr=t.lines(); print('undoable now', bool(r.get('undoableEventId') or [x for d in r['rounds'] for x in d['entries'] if x.get('undoable')])); t.end(); r=t.lines(); print('after the turn ends', bool([x for d in r['rounds'] for x in d['entries'] if x.get('undoable')]))`);
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000]]); const { MESTRE: m } = r; const w = (x, n = 500) => x.waitForTimeout(n); await w(m, 1500);
  await L.tap(m, /Registro/); await w(m); console.log((await L.btns(m)).match(/[^·]*(Desfazer)[^·]*/g)); const t = await L.text(m, 'main'); console.log((t.match(/[^|]*[Dd]esfaz[^|]*/g))); await L.shot(m, 'a12-m-undo-late', true);
  await b.close(); })();
