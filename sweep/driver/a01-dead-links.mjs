// A01-5, 4 and 10 on a phone: what a stranger reads on a link that is dead, and the person the master refused.
import { people, FOUR, key, character, evidence } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
const C = 'campaigns.v1.CampaignService/', S = 'characters.v1.CharacterService/';
evidence('A01-refused-returns');
const { M, P1, P2, P3 } = await people(FOUR);
const id = (await M.must(C + 'CreateCampaign', { name: 'Porto Velho', xpMode: 'XP_MODE_ENEMIES', idempotencyKey: key() })).campaign.id;
const inv = (o) => M.must(C + 'CreateInvite', { campaignId: id, maxUses: 1, expiresIn: '604800s', ...o });
const used = await inv(), rev = await inv(), many = await inv({ maxUses: 5, requiresApproval: true });
await P3.must(C + 'AcceptInvite', { token: used.token });
await M.must(C + 'RevokeInvite', { campaignId: id, inviteId: rev.invite.id });
await Promise.all([['used', used.token], ['revoked', rev.token], ['nonsense', 'abc']].map(async ([t, token]) => {
  const q = await open(P1, { phone: true, url: `/invite#t=${token}` });
  console.log(`[invite ${t}] ${await read(q, 500)}`); await shot(q, `invite-${t}`, { keep: true });
}));
const c = await open(P1, { phone: true, url: '/claim#t=abc' }); console.log(`[claim nonsense] ${await read(c, 600)}`);
const cid = await character(P2, id, {}).catch(() => null);
await P2.must(C + 'AcceptInvite', { token: many.token });
const { SHEETS } = await import('./party.mjs');
const made = await character(P2, id, SHEETS.P2); console.log('made', made.status, made.why, made.b.character?.state);
const q = await open(P2, { phone: true, url: `/campaigns/${id}` }); console.log(`[P2 waits] ${await read(q, 600)}`);
await M.must(S + 'RejectCharacter', { campaignId: id, characterId: made.b.character.id });
await q.waitForTimeout(3000); console.log(`[P2 3 s after the refusal, no reload] ${await read(q, 500)}`);
await q.reload(); await q.waitForTimeout(900); console.log(`[P2 reloads] ${await read(q, 500)}`); await shot(q, 'refused');
const l = await open(P2, { phone: true, url: '/campaigns' }); console.log(`[P2 list] ${await read(l, 700)}`);
const again = await open(P2, { phone: true, url: `/invite#t=${many.token}` }); await again.waitForTimeout(900); console.log(`[P2 same invite again] ${again.url().split('#')[0]} ${await read(again, 300)}`); await shot(again, 'refused-returns', { keep: true });
console.log('M reads', JSON.stringify((await M.call(C + 'ListPendingMembers', { campaignId: id })).b));
await close();
