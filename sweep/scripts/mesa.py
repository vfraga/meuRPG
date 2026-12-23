"""A small client of the public API for the sweep: a master and three players at one table.

Sessions are kept outside the repository (SWEEP_STATE), never printed and never written to the evidence.
"""
import json, os, re, sys, uuid, time, requests
BASE = os.environ.get('SWEEP_BASE', 'http://localhost:8080')
STATE = os.environ.get('SWEEP_STATE', os.path.expanduser('~/sweep-2-notes/state'))
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
USERS = {'M': 'devidp-mestre', 'J1': 'devidp-jogador', 'J2': 'devidp-nao-verificado', 'J3': 'devidp-sessoes'}
SVC = {}
P = 'meurpg.play.v1.'
for svc, names in {
  P+'CombatService': 'StartEncounter GetStartRoster GetEncounter SubmitInitiative SetInitiativeOrder BeginCombat EndTurn MoveCombatant GetMoveOptions SpendMovement StandUp OfferOpportunity WithdrawOpportunity SetCombatantSide SetCombatantMount MountCombatant DismountCombatant RollMountSave SetCombatantCover SetCombatantHidden SetMonsterReactionMode SetSunlight AddCombatants AddMonsters RemoveCombatant EndEncounter GetTurnOptions RollAttack RollDamage ApplyPendingDamage DiscardPendingDamage TakeAction AdjustCombatantHitPoints UndoLastAction CastSpell PreviewSpellArea MoveSpellZone EndSpellZone ResolveHiddenReveal UseReaction DeclineReaction DeclineOpportunity SkipOpportunity RollDeathSave ConfirmDeath SetCombatantConditions EndConcentration EndCombatEffect AnswerReaction MarkReactionRolling ResolveConcentrationSave ListCombatLog GetCombatHighlights RequestRollMode AnswerRollModeRequest CancelRollModeRequest RemoveDamagePart AnswerRageEnd EndRage UseHitRider UseCreatureAction SpendLegendaryAction',
  P+'ContestService': 'GetContestState StartContest RespondContest ResolveShove CloseContest ReleaseGrapple Hide ResolveHide RevealHider Help ClearHelp SetSurprised GetSurpriseSuggestion RequestGroupCheck',
  P+'LastingEffectService': 'ListLastingEffects AddLastingEffect ChangeLastingEffectDuration EndLastingEffect RemoveEffectTarget RollEffectSave SetExhaustion ListCharacterEffects AdvanceGameTime AddCharacterEffect LowerExhaustion',
  P+'FeatureService': 'UseFeature', P+'ReadyService': 'ReadyAction FireReadied CancelReadied',
  P+'PlayService': 'StartGameSession EndGameSession GetLiveSession AdjustCharacterVitals SetCurrentMap FireTrap ApplyTrapDamage DiscardTrapDamage ListTrapDamages CastSummon AssumeWildShape LeaveWildShape GetCharacterWildShape StartFamiliarSight StopFamiliarSight ListTrapActivity GetSessionSummary',
  P+'ResourceService': 'GetRestPreview TakeRest SpendHitDice UseArcaneRecovery AnswerHeldRoll ListHeldRolls',
  P+'RevivifyService': 'PreviewRevivify RequestRevivify ListRevivifyRequests ConfirmRevivifyTime SetRevivifyBlocked',
  P+'ChargesService': 'SetAmmunition RecoverAmmunition UseConsumable ListConsumableTargets',
  P+'CastingService': 'GetCastOptions CastSpellOutsideCombat ConfirmCastTimePassed AbandonCast EndActiveSpell ListSpellCasts',
  P+'EncounterService': 'SaveBattleEncounter',
  'meurpg.characters.v1.CharacterService': 'CreateCharacter CreateNpcFromCreature GetCharacter ListCharacters UpdateCharacter SetEquipped MarkCharacterDead ReviveCharacter PreviewCharacter PreviewChoices ListCharacterCreatures ListWildShapeForms GiveCreature DismissCreature AdjustCreatureHitPoints GetSummonOptions ApproveCharacter LevelUpCharacter',
  'meurpg.campaigns.v1.CampaignService': 'CreateCampaign CreateInvite AcceptInvite SetTableRules GetTableRules SetCampaignDiceMode',
  'meurpg.maps.v1.MapService': 'CreateMap SetMapRevealed SetMapGrid PlaceMapToken PaintMapCells SetMapFog CreateMapPoint GetMap ListMaps',
  'meurpg.rules.v1.TableContentService': 'CreateTableEntry ListTableEntries GetEffectMenu GetClassTableDefaults UpdateTableEntry',
}.items():
    for n in names.split(): SVC[n] = svc
def key(): return str(uuid.uuid4())

class Err(Exception):
    def __init__(s, r):
        s.status = r.status_code
        try: s.body = r.json()
        except Exception: s.body = {'raw': r.text[:300]}
        dbg = [d.get('debug') for d in s.body.get('details', []) if d.get('debug')]
        s.short = f"{s.status} {s.body.get('code')}: {s.body.get('message')} {json.dumps(dbg, ensure_ascii=False) if dbg else ''}"
        super().__init__(s.short)

