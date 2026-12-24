from fight import *
evidence('A04-own-monster-fight-2')
f=F('a'); M,J=f.M,f.J; O=f.st['O']
say('order now',[c['label'] for c in f.e()['combatants']])
def turn(l): 
    ok=f.to(l); say('## turn of',l,ok)
turn('Ogro'); 
o=M('GetTurnOptions',encounterId=M.enc,combatantId=f.id('Ogro')); 
mo=M.e('GetMoveOptions',_k=False,combatantId=f.id('Ogro')); say({k:(v if len(str(v))<500 else str(v)[:900]) for k,v in mo.items()})
turn('Zorvak das Cinzas'); f.put('Zorvak das Cinzas',11,8)
o=M('GetTurnOptions',encounterId=M.enc,combatantId=f.id('Zorvak das Cinzas')); say({k:str(v)[-2500:] for k,v in o.items() if k!='attackTargets'})
a=M.e('RollAttack',attackerId=f.id('Zorvak das Cinzas'),attackKey='creature:zorvak-das-cinzas@mesa#mordida-de-brasa',targetId=f.id('Sálvia'),rollInApp=True); say(a)
turn('Dona Ismália'); f.put('Dona Ismália',9,9)
a=M.e('RollAttack',attackerId=f.id('Dona Ismália'),attackKey='basic:1',targetId=f.id('Sálvia'),rollInApp=True); say(json.dumps(a,ensure_ascii=False)[:1500])
turn('Mago'); 
c=M.e('CastSpell',casterId=f.id('Mago'),spellKey='spell:fireball',slot=dict(level=3),origin=dict(col=10,row=10),targets=[],rollInApp=True); say(json.dumps(c,ensure_ascii=False)[:2500])
f.three(0,1)
