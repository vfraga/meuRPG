from fight import *
evidence('A14-hidden-attacker')
f=F('b'); M,J=f.M,f.J
f.put('Esqueleto',14,11)
for i in range(12):
    x=M.e('RollAttack',attackerId=f.id('Esqueleto'),attackKey='basic:0',targetId=f.id('Breu'),rollInApp=True)
    if 'ERR' in x: say(json.dumps(x)[:300]); break
    r=x.get('attack',x); say('dice',json.dumps({k:v for k,v in x.items() if k not in('encounter','pendingDamage')})[:260]); f.win()
    pd=x.get('pendingDamage')
    if pd: M.e('RollDamage',pendingDamageId=pd['id'],rollInApp=True); say(R(M.e('ApplyPendingDamage',pendingDamageId=pd['id']))); break
    f.undo()
say(f.hp('Breu'))
for p in (M,J[2],J[1]): say(p.name,'order',[c['label'] for c in p.e('GetEncounter',_k=False)['encounter']['combatants']]); log(p,M.enc,2)
