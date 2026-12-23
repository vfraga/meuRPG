from a09 import *
t=go('mago',[MK('mage')]); t(t.M,'MoveCombatant',combatantId=t.id('Mago'),col=12,row=9); t.to('Mago'); print([ (s.get('spell',s)).get('key') for s in t.opt('Mago',t.M)['options'].get('spells',[])].__len__()); print(t.c)
