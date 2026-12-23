"""A small table over the public API: a master and three players, for the sweep's scripts.

Signs in through the development identity provider and speaks Connect JSON.
It uses none of the server's own test code. Cookies stay outside the repository; the trace holds no invite.
"""
import html, json, re, struct, sys, uuid, zlib, pathlib, glob, requests
from urllib.parse import urljoin

BASE = 'http://localhost:8080'
ROOT = pathlib.Path(__file__).resolve().parents[2]
SVC = {}
for f in glob.glob(str(ROOT / 'proto/**/*.proto'), recursive=True):
    t = open(f).read(); pkg = re.search(r'^package (\S+);', t, re.M).group(1)
    for m in re.finditer(r'^service (\w+) \{(.*?)^\}', t, re.M | re.S):
        for r in re.finditer(r'^  rpc (\w+)\s*\((\w+)', m.group(2), re.M):
            SVC[r.group(1)] = f'{pkg}.{m.group(1)}/{r.group(1)}'

TRACE = []
class Err(Exception): pass

class Person:
    def __init__(s, user, tag):
        s.user, s.tag, s.h = user, tag, requests.Session()
        # The app's cookies are Secure and the local app is on plain http: they are carried by hand.
        keep = pathlib.Path.home() / 'sweep-1-notes/cookies' / (tag + '.txt')
        if keep.exists():
            s.h.headers['Cookie'] = keep.read_text()
            if s.h.post(f"{BASE}/{SVC['GetMe']}", json={}, headers={'Connect-Protocol-Version': '1'}, timeout=20).ok: return
        idp, jar = requests.Session(), {}
        r = requests.get(BASE + '/auth/login?return_to=/', allow_redirects=False, timeout=20)
        jar.update(re.findall(r'(__Host-\w+)=([^;]+)', r.headers.get('Set-Cookie', '')))
        r = idp.get(r.headers['Location'], timeout=20)
        form = re.search(r'<form.*?</form>', r.text, re.S).group(0)
        data = {k: html.unescape(v) for k, v in re.findall(r'type="hidden" name="([^"]+)" value="([^"]*)"', form)}
        data['user'] = re.search(r'value="([^"]+)">' + re.escape(user) + '<', form).group(1)
        r = idp.post(urljoin(r.url, html.unescape(re.search(r'action="([^"]*)"', form).group(1))), data=data, allow_redirects=False, timeout=20)
        r = requests.get(r.headers['Location'], headers={'Cookie': '; '.join(f'{k}={v}' for k, v in jar.items())}, allow_redirects=False, timeout=20)
        assert r.status_code < 400, r.text[:300]
        new = dict(re.findall(r'(__Host-meurpg_session)=([^;]+)', r.headers.get('Set-Cookie', '')))
        s.h.headers['Cookie'] = '; '.join(f'{k}={v}' for k, v in new.items())
        keep.parent.mkdir(exist_ok=True); keep.write_text(s.h.headers['Cookie'])
    def try_(s, m, **b):
        r = s.h.post(f'{BASE}/{SVC[m]}', json=b, headers={'Connect-Protocol-Version': '1'}, timeout=30)
        try: j = r.json()
        except Exception: j = {'raw': r.text[:300]}
        if m not in ('GetEncounter', 'ListCombatLog', 'CreateInvite', 'AcceptInvite', 'GetMe'):
            TRACE.append({'who': s.tag, 'call': m, 'body': {k: v for k, v in b.items() if k not in ('campaignId', 'encounterId', 'idempotencyKey')}, 'status': r.status_code, **({'answer': j} if not r.ok else {})})
        return r.ok, j
    def __call__(s, m, **b):
        ok, j = s.try_(m, **b)
        if not ok: raise Err(f'{s.tag} {m}: {json.dumps(j, ensure_ascii=False)[:600]}')
        return j

def why(j):
    d = j.get('details') or [{}]
    return (j.get('code'), j.get('message'), [x.get('debug') for x in d if x.get('debug')])

