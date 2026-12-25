from tab import *
t = Tab('~/T2.json', 'a12-20b-pit.txt'); T = t.T; C = T['ch']
say('== 31 again: the damage of the pit is applied by the master in the fight')
t.fight([('goblin', 1)], chars=['Vela', 'Folha', 'Brasa', 'Sombra', 'Rocha'], inits=dict(Vela=20, Folha=18, Brasa=4, Sombra=5, Rocha=6)); t.until('Vela'); t.hp('Vela', hitPoints=2)
P = [p for p in t('MESTRE', 'MMapService/ListMapPoints', mapId=T['map']).get('points', []) if p.get('kind') == 'MAP_POINT_KIND_TRAP']; print(len(P), P and P[0].get('trap', {}).get('state'))
r = t('MESTRE', 'PPlayService/FireTrap', mapId=T['map'], pointId=P[0]['id'], targetIds=[C['Vela']]) if P else {}; print('fire', err(r) or 'ok')
D = t('MESTRE', 'PPlayService/ListTrapDamages').get('damages', []); D = [d for d in D if d.get('status') in ('PENDING_DAMAGE_STATUS_ROLLED', 'PENDING_DAMAGE_STATUS_AWAITING_ROLL')]; print([(d['amount'], d['status']) for d in D])
for d in D: q = t('MESTRE', 'PCombatService/ApplyPendingDamage', encounterId=t.e, pendingDamageId=d['id'], amount=8); print('apply', err(q) or 'ok')
t.show('Vela', 'MESTRE', 'Vela', 'Brasa'); print('due', t.cb('Vela').get('deathSaveDue'), t.cur()); r = t('Vela', 'PCombatService/EndTurn', encounterId=t.e, expectedCombatantId=t.id('Vela'), expectedRound=t.enc()['round']); print('Vela ends', err(r) or 'ok', t.cur())
