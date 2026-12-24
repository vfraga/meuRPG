const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r, page } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Pensa', 390, 844]]); const { MESTRE: m, Pensa: p } = r;
  // notes: one note open on the phone and on the laptop
  const l = await page('Pensa', 1280, 900, `/campaigns/${T.c}/session`); l.who = 'Pensa laptop'; const F = l.getByRole('button', { name: 'Fechar' }); if (await F.count()) await F.first().click().catch(() => {});
  for (const x of [p, l]) { await L.tap(x, /Anotações/); await x.waitForTimeout(500); } await D(p, 'notes'); 
  for (const x of [p, l]) { const e = x.getByRole('button', { name: /Editar/ }); console.log('edit', await e.count()); await e.first().click(); await x.waitForTimeout(400); }
  const ta = x => x.locator('[role=dialog] textarea, mat-dialog-container textarea, mat-bottom-sheet-container textarea').last();
  await ta(p).fill('CELULAR: a senha é lírio'); await L.tap(p, /Salvar/); await l.waitForTimeout(800); console.log('laptop editor now', await ta(l).inputValue()); await ta(l).fill('LAPTOP: o anel é de prata'); await L.tap(l, /Salvar/); await l.waitForTimeout(600); await D(l, 'after both'); await D(p, 'phone after'); await L.shot(l, 'a06-notes-lost');
  // passive values
  const s = await page('MESTRE', 1280, 1000, `/campaigns/${T.c}/characters/${T.ch.Vela}`); const t = await L.text(s); for (const k of ['passiva', 'Passiva']) { const i = t.indexOf(k); console.log(k, i < 0 ? 'absent' : t.slice(Math.max(0, i - 60), i + 60)); }
  // does the reader choice stay after sending
  const dlg = m.locator('mat-dialog-container, [role=dialog]').last(); await m.getByText('Para', { exact: true }).last().locator('xpath=..').getByRole('button').click(); await m.waitForTimeout(400);
  await dlg.getByText('Só algumas pessoas').click(); await dlg.getByText('Pensa').first().click(); await dlg.getByText('Folha').first().click(); await L.tap(m, 'Pronto');
  const box = m.locator('textarea').last(); await box.fill('Só para a sala.'); await m.getByRole('button', { name: /Enviar/ }).last().click(); await m.waitForTimeout(800); console.log('Para after send:', (await m.getByText('Para', { exact: true }).last().locator('xpath=..').innerText()).replace(/\n/g, ' '));
  await b.close(); })();
