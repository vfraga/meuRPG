from a09 import *
t=go('sacerdote',[MK('priest'),MK('cult-fanatic'),MK('druid')]); L=[c['label'] for c in t.enc()['combatants'] if c['label'] not in t.ch]; print(L); [t(t.M,'MoveCombatant',combatantId=t.id(x),col=10,row=7+2*i) for i,x in enumerate(L)]
for x in L: o=t.opt(x,t.M)['options']; print(x,[a['attack']['namePt'] for a in o['attacks']],[(s.get('spell',s)).get('key')[6:] for s in o.get('spells',[])])
t.to(L[0]); ok,j=t.tcast(L[0],'sacred-flame',0,['Vela']); print('sacred flame by API',r_((ok,j),300)); t.tend(discardPendingDamage=True) if 0 else None
print(t.c)
