from undodiff import *
import sys
part=sys.argv[1]; evidence('A14-undo-react-'+part); f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
f.win()
def ans(p,kind,**kw):
    r={}
    for w in f.e().get('reactionWindows',[]):
        if kind in w['kind'] and 'OPEN' in w.get('status',''): r=p.e('AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE',rollInApp=True,**kw); say('  use',kind,R(r))
    return r
def dmgs(p=None):
    for e in f.last():
        d=e.get('damage') or {}
        if d.get('status','').endswith('AWAITING_ROLL'): say('  roll',R((p or M).e('RollDamage',pendingDamageId=d['id'],rollInApp=True)),R(M.e('ApplyPendingDamage',pendingDamageId=d['id'])).__str__()[:80])
if part=='oa':
    f.to('Ogro 1'); r=f.c('Rocha'); f.put('Ogro 1',10,6); f.put('Rocha',12,6); f.put('Pavio',9,8)
    def go():
        x=M.e('MoveCombatant',combatantId=f.id('Ogro 1'),col=4,row=2); say('  walk',R(x)); 
        ans(Ro,'OPPORTUNITY'); say('  windows',[(w['kind'][14:],w['reactorLabel'],w.get('status')) for w in f.e().get('reactionWindows',[])]); dmgs(Ro); f.win(); return x
    check(f,'ogre walks away, Rocha strikes',go)
if part=='rebuke':
    f.to('Ogro 2'); f.put('Breu',15,6); f.put('Ogro 2',13,5)
    def hit():
        for i in range(15):
            x=f.att('Ogro 2','basic:0','Breu'); 
            if 'ERR' in x: return x
            if any('REBUKE' in w['kind'] for w in f.e().get('reactionWindows',[])): break
            if 'MISS' in str(x.get('roll')): f.undo(); continue
        ans(B,'REBUKE',slot=dict(level=3,pact=True)); dmgs(B); return x
    check(f,'hit answered with a rebuke',hit)
if part=='moon':
    f.to('Urze'); 
    if f.c('Urze').get('wildShapeBeastKey'): say('out of wolf',R(U.t('LeaveWildShape',characterId=f.st['pcs'][1])))
    say(R(f.cast(U,'Urze','spell:moonbeam',2,origin=dict(col=18,row=2)))); f.end(); f.to('Urze'); z=next((v for v in f.e().values() if isinstance(v,list) and v and isinstance(v[0],dict) and 'spellKey' in v[0]),[]) ; say([k for k,v in f.e().items() if isinstance(v,list)]); say(json.dumps(z)[:300])
    if z: check(f,'moonbeam moved',lambda:U.e('MoveSpellZone',zoneId=z[0]['id'],origin=dict(col=14,row=5)))
if part=='grapple':
    f.to('Rocha'); f.put('Rocha',12,6); f.put('Ogro 2',13,5)
    def g(): x=Ro.e('StartContest',initiatorId=f.id('Rocha'),targetId=f.id('Ogro 2'),purpose='CONTEST_PURPOSE_GRAPPLE',kind='CONTEST_KIND_GRAPPLE',roll=dict(rollInApp=True)); say(R(x)); f.win(); return x
    check(f,'grapple',g)
    check(f,'help',lambda:Ro.e('Help',combatantId=f.id('Rocha'),kind='HELP_KIND_ATTACK',allyId=f.id('Pavio'),targetId=f.id('Ogro 2')))
