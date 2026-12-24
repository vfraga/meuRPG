from fight import *
m=makemap(); st['camps'][TAG]['map']=m; mp.save(st)
for i,w in enumerate(('art1','art2','druida','bruxo','maga','tarde')):
    r=M('PlaceMapToken',campaignId=C,mapId=m,characterId=ids[w],xBp=int((3+.5)/20*10000),yBp=int((2+i+.5)/12*10000)); 
    if err(r): print(short(r,200))
e=start(['art1','art2','druida','bruxo','maga'],[('goblin',4),('hobgoblin',1)])
if e:
    print([(x['label'],x['kind'][15:],x.get('col'),x.get('row'),x.get('placed'),x.get('armorClass'),x.get('hitPointsCurrent')) for x in e['combatants']]); init(e)
