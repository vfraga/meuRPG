exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('T2.json','T1.json').replace('a12-1-fall','a12-8-shape-exh'))
sx = lambda n, lv, old, **k: t('MESTRE', 'PLastingEffectService/SetExhaustion', combatantId=t.id(n), encounterId=t.e, level=lv, expectedLevel=old, **k)
e0 = t.cb('Brasa').get('exhaustionLevel', 0); print('brasa exh', e0, 'failures', t.cb('Brasa').get('deathFailures')); print('lower', err(sx('Brasa', 0, e0))); t.show('Brasa', 'MESTRE'); t.setv('Brasa', hitPointsCurrent=31); t.show('Brasa', 'MESTRE')
say('== 22/23 level 6'); 
for lv, old in ((3, 0), (5, 3)): print(lv, err(sx('Brasa', lv, old)) or 'ok')
print({k: t.cb('Brasa').get(k) for k in ('speedFt', 'movementLeftFt', 'speedDft', 'hitPointsCurrent', 'hitPointsMax')})
r = sx('Brasa', 6, 5); print('6 without confirm', err(r) or 'ok'); t.show('Brasa', 'MESTRE', 'Brasa', 'Pensa'); r = t('Vela', 'PCombatService/GetEncounter', encounterId=t.e); 
t.until('Brasa'); print('Brasa acts at 6?', err(t('Brasa', 'PCombatService/TakeAction', encounterId=t.e, combatantId=t.id('Brasa'), actionKey='standard:dodge')) or 'ok')
r = t('MESTRE', 'PCombatService/ConfirmDeath', encounterId=t.e, combatantId=t.id('Brasa')); print('confirm', err(r) or 'ok'); t.show('Brasa', 'MESTRE', 'Brasa')
r = t('MESTRE', 'HCharacterService/ReviveCharacter', characterId=C['Brasa']); print('revive', err(r) or 'ok'); t.show('Brasa', 'MESTRE')
say('== 19 wild shape'); t.until('Folha'); r = t.ck('Folha', 'PPlayService/AssumeWildShape', characterId=C['Folha'], beastKey='monster:wolf'); t.show('Folha', 'MESTRE'); f = lambda: print({k: t.cb('Folha').get(k) for k in ('state', 'hitPointsCurrent', 'wildShapeBeastKey', 'wildShapeHitPointsCurrent', 'conditions')}); f(); t.put('Ogro', 4, 9)
t.hit('Ogro', 'Folha', O, 18, 25); f(); t.end()
t.setv('Folha', resourcesUsed=[dict(key='wild_shape', used=0)]); t.until('Folha'); r = t.ck('Folha', 'PPlayService/AssumeWildShape', characterId=C['Folha'], beastKey='monster:wolf'); t.hp('Folha', hitPoints=4); f(); t.hit('Ogro', 'Folha', O, 18, 25); f()
say('== 17 unconscious by hand'); r = t('MESTRE', 'PCombatService/SetCombatantConditions', encounterId=t.e, combatantId=t.id('Goblin'), conditions=dict(keys=['condition:unconscious'])); print('conds', err(r) or 'ok'); t.show('Goblin', 'MESTRE', 'Brasa')
