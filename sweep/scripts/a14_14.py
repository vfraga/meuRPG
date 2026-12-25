from fight import *
evidence('A14-hidden-and-secret')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
say('revive Pavio',R(M.t('ReviveCharacter',characterId=f.st['pcs'][4]))); f.vit('Pavio',hitPointsCurrent=30)
say('### S11 secret roll'); say({k:v for k,v in M.t('RollFreeDice',sides=20,count=1,modifier=4,secret=True).items()}); 
for p in (M,J[0]): say(p.name,'free rolls',p.t('ListFreeRolls',_k=False).get('rolls'))
say(R(M.t('RollNpcCheck',monsterKey='monster:goblin',checkKey='skill:insight',rollInApp=True)))
for p in (J[0],J[1]): say(p.name,p.t('GetNpcCheck',_k=False),str(p.t('ListFreeRolls',_k=False))[:200])
say('### S10 hidden from some'); f.end(); f.win(); f.to('Goblin 2'); f.put('Goblin 2',2,12); f.put('Esqueleto',17,2)
pp=[(c['name'],c.get('sheet',{}).get('full',{}).get('passivePerception')) for c in M('ListCharacters',quiet=True)['characters']]; say(pp)
r=M.e('Hide',combatantId=f.id('Goblin 2'),actionKey='action:nimble-escape-hide',roll=dict(rollInApp=True)); say(R(r)); 
if 'ERR' in r: r=M.e('Hide',combatantId=f.id('Goblin 2'),roll=dict(rollInApp=True)); say(R(r))
say(json.dumps({k:v for k,v in r.items() if k!='encounter'},ensure_ascii=False)[:1500])
