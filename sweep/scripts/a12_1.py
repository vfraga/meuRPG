from tab import *
t = Tab('~/T2.json', 'a12-1-fall.txt'); C = t.T['ch']; T = t.T; O = 'basic:0'
def log_(who='MESTRE', n=4):
    r = t.lines(who); L = sorted([x for d in r.get('rounds', []) for x in d.get('entries', [])], key=lambda x: int(x.get('seq', 0)) or 0)
    for x in (L[-n:] if who == 'MESTRE' else L[:n]): say(f'   log {who}: ' + json.dumps({k: v for k, v in x.items() if k not in ('id', 'at', 'actorId', 'targetId', 'seq', 'key')}, ensure_ascii=False)[:330])
def save(who, label, **b): return t.ck(who, 'PCombatService/RollDeathSave', encounterId=t.e, combatantId=t.id(label), **b)
def turn(l): t.until(l)
t.heal_all(); t.fight([('ogre', 1), ('goblin', 1)], inits=dict(Pensa=20, Vela=18, Folha=1, Brasa=1, Sombra=1, Rocha=3)); M = ('MESTRE', 'Pensa', 'Brasa'); t.put('Ogro', 4, 4)
say('== 11/1 Pensa concentrates, then falls to 0'); turn('Pensa')
t.ck('Pensa', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Pensa'), spellKey='spell:fly', slot=dict(level=3), targets=[dict(combatantId=t.id('Pensa'))], rollInApp=True)
t.hit('Ogro', 'Pensa', O, 15, 28); t.show('Pensa', *M); t.hit('Ogro', 'Pensa', O, 15, 9); t.show('Pensa', *M); log_(); log_('Brasa')
say('== 2 the turn begins'); t.end(); turn('Pensa'); t.show('Pensa', 'Pensa', 'Brasa')
print('end without the save:', err(t.end('Pensa'))); print('master:', err(t.end())); print(t.cur())
if t.cur() != 'Pensa': t.until('Pensa')
r = t('Pensa', 'PCombatService/MoveCombatant', encounterId=t.e, combatantId=t.id('Pensa'), col=4, row=5); print('move at 0:', err(r))
save('Brasa', 'Pensa', d20Face=20); save('Pensa', 'Pensa', d20Face=10); t.show('Pensa', *M); save('Pensa', 'Pensa', d20Face=10); print('end', err(t.end('Pensa')))
say('== 7 ogre with javelin from far, then club near'); t.put('Ogro', 9, 5); t.hit('Ogro', 'Pensa', 'basic:1', 15, 3); t.show('Pensa', 'MESTRE'); 
say('== 10 healing word'); turn('Vela'); r = t.cast('Vela', 'healing-word', ['Pensa'], 1); print(json.dumps(r, ensure_ascii=False)[:600] if t.cb('Pensa')['hitPointsCurrent']==0 else ''); t.show('Pensa', *M); log_('Brasa', 2)
