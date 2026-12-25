from at import *
t = open_tab('a11-14-command-large.txt'); C = t.T['ch']; O = 'basic:0'; t.heal_all(); G = t.T['cls'].split(':')[1].split('@')[0]
if t.e: t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e)
g = t('Tina', 'HCharacterService/GetSummonOptions', characterId=C['Tina'])['spells'][0]
r = t('Tina', 'PPlayService/CastSummon', characterId=C['Tina'], spellKey=g['spellKey'], grantedBy=g['grantedBy'], summon=dict(option=0, creatureKeys=['monster:wolf'], names=['Lata'])); print('Lata', err(r) or 'ok')
t('MESTRE', 'PPlayService/LeaveWildShape', _q=True, characterId=C['Lia'])
t.fight([('ogre', 1)], chars=['Tina', 'Lia', 'Rocha', 'Folha'], inits=dict(Tina=20, Lia=15, Rocha=10, Folha=5)); print(order(t)); t.until('Tina'); t.put('Ogro', 10, 10); t.put('Lata', 9, 10); t.put('Tina', 4, 13); L = t.id('Lata')
say('== 15 order: bite, undo, bite, a second bite'); b = lambda who='Tina', **k: t(who, 'PCombatService/RollAttack', encounterId=t.e, attackerId=L, targetId=t.id('Ogro'), attackKey='monster:wolf#bite', d20Face=15, **k)
eco = lambda: {k: v for k, v in t('Tina', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Tina'))['options']['economy'].items() if k in ('bonusAction', 'action')}
print('before', eco()); r = b(); print('bite', err(r) or r['roll']['outcome'], eco()); 
if r.get('pendingDamage'): t('Tina', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=r['pendingDamage']['id'], rollInApp=True)
print('second bite', err(b())); t.undo(); print('after undo', eco()); print('Tina heals too:', err(t('Tina', 'PFeatureService/UseFeature', encounterId=t.e, combatantId=t.id('Tina'), actionKey=g['spellKey'].replace('spell:feature-', 'feature:').replace('lata-a-companheira', 'remendo-rapido'), targetIds=[t.id('Lia')])) or 'ok', eco()); print('then a bite', err(b()) or 'ok'); print('Rocha reads', json.dumps({k: v for k, v in t.cb('Lata', 'Rocha').items() if k not in ('id', 'characterId')}, ensure_ascii=False)[:400])
say('== 7 the large form'); t.until('Lia'); t.put('Lia', 3, 3); r = t('Lia', 'PPlayService/AssumeWildShape', characterId=C['Lia'], beastKey='monster:riding-horse'); print('horse', err(r) or 'ok'); shape(t, 'Lia', 'MESTRE'); print([x for x in order(t) if x[0] in ('Lia', 'Rocha', 'Folha')])
say('== 19 Rocha rides the druid'); t.until('Rocha'); c = t.cb('Lia'); t.put('Rocha', c['col'] + 2, c['row']); r = t('Rocha', 'PCombatService/MountCombatant', encounterId=t.e, combatantId=t.id('Rocha'), riderId=t.id('Rocha'), mountId=t.id('Lia')); print('mount', err(r) or 'ok')
