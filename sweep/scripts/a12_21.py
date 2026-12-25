exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('T2.json','T1.json').replace('a12-1-fall','a12-29-gaps').replace('t.put(\'Ogro\', 4, 4)', ''))
c = t.cb('Pensa'); print('Pensa at', c.get('col'), c.get('row')); 
say('== 29 the blow is undone in the same turn'); t.cast('Pensa', 'fly', ['Pensa'], 3); t.hp('Pensa', hitPoints=6); t.until('Ogro')
for co, ro in ((c['col'] + 1, c['row']), (c['col'], c['row'] + 1), (c['col'], c['row'] - 2), (c['col'] - 2, c['row']), (c['col'] + 1, c['row'] - 1)):
    r = t('MESTRE', 'PCombatService/MoveCombatant', encounterId=t.e, combatantId=t.id('Ogro'), col=co, row=ro, forced=True); print(co, ro, err(r) or 'ok')
    if not err(r): break
t.hit('Ogro', 'Pensa', O, 15, 9); t.show('Pensa', *M); t.undo(); t.show('Pensa', 'MESTRE'); t.undo(); t.undo(); t.show('Pensa', *M)
say('== 7 a hit from 1.5 m on the fallen'); t.hp('Pensa', hitPoints=0); t.end(); t.until('Pensa'); print('player ends without the save:', err(t.end('Pensa'))); print('master ends without the save:', err(t.end())); save('Pensa', 'Pensa', d20Face=12); t.hit('Ogro', 'Pensa', O, 15, 5); t.show('Pensa', *M)
