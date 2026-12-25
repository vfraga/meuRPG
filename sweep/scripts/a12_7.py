exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('T2.json','T1.json').replace('a12-1-fall','a12-7-monsters').replace("('goblin', 1)]","('goblin', 1), ('spy', 1)]"))
say('== 17/18 a monster at 0 by a melee blow: anything asked?'); t.until('Brasa'); t.put('Goblin', 4, 3)
o = t('Brasa', 'PCombatService/GetTurnOptions', encounterId=t.e, combatantId=t.id('Brasa'))['options']; A = o['attacks'][0]['attack']['key']; print(A, [x['action']['key'] for x in o['standardActions']])
r = t.hit('Brasa', 'Goblin', A, 15, 20, who='Brasa'); g = lambda *w: t.show('Goblin', *w); g('MESTRE', 'Brasa', 'Pensa'); print(json.dumps(r, ensure_ascii=False)[:200]); log_(n=1); r = t.hp('Goblin', hitPoints=1); g('MESTRE'); r = t('MESTRE', 'PCombatService/SetCombatantConditions', encounterId=t.e, combatantId=t.id('Goblin'), conditions=['condition:unconscious']); print('conds', err(r)); g('MESTRE', 'Brasa')
say('== 18 important one: death save by the master'); [x for x in t.enc()['combatants']]; sp = next(c['label'] for c in t.enc()['combatants'] if 'spi' in c['label'].lower() or 'spy' in str(c.get('monsterKey'))); t.hp(sp, hitPoints=0); t.show(sp, 'MESTRE', 'Brasa'); save('MESTRE', sp, d20Face=12); print(t.until(sp), t.cur())
say('== 34 heal a fallen goblin'); t.hp(sp, hitPoints=3); t.show(sp, 'MESTRE')
say('== 19 wild shape overflow'); t.until('Folha'); r = t.ck('Folha', 'PCombatService/AssumeWildShape', encounterId=t.e, combatantId=t.id('Folha'), beastKey='monster:wolf'); t.show('Folha', 'MESTRE', 'Folha'); t.put('Ogro', 4, 9)
t.hit('Ogro', 'Folha', O, 18, 25); f = t.cb('Folha'); print({k: f.get(k) for k in ('state', 'hitPointsCurrent', 'hitPointsMax', 'wildShapeBeastKey', 'wildShapeHitPointsCurrent', 'conditions')}); 
say('== 22/23 exhaustion 1..6'); X = 0
for lv in (2, 4, 5, 6):
    r = t('MESTRE', 'PLastingEffectService/SetExhaustion', combatantId=t.id('Brasa'), encounterId=t.e, level=lv, expectedLevel=X, confirmDeath=lv == 6); print(lv, err(r) or 'ok'); X = lv; b = t.cb('Brasa'); print({k: b.get(k) for k in ('state', 'hitPointsCurrent', 'hitPointsMax', 'speedFt', 'exhaustionLevel', 'deathFailures')})
t.show('Brasa', 'Brasa', 'Pensa')
r = t.ck('MESTRE', 'HCharacterService/ReviveCharacter', characterId=C['Brasa']); t.show('Brasa', 'MESTRE')
