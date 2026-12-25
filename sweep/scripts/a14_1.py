from fight import *
e=enc(); ENC[0]=e['id']; I=lambda n: byname(enc(),n)['id']
for n,f in (('Ferro',19),('Urze',17),('Cinza',13),('Sálvia',10),('Latão',4),('Goblin 1',14),('Goblin 2',14),('Hobgoblin',2)):
    r=E_('mestre','SubmitInitiative',combatantId=I(n),idempotencyKey=key(),d20Face=f); print(n,'ok' if not err(r) else short(r,200))
for n,c_,r_ in (('Ferro',6,5),('Urze',5,7),('Cinza',3,5),('Sálvia',2,7),('Latão',5,3),('Goblin 1',7,5),('Goblin 2',7,6),('Hobgoblin',12,5)):
    r=E_('mestre','MoveCombatant',combatantId=I(n),idempotencyKey=key(),col=c_,row=r_); 
    if err(r): print(n,short(r,200))
r=E_('mestre','SetCombatantHidden',combatantId=I('Hobgoblin'),hidden=True,idempotencyKey=key()); print('hide',short(r,120))
r=M('BeginCombat',campaignId=C,encounterId=ENC[0],idempotencyKey=key()); print('begin',short(r,150))
print([(x['label'],x['initiative'],x.get('hidden'),x.get('col'),x.get('row')) for x in enc()['combatants']])
