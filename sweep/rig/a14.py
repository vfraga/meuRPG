import time
# a14.py: the master's hand, by the public API. Snapshots before each step are compared after each undo.
from a09 import *
SKIP={'revision','undoableEventId','updatedAt','startedAt'}
def cl(o):
    if isinstance(o,dict): return {k:cl(v) for k,v in o.items() if k not in SKIP}
    return [cl(x) for x in o] if isinstance(o,list) else o
def snap(t):
    s={k:cl(t.enc(p)) for k,p in (('M',t.M),*t.P.items())}
    for k,p in t.P.items(): s['v'+k]=cl({a:b for a,b in p.try_('GetCharacter',campaignId=t.c,characterId=t.ch[k])[1].items()})
    return s
def diff(a,b,path=''):
    if type(a)!=type(b): return [(path,str(a)[:60],str(b)[:60])]
    if isinstance(a,dict): return [x for k in sorted(set(a)|set(b)) for x in diff(a.get(k),b.get(k),path+'/'+k)]
    if isinstance(a,list):
        if len(a)!=len(b): return [(path,len(a),len(b))]
        return [x for i,(p,q) in enumerate(zip(a,b)) for x in diff(p,q,f'{path}[{i}]')]
    return [] if a==b else [(path,str(a)[:60],str(b)[:60])]
class Hist:
    def __init__(s,t): s.t=t; s.h=[]
    def __call__(s,l,f): s.h.append((l,snap(s.t),s.t.log().get('undoableEventId'))); r=f(); print('do',l,r_(r,140) if isinstance(r,tuple) else 'done'); return r
    def back(s,n=12):
        for _ in range(n):
            u=s.t.log().get('undoableEventId'); ok,j=s.t.undo()
            if not ok: print('UNDO stops:',(j.get('code'),j.get('message'))); break
            now=snap(s.t); near=[(len(diff(b,now)),l) for l,b,_ in s.h]; m=min(near) if near else None; best=next((b for l,b,_ in s.h if m and l==m[1]),None)
            print('UNDO -> as before',m and m[1],'| differences',m and m[0],(diff(best,now)[:5] if m and m[0] else ''))
def s01():
    'wrong goblin'
    t=go('14-1',n=2); H=Hist(t); t.to('Brasa'); H('attack',lambda:t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id('Goblin 2'),d20Face=15)); d=pds(t)[0]['id']; H('damage',lambda:t.try_(t.P['Brasa'],'RollDamage',pendingDamageId=d,typedSum=8)); H.back(); t.logs(5,('Vela',)); print('again',r_(t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id('Goblin 1'),d20Face=15),80)); print(t.cb('Goblin 1').get('hitPointsCurrent'),t.cb('Goblin 2').get('hitPointsCurrent'))
def s02():
    'hit points set right two turns later'
    t=go('14-2',n=1); t.nxt('Musgo'); print(r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=t.id('Vela'),hitPoints=22),100)); t.nxt('Brasa'); print(r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=t.id('Vela'),hitPoints=32),100)); t.logs(5,('M','Vela','Brasa')); print('over the top',r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=t.id('Vela'),hitPoints=99),200),t.hp('Vela')); print('heal 50',r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=t.id('Vela'),heal=50),200),t.hp('Vela')); print('temp 5',r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=t.id('Vela'),hitPointsTemporary=5),200)); print('temp 3',r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=t.id('Vela'),hitPointsTemporary=3),200)); print({k:v for k,v in t.cb('Vela').items() if 'hitP' in k})
def s03():
    'three steps back past the end of a turn'
    t=go('14-3',n=2); H=Hist(t); t.to('Vela'); H('vela move',lambda:t.mv('Vela',8,8,t.P['Vela'])); H('web',lambda:t.tcast('Vela','web',2,origin={'col':14,'row':4})); H('end vela',lambda:t.tend(t.P['Vela'])); H('brasa move',lambda:t.mv('Brasa',7,11,t.P['Brasa'])); H('end brasa',lambda:t.tend(t.P['Brasa'])); H.back()
def s04():
    'undo of a fireball that dropped a player and broke concentration'
    t=go('14-4',n=1,at={'Goblin':(6,10)}); t.to('Musgo'); t.tcast('Musgo','moonbeam',2,origin={'col':15,'row':4}); t.set('Musgo',5); t.nxt('Vela'); H=Hist(t); H('fireball',lambda:t.tcast('Vela','fireball',3,origin={'col':5,'row':11}))
    P=[d['id'] for d in pds(t)]; H('roll',lambda:t.try_(t.P['Vela'],'RollDamage',pendingDamageId=P[0],typedSum=30))
    for d in [d['id'] for d in pds(t)]: H('apply '+d[:3],lambda:t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d))
    print([(c['label'],c.get('hitPointsCurrent')) for c in t.enc()['combatants']],'zones',len(t.enc().get('zones',[]))); wins(t); H.back(); print([(c['label'],c.get('hitPointsCurrent')) for c in t.enc()['combatants']],'zones',len(t.enc().get('zones',[])))
