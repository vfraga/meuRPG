"""Third player joins with the Consertador at level 5; then a fight where the class's own healing, hook, aura and companion meet the fall."""
from setup import *
P = people(); gm = P[0]; T = json.load(open(os.path.expanduser('~/T3.json'))); c = T['c']; evidence('a12-32-own-class.txt')
p = P[2]; n = 'Tina'   # the account of Pensa, who has no character at this table... the third seat
i = gm.call('CCampaignService/CreateInvite', dict(campaignId=c, maxUses=1, expiresIn='3600s'), quiet=True); r = P[3].call('CCampaignService/AcceptInvite', dict(token=i['token']), quiet=True); print('join', err(r) or 'ok')
sh = sheet('x', '', 5, 'human', '', (10,14,14,16,12,8), ['investigation','medicine'], 'leather-armor', False, ['dagger'])
sh['classes'] = [dict(classKey=T['cls'], level=5)]; choices(T, P[3], sh)
v = P[3].call('HCharacterService/PreviewChoices', dict(campaignId=c, kind='CHARACTER_KIND_PLAYER', sheet=dict(full=sh)), quiet=True); print(err(v), json.dumps([dict(k=x.get('kind'), m=x.get('missing')) for g in v.get('groups', []) for x in g.get('choices', []) if x.get('missing')])[:500])
r = P[3].call('HCharacterService/CreateCharacter', dict(campaignId=c, kind='CHARACTER_KIND_PLAYER', name=n, sheet=dict(full=sh), idempotencyKey=key())); print('create', err(r) or 'ok', json.dumps(r, ensure_ascii=False)[:600] if err(r) else '')
if not err(r):
    T['ch'][n] = r['character']['id']; T['seat'] = P[3].name; place(T, gm, T['ch'][n], 3, 7); json.dump(T, open(os.path.expanduser('~/T3.json'), 'w'))
print({k: v for k, v in T.items() if k in ('ch', 'cls', 'seat')})
