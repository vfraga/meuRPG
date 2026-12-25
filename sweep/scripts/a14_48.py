from fight import *
evidence('A04-squeeze-screen-2')
f=F('b'); M,J=f.M,f.J; m1=M('ListMaps')['maps'][0]['id']
say('walls',R(M.t('PaintMapCells',_k=False,mapId=m1,layer='MAP_LAYER_WALL',value=1,squares=[dict(col=c,row=4) for c in range(20) if c!=5])))
f.to('Ogro'); say(f.cur()); f.put('Ogro',5,2); say([(c['col'],c['row']) for c in f.e()['combatants'] if c['label']=='Ogro'])
r=M.e('MoveCombatant',combatantId=f.id('Ogro'),col=5,row=4); say(R(r)); f.win(); c=f.c('Ogro'); say({k:v for k,v in c.items() if k in('col','row','squeezing','movementLeftFt','size','squeezed')})
