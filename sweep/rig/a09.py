# a09.py: spells in a fight, each situation of A09 by the public API
from rig import *
MK=lambda k,n=1,name='':{'creatureKey':'monster:'+k,'count':n,**({'name':name} if name else {})}
def go(name,mon=(),at=None,faces=None,n=0,**k):
    t=Table('A09-'+name); t.start(n,monsters=mon,at=at,faces=faces,**k); return t
def r_(x,n=900):
    ok,j=x; return (ok, J({k:v for k,v in j.items() if k!='encounter'} if ok and isinstance(j,dict) else (why(j) if isinstance(j,dict) else j),n))
def pds(t,p=None,who=None):
    o=t.opt(who or t.turn(),p or t.M); return o.get('pendingDamages',[])
def pend(t): return [(p['id'][:4],p.get('status','')[22:],p.get('amount'),p.get('half'),next((c['label'] for c in t.enc()['combatants'] if c['id']==p['targetId']),'?')) for p in pds(t)]
def rolld(t,p,apply=True,**k):
    for d in pds(t):
        if d.get('status','').endswith('AWAITING_ROLL') or not d.get('roll'): print('  roll',r_(t.try_(p,'RollDamage',pendingDamageId=d['id'],**(k or {'rollInApp':True})),200))
    if apply:
        for d in pds(t): print('  apply',why(t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d['id'])[1]))
def wins(t):
    print('  windows',[(w['kind'][14:],w.get('reactorLabel'),w.get('dc') or w.get('saveDc')) for w in t.wins()])
def saves(t,face=None,only=None):
    for _ in range(3):
        ws=[w for w in t.wins() if 'SAVE' in w['kind'] and (not only or w.get('reactorLabel') in only)]
        if not ws: break
        for w in ws: print('  save',w['kind'][14:],w.get('reactorLabel'),r_(t.ans(w,**({'d20Face':face} if face else {})),160))
def s01():
    'eldritch blast two beams at two goblins'
    t=go('1',n=2); t.to('Brasa'); print(J([a for a in t.opt('Brasa').get('attacks',[]) if 'blast' in a.get('key','')],700))
    print(r_(t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id('Goblin 1'),d20Face=15))); rolld(t,t.P['Brasa'])
    print(r_(t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id('Goblin 2'),d20Face=4)))
    print('third',r_(t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id('Goblin 2'),d20Face=14))); t.show('Brasa','Goblin 1'); t.logs(5)
def s02():
    'poison spray at an orc'
    t=go('2',[MK('orc')],at={'Orc':(6,12),'Orc 1':(6,12)}); L=[c['label'] for c in t.enc()['combatants']]; print(L); o=L[-1] if 'Orc' in L[-1] else next(x for x in L if x not in t.ch)
    t(t.M,'MoveCombatant',combatantId=t.id(o),col=6,row=12); t.to('Musgo'); print(r_(t.tcast('Musgo','poison-spray',0,[o]))); wins(t); saves(t,3); rolld(t,t.P['Musgo']); t.show('Musgo',o); t.logs(4)
def s03():
    'fireball with a friend inside'
    t=go('3',n=4,at={'Brasa':(9,9)}); v=t.P['Vela']; b=t.castbody('Vela','fireball',3); b.pop('rollInApp',None)
    print('preview',J(v('PreviewSpellArea',campaignId=t.c,encounterId=t.e,casterId=t.id('Vela'),spellKey='spell:fireball',slot={'level':3},origin={'col':11,'row':9}),700))
    print(r_(t.tcast('Vela','fireball',3,origin={'col':11,'row':9}))); wins(t); print(pend(t)); t.show('Vela')
    w=[w for w in t.wins() if w.get('reactorLabel')=='Brasa']; print('brasa own',[r_(t.ans(x,p=t.P['Brasa'],d20Face=18),200) for x in w]); saves(t); print(pend(t)); rolld(t,v); t.show('Vela','Brasa','Goblin 1','Goblin 2','Goblin 3'); t.logs(9)
    print('undo x3',[t.undo()[0] for _ in range(8)]); t.show('Vela','Brasa')