def png(w=1200, h=900):
    raw = b''.join(b'\0' + bytes([200, 190, 160]) * w for _ in range(h))
    c = lambda t, d: struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d))
    return b'\x89PNG\r\n\x1a\n' + c(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + c(b'IDAT', zlib.compress(raw)) + c(b'IEND', b'')

def full(name, race, cls, lvl, scores, bg='background:acolyte', sub=None, subrace=None, skills=(), **kw):
    k = ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma']
    c = {'classKey': cls, 'level': lvl}
    if sub: c['subclassKey'] = sub
    return {'kind': 'CHARACTER_KIND_PLAYER', 'name': name, 'sheet': {'full': {'baseScores': dict(zip(k, scores)), 'raceKey': race, **({'subraceKey': subrace} if subrace else {}), 'classes': [c], 'backgroundKey': bg, 'skillProficiencyKeys': list(skills), 'hitPoints': {'method': 'HIT_POINTS_METHOD_AVERAGE'}, **kw}}}
sp = lambda *a: ['spell:' + x for x in a]
WS = sp('magic-missile', 'shield', 'mage-armor', 'burning-hands', 'sleep', 'thunderwave', 'web', 'misty-step', 'scorching-ray', 'fireball', 'counterspell', 'haste', 'hold-person', 'fog-cloud')
WIZ = full('Vela', 'race:human', 'class:wizard', 5, [8, 14, 14, 15, 12, 10], sub='subclass:evocation', skills=['skill:arcana', 'skill:investigation'], weaponKeys=['equipment:dagger'], cantripKeys=sp('fire-bolt', 'ray-of-frost', 'light', 'mage-hand'), knownSpellKeys=WS, preparedSpellKeys=WS[:9])
WIZ['sheet']['full']['preparedSpellKeys'] = sp('magic-missile', 'shield', 'burning-hands', 'sleep', 'web', 'misty-step', 'fireball', 'counterspell', 'haste')
LK = sp('hellish-rebuke', 'misty-step', 'invisibility', 'hold-person', 'counterspell', 'fear')
LOCK = full('Brasa', 'race:human', 'class:warlock', 5, [8, 14, 14, 10, 12, 15], sub='subclass:fiend', skills=['skill:deception', 'skill:investigation'], weaponKeys=['equipment:dagger'], armorKey='equipment:leather-armor', cantripKeys=sp('eldritch-blast', 'chill-touch', 'minor-illusion'), knownSpellKeys=LK)
DR = sp('cure-wounds', 'healing-word', 'entangle', 'faerie-fire', 'moonbeam', 'spike-growth', 'barkskin', 'conjure-animals')
DRU = full('Musgo', 'race:human', 'class:druid', 5, [10, 14, 14, 8, 15, 12], sub='subclass:land', skills=['skill:perception', 'skill:nature'], weaponKeys=['equipment:scimitar'], armorKey='equipment:leather-armor', cantripKeys=sp('poison-spray', 'produce-flame', 'guidance', 'shillelagh'), preparedSpellKeys=DR)

GOB = {'kind': 'CHARACTER_KIND_MINION', 'name': 'Goblin', 'sheet': {'basic': {'hitPointsMax': 30, 'armorClass': 13, 'speedFt': 30, 'attackBonus': 4, 'damage': '1d6+2', 'description': '', 'initiativeBonus': 0, 'attacks': [
    {'name': 'Cimitarra', 'attackBonus': 4, 'damageDiceCount': 1, 'damageDiceSides': 6, 'damageBonus': 2, 'damageType': 'DAMAGE_TYPE_SLASHING', 'rangeFt': 5},
    {'name': 'Arco curto', 'attackBonus': 4, 'damageDiceCount': 1, 'damageDiceSides': 6, 'damageBonus': 2, 'damageType': 'DAMAGE_TYPE_PIERCING', 'rangeFt': 80}]}}}

USERS = [('Mestre Teste', 'M'), ('Jogador Teste', 'vela'), ('E-mail Não Verificado', 'brasa'), ('Sessões Teste', 'musgo')]
PEOPLE = None
def people():
    global PEOPLE
    if PEOPLE is None:
        PEOPLE = [Person(u, t) for u, t in USERS]
    return PEOPLE

def choices(p, cid, body):
    keys = list(body['sheet']['full'].get('featureChoiceKeys', []))
    for _ in range(12):
        ok, j = p.try_('PreviewChoices', campaignId=cid, characterId='', kind='CHARACTER_KIND_PLAYER', sheet={'full': {**body['sheet']['full'], 'featureChoiceKeys': keys}})
        if not ok: print('preview', why(j)); break
        add = False; taken = set()
        for g in j.get('groups', []):
            for c in g.get('choices', []):
                need = c.get('missing', 0)
                for o in c.get('options', []):
                    if not need: break
                    if o.get('reasonPt') or o.get('needsText') or o['key'] in c.get('picked', []) or o['storedKey'] in keys or o['key'] in taken: continue
                    if o['key'].startswith(('language:', 'proficiency:')): taken.add(o['key'])
                    keys.append(o['storedKey']); need -= 1; add = True
        if not add: break
    return {**body, 'sheet': {'full': {**body['sheet']['full'], 'featureChoiceKeys': keys}}}

class Table:
    def __init__(t, name, chars=(WIZ, LOCK, DRU), grid=24, npcs=(GOB,), rules=None, before=None):
        TRACE.clear()
        t.M, *t.ps = people(); t.name = name
        t.c = t.M('CreateCampaign', name=name, xpMode='XP_MODE_ENEMIES')['campaign']['id']
        if before: before(t)
        t.P, t.ch = {}, {}
        for p, b in zip(t.ps, chars):
            if b is None: continue
            tok = t.M('CreateInvite', campaignId=t.c, maxUses=1, expiresIn='3600s')['token']
            p('AcceptInvite', token=tok)
            b = choices(p, t.c, b)
            r = p('CreateCharacter', campaignId=t.c, **b)['character']
            t.P[b['name']] = p; t.ch[b['name']] = r['id']
        t.npc = {n['name']: t.M('CreateCharacter', campaignId=t.c, **n)['character']['id'] for n in npcs}
        t.sid = t.M('StartGameSession', campaignId=t.c)
        r = t.M.h.post(BASE + '/uploads/images', data={'campaign_id': t.c}, files={'file': ('mapa.png', png(), 'image/png')}, headers={'Connect-Protocol-Version': '1'})
        assert r.status_code == 201, r.text
        t.map = t.M('CreateMap', campaignId=t.c, name='Salão', imageId=r.json()['id'])['map']['id']
        t.M('SetMapGrid', campaignId=t.c, mapId=t.map, columns=grid)
        t.M('SetMapRevealed', campaignId=t.c, mapId=t.map, revealed=True)
        t.M('SetCurrentMap', campaignId=t.c, mapId=t.map)
        t.e = None
    def who(t, label):
        """The person who plays a label, else the master."""
        return t.P.get(label, t.M)
    def __call__(t, p, m, **b):
        return p(m, campaignId=t.c, encounterId=t.e, idempotencyKey=str(uuid.uuid4()), **b)
    def try_(t, p, m, **b):
        b.setdefault('idempotencyKey', str(uuid.uuid4()))
        return p.try_(m, campaignId=t.c, encounterId=t.e, **b)
    def start(t, n=2, hidden=0, monsters=(), theatre=False, faces=None, at=None, begin=True):
        parts = []
        if n: parts.append({'characterId': t.npc['Goblin'], 'count': n, 'hidden': False})
        if hidden: parts.append({'characterId': t.npc['Goblin'], 'count': hidden, 'hidden': True})
        r = t.M('StartEncounter', campaignId=t.c, idempotencyKey=str(uuid.uuid4()), name='Luta', participants=parts, mode='ENCOUNTER_MODE_THEATRE' if theatre else 'ENCOUNTER_MODE_GRID', **({'monsters': list(monsters), 'monstersHidden': False} if monsters else {}))
        t.e = r['encounter']['id']; e = r['encounter']
        f = {'Vela': 18, 'Brasa': 15, 'Musgo': 12, 'Goblin 1': 9, 'Goblin 2': 6, 'Goblin 3': 4, 'Goblin 4': 2, **(faces or {})}
        for c in e['combatants']:
            t(t.M, 'SubmitInitiative', combatantId=c['id'], d20Face=f.get(c['label'], 1))
        if not theatre:
            pos = {'Vela': (5, 8), 'Brasa': (5, 10), 'Musgo': (5, 12), 'Goblin 1': (9, 8), 'Goblin 2': (9, 10), 'Goblin 3': (14, 8), 'Goblin 4': (14, 10), **(at or {})}
            for c in e['combatants']:
                if c['label'] in pos: t(t.M, 'MoveCombatant', combatantId=c['id'], col=pos[c['label']][0], row=pos[c["label"]][1])
        if begin: t(t.M, 'BeginCombat')
        return t.enc()
    def enc(t, p=None): return (p or t.M)('GetEncounter', campaignId=t.c).get('encounter', {})
    def id(t, label): return next(c['id'] for c in t.enc()['combatants'] if c['label'] == label)
    def cb(t, label, p=None): return next((c for c in t.enc(p).get('combatants', []) if c['label'] == label), None)
    def turn(t):
        e = t.enc(); return next((c['label'] for c in e['combatants'] if c['id'] == e.get('currentCombatantId')), None)
    def end(t, p=None): return t(p or t.M, 'EndTurn')
    def to(t, label, cap=30):
        """The master passes turns until it is label's; answers what holds the turn by passing."""
        for _ in range(cap):
            if t.turn() == label: return
            t.clear(); ok, j = t.try_(t.M, 'EndTurn', discardPendingDamage=True)
            if not ok:
                cur = t.turn(); ok2, j2 = t.try_(t.M, 'RollDeathSave', combatantId=t.id(cur), d20Face=12)
                if not ok2: raise Err('to: ' + str(why(j)))
        raise Err('never came to ' + label)
    def clear(t):
        for w in t.enc().get('reactionWindows', []):
            if w.get('status', '').endswith('OPEN'):
                if 'SAVE' in w['kind']: t.try_(t.M, 'ResolveConcentrationSave', windowId=w['id'], rollInApp=True) if 'CONC' in w['kind'] else t.try_(t.M, 'RollEffectSave', windowId=w['id'], rollInApp=True)
                else: t.try_(t.M, 'AnswerReaction', windowId=w['id'], answer='REACTION_CHOICE_PASS')
        for o in t.enc().get('opportunityOffers', []): t.try_(t.M, 'SkipOpportunity', opportunityOfferId=o['id'])
    def atk(t, a, key, b, face=15, p=None, **kw):
        return t(p or t.who(a), 'RollAttack', attackerId=t.id(a), attackKey=key, targetId=t.id(b), **({'d20Faces': face} if isinstance(face, list) else {'d20Face': face}), **kw)
    def cast(t, a, spell, level=0, targets=(), p=None, pact=False, slot=None, **kw):
        return t(p or t.who(a), 'CastSpell', **t.castbody(a, spell, level, targets, pact, **kw))
    def castbody(t, a, spell, level=0, targets=(), pact=False, **kw):
        ids = {c['label']: c['id'] for c in t.enc()['combatants']}
        b = dict(casterId=ids[a], spellKey='spell:' + spell, targets=[{'combatantId': ids[x]} if isinstance(x, str) else {'combatantId': ids[x[0]], 'darts': x[1]} for x in targets], **kw)
        if level: b['slot'] = {'level': level, 'pact': pact}
        if not any(k in kw for k in ('rollInApp', 'd20Face', 'poolSum')): b['rollInApp'] = True
        return b
    def hp(t, label): 
        c = t.cb(label); return (c.get('hitPointsCurrent', 0), c.get('hitPointsMax'))
    def log(t, p=None): return (p or t.M)('ListCombatLog', campaignId=t.c, encounterId=t.e)
    def show(t, *labels):
        """What each of the people reads, one line for each combatant."""
        for tag, p in [('M', t.M)] + [(n, x) for n, x in t.P.items()]:
            e = t.enc(p)
            cur = next((c['label'] for c in e.get('combatants', []) if c['id'] == e.get('currentCombatantId')), 'VEZ DO MESTRE' if e.get('masterTurn') else None)
            print(f"[{tag}] {e.get('status','')[17:]} r{e.get('round')} vez={cur} wait={(e.get('reactionWait') or {}).get('titlePt')} win={[(w['kind'][14:], w.get('reactorLabel'), 'VOCÊ' if w.get('forYou') else '') for w in e.get('reactionWindows', []) if w.get('status','').endswith('OPEN')]} opp={[(o.get('moverLabel'), o.get('reactorLabel'), o.get('forYou')) for o in e.get('opportunityOffers', [])]} zones={[(z['spellNamePt'], len(z.get('squares', []))) for z in e.get('zones', [])]}")
            for c in e.get('combatants', []):
                if labels and c['label'] not in labels: continue
                print('    ', brief(c))
    def lines(t, p=None, n=8):
        out = []
        for r in t.log(p).get('rounds', []):
            for x in r.get('entries', []): out.append((x.get('seq'), r.get('round'), entry(x)))
        out.sort(key=lambda x: int(x[0] or 0), reverse=True)
        return out[:n]
    def logs(t, n=5):
        for tag, p in [('M', t.M)] + list(t.P.items()):
            print(f'--log {tag}'); [print('    ', a, b, c) for a, b, c in t.lines(p, n)]
    def undo(t, p=None):
        ev = t.log().get('undoableEventId')
        if not ev: return False, {'message': 'nothing undoable'}
        return t.try_(p or t.M, 'UndoLastAction', expectedEventId=ev)
    def save(t, name):
        f = ROOT / 'sweep/evidence' / name; f.write_text(json.dumps(TRACE, ensure_ascii=False, indent=1)); return str(f)

def brief(c):
    o = [c['label'], f"({c.get('col',0)},{c.get('row',0)})", c.get('state', '')[16:]]
    if 'hitPointsMax' in c: o.append(f"HP {c.get('hitPointsCurrent',0)}/{c['hitPointsMax']}" + (f"+{c['hitPointsTemporary']}" if c.get('hitPointsTemporary') else ''))
    if 'armorClass' in c: o.append(f"CA {c['armorClass']}+{c.get('armorClassBonus',0)}")
    o.append(f"mov {c.get('movementUsedFt',0)}/{c.get('speedFt',0)} left {c.get('movementLeftFt',0)}")
    o += [k for k in ('hidden', 'actionUsed', 'bonusActionUsed', 'reactionUsed', 'dashed', 'disengaged', 'defeated', 'deathSaveDue') if c.get(k)]
    if c.get('deathSuccesses') or c.get('deathFailures'): o.append(f"ds {c.get('deathSuccesses',0)}/{c.get('deathFailures',0)}")
    if c.get('conditions'): o.append('cond=' + ','.join(c['conditions']))
    if c.get('concentrationSpell'): o.append('conc=' + c['concentrationSpell'])
    if c.get('effects'): o.append('eff=' + ','.join(e.get('sourceNamePt', e.get('namePt', '?')) for e in c['effects']))
    if c.get('states'): o.append('st=' + ','.join(x.get('kind', '?')[21:] for x in c['states']))
    if c.get('readied'): o.append('READIED ' + json.dumps(c['readied'], ensure_ascii=False)[:160])
    return ' '.join(str(x) for x in o)

def entry(x):
    drop = {'id', 'at', 'actorId', 'targetId', 'round', 'seq', 'undoable'}
    def cl(v):
        if isinstance(v, dict): return {k: cl(w) for k, w in v.items() if k not in drop and not (k.endswith('Key') and k[:-3] + 'NamePt' in v)}
        if isinstance(v, list): return [cl(w) for w in v]
        return v
    return json.dumps(cl(x), ensure_ascii=False)[:520]
