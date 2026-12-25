from fight import *
evidence('A14-trap-undo')
f=F('b'); M,J=f.M,f.J; R0=J[3]; mp=[m for m in M('ListMaps')['maps']][0]; m1=mp['id']; 
W,H=20,14; bp=lambda c,n: int((c+.5)*10000/n)
f.to('Rocha') if f.cur()!='Rocha' else 0; say(f.cur(),f.hp('Rocha'))
r=R0.e('MoveCombatant',combatantId=f.id('Rocha'),col=13,row=10); say('Rocha walks',R(r),{k:v for k,v in r.items() if k in('stoppedEarly','provoked','stopReason')}); f.win()
c=f.c('Rocha'); say('at',(c.get('col'),c.get('row')),'move left',c.get('movementRemainingFt') or c.get('economy'))
d=M('ListTrapDamages'); L=[x for x in d.get('damages',d.get('trapDamages',[]))]; say(json.dumps(L)[:400])
for x in L: 
    if x.get('status','').endswith(('PENDING','AWAITING_APPLY','ROLLED')) or 1: say('apply',R(M.e('ApplyPendingDamage',pendingDamageId=x['id'])))
say(f.hp('Rocha')); 
for i in range(6):
    u=M.e('ListCombatLog',_k=False).get('undoableEventId')
    if not u: say('nothing left'); break
    e=[e for e in f.last() if e.get('undoable')]; say('undo',i,[x['kind'] for x in e][-1:],R(M.e('UndoLastAction',expectedEventId=u)),f.hp('Rocha'),(f.c('Rocha').get('col'),f.c('Rocha').get('row'))); 
for q in (R0,J[1]): say(q.name); log(q,M.enc,3)
