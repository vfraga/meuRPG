const L = require('./br.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T3.json'));
(async () => { const o = await L.open(); const v = await o.page('Vela', 390, 844, `/campaigns/${T.c}/characters/${T.ch.Tina}`); await v.waitForTimeout(1500); console.log(v.url());
  const find = async k => { const s = await L.text(v, 'body'); console.log(k, (s.match(/.{0,120}([Ff]erramenta|[Ll]adr|gazua).{0,200}/g) || ['nothing of tools, ' + s.length + ' characters']).slice(0, 5).join('\n--\n')); };
  await find('first page'); for (const t of await v.getByRole('tab').all()) { const n = (await t.innerText()).trim(); await t.click(); await v.waitForTimeout(500); await find(n); }
  await L.shot(v, 'a06-tina-full-sheet', true); console.log((await L.btns(v)).slice(0, 700)); await o.b.close(); })().catch(e => { console.log(String(e).split('\n').slice(0, 3).join(' ')); process.exit(1); });