def s04():
    'burning hands cone'
    t=go('4',n=2,at={'Goblin 1':(6,8),'Goblin 2':(7,9)}); print(r_(t.tcast('Vela','burning-hands',1,direction={'dx':1,'dy':0}))); wins(t); saves(t,5); rolld(t,t.P['Vela'],typedSum=9); t.show('Vela','Goblin 1','Goblin 2'); t.logs(5)
def s05():
    'magic missile split'
    t=go('5',n=2); print(r_(t.tcast('Vela','magic-missile',2,[('Goblin 1',3),('Goblin 2',1)]))); print(pend(t)); rolld(t,t.P['Vela']); t.show('Vela','Goblin 1','Goblin 2'); print('5 darts at 2nd',r_(t.tcast('Vela','magic-missile',2,[('Goblin 1',5)]))); t.logs(4)
def s06():
    'healing word then moonbeam'
    t=go('6',n=2); t.set('Vela',0); t.to('Musgo'); print(r_(t.tcast('Musgo','healing-word',1,['Vela']))); rolld(t,t.P['Musgo']); t.show('Vela','Musgo'); print('moonbeam',r_(t.tcast('Musgo','moonbeam',2,origin={'col':9,'row':8}))); print('cantrip',r_(t.tcast('Musgo','produce-flame',0,['Goblin 1']))); t.logs(5)
def s07():
    'two concentration saves'
    t=go('7',n=2,at={'Goblin 1':(6,12),'Goblin 2':(6,13)}); t.to('Musgo'); print(r_(t.tcast('Musgo','moonbeam',2,origin={'col':14,'row':3}),300)); t.to('Goblin 1')
    for g,s in (('Goblin 1',7),('Goblin 2',24)):
        t.to(g); r=t.atk(g,t.enc() and 'attack:1' if 0 else nk(t,g),'Musgo',17,t.M); 
        for w in t.wins(): t.ans(w)
        d=r['pendingDamage']; print(r_(t.try_(t.M,'RollDamage',pendingDamageId=d['id'],typedSum=5),120)); print(r_(t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d['id'],amount=s),300)); wins(t); t.show('Musgo'); print('end while waiting',r_(t.tend())); w=[w for w in t.wins()]; print([r_(t.ans(x,p=t.P['Musgo'],d20Face=(12 if s==7 else 9)),300) for x in w]); t.show('Musgo')
    t.logs(6)
def s08():
    'hold person then invisibility'
    t=go('8',[MK('bandit')],at={}); o=next(c['label'] for c in t.enc()['combatants'] if c['label'] not in t.ch); t(t.M,'MoveCombatant',combatantId=t.id(o),col=8,row=10); t.to('Brasa'); print(o,r_(t.tcast('Brasa','hold-person',3,[o],pact=True))); wins(t); saves(t,3); t.show('Brasa',o); t.nxt('Brasa'); print(r_(t.tcast('Brasa','invisibility',3,['Brasa'],pact=True))); t.show('Brasa',o); t.logs(6)
def s09():
    'web, the wizard falls'
    t=go('9',n=2); print(r_(t.tcast('Vela','web',2,origin={'col':9,'row':8}),400)); wins(t); saves(t,2); t.show('Goblin 1','Goblin 2'); t.to('Goblin 1'); wins(t); saves(t,2); t.show('Vela','Goblin 1'); t.set('Vela',0); t.show('Vela','Goblin 1','Goblin 2'); t.logs(6)
def nk(t,g): return t.opt(g,t.M)['options']['attacks'][0]['attack']['key']
def look(t,*l,who=('M','Vela','Brasa')):
    for tag,p in [('M',t.M)]+list(t.P.items()):
        if tag in who:
            e=t.enc(p); print(f"[{tag}] r{e.get('round')} z={[(z['spellNamePt'],len(z.get('squares',[])),len(z.get('occupantIds',[]))) for z in e.get('zones',[])]}"); [print('    ',brief(c)) for c in e.get('combatants',[]) if c['label'] in l]
