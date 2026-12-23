from a09 import *
t=go('raio-desfeito',n=1,at={'Goblin':(6,12)}); t.to('Musgo'); t.tcast('Musgo','moonbeam',2,origin={'col':15,'row':4}); t.set('Musgo',3); t.nxt('Goblin'); t.atk('Goblin',nk(t,'Goblin'),'Musgo',17,t.M); d=pds(t)[0]['id']; t.try_(t.M,'RollDamage',pendingDamageId=d,typedSum=6); t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d); print('zones',len(t.enc().get('zones',[])))
print(t.c)
