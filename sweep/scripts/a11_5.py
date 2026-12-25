from at import *
t = open_tab('a11-5-held-spell.txt'); C = t.T['ch']; O = 'basic:0'; t.heal_all(); t('MESTRE', 'PPlayService/LeaveWildShape', _q=True, characterId=C['Folha'])
print('rest', err(t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e)), err(t('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG')))
t.fight([('ogre', 1)], chars=['Folha', 'Lia', 'Rocha'], inits=dict(Folha=20, Lia=15, Rocha=12)); t.put('Ogro', 8, 6); t.put('Folha', 5, 6); t.until('Folha')
say('== 6 Moonbeam, then the bear'); r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:moonbeam', slot=dict(level=2), rollInApp=True, origin=dict(col=12, row=3)); print('moonbeam', err(r) or 'ok'); Z = [(k, v) for k, v in t.enc().items() if 'one' in k and isinstance(v, list) and v]; print(json.dumps(Z, ensure_ascii=False)[:500])
t.end(); t.until('Folha'); print('bear', err(t('Folha', 'PPlayService/AssumeWildShape', characterId=C['Folha'], beastKey='monster:black-bear')) or 'ok'); shape(t, 'Folha', 'MESTRE', 'Folha')
t.end(); t.until('Folha'); z = Z[0][1][0]; r = t('Folha', 'PCombatService/MoveSpellZone', encounterId=t.e, zoneId=z['id'], col=9, row=5, origin=dict(col=9, row=5)); print('move the beam as a bear', err(r) or 'ok')
if err(r) and 'unknown' in str(r): 
    r = t('Folha', 'PLastingEffectService/MoveSpellZone', encounterId=t.e, zoneId=z['id'], origin=dict(col=9, row=5)); print('  again', err(r) or 'ok')
say('== 3 the same attack twice'); t.end(); t.until('Folha'); t.put('Folha', 7, 6)
for a in ('bite', 'bite'): 
    r = t('Folha', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Folha'), targetId=t.id('Ogro'), attackKey='monster:black-bear#' + a, d20Face=12); print(a, err(r) or r['roll']['outcome']); p = r.get('pendingDamage')
    if p: t('Folha', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True)
say('== 5 healing goes to the beast'); t.hit('Ogro', 'Folha', O, 18, 9); e = t.enc(); print({k: str(v)[:300] for k, v in e.items() if 'oncentr' in k}); t.conc(20); shape(t, 'Folha', 'MESTRE')
t.end(); print('cur', t.cur()); t.until('Lia'); r = t('Lia', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Lia'), spellKey='spell:cure-wounds', slot=dict(level=1), targets=[dict(combatantId=t.id('Folha'))], rollInApp=True); print('cure', err(r) or 'ok')
for p in r.get('cast', {}).get('pendingDamages', []): t('Lia', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True)
if err(r): t.put('Lia', 7, 5); r = t('Lia', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Lia'), spellKey='spell:cure-wounds', slot=dict(level=1), targets=[dict(combatantId=t.id('Folha'))], rollInApp=True); print('cure', err(r) or 'ok'); [t('Lia', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True) for p in r.get('cast', {}).get('pendingDamages', [])]
shape(t, 'Folha', 'MESTRE')
say('== 4 the blow beyond, concentration failed'); t.end(); t.until('Ogro'); t.hit('Ogro', 'Folha', O, 18, 40); e = t.enc(); print({k: str(v)[:400] for k, v in e.items() if 'oncentr' in k}); shape(t, 'Folha', 'MESTRE', 'Folha', 'Rocha'); t.conc(1); shape(t, 'Folha', 'MESTRE'); print('zones left', [len(v) for k, v in t.enc().items() if 'one' in k and isinstance(v, list)]); last(t, 2)
t.undo(); shape(t, 'Folha', 'MESTRE')
