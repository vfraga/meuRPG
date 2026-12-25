"""Builds one table: master, wizard Pensa, warlock Kael, druid Dara, artificer Ada, fighter Brasa; map 30x20, session open."""
from lib import *
import pickle
S = lambda a, b, c, d, e, f: dict(strength=a, dexterity=b, constitution=c, intelligence=d, wisdom=e, charisma=f)
sp = lambda s: [x if ':' in x else 'spell:' + x for x in s.split()]
W1 = 'magic-missile shield burning-hands thunderwave sleep mage-armor grease'
W2 = 'misty-step web hold-person scorching-ray mirror-image blur invisibility shatter flaming-sphere ray-of-enfeeblement darkness'
W3 = 'fireball lightning-bolt haste slow hypnotic-pattern fear counterspell dispel-magic fly vampiric-touch sleet-storm stinking-cloud'
D = 'healing-word cure-wounds entangle faerie-fire charm-person thunderwave fog-cloud goodberry moonbeam flaming-sphere heat-metal spike-growth barkskin hold-person call-lightning conjure-animals dispel-magic sleet-storm animal-friendship gust-of-wind protection-from-energy plant-growth water-walk'
CHARS = {
 'W': dict(name='Pensa', race='race:gnome', sub='subrace:rock-gnome', cls='class:wizard', sc='subclass:evocation', scores=S(8, 14, 14, 16, 12, 10), skills=['skill:arcana', 'skill:history'], weapons=['equipment:dagger'],
           can='fire-bolt ray-of-frost shocking-grasp acid-splash', known=' '.join([W1, W2, W3]), prep=None),
 'K': dict(name='Kael', race='race:tiefling', sub=None, cls='class:warlock', sc='subclass:fiend', scores=S(8, 14, 14, 12, 10, 16), skills=['skill:arcana', 'skill:deception'], weapons=['equipment:dagger'], armor='equipment:leather-armor',
           can='eldritch-blast chill-touch poison-spray', known='hellish-rebuke hold-person invisibility misty-step fear shatter', prep=''),
 'D': dict(name='Dara', race='race:elf', sub='subrace:high-elf', cls='class:druid', sc='subclass:land', scores=S(10, 14, 14, 8, 16, 12), skills=['skill:nature', 'skill:perception'], weapons=['equipment:club'], armor='equipment:leather-armor',
           can='produce-flame shillelagh poison-spray', known='', prep=None),
 'B': dict(name='Brasa', race='race:human', sub=None, cls='class:fighter', sc='subclass:champion', scores=S(16, 13, 15, 10, 12, 8), skills=['skill:athletics', 'skill:perception'], weapons=['equipment:longsword', 'equipment:longbow'], armor='equipment:chain-mail', shield=True, can='', known='', prep=''),
}
def full(c, prepared, level):
    known = sp(c['known'])
    d = dict(baseScores=c['scores'], raceKey=c['race'], classes=[dict(classKey=c['cls'], level=level)],
      customBackground=dict(name='Aventureiro', skillKeys=['skill:insight', 'skill:animal-handling']), skillProficiencyKeys=c['skills'],
      hitPoints=dict(method='HIT_POINTS_METHOD_AVERAGE'), shield=c.get('shield', False), weaponKeys=c['weapons'], cantripKeys=sp(c['can']),
      knownSpellKeys=known, preparedSpellKeys=sp(prepared) if prepared else [])
    if c['sc']: d['classes'][0]['subclassKey'] = c['sc']
    if c['sub']: d['subraceKey'] = c['sub']
    if c.get('armor'): d['armorKey'] = c['armor']
    return d
