from fight import *
e=enc(); ENC[0]=e['id']
pos={'Goblin 1':(4,2),'Goblin 2':(4,3),'Goblin 3':(8,5),'Goblin 4':(8,6),'Hobgoblin':(9,4)}
for n,(a,b) in pos.items():
    r=E_('mestre','MoveCombatant',combatantId=byname(e,n)['id'],idempotencyKey=key(),col=a,row=b,place=True)
    if err(r): print(n,short(r,200))
who={'Ferro':'art1','Latão':'art2','Urze':'druida','Cinza':'bruxo','Sálvia':'maga'}
def end():
    e=enc(); c=e['currentCombatantId']; x=next(x for x in e['combatants'] if x['id']==c); r=E_('mestre','EndTurn',idempotencyKey=key(),expectedCombatantId=c); 
    if err(r): print('end',x['label'],short(r,300))
    return x['label']
for _ in range(5):
    print('ended',end()); 
e=enc(); cur=next(x for x in e['combatants'] if x['id']==e['currentCombatantId']); print('turn of',cur['label'])
o=E_('art1','GetTurnOptions',combatantId=cur['id']); print(list(o.keys())); print(short(o.get('attacks'),1500)); print('spells',[ (s.get('namePt'),s.get('disabledReason')) for s in o.get('spells',[])])
r=E_('art1','RollAttack',attackerId=cur['id'],attackKey='equipment:mace',targetId=byname(e,'Goblin 1')['id'],idempotencyKey=key(),d20Face=17); print(short(r,900))