_sess = {}
def cookie(who, fresh=False):
    f = f'{STATE}/{who}.json'
    if who in _sess and not fresh: return _sess[who]
    if os.path.exists(f) and not fresh:
        _sess[who] = json.load(open(f))['c']; return _sess[who]
    s = requests.Session(); s.trust_env = False
    jar = {}
    def go(method, url, **k):
        for _ in range(8):
            h = 'app' if url.startswith(BASE) else 'idp'
            r = s.request(method, url, allow_redirects=False, headers={'Cookie': '; '.join(f'{a}={b}' for a, b in jar.get(h, {}).items())}, **k)
            for c in r.cookies: jar.setdefault(h, {})[c.name] = c.value
            if r.status_code in (302, 303, 307):
                url = requests.compat.urljoin(url, r.headers['Location']); method = 'GET'; k = {}
                continue
            return r
    r = go('GET', BASE + '/auth/login?return_to=/')
    form = dict(re.findall(r'type="hidden" name="([^"]+)" value="([^"]*)"', r.text)); form['user'] = USERS[who]
    go('POST', requests.compat.urljoin(r.url, '/authorize'), data=form)
    c = {a: b for a, b in jar['app'].items() if 'session' in a}
    assert c, 'no session'
    json.dump({'c': c}, open(f, 'w')); _sess[who] = c
    return c

_ev = None
def ev(area, n, title):
    """Starts the evidence file of a situation."""
    global _ev
    _ev = f'{ROOT}/evidence/{area}-{n}.txt'
    open(_ev, 'a').write(f'## {area} {n}: {title}\n')
    print(f'==== {area} {n}: {title}')
def note(s):
    print('--', s)
    if _ev: open(_ev, 'a').write(f'-- {s}\n')

RAW = {'encounter'}
def slim(v):
    if isinstance(v, dict): return {k: slim(x) for k, x in v.items() if k not in RAW and k not in ('campaignId', 'encounterId', 'idempotencyKey', 'token')}
    if isinstance(v, list): return [slim(x) for x in v]
    return v
_s = requests.Session(); _s.trust_env = False
def call(who, m, quiet=False, ok=True, **b):
    """Calls m as who. A refusal is returned as an Err (never raised) unless ok='must'."""
    c = cookie(who)
    for attempt in (0, 1):
        r = _s.post(f'{BASE}/{SVC[m]}/{m}', json=b, headers={'Connect-Protocol-Version': '1', 'Cookie': '; '.join(f'{a}={x}' for a, x in c.items())})
        if r.status_code == 401 and attempt == 0: c = cookie(who, True); continue
        break
    err = None
    if r.status_code != 200: err = Err(r)
    out = err.short if err else json.dumps(slim(r.json()), ensure_ascii=False)
    line = f'{who} {m} {json.dumps(slim(b), ensure_ascii=False)}\n   => {out}'
    for i, n in NAMES.items(): line = line.replace(i, f'<{n}>')
    if _ev and not quiet: open(_ev, 'a').write(line + '\n')
    if not quiet: print(terse(line)[:700])
    if err:
        if ok == 'must': raise err
        return err
    return r.json()
NAMES = {}
def terse(t):
    t = re.sub(r'"(diceCount|diceSides|requestedAt|attackerId|targetId|combatantId|id|cover|criticalRule|suggestedMode|damageTypeKey|physical|pendingDamageId|diceCount|diceSides|coverSource|bonusKnown|attackKey|castId|status)": ("[^"]*"|true|false|\\d+)(, )?', lambda q: '' if q[1] != 'status' else q[2] + ' ', t)
    return re.sub(r'(ATTACK_OUTCOME_|PENDING_DAMAGE_STATUS_|ROLL_MODE_|SAVE_OUTCOME_|ENCOUNTER_BLOCKED_REASON_|DAMAGE_STEP_KIND_)', '', t).replace('"', '')


def D(x): return x if isinstance(x, dict) else {}

