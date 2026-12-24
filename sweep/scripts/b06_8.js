const L = require('./br.js'); const { prep, pg, tab } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json')); const cp = require('child_process');
const D = async (p, t) => { const d = p.locator('mat-dialog-container, mat-bottom-sheet-container, [role=dialog]'); console.log('DLG', p.who, t, (await d.count()) ? (await d.last().innerText()).replace(/\n+/g, ' | ').slice(0, 1300) : '-'); };
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Vela', 390, 844], ['Sombra', 390, 844]]); const { Vela: v, Sombra: s } = r;
  console.log(cp.execSync('python3 pre8.py').toString()); await v.waitForTimeout(1200);
  await pg(v, 900, 'body'); await D(v, 'asked'); await L.shot(v, 'a06-vela-asked-guidance'); await pg(s, 500);
  await L.tap(v, /Inspiração/); await D(v, 'inspiration'); await L.tap(v, /Rolar .*no app/); await D(v, 'rolled'); await L.shot(v, 'a06-vela-rolled'); await L.tap(v, 'Fechar a folha');
  await L.shot(v, 'a06-vela-after'); console.log('NAV', await v.locator('nav, [role=tablist]').allInnerTexts());
  await tab(v, /Conversa/); await pg(v, 900); await L.shot(v, 'a06-vela-conversa'); await tab(v, /Ficha/); await pg(v, 1800); await L.shot(v, 'a06-vela-ficha', true);
  await b.close(); })();
