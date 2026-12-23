from a09 import *
t=go('12b',n=2,at={'Goblin 1':(9,8),'Goblin 2':(14,8)}); t.to('Musgo'); t.tcast('Musgo','spike-growth',2,origin={'col':12,'row':8}); t.to('Goblin 1'); r=t.try_(t.M,'MoveCombatant',combatantId=t.id('Goblin 1'),col=12,row=8); print(J({k:v for k,v in r[1].items() if k!='encounter'},900))
for l in ('Goblin 1','Musgo'):
    for p in (t.M,t.P['Musgo']): 
        ok,j=p.try_('GetTurnOptions',campaignId=t.c,encounterId=t.e,combatantId=t.id(l)); print(l,p.tag,ok,J(j.get('pendingDamages'),600) if ok else why(j))
print(t.c)