import struct, zlib
def png(w=1000, h=700):
    raw = b''.join(b'\0' + bytes([200, 190, 170]) * w for _ in range(h))
    ch = lambda t, d: struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d))
    return b'\x89PNG\r\n\x1a\n' + ch(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + ch(b'IDAT', zlib.compress(raw)) + ch(b'IEND', b'')

def ab(f, d, c, i, s, k): return dict(strength=f, dexterity=d, constitution=c, intelligence=i, wisdom=s, charisma=k)
DAMP = ['archery', 'defense', 'dueling', 'agonizing', 'beguiling', 'devils-sight']
PREF = ('pact-of-the-chain',)
class Mesa:
    def __init__(s, **k): s.__dict__.update(k); s.seen = {}
    # ---- building
    @staticmethod
    def new(name, chars, rules=None, before=None, fog=False, map=True):
        m = Mesa(); m.pc = {}; m.enc = None; m.map = None; m.name = name
        m.cid = call('M', 'CreateCampaign', True, 'must', name=name, xpMode='XP_MODE_ENEMIES')['campaign']['id']
        if rules:
            cur = call('M', 'GetTableRules', True, 'must', campaignId=m.cid)['rules']; cur.update(rules)
            call('M', 'SetTableRules', True, 'must', campaignId=m.cid, rules=cur)
        tok = call('M', 'CreateInvite', True, 'must', campaignId=m.cid, maxUses=3, expiresIn='3600s')['token']
        if before: before(m)
        for who, (nm, full) in chars.items():
            call(who, 'AcceptInvite', True, 'must', token=tok)
            m.pc[who] = m.character(who, nm, full)
        m.sid = call('M', 'StartGameSession', True, 'must', campaignId=m.cid)['gameSession']['id']
        if map: m.newmap(fog)
        return m
    def character(m, who, nm, full, kind='PLAYER'):
        full = dict(full); keys = list(full.get('featureChoiceKeys', []))
        for _ in range(12):
            r = call(who, 'PreviewChoices', True, campaignId=m.cid, characterId='', kind='CHARACTER_KIND_' + kind, sheet={'full': {**full, 'featureChoiceKeys': keys}})
            if isinstance(r, Err): print(r); break
            added = False; now = set()
            for ch in [c for g in r.get('groups', []) for c in g.get('choices', [])]:
                need = ch.get('missing', 0)
                for o in sorted(ch.get('options', []), key=lambda o: (not any(p in o['key'] for p in PREF), any(d in o['key'] for d in DAMP))):
                    if not need: break
                    if o.get('reasonPt') or o.get('needsText') or o['key'] in ch.get('picked', []) or o['storedKey'] in keys or o['key'] in now: continue
                    if o['key'].startswith(('language:', 'proficiency:')): now.add(o['key'])
                    keys.append(o['storedKey']); need -= 1; added = True
            if not added: break
        r = call(who, 'CreateCharacter', True, 'must', campaignId=m.cid, kind='CHARACTER_KIND_' + kind, name=nm, sheet={'full': {**full, 'featureChoiceKeys': keys}}, idempotencyKey=key())
        c = r['character']; NAMES[c['id']] = nm
        if c['state'] == 'CHARACTER_STATE_PENDING': call('M', 'ApproveCharacter', True, 'must', campaignId=m.cid, characterId=c['id'])
        return c['id']
    def basic(m, nm, hp=20, ac=13, kind='MINION', **k):
        b = dict(hitPointsMax=hp, armorClass=ac, speedFt=30, attackBonus=4, damage='1d6+2', description='', attacks=[dict(name='Clava', attackBonus=4, damageDiceCount=1, damageDiceSides=6, damageBonus=2, damageType='DAMAGE_TYPE_BLUDGEONING', rangeFt=5)]); b.update(k)
        c = call('M', 'CreateCharacter', True, 'must', campaignId=m.cid, kind='CHARACTER_KIND_' + kind, name=nm, sheet={'basic': b}, idempotencyKey=key())['character']
        NAMES[c['id']] = nm; return c['id']
    def newmap(m, fog=False, name='Salão'):
        r = _s.post(BASE + '/uploads/images', files={'campaign_id': (None, m.cid), 'file': (name + '.png', png(), 'image/png')}, headers={'Cookie': '; '.join(f'{a}={b}' for a, b in cookie('M').items())})
        assert r.status_code == 201, r.text
        m.map = call('M', 'CreateMap', True, 'must', campaignId=m.cid, name=name, imageId=r.json()['id'], idempotencyKey=key())['map']['id']
        call('M', 'SetMapGrid', True, 'must', campaignId=m.cid, mapId=m.map, columns=20)
        if not fog: call('M', 'SetMapFog', True, 'must', campaignId=m.cid, mapId=m.map, fogEnabled=False)
        call('M', 'SetMapRevealed', True, 'must', campaignId=m.cid, mapId=m.map, revealed=True)
        call('M', 'SetCurrentMap', True, 'must', campaignId=m.cid, mapId=m.map)
    # ---- a combat
    def fight(m, monsters=(), npcs=(), order=(), at=None, hidden=(), theatre=False, begin=True):
        """monsters: [(creature, count, name)]; npcs: [(character id, count)]; order: labels first to last; at: label -> (col,row)."""
        b = dict(campaignId=m.cid, idempotencyKey=key(), name='Combate', participants=[dict(characterId=i, count=n, hidden=False) for i, n in npcs])
        if monsters: b.update(monsters=[dict(creatureKey='monster:' + k, count=n, name=nm) for k, n, nm in monsters], monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE', monstersHidden=False)
        if theatre: b['mode'] = 'ENCOUNTER_MODE_THEATRE'
        r = call('M', 'StartEncounter', True, 'must', **b); m.enc = r['encounter']['id']; m.seen = {}
        cs = m.cs('M')
        for c in cs: NAMES[c['id']] = c['label']
        labels = list(order) + [c['label'] for c in cs if c['label'] not in order]
        n = len(labels)
        # a d20 face plus the bonus: the total falls from 20 so that nobody ties
        used = set()
        for i, l in enumerate(labels):
            c = m.c(l); bonus = c.get('initiativeBonus', 0)
            face = max(1, min(20, 19 - i * max(1, 18 // n) - bonus))
            while face + bonus in used and face > 1: face -= 1
            used.add(face + bonus)
            m.do('M', 'SubmitInitiative', True, combatantId=c['id'], d20Face=face)
        for l, (x, y) in (at or {}).items(): m.do('M', 'MoveCombatant', True, combatantId=m.c(l)['id'], col=x, row=y)
        for l in hidden: m.do('M', 'SetCombatantHidden', True, combatantId=m.c(l)['id'], hidden=True)
        if begin:
            r = m.do('M', 'BeginCombat', True)
            if isinstance(r, Err): print('BEGIN', r)
        print('ordem', [(c['label'], c.get('initiative')) for c in m.cs('M')], 'vez', m.turn())
    def end(m): return m.do('M', 'EndEncounter', True)
    def do(m, who, meth, quiet=False, **b):
        if not meth.startswith(('Get', 'List', 'Preview')): b.setdefault('idempotencyKey', key())
        r = call(who, meth, quiet, campaignId=m.cid, encounterId=m.enc, **b)
        if isinstance(r, Err) and 'idempotencyKey' in r.short and 'unknown' in r.short:
            b.pop('idempotencyKey'); r = call(who, meth, quiet, campaignId=m.cid, encounterId=m.enc, **b)
        return r
    def e(m, who='M'): r = call(who, 'GetEncounter', True, campaignId=m.cid); return r.get('encounter', {}) if isinstance(r, dict) else {}
    def cs(m, who='M'): return m.e(who).get('combatants', [])
    def c(m, label, who='M'):
        for c in m.cs(who):
            if c['label'] == label or c['id'] == label: return c
        raise KeyError(label)
    def id(m, l): return m.c(l)['id']
    def turn(m):
        e = m.e(); i = e.get('currentCombatantId'); return next((c['label'] for c in e.get('combatants', []) if c['id'] == i), None)
    def owner(m, label):
        c = m.c(label)
        for w, i in m.pc.items():
            if c.get('characterId') == i or c.get('ownerCharacterId') == i: return w
        return 'M'
    def next(m, who='M', **k):
        e = m.e(); r = m.do(who, 'EndTurn', True, expectedCombatantId=e.get('currentCombatantId'), expectedRound=e.get('round'), **k)
        if isinstance(r, Err) and 'PENDING_DAMAGE' in r.short:
            m.clear(); r = m.do(who, 'EndTurn', True, expectedCombatantId=e.get('currentCombatantId'), expectedRound=e.get('round'), **k)
        if isinstance(r, Err): print('EndTurn', r); 
        elif _ev: open(_ev, 'a').write(f'{who} EndTurn => vez de {m.turn()}\n')
        return r
    def goto(m, label, lim=30):
        """Ends turns until it is label's, answering nothing."""
        for _ in range(lim):
            if m.turn() == label: return True
            r = m.next()
            if isinstance(r, Err):
                r = m.next(discardPendingDamage=True)
                if isinstance(r, Err): print('goto stuck at', m.turn()); return False
        return False
    def clear(m):
        """The master rolls and applies whatever damage waits, or lets it go."""
        for c in m.cs('M'):
            for p in m.pend(c['label']):
                if p['status'].endswith('AWAITING_ROLL'): m.do('M', 'RollDamage', True, pendingDamageId=p['id'], rollInApp=True)
        for c in m.cs('M'):
            for p in m.pend(c['label']):
                if p['status'].endswith('ROLLED'): m.do('M', 'ApplyPendingDamage', True, pendingDamageId=p['id'])
    def mv(m, label, x, y, who='M', **k): return m.do(who, 'MoveCombatant', True, combatantId=m.id(label), col=x, row=y, **k)
    def fresh(m, label, who='J1'):
        """The next turn of label, whoever is on turn now."""
        if m.turn() == label: m.next()
        return m.goto(label)
    def goto_new(m, label): m.next(); return m.goto(label)
    # ---- acts
    def hit(m, who, a, key_, t, face, dmg=None, **k):
        """An attack with a typed d20 and, on a hit, the damage rolled (typed sum when given)."""
        b = dict(attackerId=m.id(a), attackKey=key_, targetId=m.id(t), **k)
        if isinstance(face, (list, tuple)): b['d20Faces'] = list(face)
        elif face is None: b['rollInApp'] = True
        else: b['d20Face'] = face
        r = m.do(who, 'RollAttack', **b)
        if isinstance(r, Err) and 'takes 2 d20' in r.short:
            b.pop('d20Face'); r = m.do(who, 'RollAttack', d20Faces=[face, face], **b)
        if isinstance(r, Err): return r
        p = r.get('pendingDamage')
        if not p or dmg is False: return r
        return m.dmg(who, p['id'], dmg)
    def dmg(m, who, pid, dmg=None):
        return m.do(who, 'RollDamage', pendingDamageId=pid, **({'typedSum': dmg} if dmg is not None else {'rollInApp': True}))
    def opts(m, label, who=None):
        r = m.do(who or m.owner(label), 'GetTurnOptions', True, combatantId=m.id(label)); return r
    def pend(m, label=None):
        r = m.do('M', 'GetTurnOptions', True, combatantId=m.id(label or m.turn())); return [] if isinstance(r, Err) else r.get('pendingDamages', [])
    def apply(m, pid, who='M', **k): return m.do(who, 'ApplyPendingDamage', pendingDamageId=pid, **k)
    def hp(m, label, n=None, **k): return m.do('M', 'AdjustCombatantHitPoints', True, combatantId=m.id(label), **({'hitPoints': n} if n is not None else k))
    def undo(m, n=1):
        for _ in range(n):
            r = m.do('M', 'ListCombatLog', True); u = r.get('undoableEventId') if isinstance(r, dict) else None
            if not u: note('nada a desfazer'); return None
            r = m.do('M', 'UndoLastAction', expectedEventId=u)
        return r
    def log(m, who):
        r = m.do(who, 'ListCombatLog', True); return [] if isinstance(r, Err) else [x for q in reversed(r.get('rounds', [])) for x in reversed(q.get('entries', []))]
    # ---- what each one reads
    def look(m, labels=None, who=('M', 'J1', 'J2', 'J3'), log=True, full=False):
        """One line for each combatant as each reads it, and the new lines of the log."""
        out = []
        for w in who:
            if w != 'M' and w not in m.pc: continue
            e = m.e(w); tag = {'M': 'mestre'}.get(w, NAMES.get(m.pc.get(w), w)); cur = next((c['label'] for c in e.get('combatants', []) if c['id'] == e.get('currentCombatantId')), '(mestre)' if e.get('masterTurn') else '-')
            out.append(f'[{tag}] rodada {e.get("round")} vez {cur}')
            for c in e.get('combatants', []):
                if labels and c['label'] not in labels: continue
                b = [c['label'], c.get('state', '').replace('COMBATANT_STATE_', '')]
                if 'hitPointsCurrent' in c: b.append(f"PV {c['hitPointsCurrent']}/{c.get('hitPointsMax')}" + (f"+{c['hitPointsTemporary']}" if c.get('hitPointsTemporary') else ''))
                if c.get('wildShapeBeastKey'): b.append(f"forma {c.get('wildShapeBeastNamePt')} {c.get('wildShapeHitPointsCurrent')}/{c.get('wildShapeHitPointsMax')}")
                if c.get('armorClass'): b.append(f"CA {c['armorClass']}")
                if c.get('placed'): b.append(f"@{c.get('col', 0)},{c.get('row', 0)}")
                for k, n in (('conditionNamesPt', 'cond'), ('deathSuccesses', 'suc'), ('deathFailures', 'fal'), ('deathSaveDue', 'DEVE-SALVAR'), ('concentrationSpellNamePt', 'conc'), ('actionUsed', 'acao-usada'), ('bonusActionUsed', 'bonus-usada'), ('reactionUsed', 'reacao-usada'), ('defeated', 'derrotado'), ('exhaustionLevel', 'exaustao'), ('movementLeftFt', 'mov'), ('hidden', 'oculto')):
                    if c.get(k): b.append(n if c[k] is True else f'{n}={c[k] if not isinstance(c[k], list) else ",".join(c[k])}')
                if c.get('effectLabels'): b.append('rotulos=' + ','.join(str(x.get('label') or x.get('namePt') or x) for x in c['effectLabels']))
                if c.get('effects'): b.append('efeitos=' + ','.join(str(x.get('namePt') or x.get('name') or x.get('key')) for x in c['effects']))
                out.append('   ' + ' '.join(map(str, b)))
            if w != 'M':
                v = call(w, 'GetLiveSession', True, campaignId=m.cid)
                for x in (v.get('vitals', []) if isinstance(v, dict) else []): out.append(f"   ficha {x['name']}: PV {x.get('hitPointsCurrent', 0)}/{x.get('hitPointsMax')} temp {x.get('hitPointsTemporary', 0)} slots {[(q.get('level'), q.get('used', 0)) for q in x.get('spellSlots', []) if q.get('used')]}" + (f" forma {x['wildShape'].get('beastNamePt')} {x['wildShape'].get('hitPointsCurrent')}" if x.get('wildShape', {}).get('beastKey') else ''))
            for k in ('reactionPrompts', 'reactionWindows', 'opportunityOffers', 'hitRiders', 'reactionWait', 'deaths', 'mountSave', 'turnHeld', 'zones'):
                if e.get(k): out.append(f'   {k}: ' + json.dumps(slim(e[k]), ensure_ascii=False)[:700])
            if log:
                L = m.log(w); new = [x for x in L if x['id'] not in m.seen.setdefault(w, set())]
                for x in new:
                    m.seen[w].add(x['id'])
                    y = {k: v for k, v in x.items() if k not in ('id', 'at', 'round', 'actorId', 'targetId', 'undoable', 'seq', 'key', 'hidden', 'cover')}
                    if isinstance(y.get('damage'), dict): y['damage'] = {k: v for k, v in y['damage'].items() if k != 'roll'}
                    y['kind'] = y.get('kind', '').replace('COMBAT_LOG_KIND_', ''); y.pop('actorLabel', 0); y.pop('targetLabel', 0); y = {'q': x.get('actorLabel', '?') + '->' + x.get('targetLabel', ''), **y}
                    out.append('   log: ' + json.dumps(slim(y), ensure_ascii=False)[:520])
        t = '\n'.join(out)
        for i, n in NAMES.items(): t = t.replace(i, f'<{n}>')
        # the terminal gets the master's part and what a player's differs in; the file gets all
        if full or 'M' not in who: print(terse(t))
        else:
            parts = t.split('\n['); print(terse(parts[0]))
            base = {c['id']: (c.get('state'), c.get('col'), c.get('row'), c.get('defeated')) for c in m.cs('M') if not c.get('hidden')}
            for w in who[1:]:
                if w not in m.pc: continue
                got = {c['id']: (c.get('state'), c.get('col'), c.get('row'), c.get('defeated')) for c in m.cs(w)}
                dif = {NAMES.get(k): (base.get(k), got.get(k)) for k in set(base) | set(got) if base.get(k) != got.get(k)}
                if dif: print('   DIFERE para', NAMES[m.pc[w]], dif)
            for q in parts[1:]:
                L = [x for x in q.split('\n') if x.strip().startswith(('ficha', 'log:', 'reaction', 'opportunity', 'hitRiders', 'turnHeld'))]
                if L: print('  [' + q.split(']')[0] + ']\n' + terse('\n'.join(x[:330] for x in L)))
        if _ev: open(_ev, 'a').write(t + '\n')

ACO = dict(backgroundKey='background:acolyte')
def full(cls, lvl, sc, sub=None, race='race:human', **k):
    d = dict(baseScores=ab(*sc), raceKey=race, classes=[dict(classKey=cls if ':' in cls else 'class:' + cls, level=lvl, **({'subclassKey': sub} if sub else {}))], hitPoints={'method': 'HIT_POINTS_METHOD_AVERAGE'}, **ACO)
    d.update(k); return d
sp = lambda *n: ['spell:' + x for x in n]
eq = lambda *n: ['equipment:' + x for x in n]
MAGO = ('Vela', full('wizard', 5, (10, 14, 14, 16, 12, 8), 'subclass:evocation', weaponKeys=eq('quarterstaff', 'dagger', 'crossbow-light'), cantripKeys=sp('fire-bolt', 'shocking-grasp', 'ray-of-frost', 'light'),
        knownSpellKeys=sp('magic-missile', 'shield', 'misty-step', 'web', 'fireball', 'find-familiar', 'thunderwave', 'hold-person', 'mage-armor', 'sleep'), preparedSpellKeys=sp('magic-missile', 'shield', 'misty-step', 'web', 'fireball', 'find-familiar', 'thunderwave', 'hold-person')))
DRUIDA = ('Salvia', full('druid', 5, (12, 14, 14, 10, 16, 8), 'subclass:land', weaponKeys=eq('scimitar', 'sling'), armorKey='equipment:leather-armor', shield=True, cantripKeys=sp('shillelagh', 'produce-flame', 'guidance'),
        preparedSpellKeys=sp('healing-word', 'cure-wounds', 'entangle', 'conjure-animals', 'moonbeam', 'faerie-fire', 'call-lightning', 'thunderwave')))
BRUXO = ('Corvo', full('warlock', 5, (10, 14, 14, 10, 12, 16), 'subclass:fiend', weaponKeys=eq('dagger', 'crossbow-light', 'handaxe'), armorKey='equipment:leather-armor', cantripKeys=sp('eldritch-blast', 'chill-touch', 'mage-hand'),
        knownSpellKeys=sp('illusory-script', 'hellish-rebuke', 'misty-step', 'hold-person', 'counterspell', 'charm-person')))
TRIO = {'J1': MAGO, 'J2': DRUIDA, 'J3': BRUXO}
import pickle
def save(m, n): pickle.dump((m, NAMES), open(f'{STATE}/{n}.pkl', 'wb'))
def load(n):
    import __main__
    m, nn = pickle.load(open(f'{STATE}/{n}.pkl', 'rb')); NAMES.update(nn)
    e = m.e(); m.enc = e.get('id'); m.seen = m.seen if e else {}
    for c in e.get('combatants', []): NAMES[c['id']] = c['label']
    return m

def _vit(m, label, n=None, who='M', **k):
    """A player's hit points, changed on the sheet as the master does."""
    b = dict(k); 
    if n is not None: b['hitPointsCurrent'] = n
    return call(who, 'AdjustCharacterVitals', True, campaignId=m.cid, characterId=m.c(label)['characterId'], idempotencyKey=key(), **b)
def _put(m, label, x, y):
    r = m.mv(label, x, y, forced=True)
    if isinstance(r, Err): note(f'put {label}: {r}')
    return r
def _pos(m, *a): note(str({c['label']: (c.get('col', 0), c.get('row', 0), c.get('conditionNamesPt')) for c in m.cs() if c['label'] in a}))
Mesa.vit = _vit; Mesa.put = _put; Mesa.pos = _pos
def _contest(m, who, a, t, purpose, face, answer, aw='M', skill='CONTEST_SKILL_ATHLETICS', **k):
    b = dict(initiatorId=m.id(a), purpose='CONTEST_PURPOSE_' + purpose, roll=dict(d20Faces=dict(faces=[face])), **k)
    if t: b['targetId'] = m.id(t)
    r = m.do(who, 'StartContest', True, **b)
    if isinstance(r, Err) and '2 ' in r.short and 'd20' in r.short: b['roll'] = dict(d20Faces=dict(faces=[face, face])); r = m.do(who, 'StartContest', True, **b)
    if isinstance(r, Err): note(f'{a} {purpose} {t}: {r}'); return r
    i = r['contest']['id']
    for f in ([answer], [answer, answer]):
        q = m.do(aw, 'RespondContest', True, contestId=i, skill=skill, roll=dict(d20Faces=dict(faces=f)))
        if not isinstance(q, Err): break
    note(f'{a} {purpose} {t} {face} x {answer}: ' + (str(q) if isinstance(q, Err) else q['contest'].get('status', '')))
    return i
Mesa.contest = _contest
def _vit2(m, label, n=None, who='M', **k):
    i = m.c(label)['characterId'] if m.enc else label
    v = next(x for x in call('M', 'GetLiveSession', True, campaignId=m.cid)['vitals'] if x['characterId'] == i)
    b = dict(k)
    if n is not None: b['hitPointsCurrent'] = n
    return call(who, 'AdjustCharacterVitals', True, campaignId=m.cid, characterId=i, expectedRevision=v.get('revision', 0), idempotencyKey=key(), **b)
Mesa.vit = _vit2
def _skipreact(m):
    """Answers no to every reaction and offer that is open."""
    e = m.e()
    for x in e.get('opportunityOffers', []): m.do('M', 'DeclineOpportunity', True, offerId=x['id'])
    for x in e.get('reactionWindows', []): m.do('M', 'AnswerReaction', True, windowId=x['id'], answer='REACTION_CHOICE_PASS')
Mesa.skipreact = _skipreact
def _atk(m, who, a, key_, t, face, dmg=None, **k):
    """An attack with a typed die, no reactions, the damage rolled and applied; says the outcome."""
    b = dict(attackerId=m.id(a), attackKey=key_, targetId=m.id(t), **k)
    r = m.do(who, 'RollAttack', True, d20Face=face, **b)
    if isinstance(r, Err) and '2 d20' in r.short: r = m.do(who, 'RollAttack', True, d20Faces=[face, face], **b)
    if isinstance(r, Err): note(f'{a} -> {t}: {r}'); return r
    note(f"{a} -> {t} {key_}: {r['roll']['d20'].get('total')} {r['roll']['outcome'].split('_')[-1]} {r['roll'].get('mode', '')} {[s.get('textPt') for s in r['roll'].get('sources', [])]}")
    m.skipreact(); p = r.get('pendingDamage')
    if p:
        q = m.do(who, 'RollDamage', True, pendingDamageId=p['id'], **(dict(typedSum=dmg) if dmg else dict(rollInApp=True)))
        note('dano: ' + (str(q) if isinstance(q, Err) else json.dumps(slim({k: v for k, v in q['pendingDamage'].items() if k in ('amount', 'roll', 'autoParts', 'steps', 'diceCount', 'diceSides', 'bonus', 'damageTypePt', 'parts')}), ensure_ascii=False)))
        m.skipreact(); m.clear(); m.skipreact()
    return r
Mesa.atk = _atk

# ---- the table's own artificer: names, numbers and effects made up for this sweep
def latoeiro(m):
    """'Latoeiro': half caster by Intelligence. Its hammer rings: +1d4 psychic, attacks by Intelligence."""
    post = lambda meth, **b: call('M', meth, True, 'must', campaignId=m.cid, **b)
    d = post('GetClassTableDefaults'); t = next(x for x in d['tables'] if x.get('kind') == 'half' and x.get('preparation') == 'prepared')
    L = [dict(r) for r in t['rows']]
    w = post('CreateTableEntry', idempotencyKey=key(), tableWeapon=dict(namePt='Martelo-sino', descPt=['Bate como um sino. O alvo perde 3 m de deslocamento até o fim do próximo turno dele.'], category='WEAPON_CATEGORY_SIMPLE', damage='1d6', damageType='damage-type:bludgeoning', properties=['weapon-property:light'], weightOz=64, priceCp=1000))['entry']['key']
    L[0] = dict(L[0], features=[dict(namePt='Badalada', descPt=['O martelo soa por dentro da cabeça do alvo.'], effects=[dict(type='extra_damage', applies='any_target', dice='1', diceSides=4, damageType='damage-type:psychic', weapon='melee', frequency='each_hit')])])
    L[2] = dict(L[2], features=[dict(namePt='Mão de latão', descPt=['Ataca com a Inteligência com armas corpo a corpo.'], effects=[dict(type='weapon_rule', weapon='melee', attackAbility='int', damageAbility='int', magical=False)])])
    k = post('CreateTableEntry', idempotencyKey=key(), tableClass=dict(namePt='Latoeiro', hitDie=8, savingThrows=['ABILITY_CONSTITUTION', 'ABILITY_INTELLIGENCE'], skillChoose=2, skillFrom=['skill:arcana', 'skill:history', 'skill:investigation', 'skill:medicine', 'skill:nature', 'skill:perception'],
        proficiencies=['proficiency:light-armor', 'proficiency:medium-armor', 'proficiency:shields', 'proficiency:simple-weapons'], minimums=dict(intelligence=13), subclassLevel=3, casting=dict(kind='half', ability='ABILITY_INTELLIGENCE', preparation='prepared', listFrom='class:wizard'), levels=L))['entry']['key']
    return k, w
SVC.update({'SetAmmunition': 'meurpg.play.v1.ChargesService', 'RecoverAmmunition': 'meurpg.play.v1.ChargesService'})
_clear0 = Mesa.clear
def _clear(m):
    """Declines every reaction and applies every damage, until nothing waits."""
    for _ in range(3): m.skipreact(); _clear0(m)
    m.skipreact()
Mesa.clear = _clear
def _use(m, l, k, t, who='M', **d):
    """A creature's action that is not an attack, printed short."""
    r = m.do(who, 'UseCreatureAction', combatantId=m.id(l), actionKey=k, targetIds=[m.id(x) for x in t], **d); return r
Mesa.use = _use
def _st(m, l):
    c = m.c(l); note(l + ': ' + json.dumps({k: v for k, v in c.items() if k in ('limitedActions', 'hitPointsCurrent', 'hitPointsMax', 'conditionNamesPt', 'defeated', 'spellSlots', 'actionUsed', 'reactionUsed')}, ensure_ascii=False))
Mesa.st = _st
def _cond(m, l, *k): return m.do('M', 'SetCombatantConditions', True, combatantId=m.id(l), conditions=dict(keys=['condition:' + x for x in k]))
Mesa.cond = _cond
def _heal(m):
    for l in NAMES_PC(m): m.vit(l, m.c(l).get('hitPointsMax') or 38)
def NAMES_PC(m): return [NAMES[i] for i in m.pc.values()]
Mesa.heal = _heal
def _conc(m, face=None, who='M'):
    """Answers every concentration save that waits: a typed d20, or keeps the spell."""
    for w in m.e().get('reactionWindows', []):
        if w['kind'].endswith('CONCENTRATION_SAVE'): m.do(who, 'ResolveConcentrationSave', windowId=w['id'], **(dict(d20Face=face) if face else dict(keep=True)))
Mesa.conc = _conc
def cao_de_latao(m):
    """'Caldeireiro': a class of our own that calls a small brass hound and mends it."""
    post = lambda meth, **b: call('M', meth, True, 'must', campaignId=m.cid, **b)
    t = next(x for x in post('GetClassTableDefaults')['tables'] if x.get('kind') == 'half' and x.get('preparation') == 'prepared'); L = [dict(r) for r in t['rows']]
    c = post('CreateTableEntry', idempotencyKey=key(), tableCreature=dict(namePt='Cãozinho de latão', baseKey='monster:mastiff', armorClass=14, hitPointsFormula='6 + 4 * level()', traits=[dict(namePt='Feito de latão', textPt='Range ao andar. Não dorme.')],
        attacks=[dict(namePt='Dentada de latão', melee=True, reachFt=5, diceCount=1, diceSides=6, damageType='damage-type:piercing', toHit='prof() + mod("int")', damageBonus='prof()')]))['entry']['key']
    L[0] = dict(L[0], features=[
        dict(namePt='Chamar o cãozinho', descPt=['Monta o cãozinho de latão.'], effects=[dict(type='resource', resource='corda', max='1', recharge='long_rest')], summon=dict(creatureKeys=[c], count='1', turnMode='TABLE_SUMMON_TURN_MODE_OWN_INITIATIVE', role='TABLE_SUMMON_ROLE_COMPANION', replaces='TABLE_SUMMON_REPLACES_SAME_SUMMON', resourceKey='corda', resourceCost=1)),
        dict(namePt='Remendar', descPt=['Bate as mossas de volta para o lugar.'], effects=[dict(type='resource', resource='remendos', max='3', recharge='short_rest'), dict(type='grant_action', economy='action', resource='remendos', heal='2d6', textPt='Recupera 2d6 PV de uma criatura.')])])
    k = post('CreateTableEntry', idempotencyKey=key(), tableClass=dict(namePt='Caldeireiro', hitDie=8, savingThrows=['ABILITY_CONSTITUTION', 'ABILITY_INTELLIGENCE'], skillChoose=2, skillFrom=['skill:arcana', 'skill:history', 'skill:investigation', 'skill:medicine'],
        proficiencies=['proficiency:light-armor', 'proficiency:shields', 'proficiency:simple-weapons'], minimums=dict(intelligence=13), subclassLevel=3, casting=dict(kind='half', ability='ABILITY_INTELLIGENCE', preparation='prepared', listFrom='class:wizard'), levels=L))['entry']['key']
    return c, k
SVC['ListTrapPresets'] = 'meurpg.rules.v1.ContentService'
SVC['RevealTrap'] = SVC['DisarmTrap'] = 'meurpg.maps.v1.MapService'
SVC['ListTrapDamages'] = SVC['SearchForTraps'] = 'meurpg.play.v1.PlayService'
