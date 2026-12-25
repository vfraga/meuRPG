from at import *
t = open_tab('a11-25-chain3.txt'); C = t.T['ch']; W = 'monster:wolf#bite'; say('=== Tina really at 0')
t.until('Ogro'); t.hit('Ogro', 'Tina', 'basic:0', 18, 20); print({k: v for k, v in t.cb('Tina').items() if k in ('hitPointsCurrent', 'state')}); t.until('Tina'); print('cur', t.cur())
o = t('Tina', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Lata'))['options']; print([(a['attack']['key'], a.get('enabled'), a.get('reason')) for a in o['attacks']]); r = t('Tina', 'PCombatService/RollAttack', _q=True, encounterId=t.e, attackerId=t.id('Lata'), targetId=t.id('Ogro'), attackKey=W, d20Face=15); print('Lata bites for a fallen Tina:', err(r) or 'ok', str(r)[:200] if err(r) else ''); print('the master orders it', str(t('MESTRE', 'PCombatService/RollAttack', _q=True, encounterId=t.e, attackerId=t.id('Lata'), targetId=t.id('Ogro'), attackKey=W, d20Face=15))[:200])
print('heal Tina by 5 and order', end=' ')
