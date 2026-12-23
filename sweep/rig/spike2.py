from a09 import *
t=go('12c',n=2,at={'Goblin 1':(9,8),'Goblin 2':(14,8)}); t.to('Musgo'); t.tcast('Musgo','spike-growth',2,origin={'col':12,'row':8}); t.to('Goblin 1'); t.mv('Goblin 1',12,8)
print('end without discard',r_(t.tend(),300)); print('musgo pend',J(pds(t,t.M,'Musgo'),300)); t.to('Musgo'); print('musgo pend',J(pds(t,t.M,'Musgo'),300)); 
for d in pds(t,t.M,'Musgo'): print(r_(t.try_(t.P['Musgo'],'RollDamage',pendingDamageId=d['id'],rollInApp=True),300))
look(t,'Goblin 1',who=('M',)); t.logs(4,('M','Vela')); t.save('A09-12.json')