def choices(p, camp, sheet):
    for _ in range(12):
        r = p(CH, 'PreviewChoices', campaignId=camp, kind='CHARACTER_KIND_PLAYER', sheet=dict(full=sheet)); changed = False; taken = set()
        for g in r.get('groups', []):
            for ch in g.get('choices', []):
                need = ch.get('missing', 0)
                if ch['kind'].endswith('ABILITY_SCORE_IMPROVEMENT'):
                    for a in ('strength', 'charisma', 'intelligence', 'wisdom', 'dexterity'):
                        while need and sheet['baseScores'][a] > 8:
                            sheet['baseScores'][a] -= 1; x = sheet.setdefault('extraAbilityBonuses', {}); x[a] = x.get(a, 0) + 1; need -= 1; changed = True
                    continue
                opts = ch.get('options', [])
                if 'thunderous' in str(ch): pass
                opts = sorted(opts, key=lambda o: 0 if any(w in o['key'] for w in ('agonizing', 'repelling', 'forest', 'blade')) else 1)
                for o in opts:
                    if need <= 0: break
                    if o['key'] in ch.get('picked', []) or o.get('storedKey') in sheet.get('featureChoiceKeys', []) or o['key'] in taken or o.get('reasonPt') or o.get('needsText'): continue
                    taken.add(o['key']) if o['key'].startswith(('language', 'proficiency')) else None
                    sheet.setdefault('featureChoiceKeys', []).append(o['storedKey']); need -= 1; changed = True
        if not changed: return
