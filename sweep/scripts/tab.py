"""One table opened for play: T, the people by name, and short calls that show what each reads."""
from setup import *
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
        r = s('MESTRE', 'PCombatService/StartEncounter', name='Luta', participants=[dict(characterId=T['ch'][n]) for n in names] + list(extra),
              monsters=[dict(creatureKey='monster:' + k, count=n) for k, n in monsters], mode='ENCOUNTER_MODE_GRID', monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE', monstersHidden=hide)
        if err(r): print('start', err(r)); return
        s.e = r['encounter']['id']
        for i, c in enumerate(r['encounter']['combatants']):
            if c.get('initiative') is None or c.get('kind') == 'COMBATANT_KIND_PLAYER':
                f = (inits or {}).get(c['label'])
                q = s('MESTRE', 'PCombatService/SubmitInitiative', encounterId=s.e, combatantId=c['id'], **(dict(d20Face=f) if f else dict(rollInApp=True)))
                if err(q) : print('init', c['label'], err(q))
        if begin:
            r = s('MESTRE', 'PCombatService/BeginCombat', encounterId=s.e)
            if err(r): print('begin', err(r))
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
            if err(r):
                c = s.cb(s.cur()); 
                if c.get('deathSaveDue'): s('MESTRE', 'PCombatService/RollDeathSave', encounterId=s.e, combatantId=c['id'], d20Face=12)
                else: print('until', s.cur(), err(r)); return False
    def show(s, label, *who):
        f = ('state','hitPointsCurrent','hitPointsMax','hitPointsTemporary','deathSuccesses','deathFailures','deathSaveDue','deathSaveMode','conditions','concentrationSpell','exhaustionLevel')
        for w in who or ('MESTRE',): say(f'{w} reads {label}: ' + json.dumps({k: v for k, v in s.cb(label, w).items() if k in f}, ensure_ascii=False))
    def hp(s, label, **k): 
        r = s('MESTRE', 'PCombatService/AdjustCombatantHitPoints', encounterId=s.e, combatantId=s.id(label), **k)
        if err(r): print('hp', label, k, err(r))
        return r
    def undo(s):
        r = s('MESTRE', 'PCombatService/ListCombatLog', _q=True, encounterId=s.e); ev = r.get('events') or r.get('entries') or []
        for x in reversed(ev):
            if x.get('undoable') : break
        r = s('MESTRE', 'PCombatService/UndoLastAction', encounterId=s.e, expectedEventId=(r.get('undoableEventId') or (ev and x.get('id'))))
        print('undo:', err(r) or 'ok'); return r
    def lines(s, who='MESTRE', n=6):
        r = s(who, 'PCombatService/ListCombatLog', _q=True, encounterId=s.e); return r
    def vit(s, n, who='MESTRE'):
        r = s(who, 'PPlayService/GetLiveSession', _q=True); return r
    def v(s, n, who='MESTRE'):
        return next((x for x in s(who, 'PPlayService/GetLiveSession', _q=True).get('vitals', []) if x['name'] == n), {})
    def setv(s, n, **b):
        x = s.v(n); r = s('MESTRE', 'PPlayService/AdjustCharacterVitals', characterId=s.T['ch'][n], expectedRevision=x.get('revision', 0), **b)
        if err(r): print('setv', n, err(r))
        return r
    def heal_all(s):
        for n in s.T['ch']: s.setv(n, hitPointsCurrent=s.v(n)['hitPointsMax'], hitPointsTemporary=0)