def s10():
    'moonbeam: two inside, one starts, one walks in, moved'
    t=go('10',n=3,at={'Goblin 1':(9,8),'Goblin 2':(10,8),'Goblin 3':(14,8)}); t.to('Musgo'); print(r_(t.tcast('Musgo','moonbeam',2,origin={'col':9,'row':8}),500)); look(t,'Goblin 1','Goblin 2'); t.end(t.P['Musgo'])
    for g in ('Goblin 1','Goblin 2'):
        print('turn',t.turn(),'dmg',pend(t)); wins(t); saves(t,3); print(pend(t)); rolld(t,t.M); look(t,g,who=('M','Vela')); t.clear(); t.tend(discardPendingDamage=True)
    print('turn',t.turn(),t.mv('Goblin 3',10,8) if 0 else t.mv('Goblin 3',10,9),t.mv('Goblin 3',9,9)); wins(t); saves(t,18); print(pend(t)); rolld(t,t.M); look(t,'Goblin 3',who=('M',)); print('out and in again',t.mv('Goblin 3',12,9)[0],t.mv('Goblin 3',10,9)[0]); wins(t); t.nxt('Musgo')
    z=t.enc()['zones'][0]; print('move beam onto G3',r_(t.try_(t.P['Musgo'],'MoveSpellZone',zoneId=z['id'],origin={'col':12,'row':9}),200)); wins(t); print(pend(t)); look(t,'Musgo','Goblin 3',who=('M','Vela')); t.logs(9)
def s11():
    'entangle and web: break free'
    t=go('11',n=2); t.to('Musgo'); print(r_(t.tcast('Musgo','entangle',1,origin={'col':9,'row':9}),500)); wins(t); saves(t,2); look(t,'Goblin 1','Goblin 2'); t.to('Goblin 1'); print('move',t.mv('Goblin 1',8,8)); o=t.opt('Goblin 1',t.M)['options']; print(J([a for a in o.get('actions',[]) if 'standard' not in a.get('key','')],600)); print(J(t.opt('Goblin 1',t.M).get('effectNotes'),500)); t.logs(4,('M','Vela'))
def s12():
    'spike growth walk'
    t=go('12',n=2,at={'Goblin 1':(9,8),'Goblin 2':(14,8)}); t.to('Musgo'); print(r_(t.tcast('Musgo','spike-growth',2,origin={'col':12,'row':8}),300)); t.to('Goblin 1'); print(t.mv('Goblin 1',12,8)); wins(t); print(pend(t)); rolld(t,t.M); look(t,'Goblin 1'); t.logs(5,('M','Vela'))
def s13():
    'hold person repeat save and critical'
    t=go('13',[MK('bandit',4)],at={}); L=[c['label'] for c in t.enc()['combatants'] if c['label'] not in t.ch]; [t(t.M,'MoveCombatant',combatantId=t.id(o),col=6,row=8+i*2) for i,o in enumerate(L)]; t.to('Brasa'); r=t.tcast('Brasa','hold-person',3,L[:2],pact=True); print(r_(r,700)); wins(t); saves(t,3); look(t,*L)
    held=[c['label'] for c in t.enc()['combatants'] if 'condition:paralyzed' in c.get('conditions',[])]; print('held',held)
    if held:
        o=held[0]; b1=t.id([x for x in L if x!=o][0]); [t(t.M,'MoveCombatant',combatantId=t.id(x),col=20,row=2+i*2) for i,x in enumerate(L) if x!=o]; t(t.M,'MoveCombatant',combatantId=t.id('Musgo'),col=5,row=t.cb(o).get('row',0)) if 0 else None; t.nxt('Vela'); c=t.cb(o); t.mv('Vela',c['col']-1,c.get('row',0)); print(r_(t.try_(t.P['Vela'],'RollAttack',attackerId=t.id('Vela'),attackKey='equipment:dagger',targetId=t.id(o),d20Faces=[8,14]),900)); t.to(o); print('turn of held',t.act(o,'dodge',t.M),t.mv(o,9,9,t.M)); print('end',r_(t.tend(),300)); wins(t); w=t.wins(); print([r_(t.ans(x,d20Face=19),300) for x in w]); look(t,o)
    t.logs(6,('M','Vela'))
