# the table screen in a fight: Vela's own map token, then her walk in the combat
from a09 import *
from pk import T0
t=T0(open('/tmp/o/last.c').read().strip()); t.map=t.enc().get('mapId')
print(r_(t.M.try_('PlaceMapToken',campaignId=t.c,mapId=t.map,characterId=t.ch['Vela'],xBp=2300,yBp=4700),300))
print('walk',r_(t.try_(t.P['Vela'],'MoveCombatant',combatantId=t.id('Vela'),col=10,row=5),200)); print([(c['label'],c.get('position')) for c in t.enc()['combatants']])
T=t.M.try_('GetTableScreen',campaignId=t.c)[1]['stage']['combat']; print('table screen tokens',J(T['map']['map'].get('tokens'),700)); print('log',T['log'])
t.save('A14-21-table-screen-during-the-walk.json')
