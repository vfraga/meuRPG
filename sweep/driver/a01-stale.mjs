// A01-3: the player waits on two pages while the master approves; does either move by itself within 50 seconds, or when the person comes back to it?
import { people, FOUR, key, character, evidence, note } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { SHEETS } from './party.mjs';
const C = 'campaigns.v1.CampaignService/', S = 'characters.v1.CharacterService/';
evidence('A01-approval-not-seen');
const { M, P1 } = await people(FOUR);
const id = (await M.must(C + 'CreateCampaign', { name: 'Lago Cinza', xpMode: 'XP_MODE_ENEMIES', idempotencyKey: key() })).campaign.id;
const inv = await M.must(C + 'CreateInvite', { campaignId: id, maxUses: 3, expiresIn: '604800s', requiresApproval: true });
await P1.must(C + 'AcceptInvite', { token: inv.token });
const cid = (await character(P1, id, SHEETS.P1)).b.character.id;
const [camp, sheet] = await Promise.all([open(P1, { phone: true, url: `/campaigns/${id}` }), open(P1, { phone: true, url: `/campaigns/${id}/characters/${cid}` })]);
await M.must(S + 'ApproveCharacter', { campaignId: id, characterId: cid });
const t0 = Date.now();
const waits = async (p) => /Esperando a aprovação/.test(await read(p, 5000));
for (const s of [5, 35, 50]) {
  await camp.waitForTimeout(Math.max(0, s * 1000 - (Date.now() - t0)));
  note(`${s} s after the approval: campaign page still says "Esperando a aprovação": ${await waits(camp)}; the sheet: ${await waits(sheet)}`);
}
await shot(camp, 'A01-approval-not-seen', { keep: true });
await Promise.all([camp, sheet].map((p) => p.evaluate(() => { document.dispatchEvent(new Event('visibilitychange')); window.dispatchEvent(new Event('focus')); })));
await camp.waitForTimeout(1500);
note(`after coming back to the tab: campaign ${await waits(camp)}, sheet ${await waits(sheet)}`);
await camp.reload(); await camp.waitForTimeout(1000); note(`after a reload: ${await waits(camp)}; reads: ${await read(camp, 500)}`);
await close();