def s16():
    'hellish rebuke'
    t=go('16',[MK('ogre')]); t(t.M,'MoveCombatant',combatantId=t.id('Ogro'),col=6,row=10); t.to('Ogro'); print(J(t.opt('Ogro',t.M),500)); k=nk(t,'Ogro'); print(k); r=t.try_(t.M,'RollAttack',attackerId=t.id('Ogro'),attackKey=k,targetId=t.id('Brasa'),d20Face=15); print(r_(r,300)); d=r[1]['pendingDamage']; wins(t); [t.ans(w) for w in t.wins()]; print(r_(t.try_(t.M,'RollDamage',pendingDamageId=d['id'],rollInApp=True),200)); print(r_(t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d['id']),200)); wins(t); t.show('Brasa')
    for w in t.wins(): print(J(w,900)); print(r_(t.ans(w,True,t.P['Brasa'],slot={'level':3,'pact':True}),900))
    print(pend(t)); rolld(t,t.P['Brasa']); look(t,'Brasa','Ogro'); t.logs(5)
def s11b():
    'entangle: a player held breaks free; keys of the actions'
    t=go('11b',n=1,at={'Goblin':(9,8)}); t.to('Musgo'); print(r_(t.tcast('Musgo','entangle',1,origin={'col':6,'row':9}),700)); wins(t); saves(t,2); t.nxt('Vela'); look(t,'Vela'); o=t.opt('Vela')['options']; print(J([k for k in o],300)); print([a.get('key') for a in o.get('actions',[])]); print(J(t.opt('Vela').get('effectNotes'),500)); print(J([e for e in t.cb('Vela').get('effects',[])],900)); t.logs(4,('Vela',))
def s14():
    'shield by player: hit turns to miss; then second attack in the round'
    t=go('14',n=2,at={'Goblin 1':(6,8),'Goblin 2':(6,9)}); t.to('Goblin 1'); r=t.atk('Goblin 1',nk(t,'Goblin 1'),'Vela',11,t.M); print(r_((True,r),400)); print('vela reads',J(t.wins(t.P['Vela']),900)); w=t.wins(); print(r_(t.ans(w[0],True,t.P['Vela'],slot={'level':1}),500)); look(t,'Vela'); print(pend(t)); t.to('Goblin 2'); r=t.atk('Goblin 2',nk(t,'Goblin 2'),'Vela',12,t.M); print('G2 total16 vs 17',r['roll']['outcome']); t.nxt('Vela'); look(t,'Vela',who=('M',)); t.logs(5)
def s15():
    'counterspell by the wizard against a mage, then the warlock counters?'
    t=go('15',[MK('mage')]); o='Mago'; print([c['label'] for c in t.enc()['combatants']]); o=[c['label'] for c in t.enc()['combatants'] if c['label'] not in t.ch][0]; t(t.M,'MoveCombatant',combatantId=t.id(o),col=10,row=9); t.to(o); op=t.opt(o,t.M)['options']; print([ (s.get('spell',s)).get('key') for s in op.get('spells',[])]); ok,j=t.tcast(o,'fireball',3,origin={'col':5,'row':9}); print(r_((ok,j),600)); wins(t); w=t.wins(); print('vela',J([x for x in t.wins(t.P['Vela'])],700)); print('brasa',J([x for x in t.wins(t.P['Brasa'])],300))
    for x in t.wins():
        if x.get('reactorLabel')=='Vela': print(r_(t.ans(x,True,t.P['Vela'],slot={'level':3}),700))
    wins(t); t.clear(); look(t,'Vela','Brasa',o,who=('M','Vela')); t.logs(5)
def s17():
    'faerie fire on three goblins one hidden; advantage'
    t=go('17',n=2,hidden=1,at={'Goblin 1':(9,8),'Goblin 2':(10,8),'Goblin 3':(9,9)}); t.to('Musgo'); ok,j=t.tcast('Musgo','faerie-fire',1,origin={'col':9,'row':8}); print(r_((ok,j),900)); wins(t); look(t,'Goblin 1','Goblin 2','Goblin 3'); t.nxt('Vela'); print([ (x,J(y,200)) for x,y in t.opt('Vela').items() if x=='attackTargets']); t.logs(6)