def s05():
    'undo while shield is asked'
    t=go('14-5',n=1,at={'Goblin':(6,8)}); t.to('Goblin'); H=Hist(t); H('attack',lambda:t.try_(t.M,'RollAttack',attackerId=t.id('Goblin'),attackKey=nk(t,'Goblin'),targetId=t.id('Vela'),d20Face=11)); w=t.wins()[0]; H.back(1); print('late answer',r_(t.ans(w,True,t.P['Vela'],slot={'level':1}),200)); wins(t); print(t.vit('Vela') if 0 else J(t.vitals('Vela'),200))
    r=t.try_(t.M,'RollAttack',attackerId=t.id('Goblin'),attackKey=nk(t,'Goblin'),targetId=t.id('Vela'),d20Face=11); w=t.wins()[0]; print('both at once',[r_(x,160) for x in both(lambda:t.undo(),lambda:t.ans(w,True,t.P['Vela'],slot={'level':1}))]); wins(t); print(J(t.vitals('Vela'),300)); t.logs(3,('Vela',))
def s07():
    'undo tapped twice'
    t=go('14-7',n=2); t.to('Brasa'); t.mv('Brasa',7,11,t.P['Brasa']); t.mv('Brasa',8,11,t.P['Brasa']); u=t.log()['undoableEventId']; print([r_(x,160) for x in both(*[lambda:t.try_(t.M,'UndoLastAction',expectedEventId=u)]*3)]); print(t.cb('Brasa')['col'])
def s04b():
    'who can be undone: damages applied to two characters, no concentration'
    t=go('14-4b',n=1,at={'Goblin':(18,3)}); t.to('Vela'); H=Hist(t); H('fireball',lambda:t.tcast('Vela','fireball',3,origin={'col':5,'row':12})); P=[d['id'] for d in pds(t)]; H('roll',lambda:t.try_(t.P['Vela'],'RollDamage',pendingDamageId=P[0],typedSum=20))
    for d in [d['id'] for d in pds(t)]: H('apply '+d[:3],lambda:t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d))
    H.back()
def s04c():
    'a beam ended by a hit to 0, then the undo of the hit: is the beam back?'
    t=go('14-4c',n=1,at={'Goblin':(6,12)}); t.to('Musgo'); t.tcast('Musgo','moonbeam',2,origin={'col':15,'row':4}); t.set('Musgo',3); t.nxt('Goblin'); H=Hist(t); H('hit',lambda:t.try_(t.M,'RollAttack',attackerId=t.id('Goblin'),attackKey=nk(t,'Goblin'),targetId=t.id('Musgo'),d20Face=17)); d=pds(t)[0]['id']; H('roll',lambda:t.try_(t.M,'RollDamage',pendingDamageId=d,typedSum=6)); H('apply',lambda:t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d))
    print('down: zones',len(t.enc().get('zones',[])),J({k:v for k,v in t.cb('Musgo').items() if 'onc' in k or 'hitPointsC' in k},300)); H.back(3); print('undone: zones',len(t.enc().get('zones',[])),J({k:v for k,v in t.cb('Musgo').items() if 'onc' in k or 'hitPointsC' in k},300)); t.save('A14-04-undo-without-the-beam.json')
    t.nxt('Musgo'); print('move the beam',r_(t.try_(t.P['Musgo'],'MoveSpellZone',zoneId=str(uuid.uuid4()),origin={'col':12,'row':4}),200)); print(t.c)
def s02b():
    'hit points of a character set right by the master'
    t=go('14-2',n=1); A=lambda **k:t.M.try_('AdjustCharacterVitals',campaignId=t.c,characterId=t.ch['Vela'],idempotencyKey=str(uuid.uuid4()),expectedRevision=t.vitals('Vela',t.M).get('revision',0),**k)
    print(r_(A(hitPointsCurrent=22),60)); t.nxt('Brasa'); print(r_(A(hitPointsCurrent=32),60)); t.logs(5,('M','Vela','Brasa')); print('99:',r_(A(hitPointsCurrent=99),200)); print('temp',r_(A(hitPointsTemporary=5),60),r_(A(hitPointsTemporary=3),60),{k:v for k,v in t.cb('Vela').items() if 'hitP' in k}); print('slot back beyond the top',r_(A(spellSlotsUsed=[{'level':1,'used':-1}]),200)); t.to('Vela'); t.tcast('Vela','magic-missile',1,['Goblin']) ; print(J([x for x in t.vitals('Vela')['spellSlots']],200)); print('give back',r_(A(spellSlotsUsed=[{'level':1,'used':0}]),60),J([x for x in t.vitals('Vela')['spellSlots']],200)); t.logs(6,('M','Vela','Brasa')); print('undoable now',t.undo())
