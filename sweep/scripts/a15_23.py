from fight import *
e=start(['art1','maga'],[('goblin',2)],name='Besta'); 
if e: init(e)
def cur(): 
    e=enc(); return next(x for x in e['combatants'] if x['id']==e['currentCombatantId'])
for _ in range(6):
    c=cur()
    if c['label']=='Ferro': break
    E_('mestre','EndTurn',idempotencyKey=key(),expectedCombatantId=c['id'],discardPendingDamage=True)
g=byname(enc(),'Goblin 1')
for n in (1,2):
    o=E_('art1','GetTurnOptions',combatantId=c['id'])['options']; print(n,o['economy'].get('attacksLeft'),[(a['enabled'],a.get('reason')) for a in o['attacks'] if a['attack']['key']=='equipment:crossbow-light'])
    r=E_('art1','RollAttack',attackerId=c['id'],attackKey='equipment:crossbow-light',targetId=g['id'],idempotencyKey=key(),d20Face=3); print(short(r,120) if err(r) else 'accepted',G('art1','art1')['sheet']['full']['ammunition'])
    if n==1: input() if 0 else None
