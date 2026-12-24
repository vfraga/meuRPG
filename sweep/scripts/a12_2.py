from tab import *
t = Tab('~/T1.json', 'a12-2-dice.txt'); C = t.T['ch']; T = t.T; O = 'basic:0'
def log_(who='MESTRE', n=4):
    r = t.lines(who); L = sorted([x for d in r.get('rounds', []) for x in d.get('entries', [])], key=lambda x: int(x.get('seq', 0)) or 0)
    for x in (L[-n:] if who == 'MESTRE' else L[:n]): say(f'   log {who}: ' + json.dumps({k: v for k, v in x.items() if k not in ('id', 'at', 'actorId', 'targetId', 'seq', 'key')}, ensure_ascii=False)[:330])
def save(who, label, **b): return t.ck(who, 'PCombatService/RollDeathSave', encounterId=t.e, combatantId=t.id(label), **b)
def turn(l): t.until(l)
t.heal_all(); t.fight([('ogre', 1), ('goblin', 1)], inits=dict(Pensa=20, Vela=18, Folha=1, Brasa=1, Sombra=1, Rocha=3)); M = ('MESTRE', 'Pensa', 'Brasa'); t.put('Ogro', 4, 4)
def down(): t.hp('Pensa', hitPoints=2); t.hit('Ogro', 'Pensa', O, 15, 5)
say('== 5/6 natural 1, natural 20 and three failures'); down(); turn('Pensa'); save('Pensa', 'Pensa', d20Face=1); t.show('Pensa', 'Pensa'); t.end('Pensa'); turn('Pensa'); save('Pensa', 'Pensa', d20Face=20); t.show('Pensa', *M)
t.ck('Pensa', 'PCombatService/StandUp', encounterId=t.e, combatantId=t.id('Pensa')); t.show('Pensa', 'Pensa')
say('== 29 undo'); [ (t.undo(), t.show('Pensa', 'Pensa')) for _ in range(3) ]
say('== 3 stable'); 
for f in (12, 5, 15): 
    turn('Pensa'); save('Pensa', 'Pensa', d20Face=f); t.show('Pensa', 'MESTRE'); t.end()
log_(n=3); t.show('Pensa', *M); turn('Pensa'); t.show('Pensa', 'Pensa'); save('Pensa', 'Pensa', d20Face=5); print('end', err(t.end('Pensa')))
say('== 13 stable is hit'); t.put('Ogro', 9, 5); t.hit('Ogro', 'Pensa', 'basic:1', 15, 3); t.show('Pensa', 'MESTRE')
say('== 4 dead'); 
for f in (5, 6): turn('Pensa'); save('Pensa', 'Pensa', d20Face=f); t.show('Pensa', *M); t.end()
print('dead takes a turn?', t.until('Pensa'), t.cur()); t.show('Pensa', 'MESTRE'); log_()
