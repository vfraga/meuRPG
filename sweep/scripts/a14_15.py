from fight import *
evidence('A14-hidden-from-some')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
cs=M('GetContestState',quiet=True,encounterId=M.enc); a=[x for x in cs.get('hideAttempts',cs.get('pendingHides',[]))]; say({k:len(v) if isinstance(v,list) else v for k,v in cs.items()})
g=f.id('Goblin 2'); hid=(a or [{}])[0].get('id') or '9149cd2d-f9ff-490a-ad5e-6fb307b25ed6'
r=M.e('ResolveHide',attemptId=hid); say(R(r),json.dumps((r.get('attempt') or {}).get('status')))
def who(l='Goblin 2'): say(l,'read by',[(p.name,(lambda c: c and (c.get('col'),c.get('row'),c.get('hiddenFrom'),c.get('hidden')))(next((c for c in p.en()['combatants'] if c['label']==l),None))) for p in f.ps])
who(); short(f.e()) 
f.end(); f.to('Breu'); say('Breu (does not see it) aims',R(B.e('RollAttack',attackerId=f.id('Breu'),attackKey='spell:eldritch-blast',targetId=g,rollInApp=True)))
f.end(); f.to('Goblin 2'); f.put('Goblin 2',13,12); who(); x=f.att('Goblin 2','basic:1','Breu'); say(json.dumps({k:v for k,v in f.last()[-1].items() if k in('kind','attackRoll','outcome','hidden')},ensure_ascii=False)); e=[z for z in f.last() if z['kind'].endswith('ATTACK')][-1]; say(e.get('attackRoll'),e.get('rollMode') or e.get('mode')); who(); log(B,M.enc,3); log(S,M.enc,3); say(f.cur())
say('undo the attack'); f.undo(); f.undo(); f.undo(); who()
