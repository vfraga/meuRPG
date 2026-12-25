from fight import *
if not M('GetLiveSession',campaignId=C).get('currentMap') : makemap()
print(adj('maga',hitPointsCurrent=0))
e=start(['maga','art1'],[('goblin',1)],name='Corredor'); init(e); print('in the fight',[(x['label'],x.get('hitPointsCurrent'),x['state']) for x in enc()['combatants']])
