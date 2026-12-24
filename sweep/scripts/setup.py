"""Builds one table: a master, six players at level 5 (3 for the fighter), a map with a grid and a session."""
import json, sys, io, struct, zlib
from lib import *
def sheet(cls, sub, lvl, race, subrace, sc, skills, armor='', shield=False, weapons=(), cantrips=(), spells=(), prepared=None, items=()):
    k = ('strength','dexterity','constitution','intelligence','wisdom','charisma')
    return dict(baseScores=dict(zip(k, sc)), raceKey='race:'+race, subraceKey=('subrace:'+subrace if subrace else ''),
      classes=[dict(classKey='class:'+cls, level=lvl, subclassKey='subclass:'+sub)],
      customBackground=dict(name='Aventureiro', skillKeys=['skill:insight','skill:animal-handling']),
      skillProficiencyKeys=['skill:'+s for s in skills], hitPoints=dict(method='HIT_POINTS_METHOD_AVERAGE'),
      armorKey=('equipment:'+armor if armor else ''), shield=shield, weaponKeys=['equipment:'+w for w in weapons],
      cantripKeys=['spell:'+s for s in cantrips], knownSpellKeys=['spell:'+s for s in spells],
      preparedSpellKeys=['spell:'+s for s in (spells if prepared is None else prepared)],
      magicItems=[dict(key=i) for i in items], coins=dict(gold=1000))
PARTY = [
 ('Brasa', sheet('fighter','champion',3,'human','',(16,13,15,10,12,8),['athletics','perception'],'chain-mail',True,['longsword','longbow'])),
 ('Pensa', sheet('wizard','evocation',5,'gnome','rock-gnome',(8,14,14,15,12,10),['arcana','investigation'],'',False,['dagger'],
    ['fire-bolt','ray-of-frost','light','mage-hand'],['magic-missile','shield','sleep','detect-magic','misty-step','hold-person','fireball','fly','mage-armor','haste'],['magic-missile','shield','sleep','misty-step','hold-person','fireball','fly'])),
 ('Vela', sheet('cleric','life',5,'dwarf','hill-dwarf',(14,10,14,8,15,12),['medicine','religion'],'chain-mail',True,['warhammer'],
    ['sacred-flame','guidance','spare-the-dying','light'],['cure-wounds','healing-word','bless','aid','revivify','spiritual-weapon','hold-person'])),
 ('Folha', sheet('druid','land',5,'dwarf','hill-dwarf',(10,14,14,10,15,8),['perception','nature'],'leather-armor',False,['scimitar'],
    ['guidance','produce-flame','shillelagh','druidcraft'],['cure-wounds','healing-word','entangle','goodberry','moonbeam','conjure-animals','pass-without-trace'])),
 ('Sombra', sheet('warlock','fiend',5,'tiefling','',(8,14,14,12,10,15),['deception','intimidation'],'leather-armor',False,['dagger'],
    ['eldritch-blast','minor-illusion','mage-hand'],['charm-person','hellish-rebuke','hold-person','misty-step','fly','fear'])),
 ('Rocha', sheet('rogue','thief',5,'halfling','lightfoot-halfling',(8,15,14,12,12,13),['stealth','sleight-of-hand','perception','deception'],'leather-armor',False,['shortsword','shortbow'])),
]
FLOORS = [8, 3]
def choices(T, p, sh, kind='CHARACTER_KIND_PLAYER'):
    for _ in range(12):
        r = p.call('HCharacterService/PreviewChoices', dict(campaignId=T['c'], kind=kind, sheet=dict(full=sh)), quiet=True)
        if err(r): print('choices', err(r)); return
        n = 0; taken = set(); ks = sh.setdefault('featureChoiceKeys', [])
        for g in r.get('groups', []):
            for c in g.get('choices', []):
                need = c.get('missing', 0)
                if c.get('kind') == 'CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT':
                    x = sh.setdefault('extraAbilityBonuses', {}); b = sh['baseScores']
                    for a in b:
                        while need > 0 and b[a] > 8 and x.get(a, 0) < 10: b[a] -= 1; x[a] = x.get(a, 0) + 1; need -= 1; n += 1
                    continue
                for o in c.get('options', []):
                    if need <= 0: break
                    if o['key'] in c.get('picked', []) or o.get('storedKey') in ks or o['key'] in taken or o.get('reasonPt') or o.get('needsText'): continue
                    taken.add(o['key']); ks.append(o['storedKey']); need -= 1; n += 1
        if not n: return
