from at import *
t = open_tab('a11-7-pack.txt'); C = t.T['ch']; O = 'basic:0'
if t.e: t.conc(20); print('end', err(t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e)))
t('MESTRE', 'PPlayService/LeaveWildShape', _q=True, characterId=C['Folha']); t.heal_all(); print('rest', err(t('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG')))
t.fight([('ogre', 1), ('goblin', 2)], chars=['Folha', 'Rocha'], inits=dict(Folha=20, Rocha=3)); t.until('Folha'); t.put('Folha', 5, 6); t.put('Ogro', 11, 6)
g = t('Folha', 'HCharacterService/GetSummonOptions', characterId=C['Folha']); print(json.dumps([c for s in g['spells'] for c in s['circles']], ensure_ascii=False)[:500])
say('== 16 eight wolves'); r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:conjure-animals', slot=dict(level=3), rollInApp=True, summon=dict(option=3, creatureKeys=['monster:wolf'] * 8)); print('conjure', err(r) or 'ok')
if err(r): r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:conjure-animals', slot=dict(level=3), rollInApp=True, summon=dict(option=3, creatureKeys=['monster:wolf'])); print('conjure one key', err(r) or 'ok')
for x in order(t): print(x)
print('Rocha reads', [(c['label'], {k: v for k, v in c.items() if 'itPoint' in k or k in ('state', 'armorClass', 'initiative', 'speedFt')}) for c in t.enc('Rocha')['combatants'] if 'obo' in c['label']][:2]); last(t, 1)
print('goblins or wolves hidden?', [(c['label']) for c in t.enc('Rocha')['combatants']]); print('concentration', t.cb('Folha').get('concentrationSpellNamePt'))
