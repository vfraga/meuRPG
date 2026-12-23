// A01 on screens: the invite signed out, waiting, approval, refusal, dead links, the claim card.
import { people, FOUR, note, key, character } from './lib.mjs';
import { open, read, shot, settle, close } from './ui.mjs';
const C = 'campaigns.v1.CampaignService/', S = 'characters.v1.CharacterService/';
const { M, P1, P2, P3 } = await people(FOUR);
const id = (await M.must(C + 'CreateCampaign', { name: 'Torre do Sal', xpMode: 'XP_MODE_ENEMIES', idempotencyKey: key() })).campaign.id;
const inv = (o) => M.must(C + 'CreateInvite', { campaignId: id, maxUses: 1, expiresIn: '604800s', ...o });
const say = async (t, page, n) => console.log(`\n[${t}] ${page.url().replace(/[#?].*/, '')}\n${await read(page, n)}`);
note('master, empty campaign');
const m = await open(M, { url: `/campaigns/${id}` }); await say('M', m); await shot(m, 'm-empty');
const five = await inv({ maxUses: 5, requiresApproval: true });
const phone = await open(P1, { phone: true, signedOut: true, url: `/invite#t=${five.token}` }); await say('P1 signed out opens the invite', phone, 700); await shot(phone, 'p1-invite-out');
await phone.getByRole('link', { name: /Entrar/ }).or(phone.getByRole('button', { name: /Entrar/ })).last().click();
await settle(phone); console.log('  at', new URL(phone.url()).host);
await phone.getByRole('button', { name: 'Jogador Teste', exact: true }).click(); await settle(phone, 1800);
await say('P1 after sign-in', phone, 900); await shot(phone, 'p1-after');
const p2 = await open(P2, { phone: true, url: `/invite#t=${five.token}` }); await settle(p2, 1500); await say('P2 signed in opens the invite', p2, 600);
await settle(m, 1500); await m.reload(); await settle(m, 1000); await say('M with two pending without a character', m, 2600); await shot(m, 'm-pending', { full: true });
for (const [t, tok] of [['used up', null], ['revoked', null], ['nonsense', 'abc']]) {
  let token = tok;
  if (!token) { const i = await inv(); token = i.token; if (t === 'revoked') await M.must(C + 'RevokeInvite', { campaignId: id, inviteId: i.invite.id }); else await P3.must(C + 'AcceptInvite', { token }); }
  const q = await open(P2, { phone: true, url: `/invite#t=${token}` }); await settle(q, 800); await say(`P2 opens a ${t} invite`, q, 600);
}
console.log('page errors', { m: m.errors, phone: phone.errors, p2: p2.errors });
await close();
