const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T3.json'));
(async () => {
  py('~/T3.json', 'a06-40-own-tool.txt', `print(err(t('MESTRE','PCombatService/EndEncounter',encounterId=t.enc()['id']))); t.heal_all()`);
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Vela', 390, 844]]); const { Vela: v } = r; const w = (x, n = 600) => x.waitForTimeout(n); await w(v, 1500);
  await v.getByRole('button', { name: 'Ficha' }).last().click().catch(() => tab(v, 'Ficha')); await w(v, 1200); const s = await L.text(v, 'body'); console.log((s.match(/.{0,160}([Ff]erramenta|[Ll]adr).{0,260}/g) || ['no tool on the sheet']).slice(0, 4).join('\n--\n')); await L.shot(v, 'a06-tina-sheet', true);
  await L.tap(v, 'Dados'); await w(v); await D(v, 'dados', 1500); await L.shot(v, 'a06-tina-dice'); console.log((await L.btns(v)).slice(0, 900));
  await b.close(); })().catch(e => { console.log(String(e).split('\n').slice(0, 3).join(' ')); process.exit(1); });
