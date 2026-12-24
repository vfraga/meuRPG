const L = require('./br.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, page } = await L.open(); const u = `/campaigns/${T.c}/session`;
  const [m, br, pe] = await Promise.all([page('MESTRE', 1280, 800, u), page('Brasa', 390, 844, u), page('Pensa', 390, 844, u)]);
  for (const p of [m, br, pe]) { console.log('=====', p.who); console.log((await L.text(p)).slice(0, 2600)); console.log('BTN', (await L.btns(p)).slice(0, 1800)); }
  await L.shot(m, 'a06-m-idle'); await L.shot(br, 'a06-brasa-idle');
  await b.close(); })();
