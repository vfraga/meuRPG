from fight import *
evidence('A14-hide-then-attack-2')
ROLL={'d20Faces':{'faces':[8]}}
f=F('b'); M,J=f.M,f.J
f.end(); f.win(); f.to('Goblin'); say(f.cur())
f.put('Goblin',3,2)
r=M.e('Hide',combatantId=f.id('Goblin'),roll=ROLL); say('hide',R(r)); cs=M('GetContestState',quiet=True,encounterId=M.enc); k=[x for x in cs if 'ide' in x]; hid=(r.get('attempt') or cs[k[0]][-1])['id']
r=M.e('ResolveHide',attemptId=hid); a=r.get('attempt') or {}; say(json.dumps(a)[:900])
n=f.cur()
for i in range(8):
    f.end(); f.win()
    if f.cur()=='Goblin': break
say('next round',f.cur())
nm={c['id']:c['label'] for c in f.e()['combatants']}
x=M.e('RollAttack',attackerId=f.id('Goblin'),attackKey='basic:1',targetId=f.id('Breu'),rollInApp=True); r=x.get('roll') or x; say(json.dumps({k:v for k,v in r.items() if k in('d20','outcome','rollMode','mode','suggestedMode','modeReasons','suggestedModeReasons','circumstances','ERR','msg','details')},ensure_ascii=False)[:900],list(r))
