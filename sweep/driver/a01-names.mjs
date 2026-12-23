// A01-2, 25: is a new player offered to choose a name; what the master reads with and without it; a very long name and two equal ones.
import { people, FOUR, key, evidence, note, join, character } from './lib.mjs';
import { SHEETS } from './party.mjs';
import { open, read, shot, close } from './ui.mjs';
const C = 'campaigns.v1.CampaignService/';
const ppl = await people(FOUR); const { M, P1, P2, P3 } = ppl; evidence('A01-names');
const id = (await M.must(C + 'CreateCampaign', { name: 'A01 Nomes', xpMode: 'XP_MODE_ENEMIES', idempotencyKey: key() })).campaign.id;
for (const k of ['P1', 'P2', 'P3']) { await join(M, ppl[k], id, true); await character(ppl[k], id, SHEETS[k]).catch((e) => note(String(e).slice(0, 200))); }
const [p1, m] = await Promise.all([open(P1, { phone: true, url: `/campaigns/${id}` }), open(M, { url: `/campaigns/${id}` })]); await m.waitForTimeout(900);
const strip = (t) => t.replace(/sensors \| A sessão.*?close \| /g, ''); console.log('[P1 waiting]', strip(await read(p1, 6000)).slice(0, 900)); console.log('[M]', strip(await read(m, 6000)).slice(60, 1500)); await shot(m, 'pending-without-names', { keep: true }); await shot(p1, 'p1-pending-names', { full: true });
console.log('P1 is offered to choose a name:', await p1.getByText(/nome que a mesa/i).count(), '; M:', await m.getByText(/nome que a mesa/i).count());
await close();
