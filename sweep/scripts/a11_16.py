from at import *
t = open_tab('a11-16-mounts.txt'); C = t.T['ch']; O = 'basic:0'; t.heal_all()
if not any(x['name'] == 'Pingo' for x in pets(t, 'Rocha')): print('horse given', err(t('MESTRE', 'HCharacterService/GiveCreature', characterId=C['Rocha'], monsterKey='monster:riding-horse', name='Pingo')) or 'ok')
t.fight([('ogre', 1)], chars=['Rocha', 'Tina', 'Lia'], inits=dict(Lia=20, Rocha=15, Tina=10)); t.until('Lia'); t.put('Lia', 3, 3); print('horse form', err(t('Lia', 'PPlayService/AssumeWildShape', characterId=C['Lia'], beastKey='monster:riding-horse')) or 'ok')
t.put('Pingo', 3, 10); mt = lambda w, a, b: print(f'{w}: {a} on {b}:', err(t(w, 'PCombatService/MountCombatant', encounterId=t.e, riderId=t.id(a), mountId=t.id(b))) or 'ok')
t.until('Rocha'); t.put('Rocha', 5, 10); mt('Rocha', 'Rocha', 'Pingo'); print({k: v for k, v in t.cb('Rocha').items() if 'ount' in k or 'ide' in k}, [x for x in order(t) if x[0] in ('Rocha', 'Pingo')])
t.until('Tina'); t.put('Tina', 5, 3); mt('Tina', 'Tina', 'Lia'); mt('MESTRE', 'Tina', 'Lia')
r = t('MESTRE', 'PCombatService/SetCombatantMount', encounterId=t.e, combatantId=t.id('Lia'), mountKind='MOUNT_KIND_CONTROLLED'); print('mark Lia as a mount', err(r) or 'ok'); r = t('MESTRE', 'PCombatService/SetCombatantMount', encounterId=t.e, combatantId=t.id('Lia'), mountKind='MOUNT_KIND_INDEPENDENT'); print('independent', err(r) or 'ok'); mt('MESTRE', 'Tina', 'Lia')
say('== the horse carries Rocha and is killed'); t.until('Ogro'); print(order(t)); p = t.cb('Pingo'); t.put('Ogro', p['col'] + 3, p['row']); t.hit('Ogro', 'Pingo', O, 18, 30); print({k: v for k, v in t.cb('Rocha').items() if 'ount' in k or k in ('col', 'row', 'conditions')}, [(w.get('kind'), w.get('reactorLabel')) for w in t.enc().get('reactionWindows', [])]); last(t, 2)
