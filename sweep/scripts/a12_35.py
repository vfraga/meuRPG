exec(open('a12_34.py').read().split("t.heal_all(); t.fight(")[0].replace('a12-34-own-class-b', 'a12-35-own-class-c'))
G = PRE + 'lata-a-companheira@mesa'; t.e = t.enc()['id']
say('== control again: the save of Brasa, with its parts'); t.hp('Brasa', hitPoints=20); t.until('Vela'); t.end(); t.until('Vela')
r = t('Vela', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Vela'), spellKey='spell:sacred-flame', targets=[dict(combatantId=t.id('Brasa'))], rollInApp=True); print('flame', err(r) or 'ok'); last('CAST'); 
for x in t.enc().get('pendingDamages', []): t('MESTRE', 'PCombatService/ApplyPendingDamage', encounterId=t.e, pendingDamageId=x['id'], amount=1)
print('aura on the map or on Tina:', json.dumps([{k: v for k, v in c.items() if 'ffect' in k} for c in t.enc()['combatants']], ensure_ascii=False)[:900])
say('== the companion, with its own resource'); t.until('Tina')
for body in (dict(slot=dict(resource='lata')), dict(slot=dict(resource='lata', level=1)), dict(slot=dict(level=1))):
    r = t('Tina', 'PPlayService/CastSummon', characterId=C['Tina'], spellKey='spell:feature-class-consertador-600ee9--lata-a-companheira@mesa', grantedBy=G, summon=dict(option=0, creatureKeys=['monster:wolf'], names=['Lata']), **body); print('summon', body, err(r) or 'ok')
    if not err(r): break
print([(c['label'], c.get('kind'), c.get('initiative'), c.get('hitPointsCurrent'), c.get('col'), c.get('row')) for c in t.enc()['combatants']])
say('== Tina falls (the hook holds once) and the companion stays'); t.put('Ogro', 4, 7); t.hp('Tina', hitPoints=6); t.end(); t.until('Ogro'); t.hit('Ogro', 'Tina', O, 15, 12); t.show('Tina'); last('ATTACK')
t.end(); t.until('Ogro'); t.hit('Ogro', 'Tina', O, 15, 12); t.show('Tina', *W); print([(c['label'], c.get('state'), c.get('hitPointsCurrent')) for c in t.enc()['combatants']])
say('== the aura of a fallen Tina, and what the companion can do'); t.until('Tina'); r = t('Tina', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Lata')); print('options of Lata', err(r) or json.dumps(r, ensure_ascii=False)[:600])