class T:
    def __init__(t, name='A09', level=5, prep=None, who='WKDB', offset=1, walls=(), dice='DICE_MODE_PLAYERS_CHOOSE', content=None, rules=None):
        prep = prep or {}
        t.M = Person('devidp-mesa-1'); t.P = {}; t.ch = {}
        t.camp = t.M(CA, 'CreateCampaign', name=name, xpMode='XP_MODE_ENEMIES', idempotencyKey=idk())['campaign']['id']
        t.M(CA, 'SetCampaignDiceMode', campaignId=t.camp, mode=dice)
        for i, k in enumerate(who):
            t.P[k] = Person(f'devidp-mesa-{i+2}')
            tok = t.M(CA, 'CreateInvite', campaignId=t.camp, maxUses=1, expiresIn='3600s')['token']
            t.P[k](CA, 'AcceptInvite', token=tok)
        t.keys = content(t) if content else {}
        for k in who:
            c = dict(CHARS[k]) if k in CHARS else t.keys['char'](k)
            sh = full(c, prep.get(k, c.get('prep')) or '', level)
            choices(t.P[k], t.camp, sh)
            r = t.P[k](CH, 'CreateCharacter', campaignId=t.camp, kind='CHARACTER_KIND_PLAYER', name=c['name'], sheet=dict(full=sh), idempotencyKey=idk())
            t.ch[k] = r['character']['id']
        r = t.M.h.post(BASE + '/uploads/images', data={'campaign_id': t.camp}, files={'file': ('m.png', png(COLS * 40, ROWS * 40), 'image/png')})
        t.map = t.M(MP, 'CreateMap', campaignId=t.camp, name='Masmorra', imageId=r.json()['id'], idempotencyKey=idk())['map']['id']
        t.M(MP, 'SetMapRevealed', campaignId=t.camp, mapId=t.map, revealed=True)
        t.M(MP, 'SetMapGrid', campaignId=t.camp, mapId=t.map, columns=COLS)
        if walls: t.M(MP, 'PaintMapCells', campaignId=t.camp, mapId=t.map, layer='MAP_LAYER_WALL', value=1, squares=[dict(col=a, row=b) for a, b in walls])
        for i, k in enumerate(who):
            t.M(MP, 'PlaceMapToken', campaignId=t.camp, mapId=t.map, characterId=t.ch[k], xBp=mid(2, COLS), yBp=mid(4 + 2 * i, ROWS))
        t.sess = t.M(PL, 'StartGameSession', campaignId=t.camp, idempotencyKey=idk())['gameSession']['id']
        t.M(PL, 'SetCurrentMap', campaignId=t.camp, mapId=t.map)
        t.enc = None
    # --- fight
    def fight(t, mons, pos=None, first=None, hidden=False):
        """mons: [(creature, name, (col,row))]; pos: {'W':(c,r)}; first: order of initiative (labels or letters)."""
        r = t.M.raw(C, 'GetEncounter', dict(campaignId=t.camp))[1].get('encounter')
        if r and not r.get('endedAt') and r.get('id'): t.enc = r['id']; t.end()
        for k in t.ch:
            v = t.vit(k)
            if v.get('hitPointsCurrent', 0) <= 0: t.hp(k, 5)
        t.M('play.v1.ResourceService', 'TakeRest', campaignId=t.camp, kind='REST_KIND_LONG', idempotencyKey=idk()) if getattr(t, 'rested', None) else None
        t.rested = True
        cnt = {}
        for k, n, _ in mons: cnt.setdefault(k, []).append(n)
        r = t.M(C, 'StartEncounter', campaignId=t.camp, idempotencyKey=idk(), name='Luta', monstersHidden=hidden, mode='ENCOUNTER_MODE_GRID',
                monsters=[dict(creatureKey='monster:' + k if ':' not in k else k, count=len(v)) for k, v in cnt.items()], monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE')
        t.enc = r['encounter']['id']; t.lab = {}
        for c in r['encounter']['combatants']:
            if c.get('monsterKey') or c.get('bestiaryCreatureKey'):
                l = cnt.get((c.get('monsterKey') or c.get('bestiaryCreatureKey')).replace('monster:', ''))
                if l: t.lab[l.pop(0)] = c['id']; continue
            t.lab[c['label']] = c['id']
            for k, v in t.ch.items():
                if c.get('characterId') == v: t.lab[k] = c['id']
        order = first or list(t.ch) + [n for _, n, _ in mons]
        for i, k in enumerate(order):
            t.M(C, 'SubmitInitiative', campaignId=t.camp, encounterId=t.enc, combatantId=t.id(k), idempotencyKey=idk(), d20Face=max(1, 20 - 2 * i))
        for c in t.E()['combatants']:
            if 'initiative' not in c: t.M(C, 'SubmitInitiative', campaignId=t.camp, encounterId=t.enc, combatantId=c['id'], idempotencyKey=idk(), d20Face=1)
        g = {}
        for c in t.E()['combatants']:
            if c.get('tieUnresolved'): g.setdefault((c.get('initiative'), c.get('initiativeBonus')), []).append(c['id'])
        for v in g.values(): t.M(C, 'SetInitiativeOrder', campaignId=t.camp, encounterId=t.enc, combatantIds=v, idempotencyKey=idk())
        t.M(C, 'BeginCombat', campaignId=t.camp, encounterId=t.enc, idempotencyKey=idk())
        for i, k in enumerate(list(t.ch) + [n for _, n, _ in mons]): t.put(k, (2 * i, 18))
        for _, n, xy in mons: t.put(n, xy)
        for k, xy in (pos or {}).items(): t.put(k, xy)
        show(t, '', quiet=True)
        return t
    def id(t, k):
        return t.lab.get(k) or next(v for n, v in t.lab.items() if n.startswith(k))
    def E(t, who=None): return (t.P[who] if who and who != 'M' else t.M)(C, 'GetEncounter', campaignId=t.camp, encounterId=t.enc)['encounter']
    def cb(t, k, who=None): return next((c for c in t.E(who)['combatants'] if c['id'] == t.id(k)), None)
    def put(t, k, xy):
        f = dict(place=True) if not t.cb(k).get('placed') else dict(forced=True)
        return t.M(C, 'MoveCombatant', campaignId=t.camp, encounterId=t.enc, combatantId=t.id(k), idempotencyKey=idk(), col=xy[0], row=xy[1], **f)
    def by(t, k): return t.P[k] if k in t.P else t.M
    def do(t, person, m, svc=C, **kw):
        kw.setdefault('idempotencyKey', idk())
        return (t.by(person) if isinstance(person, str) else person)(svc, m, campaignId=t.camp, encounterId=t.enc, **kw)
    def walk(t, k, xy, by=None, **kw): return t.do(by or k, 'MoveCombatant', combatantId=t.id(k), col=xy[0], row=xy[1], **kw)
    def cast(t, k, spell, tg=(), lvl=None, at=None, dir=None, by=None, pact=None, **kw):
        b = dict(casterId=t.id(k), spellKey='spell:' + spell if ':' not in spell else spell, targets=[dict(combatantId=t.id(x)) if isinstance(x, str) else dict(combatantId=t.id(x[0]), darts=x[1]) for x in tg])
        if lvl: b['slot'] = dict(level=lvl, pact=(k == 'K') if pact is None else pact)
        if at: b['origin'] = dict(col=at[0], row=at[1])
        if dir: b['direction'] = dict(dx=dir[0], dy=dir[1])
        if not any(x in kw for x in ('d20Face', 'poolSum', 'd20Faces', 'rayRolls')): b['rollInApp'] = True
        r = t.do(by or k, 'CastSpell', **(b | kw)); t.last = r; return r
    def dmg(t, by=None, total=None):
        """rolls every pending damage that waits, then the master applies"""
        out = []
        for who in ([by] if by else ['M']):
            for _ in range(12):
                pend = [p for p in t.pend() if p.get('status', '').endswith('ROLL') or 'WAITING_ROLL' in p.get('status', '') or p['status'].endswith('PENDING')]
                todo = [p for p in t.pend() if 'roll' not in p and 'amount' not in p]
                if not todo: break
                p = todo[0]
                r = t.do('M' if who == 'M' else who, 'RollDamage', pendingDamageId=p['id'], rollInApp=True)
                out.append(r)
        for p in t.pend():
            if p.get('status', '').endswith('ROLLED'):
                try: out.append(t.M(C, 'ApplyPendingDamage', campaignId=t.camp, encounterId=t.enc, pendingDamageId=p['id'], idempotencyKey=idk(), **({'amount': total} if total else {})))
                except Err as e: out.append(str(e))
        return out
    def opts(t, k, who='M'): return t.by(who)(C, 'GetTurnOptions', campaignId=t.camp, encounterId=t.enc, combatantId=t.id(k))
    def pend(t, who='M'):
        try: return t.opts(t.cur(), who).get('pendingDamages', [])
        except Err as e: return []
    def cur(t):
        e = t.E(); i = e.get('currentCombatantId')
        if not i:
            g = [x for x in e.get('turnGroupIds', []) if not next(c for c in e['combatants'] if c['id'] == x).get('turnPartEnded')]
            i = (g or e.get('turnGroupIds'))[0]
        return t.name_of(i)
    def name_of(t, i): return next(k for k, v in t.lab.items() if v == i)
    def act(t, k, a, by=None, **kw): return t.do(by or k, 'TakeAction', combatantId=t.id(k), actionKey=a, rollInApp=True, **kw)
    def hit(t, k, tg, face=15, key=None, by=None, **kw):
        if not key: key = next(a['attack']['key'] for a in t.opts(k)['options']['attacks'])
        b = dict(attackerId=t.id(k), attackKey=key, targetId=t.id(tg), **kw)
        if face is None: return t.do(by or k, 'RollAttack', rollInApp=True, **b)
        try: return t.do(by or k, 'RollAttack', d20Face=face, **b)
        except Err as e:
            if 'takes 2 d20' in str(e): print('  (two d20)'); return t.do(by or k, 'RollAttack', d20Faces=[face, face], **b)
            raise
    def endturn(t, by='M'):
        for k in t.ch:
            c = t.cb(k)
            if c and c.get('deathSaveDue'): t.do('M', 'RollDeathSave', combatantId=c['id'], d20Face=11)
        e = t.E(); return t.do(by, 'EndTurn', expectedCombatantId=t.id(t.cur()), expectedRound=e['round'], discardPendingDamage=True)
    def to(t, k, n=30):
        """ends turns until k's turn, answering saves in the app"""
        for _ in range(n):
            t.settle()
            if t.cur() == k or t.lab.get(k) == t.id(t.cur()) or t.id(k) in t.E().get('turnGroupIds', []): return
            t.dmg(); t.settle(); t.endturn()
        raise Exception('never ' + k)
    def nt(t, k):
        """the next turn of k: ends the one that runs, then goes on to k"""
        t.settle(); t.dmg(); t.settle(); t.endturn(); t.to(k)
    def windows(t, who='M'): return [w for w in t.E(who).get('reactionWindows', []) if w['status'].endswith('OPEN')]
    def settle(t, choice='REACTION_CHOICE_PASS'):
        for _ in range(12):
            w = t.windows()
            if not w: return
            for x in w: t.answer(x, choice)
    def answer(t, x, choice='REACTION_CHOICE_PASS', by='M', **kw):
        b = dict(windowId=x['id'])
        if 'effectSave' in x: return t.do(by, 'RollEffectSave', svc='play.v1.LastingEffectService', **b, **(kw or {'rollInApp': True}))
        if 'concentrationSave' in x: return t.do(by, 'ResolveConcentrationSave', **b, **(kw or {'rollInApp': True}))
        if 'hellishRebukeSave' in x: return t.do(by, 'AnswerReaction', **b, answer='REACTION_CHOICE_USE', rollInApp=True)
        return t.do(by, 'AnswerReaction', **b, answer=choice, **kw)
    def undo(t):
        r = t.M(C, 'ListCombatLog', campaignId=t.camp, encounterId=t.enc)
        return t.M(C, 'UndoLastAction', campaignId=t.camp, encounterId=t.enc, expectedEventId=r.get('undoableEventId', ''), idempotencyKey=idk())
    def log(t, who='M', last=None):
        r = (t.by(who))(C, 'ListCombatLog', campaignId=t.camp, encounterId=t.enc)
        l = [e for g in r.get('rounds', []) for e in g.get('entries', [])]
        l = sorted(l, key=lambda e: int(e.get('seq', 0))) if all('seq' in e for e in l) else l[::-1]
        return l[-last:] if last else l
    def vit(t, k, who='M'):
        r = t.by(who)(PL, 'GetLiveSession', campaignId=t.camp)
        s = json.dumps(r); 
        def f(o):
            if isinstance(o, dict):
                if o.get('characterId') == t.ch[k] and 'hitPointsMax' in o: return o
                for v in o.values():
                    x = f(v)
                    if x: return x
            if isinstance(o, list):
                for v in o:
                    x = f(v)
                    if x: return x
        return f(r)
    def end(t):
        t.M(C, 'EndEncounter', campaignId=t.camp, encounterId=t.enc, idempotencyKey=idk()); t.enc = None
    def hp(t, k, n):
        if k in t.ch: return t.M(PL, 'AdjustCharacterVitals', campaignId=t.camp, characterId=t.ch[k], idempotencyKey=idk(), hitPointsCurrent=n, expectedRevision=t.vit(k).get('revision', 0))
        return t.do('M', 'AdjustCombatantHitPoints', combatantId=t.id(k), hitPoints=n)
    def line(t, who='M'):
        o = []
        for c in t.E(who)['combatants']:
            o.append(' '.join(str(x) for x in [c['label'], f"({c.get('col')},{c.get('row')})", 'hp', c.get('hitPointsCurrent', '?'), c.get('state', '')[16:], 'cond', c.get('conditions', []), 'conc', c.get('concentrationSpell', '') or c.get('concentrating', ''), 'ef', [x['textPt'] for x in c.get('effectLabels', [])], 'A' if c.get('actionUsed') else '', 'B' if c.get('bonusActionUsed') else '', 'R' if c.get('reactionUsed') else '', 'HID' if c.get('hidden') else '']))
        return '\n'.join(o)
def short(o, n=1500):
    drop = {'idempotencyKey', 'createdAt', 'at'}
    def f(x):
        if isinstance(x, dict): return {k: f(v) for k, v in x.items() if k not in drop and k != 'encounter'}
        if isinstance(x, list): return [f(v) for v in x]
        return x
    return json.dumps(f(o), ensure_ascii=False)[:n]

def load(name='t', **kw):
    """the table of this name, kept between scripts; its running fight is ended by the next one"""
    import atexit
    f = f'/root/{name}.pkl'
    new = not os.path.exists(f)
    t = T(**kw) if new else pickle.load(open(f, 'rb'))
    if not getattr(t, 'prepped', None):
        r = t.M.raw(C, 'GetEncounter', dict(campaignId=t.camp))[1].get('encounter')
        if r and not r.get('endedAt') and r.get('id'): t.enc = r['id']; t.end()
        if 'W' in t.ch: prepare(t, 'W', CHARS['W']['known'], CHARS['W']['can'] + ' chill-touch')
        if 'D' in t.ch: prepare(t, 'D', D + ' longstrider jump detect-magic')
        t.prepped = True
    atexit.register(lambda: (t.keys.pop("char", None), pickle.dump(t, open(f, 'wb'))))
    return t
def prepare(t, k, prep, cant=None):
    """the master writes the sheet: what is prepared (all of it, over the class's number)"""
    c = t.M(CH, 'GetCharacter', campaignId=t.camp, characterId=t.ch[k])['character']; f = c['sheet']['full']
    f['preparedSpellKeys'] = sp(prep)
    if cant: f['cantripKeys'] = sp(cant)
    return t.M(CH, 'UpdateCharacter', campaignId=t.camp, characterId=t.ch[k], name=c['name'], sheet=dict(full=f), revision=c['revision'])
def ent(e):
    """one log line, short"""
    drop = {'id', 'at', 'seq', 'undoable', 'actorId', 'targetId', 'round', 'distanceDft'}
    def f(x):
        if isinstance(x, dict): return {k: f(v) for k, v in x.items() if k not in drop and not k.endswith('Id')}
        if isinstance(x, list): return [f(v) for v in x]
        return x
    s = json.dumps(f(e), ensure_ascii=False)
    return s.replace('"', '')[:700]
def show(t, title, who='WB', n=1):
    print('\n##', title)
    print('M log:', *[ent(e) for e in t.log('M')[-n:]], sep='\n   ')
    for w in who:
        try: print(f'{w} log:', *[ent(e) for e in t.log(w)[-n:]], sep='\n   ')
        except Err as e: print(w, 'ERR', e)
def st(t, who='M', only=None):
    for l in t.line(who).split('\n'):
        if not only or any(l.startswith(o) for o in only): print('  ', who, l)
def tr(f, *a, **k):
    try: r = f(*a, **k); return r
    except Err as e: print('  REFUSED', str(e)[:600]); return None
def dig(e):
    """a log line as somebody reads it, in one short text"""
    def r(x): return f"[{'+'.join(map(str, x.get('faces', [])))}{x.get('modifier', 0):+d}={x.get('total')}]" if x else ''
    def d(x):
        return '' if not x else f"{x.get('amount', '?')} {x.get('damageTypePt', '')}{r(x.get('roll'))} {x.get('status', '')[22:]}{' half' if x.get('half') else ''}{' DOWN' if x.get('targetDefeated') else ''}"
    o = [e['kind'][16:], e.get('actorLabel', ''), '->', e.get('targetLabel', ''), e.get('keyNamePt', '') or e.get('key', ''), e.get('outcome', '')[15:], r(e.get('attackRoll')), d(e.get('damage'))]
    for t in e.get('spell', {}).get('targets', []):
        s = t.get('save', {}); o.append(f"<{t.get('targetLabel')}: {s.get('outcome', '')[13:]} {r(s.get('roll'))} dc{s.get('dc', '-')} {d(t.get('damage'))} {t.get('attackOutcome', '')[15:]} " + json.dumps({k: v for k, v in t.items() if k not in ('targetLabel', 'save', 'damage', 'targetId', 'cover', 'coverSource', 'attackMode', 'combatantId')}, ensure_ascii=False) + '>')
    rest = {k: v for k, v in e.items() if k not in ('kind', 'actorLabel', 'targetLabel', 'key', 'keyNamePt', 'outcome', 'attackRoll', 'damage', 'id', 'at', 'seq', 'undoable', 'actorId', 'targetId', 'round', 'distanceDft', 'spell', 'cover', 'coverSource', 'distanceFt', 'spentDft')}
    rest |= {k: v for k, v in e.get('spell', {}).items() if k != 'targets'}
    return ' '.join(x for x in o if x) + (' ' + json.dumps(rest, ensure_ascii=False)[:420] if rest else '')
_seen = {}
def show(t, title, who='WB', quiet=False):
    """what is new or changed in the log for the master and each player, and in the order"""
    if title: print('\n##', title)
    who = ''.join(w for w in who if w in t.ch)
    for w in 'M' + ''.join(sorted(set(who + ''.join(t.ch)))) if quiet else 'M' + who:
        l = {e['id']: dig(e) for e in t.log(w)}; old = _seen.get((t.enc, w), {})
        _seen[(t.enc, w)] = l
        ln = {c['id']: ' '.join(str(x) for x in [c['label'], f"({c.get('col')},{c.get('row')})", f"hp {c['hitPointsCurrent']}" if 'hitPointsCurrent' in c else '', c.get('state', '')[16:], c.get('conditions') or '', 'CONC:' + (c.get('concentrationSpell') or '?') if c.get('concentrating') else '', [x['textPt'] for x in c.get('effectLabels', [])] or '', ('A' if c.get('actionUsed') else '') + ('B' if c.get('bonusActionUsed') else '') + ('R' if c.get('reactionUsed') else '')] if x != '') for c in t.E(w)['combatants']}
        prev = _seen.get((t.enc, w, 'l'), {}); _seen[(t.enc, w, 'l')] = ln
        if quiet: continue
        for i, x in l.items():
            if old.get(i) != x: print(f'  {w} log | {x}')
        for i in old:
            if i not in l: print(f'  {w} log - gone: {old[i][:60]}')
        for i, x in ln.items():
            if prev.get(i) != x: print(f'  {w} ord | {x}')
def zones(t, who='M'):
    for z in t.E(who).get('zones', []): print(f"  {who} zone | {z.get('spellNamePt')} at {z.get('origin')} n={len(z.get('squares', []))} left={z.get('roundsLeft')} in={[t.name_of(i) for i in z.get('occupantIds', [])]} dc={z.get('saveDc')} mv={z.get('moveOfferd') or z.get('moveOffered')} {z.get('moveBlocked', '')} notes={z.get('notes')}")
def win(t, who='MWKDB'):
    for w in who:
        for x in t.windows(w):
            p = next((k for k in x if k in ('shield','hellishRebuke','counterspell','concentrationSave','hellishRebukeSave','effectSave','masterCheck','legendaryResistance')), '?')
            print(f"  {w} window | {x['kind'][14:]} for {x.get('reactorLabel')} forYou={x.get('forYou')} {json.dumps(x.get('trigger', {}), ensure_ascii=False)[:300]} {json.dumps(x.get(p, {}), ensure_ascii=False)[:420]}")
        r = t.E(w).get('reactionWait')
        if r: print(f'  {w} wait | {r}')
def dm(t, by=None, **kw):
    r = t.dmg(by, **kw)
    for x in r:
        if isinstance(x, str): print('  dmg REFUSED', x[:200])
    return r
def uncast(t, n=12):
    """the master undoes until the last cast is gone"""
    c0 = sum(e['kind'].endswith('SPELL_CAST') for e in t.log())
    for i in range(1, n + 1):
        try: t.undo()
        except Err as e: print('  undo REFUSED', e); return
        if sum(e['kind'].endswith('SPELL_CAST') for e in t.log()) < c0: print(f'  (undone in {i} steps)'); return
