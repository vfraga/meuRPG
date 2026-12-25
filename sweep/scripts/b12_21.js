const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T2.json'));
(async () => {
  const S = `print([(d['id'][:4], d['amount'], d['status'], d.get('encounterId','')[:4]) for d in t('MESTRE','PPlayService/ListTrapDamages').get('damages',[])], 'now', t.enc().get('id','')[:4], t.enc().get('status'))\n`;
  py('~/T2.json', 'a12-22-pit-left.txt', S + `t.e=t.enc()['id']; print('end', err(t('MESTRE','PCombatService/EndEncounter',encounterId=t.e)))\n` + S);
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Vela', 390, 844]]); const { MESTRE: m, Vela: v } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  { const q = m.getByRole('button', { name: /Voltar à sessão/ }); if (await q.count()) { await q.first().click(); await w(m); } }
  const t = await L.text(m, 'main'); const i = t.search(/Fosso|[Aa]rmadilha/); console.log('M', i < 0 ? 'no trap text' : t.slice(Math.max(0, i - 200), i + 600)); console.log((await L.btns(m)).match(/[^·]*(Aplicar|Descartar|dano)[^·]*/gi)); await L.shot(m, 'a12-m-pit-left', true);
  const a = m.getByRole('button', { name: /Aplicar/ }); if (await a.count()) { await a.first().click(); await w(m, 900); console.log('after Aplicar', (await L.text(m)).match(/[^|]*(não|erro|Fosso)[^|]*/gi)); }
  py('~/T2.json', 'a12-22-pit-left.txt', S + `print(t.v('Vela').get('hitPointsCurrent'))\nfor d in t('MESTRE','PPlayService/ListTrapDamages').get('damages',[]):\n    if 'ROLLED' in d['status']: print('apply', err(t('MESTRE','PPlayService/ApplyTrapDamage',trapDamageId=d['id'])) or 'ok')\nprint(t.v('Vela').get('hitPointsCurrent'))\n` + S);
  await b.close(); })();