def s24():
    'death saves failed twice, then the master corrects hit points'
    t=go('14-24',n=1); t.set('Vela',0); t.to('Vela'); t.nxt('Vela'); t.try_(t.P['Vela'],'RollDeathSave',combatantId=t.id('Vela'),d20Face=5); t.nxt('Vela'); print(r_(t.try_(t.P['Vela'],'RollDeathSave',combatantId=t.id('Vela'),d20Face=5),300)); g=lambda:{k:v for k,v in {**t.vitals('Vela'),**t.cb('Vela')}.items() if 'eath' in k or 'hitPointsC' in k or 'onsc' in k or k=='state'}; print(g(),t.cb('Vela').get('conditions')); t.set('Vela',7); print('7:',g(),t.cb('Vela').get('conditions')); t.set('Vela',0); print('0:',g()); t.logs(6,('Vela',))
def s16():
    'poisoned by hand, on and off; its effect on a roll; many at a time'
    t=go('14-16',n=1,at={'Goblin':(6,10)}); C=lambda w,k:t.try_(t.M,'SetCombatantConditions',combatantId=t.id(w),conditions={'keys':k}); print(r_(C('Brasa',['condition:poisoned']),80)); t.to('Brasa'); print('conditions',t.cb('Brasa',t.P['Brasa']).get('conditions')); a=[x for x in t.opt('Brasa')['attackTargets'] if x['attackKey']=='equipment:dagger']; print(J([y for y in a[0]['targets'] if y['label']=='Goblin'],400)); print(r_(C('Brasa',[]),80)); t.logs(4,('M','Brasa','Vela')); print(t.undo())
def s19():
    'the master moves tokens by hand: no reaction, no movement'
    t=go('14-19',n=1,at={'Goblin':(6,8)}); t.to('Vela'); print('M moves Vela on her turn',t.mv('Vela',12,8,t.M),t.cb('Vela').get('movementLeftFt')); wins(t); [t.try_(t.M,'SkipOpportunity',windowId=w['id']) for w in t.wins()]; t.clear(); print('teleport back',r_(t.try_(t.M,'MoveCombatant',combatantId=t.id('Vela'),col=5,row=8,forced=True),200),t.cb('Vela').get('movementLeftFt')); wins(t); print('goblin out of turn',t.mv('Goblin',12,12,t.M)); wins(t); t.logs(5,('M','Brasa')); print([ (c['label'],c.get('col'),c.get('row')) for c in t.enc(t.P['Musgo'])['combatants']])
def s20():
    'change the order in the middle of a round'
    t=go('14-20',n=2); O=[c['label'] for c in t.enc()['combatants']]; print(O); t.to('Brasa'); N=['Vela','Musgo','Brasa','Goblin 2','Goblin 1']; print(r_(t.try_(t.M,'SetInitiativeOrder',combatantIds=[t.id(x) for x in N]),300)); print([c['label'] for c in t.enc()['combatants']],t.turn()); seq=[]
    for _ in range(6): seq.append((t.enc()['round'],t.turn())); t.end(t.M)
    print(seq); t.logs(8,('Vela',)); print('initiative again',r_(t.try_(t.M,'SubmitInitiative',combatantId=t.id('Musgo'),d20Face=20),200))
def s26():
    'a monster removed by mistake; one killed by mistake'
    t=go('14-26',n=2); t(t.M,'SetCombatantConditions',combatantId=t.id('Goblin 1'),conditions={'keys':['condition:poisoned']}); t.set('Goblin 1',12); print(r_(t.try_(t.M,'RemoveCombatant',combatantId=t.id('Goblin 1')),60)); print('undo',t.undo()); print([(c['label'],c.get('hitPointsCurrent'),c.get('conditions')) for c in t.enc()['combatants']]); g=t.id('Goblin 2'); print(r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=g,damage=50),60),t.cb('Goblin 2').get('state')); print('heal',r_(t.try_(t.M,'AdjustCombatantHitPoints',combatantId=g,hitPoints=30),60),t.cb('Goblin 2').get('state')); print('or undo',t.undo()); t.logs(5,('M','Vela'))
