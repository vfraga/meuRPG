from fight import *
evidence('A04-corridor-fight')
f=F('a'); M,J=f.M,f.J
eid=M("GetEncounter",quiet=True).get("encounter",{}).get("id")
if not eid: raise SystemExit("none")
f.st['enc']=eid; save(f.st,'a'); 
for p in f.ps: p.enc=eid
f.begin([]); f.three(0,1)
f.to('Ogro'); f.put('Ogro',10,4) 
mo=M.e('GetMoveOptions',_k=False,combatantId=f.id('Ogro')); say('ogre at the door: squares in the gap and beyond',[ (x.get('col'),x.get('row',0),{k:v for k,v in x.items() if k not in('col','row')}) for x in mo.get('reachable',[])+mo.get('refused',[]) if x.get('row',0) in(5,6,7) and 9<=x.get('col',0)<=11])
r=M.e('MoveCombatant',combatantId=f.id('Ogro'),col=10,row=6); say('ogre into the 1-wide gap',R(r))
c=f.c('Ogro'); say({k:v for k,v in c.items() if k not in('id',)})
say('J1 reads',[ (x['label'],x.get('col'),x.get('row')) for x in J[0].en()['combatants']])
a=J[3].e('GetTurnOptions',_k=False,combatantId=f.id('Rocha')); 
at=M.e('RollAttack',attackerId=f.id('Ogro'),attackKey='basic:0',targetId=f.id('Sálvia'),rollInApp=True); say('squeezed ogre attacks',R(at)); say(json.dumps({k:v for k,v in f.last()[-1].items()},ensure_ascii=False)[:900])
log(M,eid,6)
