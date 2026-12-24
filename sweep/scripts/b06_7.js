const L = require('./br.js'); const { prep, pg, tab } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
const D = async (p, t) => { const d = p.locator('mat-dialog-container, mat-bottom-sheet-container, [role=dialog]'); console.log('DLG', p.who, t, (await d.count()) ? (await d.last().innerText()).replace(/\n+/g, ' | ').slice(0, 1200) : '-'); };
const cut = async (p, a, n = 900) => { const t = await L.text(p, 'main'); const i = t.indexOf(a); console.log(p.who, a, '>>', i < 0 ? 'absent' : t.slice(i, i + n)); };
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1400], ['Brasa', 390, 844], ['Pensa', 390, 844], ['Vela', 390, 844]]); const { MESTRE: m, Brasa: br, Pensa: pe, Vela: ve } = r;
  await tab(m, /Cena/); await cut(m, 'Teste'); await L.shot(m, 'a06-m-check-open');
  await pg(ve, 500); await D(pe, 'before'); await L.shot(pe, 'a06-pensa-asked'); await pe.reload(); await pe.waitForTimeout(1500); await D(pe, 'after reload');
  if (!(await pe.getByRole('button', { name: 'Digitar o resultado' }).count())) await L.tap(pe, 'Rolar o teste');
  await L.tap(pe, 'Digitar o resultado'); await D(pe, 'typing'); await L.shot(pe, 'a06-pensa-type');
  const i = pe.locator('[role=dialog] input, mat-bottom-sheet-container input, mat-dialog-container input').last(); console.log('inputs', await i.count()); if (await i.count()) { await i.fill('25'); await pe.waitForTimeout(300); await D(pe, '25'); await i.fill('9'); }
  const ok = pe.getByRole('button', { name: /Confirmar|Enviar|Usar|Rolar com|Salvar|Registrar/ }); console.log(await L.btns(pe)); if (await ok.count()) { await ok.last().dblclick(); await pe.waitForTimeout(900); } await D(pe, 'typed');
  await cut(m, 'Teste pedido', 1500); await L.shot(m, 'a06-m-check-answered');
  if (await L.tap(m, /Encerrar/)) { await cut(m, 'Teste pedido', 700); await L.shot(m, 'a06-m-check-closed'); await br.waitForTimeout(500); await pg(br, 600); await D(pe, 'closed'); await L.shot(br, 'a06-brasa-closed'); }
  await b.close(); })();
