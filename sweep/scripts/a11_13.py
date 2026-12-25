from at import *
t = open_tab('a11-13-touch-pocket.txt'); C = t.T['ch']; t.heal_all()
r = t('Pensa', 'PPlayService/CastSummon', characterId=C['Pensa'], spellKey='spell:find-familiar', ritual=True, summon=dict(option=0, creatureKeys=['monster:owl'], names=['Coruja'])); print('called again', err(r) or 'ok')
t.fight([('ogre', 1)], chars=['Pensa', 'Rocha', 'Sombra'], inits=dict(Pensa=20, Sombra=15, Rocha=10)); t.until('Pensa'); t.put('Pensa', 2, 13); t.put('Rocha', 7, 6); t.put('Ogro', 8, 6); t.put('Coruja', 8, 5)
o = t('Pensa', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Pensa')); print([x['attack']['key'] for x in o['options']['attacks']], [(s.get('key') or s.get('spell', {}).get('key')) for s in o['options'].get('spells', [])])
say('== 12 touch attack and touch spell with the owl beside the target, the wizard far')
for a in ('spell:shocking-grasp',): print('grasp', err(t('Pensa', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Pensa'), targetId=t.id('Ogro'), attackKey=a, d20Face=15)) or 'ok')
print('invisibility on Rocha', err(t('Pensa', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Pensa'), spellKey='spell:invisibility', slot=dict(level=2), targets=[dict(combatantId=t.id('Rocha'))], rollInApp=True)) or 'ok')
x = t('MESTRE', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Pensa'), spellKey='spell:invisibility', slot=dict(level=2), targets=[dict(combatantId=t.id('Rocha'))], rollInApp=True); print('the master, same', err(x) or 'ok')
say('== 11 again: who reads the conditions'); t.put('Coruja', 4, 12); r = t('Pensa', 'PPlayService/StartFamiliarSight', characterId=C['Pensa']); print('eyes', err(r) or 'ok'); [say(f"{w} reads {t.cb('Pensa', w).get('conditions')} labels {json.dumps(t.cb('Pensa', w).get('effectLabels'), ensure_ascii=False)}") for w in ('MESTRE', 'Pensa', 'Rocha')]
say('== 13 dismissing it in the fight'); i = pets(t, 'Pensa')[0]['id']; r = t('Pensa', 'HCharacterService/DismissCreature', creatureId=i, dismissal='CREATURE_DISMISSAL_DISMISS'); print('dismiss', err(r) or json.dumps(r)[:200]); print(pets(t, 'Pensa'), [x[0] for x in order(t)]); last(t, 2)
