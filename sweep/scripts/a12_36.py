exec(open('a12_34.py').read().split("t.heal_all(); t.fight(")[0].replace('a12-34-own-class-b', 'a12-37-own-class-e'))
t.e = t.enc()['id']; t.until('Tina') if t.cur() != 'Tina' else None
say('== owner at 0: can the owner or the master act with the companion?'); t.put('Ogro', 2, 5)
for who in ('Tina', 'MESTRE'):
    o = t(who, 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Lobo')); print(who, err(o) or json.dumps(o, ensure_ascii=False)[:900])
    a = re.search(r'"key": "((?:basic|action|attack|weapon|creature)[^"]*)"', json.dumps(o)); k = a and a[1]
    r = t(who, 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Lobo'), targetId=t.id('Ogro'), attackKey=k or 'basic:0', d20Face=12); print('  attack', k, err(r) or 'ok')
    print('  move', err(t(who, 'PCombatService/MoveCombatant', encounterId=t.e, combatantId=t.id('Lobo'), col=2, row=7)) or 'ok')
say('== the companion at 0, healed by the feature'); r = t('MESTRE', 'PCombatService/RollDeathSave', encounterId=t.e, combatantId=t.id('Tina'), d20Face=20); t.hp('Tina', hitPoints=20)
t.hp('Lobo', hitPoints=0); t.show('Lobo', *W); r = t('Tina', 'PFeatureService/UseFeature', encounterId=t.e, combatantId=t.id('Tina'), actionKey=PRE + 'remendo-rapido@mesa', targetIds=[t.id('Lobo') or 'x']); print('remendo on Lobo', err(r) or 'ok'); print([(c['label'], c.get('state'), c.get('hitPointsCurrent')) for c in t.enc()['combatants']])
