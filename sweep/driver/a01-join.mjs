// A01, situations 1 to 12 and 25 over the API.
import { people, FOUR, evidence, note, key, character, join } from './lib.mjs';
const C = 'campaigns.v1.CampaignService/', S = 'characters.v1.CharacterService/';
evidence('A01-join');
const { M, P1, P2, P3, P1b } = await people({ ...FOUR, P1b: 'Jogador Teste' });
const show = (t, r) => console.log(`  ${t}: ${r.status} ${r.ok ? JSON.stringify(r.b).slice(0, 420) : r.why}`);
const campaign = async (name) => (await M.must(C + 'CreateCampaign', { name, xpMode: 'XP_MODE_ENEMIES', idempotencyKey: key() })).campaign.id;
const wizard = (name) => ({ name, race: 'race:gnome', subrace: 'subrace:rock-gnome', cls: 'class:wizard', sub: 'subclass:evocation', scores: [8, 14, 13, 15, 12, 10], skills: ['skill:investigation', 'skill:insight'] });
const invite = (campaignId, o = {}) => M.must(C + 'CreateInvite', { campaignId, maxUses: 1, expiresIn: '604800s', ...o });

note('1 the master creates the campaign; a player sees nothing of it');
const id = await campaign('A01 Cripta');
show('P1 opens it by id', await P1.call(C + 'GetCampaign', { campaignId: id }));
show('P1 lists', await P1.call(C + 'ListMyCampaigns'));

note('2+6 one invite with approval for five; P1 accepts on two devices at once, P2 once');
const five = await invite(id, { maxUses: 5, requiresApproval: true });
const acc = await Promise.all([P1.call(C + 'AcceptInvite', { token: five.token }), P1b.call(C + 'AcceptInvite', { token: five.token }), P2.call(C + 'AcceptInvite', { token: five.token })]);
acc.forEach((r, i) => show(['P1', 'P1 second device', 'P2'][i], r));
show('M pending', await M.call(C + 'ListPendingMembers', { campaignId: id }));
show('M invites (uses)', await M.call(C + 'ListInvites', { campaignId: id }));

note('12 P1 and P2 make a character; M asks for a change, P1 sends again, M approves; 4 M refuses P2');
const a = await character(P1, id, wizard('Pensantus')); show('P1 character', { ...a, b: { state: a.b.character?.state } });
const b = await character(P2, id, wizard('Pensantus')); show('P2 character of the same name', { ...b, b: { state: b.b.character?.state } });
const [ca, cb] = [a.b.character?.id, b.b.character?.id];
show('M asks for a change', { ...(await M.call(S + 'RequestCharacterChanges', { campaignId: id, characterId: ca, reason: 'Troque a perícia.', idempotencyKey: key() })), b: 'ok' });
const rd = await P1.call(S + 'GetCharacter', { campaignId: id, characterId: ca }); show('P1 reads', { ...rd, b: rd.b.character?.review });
show('P2 reads P1 character', await P2.call(S + 'GetCharacter', { campaignId: id, characterId: ca }));
show('P1 sends again', { ...(await P1.call(S + 'ResubmitCharacter', { campaignId: id, characterId: ca, idempotencyKey: key() })), b: 'ok' });
const twice = await Promise.all([1, 2].map(() => M.call(S + 'ApproveCharacter', { campaignId: id, characterId: ca })));
twice.forEach((r) => show('M approves (double tap)', { ...r, b: r.b.character?.state }));
show('M refuses P2', await M.call(S + 'RejectCharacter', { campaignId: id, characterId: cb }));
show('P2 opens the campaign after the refusal', await P2.call(C + 'GetCampaign', { campaignId: id }));
show('P2 opens the old invite again', await P2.call(C + 'AcceptInvite', { token: five.token }));
show('M pending again', await M.call(C + 'ListPendingMembers', { campaignId: id }));
show('M members', await M.call(C + 'ListMembers', { campaignId: id }));

note('7 a member opens the invite again; 8 the master opens the own invite');
show('P1 again', await P1.call(C + 'AcceptInvite', { token: five.token }));
show('M own', await M.call(C + 'AcceptInvite', { token: five.token }));
show('invites', await M.call(C + 'ListInvites', { campaignId: id }));

note('5 used up, revoked, nonsense; two people race for the last use');
const one = await invite(id);
(await Promise.all([P2, P3].map((p) => p.call(C + 'AcceptInvite', { token: one.token })))).forEach((r, i) => show(`race ${['P2', 'P3'][i]}`, r));
const rev = await invite(id);
await M.must(C + 'RevokeInvite', { campaignId: id, inviteId: rev.invite.id });
show('P3 revoked', await P3.call(C + 'AcceptInvite', { token: rev.token }));
show('P3 nonsense', await P3.call(C + 'AcceptInvite', { token: 'abc' }));

note('9 to 11 the reserved character');
const id2 = await campaign('A01 Reserva');
const r1 = await character(M, id2, { ...wizard('Brisa'), forPlayer: true }); show('M reserves', { ...r1, b: { state: r1.b.character?.state, reserved: r1.b.character?.reserved } });
const cr = r1.b.character.id;
show('M own claim', await M.call(S + 'PreviewClaim', { token: (await M.must(S + 'CreateClaimLink', { campaignId: id2, characterId: cr, validityDays: 7 })).token }));
const link = (await M.must(S + 'CreateClaimLink', { campaignId: id2, characterId: cr, validityDays: 7 })).token;
show('P2 card', await P2.call(S + 'PreviewClaim', { token: link }));
const race = await Promise.all([P2, P3].map((p) => p.call(S + 'ClaimCharacter', { token: link })));
race.forEach((r, i) => show(`claim ${['P2', 'P3'][i]}`, r));
const list = await M.call(S + 'ListCharacters', { campaignId: id2 }); show('M list', list);
const wrong = race[0].ok ? P2 : P3, right = race[0].ok ? P3 : P2;
show('M gives back to the reserve', { ...(await M.call(S + 'ReturnCharacterToReserve', { campaignId: id2, characterId: cr })), b: 'ok' });
show('the wrong person reads the sheet', await wrong.call(S + 'GetCharacter', { campaignId: id2, characterId: cr }));
const link2 = (await M.must(S + 'CreateClaimLink', { campaignId: id2, characterId: cr, validityDays: 1 })).token;
show('the right person claims', await right.call(S + 'ClaimCharacter', { token: link2 }));
show('claims the same again (double tap)', await right.call(S + 'ClaimCharacter', { token: link2 }));
show('members', await M.call(C + 'ListMembers', { campaignId: id2 }));
note('expired: kept for a later look'); const ex = await invite(id2, { expiresIn: '300s' });
const { state } = await import('./lib.mjs'); state.set({ expiring: { token: ex.token, at: Date.now() + 300e3 }, a01: id, a01r: id2, a01c: ca });
