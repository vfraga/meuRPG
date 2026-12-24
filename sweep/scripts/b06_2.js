const L = require('./br.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
const say = async (p, n = 2200) => { console.log('=====', p.who); console.log((await L.text(p, 'main')).slice(0, n)); console.log('BTN', (await L.btns(p)).slice(0, 1500)); };
(async () => { const { b, page } = await L.open(); const u = `/campaigns/${T.c}/session`;
  const [m, br, pe] = await Promise.all([page('MESTRE', 1280, 800, u), page('Brasa', 390, 844, u), page('Pensa', 390, 844, u)]);
  await L.tap(m, 'Voltar à sessão'); await say(m, 3000); await L.shot(m, 'a06-m-session');
  await L.tap(pe, 'Fechar'); await L.tap(br, 'Fechar');
  await L.tap(m, /Teste em grupo|Pedir teste|Pedir/); console.log('DIALOG', (await L.btns(m)).slice(0, 2500)); await L.shot(m, 'a06-m-ask');
  const d = m.locator('mat-dialog-container, [role=dialog]'); if (await d.count()) console.log('TXT', (await d.first().innerText()).replace(/\n+/g, ' | ').slice(0, 3000));
  await b.close(); })();