def png(w, h, rgb):
    raw = b''.join(b'\0' + bytes(rgb) * w for _ in range(h))
    ch = lambda t, d: struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d))
    return b'\x89PNG\r\n\x1a\n' + ch(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + ch(b'IDAT', zlib.compress(raw)) + ch(b'IEND', b'')
def upload(T, gm, rgb, name):
    r = requests.post(BASE + '/uploads/images', headers={'Cookie': gm.cookie, 'Origin': BASE, 'Sec-Fetch-Site': 'same-origin'}, data=dict(campaign_id=T['c']), files=dict(file=(name, png(960, 640, rgb), 'image/png')))
    if r.status_code != 201: print('upload', r.status_code, r.text[:200]); return None
    return r.json()['id']
JAR = os.path.expanduser('~/cookies.json')  # never in the repository
def people():
    jar = json.load(open(JAR)) if os.path.exists(JAR) else {}; out = []
    for i, n in zip(range(1, 8), ['MESTRE'] + [c[0] for c in PARTY]):
        p = Person(f'devidp-mesa-{i}', n)
        for wait in (0, 5, 10, 20):
            if n in jar: p.cookie = jar[n]; break
            time.sleep(wait)
            try: p.login(); jar[n] = p.cookie
            except Exception: pass
        out.append(p)
    json.dump(jar, open(JAR, 'w')); return out
def build(name, party=PARTY):
    P = people(); gm = P[0]; T = dict(ch={}, u={})
    r = gm.call('CCampaignService/CreateCampaign', dict(name=name, xpMode='XP_MODE_ENEMIES', idempotencyKey=key()))
    if err(r): print(err(r)); sys.exit(1)
    T['c'] = r['campaign']['id']
    for p, (n, sh) in zip(P[1:], party):
        i = gm.call('CCampaignService/CreateInvite', dict(campaignId=T['c'], maxUses=1, expiresIn='3600s'), quiet=True)
        r = p.call('CCampaignService/AcceptInvite', dict(token=i['token']), quiet=True)
        if err(r): print(n, err(r))
        sh = json.loads(json.dumps(sh)); choices(T, p, sh)
        r = p.call('HCharacterService/CreateCharacter', dict(campaignId=T['c'], kind='CHARACTER_KIND_PLAYER', name=n, sheet=dict(full=sh), idempotencyKey=key()))
        if err(r): print(n, err(r)); continue
        T['ch'][n] = r['character']['id']
        T['u'][n] = p.call('IIdentityService/GetMe', {}, quiet=True).get('user', {}).get('id')
    T['img'] = upload(T, gm, (150, 140, 110), 'chao.png'); T['img2'] = upload(T, gm, (40, 90, 160), 'mural.png'); T['img3'] = upload(T, gm, (160, 60, 60), 'carta.png')
    r = gm.call('MMapService/CreateMap', dict(campaignId=T['c'], name='Cripta', imageId=T['img'], idempotencyKey=key())); T['map'] = r['map']['id']
    gm.call('MMapService/SetMapRevealed', dict(campaignId=T['c'], mapId=T['map'], revealed=True))
    r = gm.call('MMapService/SetMapGrid', dict(campaignId=T['c'], mapId=T['map'], columns=24)); print('grid', err(r))
    for i, n in enumerate(T['ch']): place(T, gm, T['ch'][n], 3, 3 + i * 2)
    r = gm.call('PPlayService/StartGameSession', dict(campaignId=T['c'], idempotencyKey=key())); T['s'] = r['gameSession']['id']
    gm.call('PPlayService/SetCurrentMap', dict(campaignId=T['c'], mapId=T['map']))
    return T
def place(T, gm, cid, col, row, cols=24, rows=16):
    r = gm.call('MMapService/PlaceMapToken', dict(campaignId=T['c'], mapId=T['map'], characterId=cid, xBp=(2*col+1)*10000//(2*cols), yBp=(2*row+1)*10000//(2*rows)))
    if err(r): print('place', err(r))
if __name__ == '__main__':
    PKG['I'] = 'identity'
    T = build(sys.argv[1]); json.dump(T, open(sys.argv[2], 'w')); print(T)
