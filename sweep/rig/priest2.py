from a09 import *
t=go('sacerdote2',[MK('priest')]); t(t.M,'MoveCombatant',combatantId=t.id('Sacerdote'),col=10,row=8); t.to('Sacerdote'); t.save('A09-02-priest-options.json') if 0 else None
print(t.c)
