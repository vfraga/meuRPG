"""One table opened for play: T, the people by name, and short calls that show what each reads."""
from setup import *
import sys
class Tab:
    def __init__(s, f, ev):
        evidence(ev); s.T = json.load(open(os.path.expanduser(f))); s.p = {x.name: x for x in people()}; s.gm = s.p['MESTRE']; s.c = s.T['c']; s.e = None
    def __call__(s, who, m, _q=False, **b):
        b.setdefault('campaignId', s.c)
        if not re.match(r'Get|List|Preview', m.split('/')[1]) : b.setdefault('idempotencyKey', key())
        for k in list(b):
            if b[k] is None: del b[k]
        r = s.p[who].call(m, b, quiet=_q)
        if err(r) and 'unknown field "idempotencyKey"' in str(r): del b['idempotencyKey']; r = s.p[who].call(m, b, quiet=_q)
        return r
    def ck(s, who, m, **b):
        r = s(who, m, **b); print(f'{who} {m.split("/")[1]}:', err(r) or 'ok'); return r
    # combat
    def enc(s, who='MESTRE'):
        r = s(who, 'PCombatService/GetEncounter', _q=True, encounterId=s.e); return r.get('encounter', r)
    def fight(s, monsters=(), chars=None, hide=False, begin=True, inits=None, extra=()):
        T = s.T; names = chars or list(T['ch'])
        old = s.enc().get('id')
        if old: print('old fight ended:', err(s('MESTRE', 'PCombatService/EndEncounter', _q=True, encounterId=old)))
        r = s('MESTRE', 'PCombatService/StartEncounter', name='Luta', participants=[dict(characterId=T['ch'][n]) for n in names] + list(extra),
              monsters=[dict(creatureKey='monster:' + k, count=n) for k, n in monsters], mode='ENCOUNTER_MODE_GRID', monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE', monstersHidden=hide)
        if err(r): print('start', err(r)); sys.exit(1)
        s.e = r['encounter']['id']
        for i, c in enumerate(r['encounter']['combatants']):
            if c.get('initiative') is None or c.get('kind') == 'COMBATANT_KIND_PLAYER':
                f = (inits or {}).get(c['label'])
                q = s('MESTRE', 'PCombatService/SubmitInitiative', encounterId=s.e, combatantId=c['id'], **(dict(d20Face=f) if f else dict(rollInApp=True)))
                if err(q) : print('init', c['label'], err(q))
        if begin:
            r = s('MESTRE', 'PCombatService/BeginCombat', encounterId=s.e)
            if err(r): print('begin', err(r)); sys.exit(1)
    def cb(s, label, who='MESTRE'):
        return next((c for c in s.enc(who).get('combatants', []) if c['label'] == label), {})
    def id(s, label): return s.cb(label).get('id')
    def cur(s):
        e = s.enc(); return next((c['label'] for c in e['combatants'] if c['id'] == e.get('currentCombatantId')), None)
    def end(s, who='MESTRE'):
        e = s.enc(); return s(who, 'PCombatService/EndTurn', encounterId=s.e, expectedCombatantId=e.get('currentCombatantId'), expectedRound=e.get('round'), discardPendingDamage=True)
    def until(s, label):
        for _ in range(20):
            if s.cur() == label: return True
            r = s.end()
            if 'CONCENTRATION' in str(r) and err(r): s.conc(); r = s.end()
            if err(r):
                c = s.cb(s.cur()); 
                if c.get('deathSaveDue'): s('MESTRE', 'PCombatService/RollDeathSave', encounterId=s.e, combatantId=c['id'], d20Face=12)
                else: print('until', s.cur(), err(r)); return False
    def show(s, label, *who):
        f = ('state','hitPointsCurrent','hitPointsMax','hitPointsTemporary','deathSuccesses','deathFailures','deathSaveDue','deathSaveMode','conditions','instantDeath','concentrationSpell','exhaustionLevel')
        for w in who or ('MESTRE',): say(f'{w} reads {label}: ' + json.dumps({k: v for k, v in s.cb(label, w).items() if k in f}, ensure_ascii=False))
    def hp(s, label, **k): 
        if label in s.T['ch']:
            v = s.v(label).get('hitPointsCurrent', 0); return s.setv(label, hitPointsCurrent=k['hitPoints'] if 'hitPoints' in k else max(0, v - k.get('damage', 0) + k.get('heal', 0)))
        r = s('MESTRE', 'PCombatService/AdjustCombatantHitPoints', encounterId=s.e, combatantId=s.id(label), **k)
        if err(r): print('hp', label, k, err(r))
        return r
    def hit(s, a, b, k, d20=None, dmg=None, mode=None, apply=True, faces=None, who='MESTRE', **x):
        """The master hits b with a's attack k; d20 and damage are typed."""
        if s.cb(a).get('id') and s.cur() != a: s.until(a)
        body = dict(encounterId=s.e, attackerId=s.id(a), targetId=s.id(b), attackKey=k, rollMode=mode, modeReason='mesa' if mode else None, **x)
        r = {}
        for i in range(4):
            r = s(who, 'PCombatService/RollAttack', **body, **(dict(d20Faces=faces) if faces else dict(d20Face=d20) if d20 else dict(rollInApp=True)))
            m = re.findall(r'MASTER_RULE_\w+', str(r)) if err(r) else []
            if m: body['confirmedRules'] = sorted(set(body.get('confirmedRules', []) + m)); continue
            if err(r) and d20 and not faces and 'd20_faces' in str(r): faces = [d20, d20]; continue
            break
        if err(r): print(f'hit {a}->{b}', err(r)); return r
        p = r.get('pendingDamage'); say(f"  {a} hits {b}: {r['roll'].get('outcome')} mode={r['roll'].get('mode')} crit={p and p.get('critical')} {json.dumps(r['roll'].get('modeReasons') or '', ensure_ascii=False)[:200]}")
        if not p or not apply: return r
        for z in s.enc().get('pendingDamages', []) or [p]:
            if 'REACTION' in z.get('status', ''): s('MESTRE', 'PCombatService/DeclineReaction', encounterId=s.e, pendingDamageId=z['id'])
        for z in s.enc().get('reactionWindows', []): s('MESTRE', 'PCombatService/AnswerReaction', encounterId=s.e, windowId=z['id'], answer='REACTION_CHOICE_PASS')
        q = s(who, 'PCombatService/RollDamage', encounterId=s.e, pendingDamageId=p['id'], rollInApp=True)
        if err(q): print('dmg', err(q))
        q = s('MESTRE', 'PCombatService/ApplyPendingDamage', encounterId=s.e, pendingDamageId=p['id'], amount=dmg)
        if 'DAMAGE_RESOLVED' in str(q): say('  damage applied by itself at the roll'); return r
        if err(q): print('apply', err(q)); sys.exit(1)
        else: say('  applied ' + json.dumps({k: v for k, v in q['pendingDamage'].items() if k in ('appliedAmount','deathFailuresAdded','concentrationDc','instantDeath','targetDefeated','amount','critical')}))
        return q
    def put(s, label, col, row):
        r = s('MESTRE', 'PCombatService/MoveCombatant', encounterId=s.e, combatantId=s.id(label), col=col, row=row, forced=True)
        if err(r): print('put', label, err(r))
    def conc(s, face=20):
        for w in s.enc().get('concentrationSaves', []) + s.enc().get('pendingConcentrationSaves', []):
            q = s('MESTRE', 'PCombatService/ResolveConcentrationSave', encounterId=s.e, windowId=w.get('id') or w.get('windowId'), d20Face=face); print('conc save', err(q) or 'ok')
    def cast(s, who, spell, on, level=None, apply=True, amount=None, **x):
        """The caster's turn; one spell on named targets; whatever is left to roll is rolled and applied."""
        s.until(who); r = s(who, 'PCombatService/CastSpell', encounterId=s.e, casterId=s.id(who), spellKey='spell:' + spell, slot=dict(level=level) if level else None, targets=[dict(combatantId=s.id(o)) for o in on], rollInApp=True, **x)
        print(f'{who} casts {spell} on {on}:', err(r) or 'ok')
        for p in (r.get('cast', {}).get('pendingDamages', []) if apply and not err(r) else []):
            if not p or p.get('status') in ('PENDING_DAMAGE_STATUS_APPLIED', 'PENDING_DAMAGE_STATUS_DISCARDED'): continue
            q = s(who, 'PCombatService/RollDamage', encounterId=s.e, pendingDamageId=p['id'], rollInApp=True)
            q2 = s('MESTRE', 'PCombatService/ApplyPendingDamage', encounterId=s.e, pendingDamageId=p['id'], amount=amount); say(f'   rolled {err(q)} applied {err(q2)}')
        return r
    def undo(s):
        r = s('MESTRE', 'PCombatService/ListCombatLog', _q=True, encounterId=s.e); ev = [x for d in r.get('rounds', []) for x in d.get('entries', [])]
        x = max([x for x in ev if x.get('undoable')] or [{}], key=lambda x: int(x.get('seq', 0)))
        say(f"  undoing {x.get('kind')} of {x.get('actorLabel')} on {x.get('targetLabel')}")
        r = s('MESTRE', 'PCombatService/UndoLastAction', encounterId=s.e, expectedEventId=r.get('undoableEventId') or x.get('id'))
        print('undo:', err(r) or 'ok'); return r
    def lines(s, who='MESTRE', n=6):
        r = s(who, 'PCombatService/ListCombatLog', _q=True, encounterId=s.e); return r
    def vit(s, n, who='MESTRE'):
        r = s(who, 'PPlayService/GetLiveSession', _q=True); return r
    def v(s, n, who='MESTRE'):
        return next((x for x in s(who, 'PPlayService/GetLiveSession', _q=True).get('vitals', []) if x['name'] == n), {})
    def setv(s, n, **b):
        x = s.v(n); r = s('MESTRE', 'PPlayService/AdjustCharacterVitals', characterId=s.T['ch'][n], expectedRevision=x.get('revision', 0), **{k: v for k, v in b.items() if v is not None})
        if err(r): print('setv', n, err(r))
        return r
    def heal_all(s):
        for n in s.T['ch']:
            if not s.v(n): continue
            if 'hitPointsMax' not in s.v(n): print(n, 'was dead; the master revives:', err(s('MESTRE', 'HCharacterService/ReviveCharacter', characterId=s.T['ch'][n])) or 'ok')
            s.setv(n, hitPointsCurrent=s.v(n)['hitPointsMax'], hitPointsTemporary=0, spellSlotsUsed=[dict(level=l, used=0) for l in (1, 2, 3)] if n in ('Pensa', 'Vela', 'Folha') else None)