def s18():
    'haste: AC, speed, extra action, the end'
    t=go('18',n=1,at={'Goblin':(9,8)}); print(r_(t.tcast('Vela','haste',3,['Brasa']),300)); look(t,'Brasa'); t.to('Brasa'); print(J(t.opt('Brasa')['options'].get('economy'),500),J(t.opt('Brasa').get('extraAction'),400)); print(t.mv('Brasa',5,1)[0],t.act('Brasa','dodge')); print(brief(t.cb('Brasa'))); print('extra dash',t.act('Brasa','dash')); print('end conc',r_(t.try_(t.P['Vela'],'EndConcentration',combatantId=t.id('Vela')),200)); look(t,'Brasa','Vela'); t.end(t.P['Brasa']); t.nxt('Brasa'); look(t,'Brasa',who=('M','Brasa')); print('act',t.act('Brasa','dodge'),t.mv('Brasa',6,1)); print('end',t.tend(t.P['Brasa'],'Brasa')[0]); t.nxt('Brasa'); look(t,'Brasa',who=('M',)); t.logs(8)
def s19():
    'cure wounds at 2nd; fireball without 3rd slots'
    t=go('19',n=1); t.set('Vela',5); t.to('Musgo'); t.mv('Musgo',5,9); print(r_(t.tcast('Musgo','cure-wounds',2,['Vela']),500)); print(pend(t)); rolld(t,t.P['Musgo'],typedSum=9); look(t,'Vela'); t.nxt('Vela'); print('fireball at 2nd',r_(t.tcast('Vela','fireball',2,origin={'col':14,'row':9}))); print('fb 3',t.tcast('Vela','fireball',3,origin={'col':14,'row':9})[0]); [t.try_(t.M,'DiscardPendingDamage',pendingDamageId=d['id']) for d in pds(t)]; t.nxt('Vela'); print(t.tcast('Vela','fireball',3,origin={'col':14,'row':9})[0]); [t.try_(t.M,'DiscardPendingDamage',pendingDamageId=d['id']) for d in pds(t)]; t.nxt('Vela'); print('third',r_(t.tcast('Vela','fireball',3,origin={'col':14,'row':9})))
def s20():
    'last pact slot, double tap, two tabs'
    t=go('20',n=1); t.to('Brasa'); print(t.tcast('Brasa','invisibility',3,['Vela'],pact=True)[0]); t.nxt('Brasa'); b=t.castbody('Brasa','invisibility',3,['Musgo'],pact=True); k=str(uuid.uuid4())
    print([r_(x,250) for x in both(*[lambda:t.try_(t.P['Brasa'],'CastSpell',**b) for _ in range(3)])]); look(t,'Vela','Musgo','Brasa',who=('M','Brasa')); print(J(t.vitals('Brasa'),700))
def s21():
    'sleep with a hidden goblin'
    t=go('21',n=3,hidden=1,at={'Goblin 1':(9,8),'Goblin 2':(10,8),'Goblin 3':(9,9),'Goblin 4':(10,9)}); [t.set(g,h) for g,h in (('Goblin 1',4),('Goblin 2',20),('Goblin 3',9),('Goblin 4',6))]; print(r_(t.try_(t.P['Vela'],'CastSpell',**t.castbody('Vela','sleep',1,poolSum=24,origin={'col':9,'row':8})),1200)); look(t,'Goblin 1','Goblin 2','Goblin 3','Goblin 4'); t.logs(6)
def s22():
    'invisible warlock attacks'
    t=go('22',n=1,at={'Goblin':(6,10)}); t.to('Brasa'); print(t.tcast('Brasa','invisibility',3,['Brasa'],pact=True)[0]); look(t,'Brasa'); t.nxt('Brasa'); r=t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='equipment:dagger',targetId=t.id('Goblin'),d20Faces=[5,17]); print(r_(r,600)); look(t,'Brasa'); t.logs(5)
