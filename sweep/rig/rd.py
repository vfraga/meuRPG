# rd.py: Vela holds a dagger attack, the master fires it; open the printed campaign on Vela's phone
from rig import *
t=Table('Preparada'); t.start(1,at={'Goblin':(6,8)}); v=t.P['Vela']
print('ready',t.try_(v,'ReadyAction',combatantId=t.id('Vela'),triggerText='se atacar',kind='READIED_KIND_ATTACK',actionKey='equipment:dagger')[0]); t.to('Goblin'); r=t.cb('Vela')['readied']['id']; print('fire',t.try_(t.M,'FireReadied',readiedId=r)[0]); print(t.c)
