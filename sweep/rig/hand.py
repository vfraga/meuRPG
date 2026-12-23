# one table for the master's hand on the screens
from a09 import *
t=go('mao',[MK('assassin',1,'Guarda')],n=2,at={'Goblin 1':(6,9),'Goblin 2':(9,12)}); t(t.M,'SetCombatantHidden',combatantId=t.id('Guarda'),hidden=True); t(t.M,'MoveCombatant',combatantId=t.id('Guarda'),col=12,row=9); t.to('Guarda'); print(t.c)
