from fight import *
evidence('A14-trap-undo')
f=F('b'); M,J=f.M,f.J; R0=J[3]; mp=[m for m in M('ListMaps')['maps']][0]; m1=mp['id']; 
W,H=20,14; bp=lambda c,n: int((c+.5)*10000/n)
t=M.t('CreateMapPoint',mapId=m1,kind='MAP_POINT_KIND_TRAP',name='Tábua podre',description='A tábua cede.',xBp=bp(13,W),yBp=bp(10,H),trap=dict(noticeDc=25,findDc=15,areaSize=2,trigger='TRAP_TRIGGER_ENTER',effect=dict(targets='TRAP_TARGETS_AREA',save=dict(ability='ABILITY_DEXTERITY',dc=30,appliesTo='TRAP_SAVE_APPLIES_CAUGHT',onFail=dict(damage=[dict(dice='2d6',damageTypeKey='damage-type:bludgeoning')]),onPass='TRAP_PASS_OUTCOME_NONE')))); say('trap',R(t))
f.to('Rocha') if f.cur()!='Rocha' else 0; say(f.cur(),f.hp('Rocha'))
r=R0.e('MoveCombatant',combatantId=f.id('Rocha'),col=14,row=9); say('Rocha walks',R(r),{k:v for k,v in r.items() if k in('stoppedEarly','provoked','stopReason')}); f.win()
c=f.c('Rocha'); say('at',c.get('position'),'move left',c.get('movementRemainingFt') or c.get('economy'))
d=M('ListTrapDamages'); L=[x for x in d.get('damages',d.get('trapDamages',[]))]; say(json.dumps(L)[:400])
for x in L: 
    if x.get('status','').endswith(('PENDING','AWAITING_APPLY','ROLLED')) or 1: say('apply',R(M.t('ApplyTrapDamage',trapDamageId=x['id'])))
say(f.hp('Rocha')); 
for i in range(6):
    u=M.e('ListCombatLog',_k=False).get('undoableEventId')
    if not u: say('nothing left'); break
    e=[e for e in f.last() if e.get('undoable')]; say('undo',i,[x['kind'] for x in e][-1:],R(M.e('UndoLastAction',expectedEventId=u)),f.hp('Rocha'),f.c('Rocha').get('position')); 
p=[x for x in M('ListMapPoints',mapId=m1)['points'] if x['name']=='Tábua podre'][0]; say('trap armed again?',{k:v for k,v in p['trap'].items() if k in('state','armed','fired','status')})
for q in (R0,J[1]): say(q.name); log(q,M.enc,3)
