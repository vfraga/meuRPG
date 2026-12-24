from fight import *
evidence('A04-own-monster-fight')
f=F('a'); M,J=f.M,f.J; k=f.st['beast']
f.start('Corredor',[dict(creatureKey='monster:ogre',count=1,hidden=False),dict(creatureKey=k,count=1,hidden=False),dict(creatureKey='monster:mage',count=1,hidden=False)],parts=f.st['pcs']+[f.st['npc']])
short(f.e()); L=[c['label'] for c in f.e()['combatants']]; say(L)
O=[l for l in L if l not in('Sálvia','Urze','Breu','Rocha','Pavio')]; f.st['O']=O; save(f.st,'a')
f.begin(O+['Rocha','Sálvia','Urze','Breu','Pavio'])
f.three(0,1)
for l in O:
    o=M('GetTurnOptions',encounterId=M.enc,combatantId=f.id(l)); say(l,json.dumps({k:v for k,v in o.items()},ensure_ascii=False)[:3000])
