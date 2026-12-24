// A01 21-24: nobody removed, nobody leaves; a character returned to the reserve, in and out of a fight.
import { W, st, ids, npc, show, cid } from './st.mjs'; import * as F from './fight.mjs'; const M = W.mestre, C = W.bruxo; await F.session();
const uid = (await M.c('Play/GetLiveSession')).vitals.find(v => v.characterId === ids.bruxo).playerUserId;
show('remove a member through the pending call', await M.c('Campaign/RemovePendingMember', { userId: uid }, { quiet: true }));
show('return to reserve in a fight', await M.c('Character/ReturnCharacterToReserve', { characterId: ids.bruxo }, { quiet: true })); await F.closeFight();
const wc = C.watch(); await new Promise(r => setTimeout(r, 300)); show('return out of a fight', (await M.c('Character/ReturnCharacterToReserve', { characterId: ids.bruxo })).character?.reserved); await new Promise(r => setTimeout(r, 400)); show('C events', wc.take()); wc.stop();
show('C live', (await C.c('Play/GetLiveSession')).vitals ?? 'no character'); show('C still member', (await C.c('Campaign/ListMembers')).members.length);
show('M vitals', (await M.c('Play/GetLiveSession')).vitals.map(v => v.name)); const f = await F.fight({ names: ['mago', 'bruxo'] }); show('fight with the reserved one', f.ERR ? f : F.line(f)); await F.closeFight();
const l = await M.c('Character/CreateClaimLink', { characterId: ids.bruxo, validityDays: 1 }); show('C claims back', (await C.c('Character/ClaimCharacter', { campaignId: undefined, token: l.token })).characterName); show('state', (await C.c('Character/GetCharacter', { characterId: ids.bruxo })).character.state);
