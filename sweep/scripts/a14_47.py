from fight import *
evidence('A04-squeeze-screen')
f=F('b'); M,J=f.M,f.J; f.win(); M.e('EndEncounter'); mp=[m for m in M('ListMaps')['maps']]; say([(m['name'],m['id'][:6]) for m in mp])
f.start('Corredor',[dict(creatureKey='monster:ogre',count=1,hidden=False)]); f.begin([],Ogro=(3,3)); say([(c['label'],c.get('col'),c.get('row'),c.get('size'),c.get('squeezing')) for c in f.e()['combatants'] if c['label']=='Ogro'])
