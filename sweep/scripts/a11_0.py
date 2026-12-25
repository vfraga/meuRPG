"""The table for A11: two druids (5 and 3), a wizard and a chain warlock with familiars, a rogue, and the table's own Consertador with a companion that acts on a bonus action."""
import setup
from setup import *
PKG['R'] = 'rules'; PKG['I'] = 'identity'
def s2(n): return json.loads(json.dumps(next(x for x in PARTY if x[0] == n)[1]))
fol = s2('Folha'); lia = s2('Folha'); lia['classes'][0]['level'] = 3
for k in ('knownSpellKeys', 'preparedSpellKeys'): lia[k] = ['spell:' + s for s in ('cure-wounds', 'entangle', 'moonbeam', 'goodberry', 'flaming-sphere')]
lia['cantripKeys'] = ['spell:guidance', 'spell:produce-flame', 'spell:shillelagh']
pen = s2('Pensa'); pen['cantripKeys'] = ['spell:' + s for s in ('fire-bolt', 'shocking-grasp', 'light', 'mage-hand')]
pen['knownSpellKeys'] = ['spell:' + s for s in ('magic-missile', 'shield', 'sleep', 'find-familiar', 'misty-step', 'invisibility', 'fireball', 'fly', 'mage-armor', 'haste')]; pen['preparedSpellKeys'] = ['spell:' + s for s in ('magic-missile', 'shield', 'find-familiar', 'misty-step', 'invisibility', 'fireball', 'fly')]
som = s2('Sombra')
f3 = os.path.expanduser('~/T4.json')
if __name__ == '__main__':
    gm = people()[0]; print('me', err(gm.call('IIdentityService/GetMe', {}, quiet=True)) or 'in')
    v = gm.call('HCharacterService/PreviewChoices', dict(campaignId=json.load(open(os.path.expanduser('~/T1.json')))['c'], kind='CHARACTER_KIND_PLAYER', sheet=dict(full=som)), quiet=True)
    for g in v.get('groups', []):
        for c in g.get('choices', []):
            for o in c.get('options', []):
                if 'pact' in o['key']: print(o['key'], o.get('storedKey'))
                if 'chain' in str(o.get('storedKey')): som.setdefault('featureChoiceKeys', []).append(o['storedKey'])
    T = build('Mesa bichos', [('Lia', lia), ('Pensa', pen), ('x', {}), ('Folha', fol), ('Sombra', som), ('Rocha', s2('Rocha'))])
    c = T['c']; src = open('a12_30.py').read(); a = src.index('D = gm.call'); b = src.index("json.dump(T, open(os.path.expanduser('~/T3.json')", a); exec(src[a:b])
    P = people(); sh = sheet('x', '', 5, 'human', '', (10,14,14,16,12,8), ['investigation','medicine'], 'leather-armor', False, ['dagger']); sh['classes'] = [dict(classKey=T['cls'], level=5)]; choices(T, P[3], sh)
    r = P[3].call('HCharacterService/CreateCharacter', dict(campaignId=c, kind='CHARACTER_KIND_PLAYER', name='Tina', sheet=dict(full=sh), idempotencyKey=key())); print('Tina', err(r) or 'ok')
    if not err(r): T['ch']['Tina'] = r['character']['id']; place(T, gm, T['ch']['Tina'], 3, 13)
    json.dump(T, open(f3, 'w')); print(T['ch'])