def s23():
    'mage armor then barkskin then shield'
    W=json.loads(json.dumps(WIZ)); W['sheet']['full']['preparedSpellKeys']=sp('mage-armor','shield','fireball','haste')
    t=Table('A09-23',chars=(W,LOCK,DRU)); v=t.P['Vela']; print(why(v.try_('CastSpellOutsideCombat',campaignId=t.c,casterCharacterId=t.ch['Vela'],spellKey='spell:mage-armor',slot={'level':1},targetIds=[t.ch['Vela']],rollInApp=True,idempotencyKey=str(uuid.uuid4()))[1])); t.start(1,at={'Goblin':(6,8)}); look(t,'Vela'); t.to('Musgo'); t.mv('Musgo',5,9); print(r_(t.tcast('Musgo','barkskin',2,['Vela']),300)); look(t,'Vela'); t.to('Goblin'); r=t.atk('Goblin',nk(t,'Goblin'),'Vela',14,t.M); print(r['roll']['outcome'],r['roll']['d20']['total']); wins(t); w=t.wins(); print([r_(t.ans(x,True,v,slot={'level':1}),300) for x in w]); look(t,'Vela'); t.logs(4)
def s25():
    'fog cloud over a goblin: attack roll and sight spells'
    W=json.loads(json.dumps(WIZ)); W['sheet']['full']['preparedSpellKeys']=sp('fog-cloud','hold-person','shield','misty-step')
    t=Table('A09-25',chars=(W,LOCK,DRU)); t.start(0,monsters=[MK('bandit')]); o='Bandido'; t(t.M,'MoveCombatant',combatantId=t.id(o),col=12,row=9); t.to('Vela'); print(r_(t.tcast('Vela','fog-cloud',1,origin={'col':12,'row':9}),200)); t.to('Brasa'); print(J([x for x in t.opt('Brasa')['attackTargets'] if 'blast' in J(x)],500)); r=t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id(o),d20Face=9); print(r_(r,700)); t.clear(); print('hold',r_(t.tcast('Brasa','hold-person',3,[o],pact=True),500)); t.nxt('Brasa'); print('hold',r_(t.tcast('Brasa','hold-person',3,[o],pact=True),500)); t.logs(4)
def s26():
    'conjure animals: eight wolves'
    t=go('26',n=2); t.to('Musgo'); ok,j=t.tcast('Musgo','conjure-animals',3,summon={'option':0,'creatureKeys':['monster:wolf']}); print(r_((ok,j),500)); print(r_(t.tcast('Musgo','conjure-animals',3,summon={'option':3,'creatureKeys':['monster:wolf']}),500)); [print('  ',brief(c),c.get('initiative'),c.get('mine')) for c in t.enc()['combatants']]; t.logs(3)
def s28():
    'range and wall'
    t=go('28',n=1,at={'Goblin':(23,8)},grid=24) if 0 else None; t=Table('A09-28',grid=40); t.start(1,at={'Goblin':(35,8)}); print('fire bolt at 150 ft',r_(t.try_(t.P['Vela'],'RollAttack',attackerId=t.id('Vela'),attackKey='spell:fire-bolt',targetId=t.id('Goblin'),d20Face=15),300)); print('master',r_(t.try_(t.M,'RollAttack',attackerId=t.id('Vela'),attackKey='spell:fire-bolt',targetId=t.id('Goblin'),d20Face=15),300))
