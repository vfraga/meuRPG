"""The A11 table: names are the characters'; Lia sits in Brasa's seat, Tina in Vela's."""
from tab import *
def open_tab(ev):
    t = Tab('~/T4.json', ev); t.p['Lia'] = t.p['Brasa']; t.p['Tina'] = t.p['Vela']; t.e = t.enc().get('id'); return t
def order(t, who='MESTRE'): return [(c['label'], c.get('kind', '')[15:], c.get('initiative'), c.get('hitPointsCurrent'), c.get('state', '')[16:], c.get('col'), c.get('row')) for c in t.enc(who).get('combatants', [])]
def shape(t, n, *who):
    for w in who or ('MESTRE', n, 'Rocha'):
        c = t.cb(n, w); say(f'{w} reads {n}: ' + json.dumps({k: v for k, v in c.items() if 'ildShape' in k or k in ('state', 'hitPointsCurrent', 'hitPointsMax', 'hitPointsTemporary', 'conditions', 'armorClass', 'speedFt', 'size', 'concentrationSpell')}, ensure_ascii=False))
def last(t, n=1, who='MESTRE', kind=''):
    r = t(who, 'PCombatService/ListCombatLog', _q=True, encounterId=t.e); x = [x for d in r.get('rounds', []) for x in d.get('entries', []) if kind in x.get('kind', '')]
    for y in sorted(x, key=lambda y: int(y.get('seq', 0)))[-n:]: say(f'   log of {who} ' + json.dumps({k: v for k, v in y.items() if k not in ('id', 'at', 'seq', 'actorId', 'targetId', 'round')}, ensure_ascii=False)[:700])
def pets(t, n, who=None):
    r = t(who or n, 'HCharacterService/ListCharacterCreatures', _q=True, characterId=t.T['ch'][n]); return r.get('creatures', []) if not err(r) else err(r)
def conc(t, face):
    """Answers every waiting concentration save with this die."""
    for w in [w for w in t.enc().get('reactionWindows', []) if w.get('concentrationSave')]:
        q = t('MESTRE', 'PCombatService/ResolveConcentrationSave', encounterId=t.e, windowId=w['id'], d20Face=face); say(f"   concentration save, die {face}: {err(q) or 'ok'}")
Tab.conc = conc
def rolls(t, who, r):
    for p in r.get('cast', {}).get('pendingDamages', []): 
        q = t(who, 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True); q2 = t('MESTRE', 'PCombatService/ApplyPendingDamage', _q=True, encounterId=t.e, pendingDamageId=p['id']); say(f'   rolled {err(q)} applied {err(q2)}')