def s03b():
    'a turn passed by mistake: is there any way to give it back?'
    t=go('14-3b',n=1); t.to('Vela'); print('end',r_(t.tend(t.P['Vela']),30)); print('undo',t.undo()); print('act for her out of turn',r_(t.try_(t.M,'RollAttack',attackerId=t.id('Vela'),attackKey='spell:fire-bolt',targetId=t.id('Goblin'),d20Face=15),200)); print('cast',r_(t.tcast('Vela','magic-missile',1,['Goblin'],p=t.M),200)); t.save('A14-03-turn-passed-by-mistake.json')
def s20c(): s20(); keep('A14-20-initiative-cannot-be-corrected.json')
def s26c(): s26(); keep('A14-26-removed-monster.json')
def keep(n):
    import rig
    (ROOT/'sweep/evidence'/n).write_text(json.dumps(rig.TRACE,ensure_ascii=False,indent=1))
def lines(t,p=None):
    L=t.log(p) if p else t.log()
    return [x for r in L['rounds'] for x in r.get('entries',[])]
def s08():
    'every kind of act the master does for a player: does its line say so?'
    t=go('14-8',n=2); seen=set()
    def last(tag):
        time.sleep(1.2); L=lines(t,t.P['Vela'])
        for x in L:
            if x['id'] in seen: continue
            seen.add(x['id']); print(f'{tag:22}',x['kind'][16:],[f'{k}={v}' for k,v in x.items() if k not in('id','kind','at','round','actorId','targetId','damage')][:12])
    last('start'); t.to('Vela'); t.tcast('Vela','magic-missile',1,['Goblin 1'],p=t.M); last('spell')
    for x in pds(t): t.try_(t.M,'RollDamage',pendingDamageId=x['id'],typedSum=9); t.try_(t.M,'ApplyPendingDamage',pendingDamageId=x['id'])
    t.nxt('Vela'); print(r_(t.try_(t.M,'RollAttack',attackerId=t.id('Vela'),attackKey='spell:fire-bolt',targetId=t.id('Goblin 1'),d20Face=2),60)); last('attack')
    print('move',r_(t.try_(t.M,'MoveCombatant',combatantId=t.id('Vela'),col=t.pos('Vela')[0]+1 if hasattr(t,'pos') else 6,row=4),160)); last('move')
    print(r_(t.tend(t.M),60)); last('end of turn')
    t.to('Goblin 1'); t.atk('Goblin 1',nk(t,'Goblin 1'),'Vela',11,t.M); d=pds(t)[0]['id']; print('shield',r_(t.try_(t.M,'UseReaction',pendingDamageId=d,spellKey='spell:shield',slot={'level':1}),200)); last('shield')
    t.vit('Vela',hitPointsCurrent=0); t.nxt('Vela'); print('death',r_(t.try_(t.M,'RollDeathSave',combatantId=t.id('Vela'),d20Face=12),160)); last('death save'); t.save('A14-08-which-lines-say-by-the-master.json')
def s18():
    'the master takes 10 HP by hand from a concentrating druid (a falling stone); then undo, go on, and look for a redo'
    t=go('14-18',n=1,at={'Goblin':(6,12)}); t.to('Musgo'); t.tcast('Musgo','moonbeam',2,origin={'col':15,'row':4}); t.vit('Musgo',hitPointsCurrent=28); time.sleep(.5); print('windows',[(w['kind'],w.get('reactorLabel')) for w in t.wins()]); t.show('Musgo')
    t.vit('Musgo',hitPointsCurrent=0); time.sleep(.5); t.show('Musgo'); t.vit('Musgo',hitPointsCurrent=20); time.sleep(.5); t.show('Musgo'); t.save('A14-18-damage-by-hand-on-a-concentrating-druid.json')
def s06():
    t=go('14-6',n=1); t.to('Vela'); t.atk('Vela','spell:fire-bolt','Goblin',15,t.P['Vela']); d=pds(t)[0]['id']; t.try_(t.P['Vela'],'RollDamage',pendingDamageId=d,typedSum=9); t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d); t.show('Goblin','Vela')
    print([t.undo()[0] for _ in range(3)]); t.show('Goblin','Vela'); a=t.atk('Vela','spell:fire-bolt','Goblin',15,t.P['Vela']); d=pds(t)[0]['id']; print(r_(t.try_(t.P['Vela'],'RollDamage',pendingDamageId=d,typedSum=9),60)); t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d); t.show('Goblin','Vela')
if __name__=='__main__': run(globals())
