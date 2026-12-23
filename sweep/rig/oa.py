from rig import *
t=Table('Oportunidade'); t.start(1,at={'Goblin':(6,8)}); t.to('Goblin'); print('move',t.mv('Goblin',11,8)); print(t.c)
