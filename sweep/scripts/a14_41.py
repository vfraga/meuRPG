from undodiff import *
import sys
part=sys.argv[1]; evidence('A14-undo-all-'+part)
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
def go(w): f.win(); f.to(w); say('==',f.cur())
def feat(p,w,k,**kw): return lambda: p.e('TakeAction',combatantId=f.id(w),actionKey=k,**({'rollInApp':True} if 'second' in k else {}),**kw)
def act(p,w,k): return lambda: p.e('TakeAction',combatantId=f.id(w),actionKey=k)
def cast(p,w,k,lv=None,t=(),**kw): return lambda: full(p,f.cast(p,w,k,lv,t,dmg=False,**kw))
def full(p,x):
    for d in (x.get('cast') or {}).get('pendingDamages',[]):
        y=p.e('RollDamage',pendingDamageId=d['id'],rollInApp=True); z=M.e('ApplyPendingDamage',pendingDamageId=d['id'])
        if 'ERR' in y: say('  roll',R(y))
        if 'ERR' in z and 'waiting' not in z['msg']: say('  apply',R(z)['msg'])
    f.win(); return x
def mv(p,w,c,r,**kw): return lambda: p.e('MoveCombatant',combatantId=f.id(w),col=c,row=r,**kw)
if part=='rocha':
    go('Rocha'); f.vit('Rocha',hitPointsCurrent=15)
    check(f,'second wind',feat(Ro,'Rocha','feature:second-wind'))
    check(f,'action surge',feat(Ro,'Rocha','feature:action-surge-1-use'))
    check(f,'second wind then surge',lambda:[feat(Ro,'Rocha','feature:second-wind')(),feat(Ro,'Rocha','feature:action-surge-1-use')()])
    check(f,'attack+damage',lambda:f.att('Rocha','equipment:longsword','Ogro 1',who=Ro))
    check(f,'jump',mv(Ro,'Rocha',10,8,jump='JUMP_KIND_LONG'))
    check(f,'walk',mv(Ro,'Rocha',11,8))
    for a in ('standard:dash','standard:disengage','standard:dodge','standard:ready','standard:search'): check(f,a,act(Ro,'Rocha',a))
if part=='pavio':
    f.vit('Rocha',hitPointsCurrent=9); go('Pavio')
    check(f,'turn undead',feat(Pa,'Pavio','feature:channel-divinity-turn-undead'))
    check(f,'bless',cast(Pa,'Pavio','spell:bless',1,('Pavio','Rocha','Urze')))
    check(f,'cure',cast(Pa,'Pavio','spell:cure-wounds',2,('Rocha',)))
    check(f,'healing word',cast(Pa,'Pavio','spell:healing-word',1,('Rocha',)))
    check(f,'guiding bolt',cast(Pa,'Pavio','spell:guiding-bolt',1,('Ogro 1',)))
    check(f,'sacred flame',cast(Pa,'Pavio','spell:sacred-flame',None,('Ogro 1',)))
if part=='urze':
    go('Urze')
    check(f,'wild shape',feat(U,'Urze','feature:wild-shape-cr-1-4-or-below-no-flying-or-swim-speed',choice='monster:wolf'))
    check(f,'moonbeam',cast(U,'Urze','spell:moonbeam',2,origin=dict(col=14,row=5)))
    check(f,'entangle',cast(U,'Urze','spell:entangle',1,origin=dict(col=14,row=5)))
    check(f,'thunderwave',cast(U,'Urze','spell:thunderwave',1,direction=dict(dx=0,dy=-1)))
    check(f,'faerie fire',cast(U,'Urze','spell:faerie-fire',1,('Ogro 2',)))
if part=='std':
    go('Rocha')
    for a in ('standard:dash','standard:disengage','standard:dodge','standard:search'): check(f,a,act(Ro,'Rocha',a))
    check(f,'unarmed + dash by surge',lambda:[feat(Ro,'Rocha','feature:action-surge-1-use')(),act(Ro,'Rocha','standard:dash')(),act(Ro,'Rocha','standard:dodge')()])
if part=='druid':
    go('Urze'); f.vit('Urze',hitPointsCurrent=20)
    check(f,'wild shape',lambda:U.t('AssumeWildShape',characterId=f.st['pcs'][1],beastKey='monster:wolf'))
    f.c('Urze').get('wildShapeBeastKey') or say(R(U.t('AssumeWildShape',characterId=f.st['pcs'][1],beastKey='monster:wolf'))); say(f.hp('Urze'),{k:v for k,v in f.c('Urze').items() if 'orm' in k or 'eas' in k})
    go('Ogro 1'); f.put('Ogro 1',10,8)
    def drop():
        for i in range(15):
            x=f.att('Ogro 1','basic:0','Urze'); 
            if 'ERR' in x or 'MISS' not in str(x.get('roll')): return x
            f.undo()
    check(f,'hit that ends the wolf',drop)
if part=='breu':
    PACT=dict(level=3,pact=True); go('Breu'); f.vit('Sálvia',hitPointsCurrent=32)
    check(f,'blast',cast(B,'Breu','spell:eldritch-blast',None,('Ogro 2',)))
    check(f,'misty',cast(B,'Breu','spell:misty-step',PACT,destination=dict(col=15,row=12)))
    check(f,'hold',cast(B,'Breu','spell:hold-person',PACT,('Rocha',)))
    check(f,'invisible',cast(B,'Breu','spell:invisibility',PACT,('Rocha','Breu')))
    check(f,'fly',cast(B,'Breu','spell:fly',PACT,('Rocha',)))
    check(f,'darkness',cast(B,'Breu','spell:darkness',None,origin=dict(col=14,row=5)))
if part=='salvia':
    go('Sálvia'); f.put('Rocha',12,4)
    check(f,'missile',cast(S,'Sálvia','spell:magic-missile',2,(dict(combatantId=f.id('Ogro 2'),darts=2),dict(combatantId=f.id('Ogro 1'),darts=2))))
    check(f,'fireball on friend',cast(S,'Sálvia','spell:fireball',3,origin=dict(col=13,row=5)))
    check(f,'misty+walk',lambda:[cast(S,'Sálvia','spell:misty-step',2,destination=dict(col=18,row=8))(),mv(S,'Sálvia',17,8)()])
