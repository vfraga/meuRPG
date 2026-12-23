# mk5.py: Vela at 0 hit points and prone Brasa; Vela's turn
from rig import *
t=Table('Caida'); t.start(1,at={'Goblin':(6,8)}); t.to('Goblin'); t.set('Vela',0); t(t.M,'SetCombatantConditions',combatantId=t.id('Brasa'),conditions={'keys':['condition:prone']}); print([w['kind'] for w in t.wins()]); print(t.end()); print(t.turn()); print(t.c)