def s22b():
    'invisible by condition, then by spell; who gets advantage; end'
    t=go('22b',n=1,at={'Goblin':(6,10)}); t.to('Brasa'); t.tcast('Brasa','invisibility',3,['Brasa'],pact=True); t.to('Goblin'); r=t.try_(t.M,'RollAttack',attackerId=t.id('Goblin'),attackKey=nk(t,'Goblin'),targetId=t.id('Brasa'),d20Face=5); print('goblin on invisible (spell)',r_(r,500))
    [t.try_(t.M,'DiscardPendingDamage',pendingDamageId=d['id']) for d in pds(t)]; t.nxt('Brasa'); print('my conditions',brief(t.cb('Brasa',t.P['Brasa']))); r=t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='equipment:dagger',targetId=t.id('Goblin'),d20Face=15); print(r_(r,700)); look(t,'Brasa'); t.logs(5)
    [t.try_(t.M,'DiscardPendingDamage',pendingDamageId=d['id']) for d in pds(t)]; t(t.M,'SetCombatantConditions',combatantId=t.id('Brasa'),conditions={'keys':['condition:invisible']}); t.nxt('Brasa'); print('with the condition',r_(t.try_(t.P['Brasa'],'RollAttack',attackerId=t.id('Brasa'),attackKey='equipment:dagger',targetId=t.id('Goblin'),d20Faces=[5,17]),500)); look(t,'Brasa'); t.save('A09-22.json')
def s20b():
    'last pact slot, triple tap'
    t=go('20b',n=1,at={'Brasa':(5,9),'Musgo':(5,10)}); t.to('Brasa'); print(t.tcast('Brasa','invisibility',3,['Vela'],pact=True)[0]); t.nxt('Brasa')
    print([r_(x,250) for x in both(*[lambda:t.try_(t.P['Brasa'],'CastSpell',**t.castbody('Brasa','invisibility',3,['Musgo'],pact=True)) for _ in range(3)])]); look(t,'Brasa',who=('M','Brasa')); print(J(t.vitals('Brasa'),500)); t.nxt('Brasa'); print('no slot',r_(t.tcast('Brasa','invisibility',3,['Musgo'],pact=True))); t.logs(5,('Vela',))
def s17b():
    'faerie fire by targets'
    t=go('17b',n=2,hidden=1,at={'Goblin 1':(9,8),'Goblin 2':(10,8),'Goblin 3':(9,9)}); t.to('Musgo'); print('hidden one named by the player',r_(t.tcast('Musgo','faerie-fire',1,['Goblin 1','Goblin 2','Goblin 3']),500)); vis=[c['label'] for c in t.enc(t.P['Musgo'])['combatants'] if 'Goblin' in c['label']]; print(vis); print(r_(t.tcast('Musgo','faerie-fire',1,vis),900)); wins(t); look(t,'Goblin 1','Goblin 2','Goblin 3'); t.nxt('Vela'); print([(x['label'],x.get('rollMode')) for y in t.opt('Vela')['attackTargets'] if y['attackKey']=='spell:fire-bolt' for x in y['targets']]); t.logs(6,('M','Vela'))
def s26b():
    'eight wolves'
    t=go('26b',n=2); t.to('Musgo'); ok,j=t.tcast('Musgo','conjure-animals',3,summon={'option':3,'creatureKeys':['monster:wolf']}); print(r_((ok,j),700)); [print('  ',brief(c),c.get('initiative')) for c in t.enc()['combatants'] if 'Lobo' in c['label']]; t.nxt('Vela'); t.end(t.P['Vela']); t.end(t.P['Brasa']) if t.turn()=='Brasa' else 0; print('turn',t.turn(),t.enc().get('turnGroupIds')); L=[c['label'] for c in t.enc()['combatants'] if 'Lobo' in c['label']]
    print('musgo moves a wolf',t.mv(L[0],9,9,t.P['Musgo'])); print('vela moves a wolf',t.mv(L[1],8,9,t.P['Vela'])); print('attack',r_(t.try_(t.P['Musgo'],'RollAttack',attackerId=t.id(L[0]),attackKey=t.opt(L[0],t.P['Musgo'])['options']['attacks'][0]['attack']['key'],targetId=t.id('Goblin 1'),d20Face=15),300)); print('end conc',r_(t.try_(t.P['Musgo'],'EndConcentration',combatantId=t.id('Musgo')),100)); print([c['label'] for c in t.enc()['combatants']]); print('undo',t.undo()[0],[c['label'] for c in t.enc()['combatants']]); t.logs(5,('M','Vela'))
if __name__=='__main__': run(globals())
