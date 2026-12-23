// A16-13b: does the wizard find Arcane Recovery on a phone; what the dropped druid and the one who did not rest read.
import { evidence, note } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { table, load } from './evening.mjs';
evidence('A16-8-arcane'); const ppl = await table(); const { id, ch } = load();
const [z, zs] = await Promise.all([open(ppl.Z, { phone: true, url: `/campaigns/${id}/session` }), open(ppl.Z, { phone: true, url: `/campaigns/${id}/characters/${ch.Z}` })]);
const f = z.getByRole('button', { name: 'Fechar', exact: true }); if (await f.count()) await f.first().click(); await z.getByRole('button', { name: /Ficha/ }).or(z.getByRole('tab', { name: /Ficha/ })).last().click(); await z.waitForTimeout(500);
console.log('[Z panel]', (await read(z, 2500)).slice(60)); await shot(z, 'a16-wizard-panel'); await z.getByRole('button', { name: /Gastar dados de vida/ }).click(); await z.waitForTimeout(700); console.log('[Z rest dialog]', (await z.getByRole('dialog').last().innerText()).replace(/\s+/g, ' ')); console.log('[Z sheet page]', (await read(zs, 12000)).match(/.{80}Recuperação Arcana.{0,200}/g)); await close();
