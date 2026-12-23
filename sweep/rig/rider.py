from a09 import *
t=go('mordida',n=1,at={'Goblin':(6,12)}); t.to('Musgo'); ok,j=t.tcast('Musgo','conjure-animals',3,summon={'option':1,'creatureKeys':['monster:dire-wolf']*2}); print(ok,j if not ok else ''); L=[c['label'] for c in t.enc()['combatants'] if 'Lobo' in c['label']]; print(L)
for _ in range(9):
    if (t.turn() or '').startswith('Lobo'): break
    t.clear(); t.tend()
w=L[0]; g=t.cb('Goblin'); print(t.mv(w,g['col'],g['row']-1,t.P['Musgo'])); k=t.opt(w,t.P['Musgo'])['options']['attacks'][0]['attack']['key']; r=t.try_(t.P['Musgo'],'RollAttack',attackerId=t.id(w),attackKey=k,targetId=t.id('Goblin'),d20Face=16)
if not r[0]: r=t.try_(t.P['Musgo'],'RollAttack',attackerId=t.id(w),attackKey=k,targetId=t.id('Goblin'),d20Faces=[16,3])
print(r_(r,500)); d=r[1]['pendingDamage']; print(t.try_(t.P['Musgo'],'RollDamage',pendingDamageId=d['id'],rollInApp=True)[0])
for p in (t.M,t.P['Musgo']): print(p.tag,'riders',J(t.enc(p).get('hitRiders'),500))
t.save('A09-26-summoned-wolf.json'); print(t.c)
