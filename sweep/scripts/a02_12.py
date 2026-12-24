from fight import *
e=enc(); ENC[0]=e['id']; print([(x['label'],x.get('col'),x.get('row')) for x in e['combatants']], e.get('mode'))
cur=lambda: (lambda e: next(x for x in e['combatants'] if x['id']==e['currentCombatantId']))(enc())
c=cur(); o=E_('art1','GetTurnOptions',combatantId=c['id'])['options']; print(short({k:(v if k!='spells' else '..') for k,v in o.items()},3500))
r=E_('art1','RollAttack',attackerId=c['id'],attackKey='equipment:crossbow-light',targetId=byname(e,'Goblin 1')['id'],idempotencyKey=key(),d20Face=17); print(short(r,1200))
