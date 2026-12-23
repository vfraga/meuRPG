from rig import *
t=Table('Rastejar'); t.start(1); t(t.M,'SetCombatantConditions',combatantId=t.id('Vela'),conditions={'keys':['condition:prone']}); print('20 ft',t.mv('Vela',5,4)); print(t.cb('Vela').get('turn') or brief(t.cb('Vela'))); print('10 more',t.mv('Vela',5,2)); print(brief(t.cb('Vela'))); t.logs(2); t.save('A07-25-crawl.json')
