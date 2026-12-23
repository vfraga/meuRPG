from a09 import *
t=go('castigo',[MK('ogre'),MK('mage')],at={}); t(t.M,'MoveCombatant',combatantId=t.id('Ogro'),col=6,row=10); t(t.M,'MoveCombatant',combatantId=t.id('Mago'),col=10,row=9)
t.to('Ogro'); r=t.atk('Ogro','basic:0','Brasa',15,t.M); d=r['pendingDamage']; [t.ans(w) for w in t.wins()]; t.try_(t.M,'RollDamage',pendingDamageId=d['id'],rollInApp=True); t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d['id']); print(t.c)
