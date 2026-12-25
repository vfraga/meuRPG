from at import *
t = open_tab('a11-23-fireball-pack.txt'); C = t.T['ch']; t.heal_all()
t.fight([('ogre', 1)], chars=['Folha', 'Pensa', 'Rocha'], inits=dict(Folha=20, Pensa=10, Rocha=2)); t.until('Folha'); t.put('Folha', 2, 5); t.put('Pensa', 2, 9)
r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:conjure-animals', slot=dict(level=3), rollInApp=True, summon=dict(option=3, creatureKeys=['monster:wolf'] * 8)); print('eight wolves', err(r) or 'ok')
ws = [x[0] for x in order(t) if x[0].startswith('Lobo')]
for i, n in enumerate(ws): t.put(n, 8 + i % 3, 4 + i // 3)
t.put('Ogro', 9, 7); t.until('Pensa')
r = t('Pensa', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Pensa'), spellKey='spell:fireball', slot=dict(level=3), rollInApp=True, origin=dict(col=9, row=5)); print('fireball', err(r) or 'ok', [k for k in r])
e = t.enc(); say('saves ' + str([(x.get('targetLabel'), x.get('status'), x.get('outcome')) for x in e.get('savePrompts', e.get('saves', []))])[:900]); say('keys ' + str([k for k, v in e.items() if isinstance(v, list) and v])); print([(x[0], x[3], x[4]) for x in order(t)]); last(t, 3)
