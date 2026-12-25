const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => {
  py('~/T1.json', 'a12-26-heal-lost.txt', `t.e=t.enc()['id']; t.hp('Pensa',hitPoints=3); t.end(); t.until('Goblin 2'); t.hp('Pensa',hitPoints=0); t.until('Vela'); t.setv('Vela',spellSlotsUsed=[dict(level=1,used=0)])`);
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Vela', 390, 844], ['MESTRE', 1280, 1000]]); const { Vela: v, MESTRE: m } = r; const w = (x, n = 500) => x.waitForTimeout(n); await w(v, 1200);
  await v.getByRole('tab', { name: /Magias/ }).first().click(); await w(v, 300); await v.getByRole('button', { name: /Conjurar Palavra Curativa/ }).first().click(); await w(v); await v.getByRole('button', { name: /Escolher na lista/ }).click(); await w(v); await v.getByText('Pensa').last().click(); await v.getByRole('button', { name: /Conjurar Palavra Curativa/ }).last().click(); await w(v, 1200);
  const rl = async (x, k) => console.log(k, (await L.btns(x)).match(/[^·]*(Rolar|Digitar|Aplicar|Descartar)[^·]*/g)); await rl(v, 'VELA live'); await rl(m, 'MESTRE live'); await L.shot(m, 'a12-m-heal-waiting', true);
  await v.reload(); await w(v, 5000); await rl(v, 'VELA reloaded'); await L.shot(v, 'a12-vela-heal-reloaded', true); const t = await L.text(v, 'main'); console.log(t.slice(0, 500), '...', /Palavra Curativa/.test(t)); await v.getByRole('button', { name: /Abrir o registro do combate/ }).click().catch(() => {}); await w(v); await rl(v, 'VELA log open');
  await m.reload(); await w(m, 5000); await rl(m, 'MESTRE reloaded'); 
  const e = v.getByRole('button', { name: /Encerrar turno/ }); await e.last().click(); await w(v, 1000); await D(v, 'end turn'); console.log('Q', (await L.text(v)).match(/[^|]*(espera|falta|Falta|rolar|perd)[^|]*/g)); await L.shot(v, 'a12-vela-heal-end');
  py('~/T1.json', 'a12-26-heal-lost.txt', `t.e=t.enc()['id']; print(t.cur(), t.v('Vela').get('spellSlots')[0]); t.show('Pensa','MESTRE')`);
  await b.close(); })();
