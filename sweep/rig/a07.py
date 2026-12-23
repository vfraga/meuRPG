from rig import *
def s01():
    'initiative: missing player, begin early, double roll, copies'
    t=Table('A07-1'); e=t.M('StartEncounter',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),name='x',participants=[{'characterId':t.npc['Goblin'],'count':4,'hidden':False}]); t.e=e['encounter']['id']
    for p in [t.M,*t.P.values()]: print(p.tag,[(c['label'],c.get('initiative'),c.get('initiativeBonus')) for c in t.enc(p)['combatants']])
    print('begin early',why(t.try_(t.M,'BeginCombat')[1]))
    v=t.P['Vela']; print('vela app',t.try_(v,'SubmitInitiative',combatantId=t.id('Vela'),rollInApp=True)[0]); print('again',why(t.try_(v,'SubmitInitiative',combatantId=t.id('Vela'),rollInApp=True)[1]))
    print('other',why(t.try_(v,'SubmitInitiative',combatantId=t.id('Brasa'),d20Face=2)[1])); print('face 25',why(t.try_(t.P['Brasa'],'SubmitInitiative',combatantId=t.id('Brasa'),d20Face=25)[1]))
    t.try_(t.P['Brasa'],'SubmitInitiative',combatantId=t.id('Brasa'),d20Face=14); t.try_(t.M,'SubmitInitiative',combatantId=t.id('Musgo'),d20Face=14)
    print('fix wrong face by M',t.try_(t.M,'SubmitInitiative',combatantId=t.id('Brasa'),d20Face=4))if 0 else None
    ok,j=t.try_(t.M,'SubmitInitiative',combatantId=t.id('Brasa'),d20Face=4); print('master corrects typed initiative',ok,ok or why(j),t.cb('Brasa').get('initiative'))
    t.show()
    print('begin',why(t.try_(t.M,'BeginCombat')[1])); print([(c['label'],c.get('initiative'),c.get('tieUnresolved')) for c in t.enc()['combatants']])
def s02():
    'tie'
    t=Table('A07-2'); t.start(1,faces={'Vela':14,'Brasa':14,'Musgo':14,'Goblin 1':16,'Goblin':16},begin=False)
    print([(c['label'],c.get('initiative'),c.get('initiativeBonus'),c.get('tieUnresolved')) for c in t.enc()['combatants']])
    print(why(t.try_(t.M,'BeginCombat')[1])); e=t.enc(); ids=[c['id'] for c in e['combatants']]
    print('order',t.try_(t.M,'SetInitiativeOrder',combatantIds=ids[::-1])[0]); print(t.try_(t.M,'BeginCombat')[0]); t.show()
    print('vela ends',t.tend(t.P['Vela'],'Vela')); t.show('Vela','Brasa')
def s03():
    'move attack move end'
    t=Table('A07-3'); t.start(2); v=t.P['Vela']; m=lambda p,l,c,r,**k:t.try_(p,'MoveCombatant',combatantId=t.id(l),col=c,row=r,**k)
    t.show()
    print(m(v,'Vela',5,10)); print(m(v,'Vela',4,9)[0]); 
    r=t.dmg('Vela','spell:fire-bolt','Goblin 1',15); print({k:r[k] for k in r if k!='encounter'}); print(m(v,'Vela',2,9)[0]); print('too far',why(m(v,'Vela',2,2)[1])); t.show('Vela','Goblin 1')
    print('2nd attack',why(t.try_(v,'RollAttack',attackerId=t.id('Vela'),attackKey='spell:fire-bolt',targetId=t.id('Goblin 1'),d20Face=11)[1])); print(t.end(v)); t.show('Vela','Brasa'); t.logs(6)
    print('stale double end',why(t.tend(v,'Vela')[1]))
def s04():
    'rubble and dash'
    t=Table('A07-4'); t.M('PaintMapCells',campaignId=t.c,mapId=t.map,layer='MAP_LAYER_DIFFICULT_TERRAIN',value=1,squares=[{'col':c,'row':r} for c in (6,7,8) for r in range(6,11)]); t.start(2,at={'Goblin 1':(16,8),'Goblin 2':(16,10)}); v=t.P['Vela']
    j=v('GetMoveOptions',campaignId=t.c,encounterId=t.e,combatantId=t.id('Vela')); print(str(j)[:300])
    print('5->9 through 3 rubble (12+?)',[why(x[1]) if not x[0] else x[1].get('stoppedEarly') for x in [t.try_(v,'MoveCombatant',combatantId=t.id('Vela'),col=9,row=8)]]); print(brief(t.cb('Vela')))
    print('2 rubble',t.try_(v,'MoveCombatant',combatantId=t.id('Vela'),col=7,row=8)[0]); print(brief(t.cb('Vela')))
    print('dash',t.try_(v,'TakeAction',combatantId=t.id('Vela'),actionKey='standard:dash')[0]); print(brief(t.cb('Vela'))); t.logs(4)
    print('undo dash',t.undo()[0],brief(t.cb('Vela'))); print('undo move',t.undo()[0],brief(t.cb('Vela')))
def s06():
    'OA by monster, drops the mover (20)'
    t=Table('A07-6'); t.start(2,at={'Goblin 1':(6,8)}); v=t.P['Vela']; t.set('Vela',3)
    r=t.try_(v,'MoveCombatant',combatantId=t.id('Vela'),col=2,row=8); print(r[0],r[1].get('provoked')); t.show('Vela','Goblin 1')
    print('move while waiting',why(t.try_(v,'MoveCombatant',combatantId=t.id('Vela'),col=1,row=8)[1])); print('cast while waiting',why(t.try_(v,'CastSpell',**t.castbody('Vela','light'))[1]))
    o=t.enc()['opportunityOffers'][0]; r=t.dmg('Goblin 1','basic:0','Vela',18,asReaction=True,opportunityOfferId=o['id'],apply=False); print({k:str(r[k])[:500] for k in r if k!='encounter'}); t.show('Vela','Goblin 1')
    for w in t.wins(): print('win',json.dumps(w,ensure_ascii=False)[:700]); print(t.ans(w,False,t.P['Vela'])[0])
    ok,j=t.try_(t.M,'RollDamage',pendingDamageId=r['pd'],rollInApp=True); print('roll',ok,'' if ok else why(j)); print('apply',t.try_(t.M,'ApplyPendingDamage',pendingDamageId=r['pd'],amount=5)[0]); t.show('Vela','Goblin 1'); t.logs(5)
    print('player acts at 0',why(t.try_(v,'CastSpell',**t.castbody('Vela','light'))[1])); print('end',t.tend(v,'Vela')[0]); t.to('Vela'); t.show('Vela'); print('end w/o save',why(t.tend(v,'Vela')[1])); print(t.try_(v,'RollDeathSave',combatantId=t.id('Vela'),d20Face=20)[0]); t.show('Vela'); print('after 20 can act:',t.try_(v,'CastSpell',**t.castbody('Vela','fire-bolt'))[1].get('message'))
def s07():
    'OA by player on master turn; late answer'
    t=Table('A07-7'); t.start(2,at={'Goblin 1':(6,8)},faces={'Goblin 1':20}); 
    r=t.try_(t.M,'MoveCombatant',combatantId=t.id('Goblin 1'),col=11,row=8); print(r[0],r[1].get('provoked'),r[1].get('message')); t.show('Vela','Goblin 1')
    o=t.enc(t.P['Vela'])['opportunityOffers']; print(json.dumps(o,ensure_ascii=False)[:900])
    print('brasa answers for vela',why(t.try_(t.P['Brasa'],'DeclineOpportunity',opportunityOfferId=o[0]['id'])[1]))
    r=t.dmg('Vela','equipment:dagger','Goblin 1',18,asReaction=True,opportunityOfferId=o[0]['id']); print(str(r.get('roll'))[:300]); t.show('Vela','Goblin 1'); print('late',why(t.try_(t.P['Vela'],'DeclineOpportunity',opportunityOfferId=o[0]['id'])[1])); t.logs(4)
    print('undo',[ (t.undo()[0],t.lines(None,1)[0][2][:120]) for _ in range(4)]); t.show('Vela','Goblin 1')
def s08():
    'disengage'
    t=Table('A07-8'); t.start(2,at={'Goblin 1':(6,8),'Goblin 2':(6,9)}); v=t.P['Vela']; print(t.try_(v,'TakeAction',combatantId=t.id('Vela'),actionKey='standard:disengage')[0]); r=t.try_(v,'MoveCombatant',combatantId=t.id('Vela'),col=1,row=8); print(r[0],r[1].get('provoked')); t.show('Vela'); t.logs(3); t.to('Brasa'); print('later turn disengaged?',t.cb('Vela').get('disengaged'))
def s09():
    'surprise of goblins, and of Vela with Shield (11)'
    t=Table('A07-9'); t.start(2,at={'Goblin 1':(6,8)},faces={'Goblin 1':20},begin=False)
    for l in ('Goblin 2','Vela'): print(l,t.try_(t.M,'SetSurprised',combatantId=t.id(l),surprised=True)[0])
    t(t.M,'BeginCombat'); t.show()
    print(str(t.M('GetContestState',campaignId=t.c,encounterId=t.e))[:600]); print('VELA reads',str(t.P['Vela']('GetContestState',campaignId=t.c,encounterId=t.e))[:600]); print('BRASA reads',str(t.P['Brasa']('GetContestState',campaignId=t.c,encounterId=t.e))[:600])
    r=t.dmg('Goblin 1','basic:0','Vela',14,sum=3); print(str(r.get('roll'))[:200]); print('windows',[(w['kind'],w.get('reactorLabel')) for w in t.wins()],brief(t.cb('Vela')))
    t.end(); v=t.P['Vela']; print('turn',t.turn()); print('move',why(t.try_(v,'MoveCombatant',combatantId=t.id('Vela'),col=4,row=8)[1])); print('cast',why(t.try_(v,'CastSpell',**t.castbody('Vela','misty-step',2,destination={'col':2,'row':8}))[1])); 
    o=v('GetTurnOptions',campaignId=t.c,encounterId=t.e,combatantId=t.id('Vela')); print(str(o['options'].get('economy')),str(o['options']['attacks'][0])[-300:],o.get('contestState'))
    print('end',t.tend(v,'Vela')[0]); t.to('Goblin 2'); print('gob2 atk',why(t.try_(t.M,'RollAttack',attackerId=t.id('Goblin 2'),attackKey='basic:1',targetId=t.id('Vela'),d20Face=11)[1])); t.to('Goblin 1'); r=t.atk('Goblin 1','basic:0','Vela',12); print('windows after',[(w['kind'],w.get('reactorLabel')) for w in t.wins()],[(p['spellKey']) for p in t.enc(v).get('reactionPrompts',[])]); t.show('Vela'); t.logs(5)

def s09b():
    'surprised player on own turn, no tie'
    t=Table('A07-9b'); t.start(1,begin=False); t.try_(t.M,'SetSurprised',combatantId=t.id('Vela'),surprised=True); t(t.M,'BeginCombat'); v=t.P['Vela']
    o=t.opt('Vela'); print(o['options']['economy'],o.get('contestState'),[a.get('reason') for a in o['options']['attacks']][:2],[s.get('reason') for s in o['options']['spells']][:3])
    print(t.mv('Vela',4,8),t.act('Vela','dash'),t.tcast('Vela','misty-step',2,destination={'col':2,'row':8})[1],t.act('Vela','dodge')); print(t.tend(v,'Vela')[0]); print(v('GetContestState',campaignId=t.c,encounterId=t.e).get('surprise')); t.nxt('Vela'); print('r2 move',t.mv('Vela',4,8))
def s12():
    'hide, attack from hiding'
    t=Table('A07-12'); t.M('PaintMapCells',campaignId=t.c,mapId=t.map,layer='MAP_LAYER_WALL',value=1,squares=[{'col':7,'row':r} for r in range(1,2)]); t.start(2); v=t.P['Vela']
    ok,j=t.try_(v,'Hide',combatantId=t.id('Vela'),actionKey='standard:hide',roll={'d20Faces':{'faces':[15]}}); print(ok,J(j.get('attempt') or why(j))); t.show('Vela')
    m=t.M('GetContestState',campaignId=t.c,encounterId=t.e); print('M',J(m,1500)); print('VELA',J(v('GetContestState',campaignId=t.c,encounterId=t.e))); print('BRASA',J(t.P['Brasa']('GetContestState',campaignId=t.c,encounterId=t.e)))
    at=(m.get('hideAttempts') or [{}])[0].get('id'); ok,j=t.try_(t.M,'ResolveHide',attemptId=at); print('resolve',ok,ok or why(j)); t.logs(2); print('VELA',J(v('GetContestState',campaignId=t.c,encounterId=t.e)))
    t.nxt('Vela'); print(t.mv('Vela',7,5),t.mv('Vela',8,5)); ok,j=t.try_(v,'RollAttack',attackerId=t.id('Vela'),attackKey='spell:fire-bolt',targetId=t.id('Goblin 1'),d20Faces=[3,17]); print(ok,J(j.get('roll') or why(j))); print(J(v('GetContestState',campaignId=t.c,encounterId=t.e)))
def s14():
    'dodge vs attacks and dex save; expires'
    t=Table('A07-14'); t.start(2,at={'Goblin 1':(6,8),'Goblin 2':(4,8)}); print(t.act('Vela','dodge')); t.show('Vela'); t.to('Goblin 1'); ok,j=t.try_(t.M,'RollAttack',attackerId=t.id('Goblin 1'),attackKey='basic:0',targetId=t.id('Vela'),d20Face=18); print('single die',ok,why(j)); ok,j=t.try_(t.M,'RollAttack',attackerId=t.id('Goblin 1'),attackKey='basic:0',targetId=t.id('Vela'),d20Faces=[18,3]); print(ok,J(j.get('roll') or why(j),700)); t.logs(1); t.to('Vela'); t.show('Vela')
def s15():
    'help attack'
    t=Table('A07-15'); t.start(2,at={'Goblin 1':(6,8)}); v=t.P['Vela']; ok,j=t.try_(v,'Help',combatantId=t.id('Vela'),kind='HELP_KIND_ATTACK',allyId=t.id('Brasa'),targetId=t.id('Goblin 1')); print(ok,ok or why(j)); t.end(v,'Vela'); b=t.P['Brasa']
    r=t.atk('Brasa','spell:eldritch-blast','Goblin 1',[4,14]); print(J(r.get('roll'),700)); ok,j=t.try_(b,'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id('Goblin 1'),d20Face=9); print('2nd beam',ok,J(j.get('roll') or why(j),500)); t.logs(4)
def s16():
    'ready attack, fired, lost'
    t=Table('A07-16'); t.start(2); b=t.P['Brasa']; t.to('Brasa'); 
    ok,j=t.try_(b,'ReadyAction',combatantId=t.id('Brasa'),triggerText='o primeiro que passar da porta',kind='READIED_KIND_ATTACK',actionKey='equipment:dagger'); print(ok,ok or why(j)); t.show('Brasa'); t.logs(1,('M','Brasa','Vela')); t.end(b,'Brasa'); t.to('Goblin 1'); print(t.mv('Goblin 1',6,10))
    r=t.cb('Brasa')['readied']; ok,j=t.try_(t.M,'FireReadied',readiedId=r.get('readiedId') or r.get('id')); print('fire',ok,ok or why(j)); t.show('Brasa','Goblin 1'); w=t.wins(b); print(J(w,900)); 
    ok,j=t.try_(b,'RollAttack',attackerId=t.id('Brasa'),attackKey='equipment:dagger',targetId=t.id('Goblin 1'),d20Face=15,asReaction=True); print('roll as reaction',ok,J(j.get('roll') or why(j))); 
    ok,j=t.ans(w[0],True,b,typed=15) if w else (0,{}); print('use',ok,ok or why(j)); t.show('Brasa','Goblin 1'); print(J(t.opt('Brasa').get('pendingDamages'))); print('end',why(t.tend()[1])); t.logs(3)
def s17():
    'ready spell, hit while holding'
    t=Table('A07-17'); t.start(2,at={'Goblin 1':(6,8)}); v=t.P['Vela']; print('web',t.tcast('Vela','web',2,origin={'col':15,'row':12})); t.nxt('Vela'); 
    ok,j=t.try_(v,'ReadyAction',combatantId=t.id('Vela'),triggerText='quando o segundo goblin chegar perto',kind='READIED_KIND_SPELL',spellKey='spell:magic-missile',slotLevel=1); print(ok,ok or why(j)); t.show('Vela'); t.logs(3); print('slots',[x.get('slots') for x in t.opt('Vela')['options']['spells'] if x['spell']['key']=='spell:magic-missile'])
    t.to('Goblin 1'); r=t.atk('Goblin 1','basic:0','Vela',11); print([(w['kind'],w.get('reactorLabel')) for w in t.wins()]); 
    for w in t.wins(): print(t.ans(w,False,v)[0])
    d=[x for x in t.opt('Goblin 1').get('pendingDamages',[])]; print(J(d)); 
    for x in d: print('roll',t.try_(t.M,'RollDamage',pendingDamageId=x['id'],typedSum=6)[0],'apply',t.try_(t.M,'ApplyPendingDamage',pendingDamageId=x['id'])[0])
    for w in t.wins(): print(w['kind'],J(w,500)); print('fail save',t.ans(w,False,v,d20Face=2)[0])
    t.show('Vela'); t.logs(3)
def s18():
    'join late, both; duplicates'
    t=Table('A07-18',chars=(WIZ,LOCK,DRU)); t.start(1); t.to('Goblin'); t.end(); print(t.turn(),t.enc()['round'])
    k=str(uuid.uuid4()); 
    for _ in range(2): print('add x2 same key',t.try_(t.M,'AddCombatants',participants=[{'characterId':t.npc['Goblin'],'count':2,'hidden':False}],idempotencyKey=k)[0])
    t.show(); print('own turn intact',t.mv('Vela',4,8)); seen=[]
    for _ in range(12): seen.append((t.enc()['round'],t.turn())); t.clear(); t.tend()
    print(seen)
    t.save('A07-18.json')
def s19():
    'leave: the current one; a player'
    t=Table('A07-19'); t.start(2); t.to('Goblin 1'); print(t.try_(t.M,'RemoveCombatant',combatantId=t.id('Goblin 1'))[0]); t.show(); print('undo remove',t.undo()); t.to('Brasa'); print('remove brasa on her turn',t.try_(t.M,'RemoveCombatant',combatantId=t.id('Brasa'))[0]); t.show(); print('back',why(t.try_(t.M,'AddCombatants',participants=[{'characterId':t.ch['Brasa'],'count':1}])[1])); t.show(); t.logs(4)
    t.save('A07-19.json')
def s16b():
    'readied attack never used: lost at next turn; readied move'
    t=Table('A07-16b'); t.start(2); t.to('Brasa'); b=t.P['Brasa']
    print(t.try_(b,'ReadyAction',combatantId=t.id('Brasa'),triggerText='se ele correr, eu corro',kind='READIED_KIND_MOVE')[0]); t.to('Goblin 1'); ok,j=t.try_(b,'FireReadied',readiedId=t.cb('Brasa')['readied']['id']); print('player fires itself',ok,ok or why(j)); t.nxt('Brasa'); t.show('Brasa'); t.logs(2)
def s20():
    'to 0 mid move, via OA, then stuck?'
    s06()
def s23():
    'grapple by bugbear, drag, escape'
    t=Table('A07-23'); t.start(1,at={'Goblin':(6,8)}); t.to('Goblin'); 
    ok,j=t.try_(t.M,'StartContest',initiatorId=t.id('Goblin'),targetId=t.id('Vela'),purpose='CONTEST_PURPOSE_GRAPPLE',kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_ATHLETICS',roll={'d20Faces':{'faces':[19]}}); print(ok,ok or why(j)); t.show('Vela'); v=t.P['Vela']; c=v('GetContestState',campaignId=t.c,encounterId=t.e); print(J(c,900)); cid=c['contests'][0]['id'] if 'contests' in c else None
    ok,j=t.try_(v,'RespondContest',contestId=cid,skill='CONTEST_SKILL_ACROBATICS',roll={'d20Faces':{'faces':[3]}}); print(ok,ok or why(j)); t.show('Vela','Goblin'); print('drag',t.mv('Goblin',9,8),brief(t.cb('Goblin')),brief(t.cb('Vela'))); print('drag far',t.mv('Goblin',12,8)); t.logs(4); t.nxt('Vela'); print('grappled moves',t.mv('Vela',2,8)); print(J(t.opt('Vela').get('contestState'),900))
    r=t.tcast('Vela','misty-step',2,destination={'col':3,'row':5}); print('misty',str(r)[:300]); t.show('Vela','Goblin'); t.logs(3); print('moves after',t.mv('Vela',2,5)); print(t.undo(),brief(t.cb('Vela'))); print(t.undo()[1],brief(t.cb('Vela')))
    ok,j=t.try_(v,'StartContest',initiatorId=t.id('Vela'),targetId=t.id('Goblin'),purpose='CONTEST_PURPOSE_ESCAPE',kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_ACROBATICS',roll={'d20Faces':{'faces':[15]}}); print('escape',ok,ok or why(j)); c=t.M('GetContestState',campaignId=t.c,encounterId=t.e); cc=[x for x in c.get('contests',[]) if 'youAnswer' in x]; print(J(cc,600)); 
    if cc: print(t.try_(t.M,'RespondContest',contestId=cc[0]['id'],skill='CONTEST_SKILL_ATHLETICS',roll={'rollInApp':True})[0]); t.show('Vela')
    t.save('A07-23.json')
def s25():
    'prone: set by master, attack modes, stand up'
    t=Table('A07-25'); t.start(2,at={'Goblin 1':(6,12)}); t.to('Goblin 1'); print(t.try_(t.M,'SetCombatantConditions',combatantId=t.id('Musgo'),conditions={'keys':['condition:prone']})[1].get('message')); r=t.atk('Goblin 1','basic:0','Musgo',[4,18]); print(J(r['roll'].get('sources'))); t.clear(); 
    for x in t.opt('Goblin 1').get('pendingDamages',[]): t.try_(t.M,'DiscardPendingDamage',pendingDamageId=x['id'])
    t.to('Goblin 2'); r=t.atk('Goblin 2','basic:1','Musgo',[4,18]); print(J(r['roll'].get('sources'))); t.nxt('Musgo'); t.show('Musgo'); print('stand',t.try_(t.P['Musgo'],'StandUp',combatantId=t.id('Musgo'))[0]); t.show('Musgo'); print(t.mv('Musgo',1,12)); print(t.mv('Musgo',3,12)); t.clear(); t.logs(3); print('stand again',why(t.try_(t.P['Musgo'],'StandUp',combatantId=t.id('Musgo'))[1]))
def s26():
    'end with everything on'
    t=Table('A07-26'); t.start(2,at={'Goblin 1':(6,8)}); print(t.tcast('Vela','haste',3,['Brasa'])[0]); t.nxt('Musgo'); t.tcast('Musgo','barkskin',2,['Musgo']); t.to('Goblin 1'); r=t.atk('Goblin 1','basic:0','Vela',12); print('open',[w['kind'] for w in t.wins()]); ok,j=t.try_(t.M,'EndEncounter'); print('end',ok,ok or why(j)); 
    for n,p in [('M',t.M)]+list(t.P.items()): e=t.enc(p); print(n,e.get('status'),[w['kind'] for w in e.get('reactionWindows',[]) if w['status'].endswith('OPEN')])
    print('late answer',why(t.try_(t.P['Vela'],'AnswerReaction',windowId='00000000-0000-4000-8000-000000000000',answer='REACTION_CHOICE_USE')[1])); print(J(t.vitals('Brasa'),900)); print(J(t.M('ListCharacterEffects',campaignId=t.c,characterId=t.ch['Brasa']),700)); print('undo after end',t.undo()); print(J(t.vitals('Vela'),700)); print('new fight', t.start(1)['status']); t.show()
def s28():
    'half the party fights'
    t=Table('A07-28'); r=t.M('StartEncounter',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),name='x',participants=[{'characterId':t.ch['Vela']},{'characterId':t.npc['Goblin'],'count':1,'hidden':False}]); t.e=r['encounter']['id']
    for l,f in (('Vela',17),('Goblin',3)): t(t.M,'SubmitInitiative',combatantId=t.id(l),d20Face=f)
    print('begin',t.try_(t.M,'BeginCombat')[0]); t.show(); print('brasa casts outside',why(t.P['Brasa'].try_('CastSpellOutsideCombat',campaignId=t.c,characterId=t.ch['Brasa'],spellKey='spell:invisibility',slot={'level':3,'pact':True},targets=[{'characterId':t.ch['Brasa']}],rollInApp=True,idempotencyKey=str(uuid.uuid4()))[1]))
    print('brasa joins',why(t.try_(t.M,'AddCombatants',participants=[{'characterId':t.ch['Brasa'],'count':1}])[1])); print('second combat',why(t.M.try_('StartEncounter',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),name='y',participants=[{'characterId':t.ch['Brasa']}])[1]))
    print('vela leaves',why(t.try_(t.M,'RemoveCombatant',combatantId=t.id('Vela'))[1])); t.save('A07-28.json')

def s26b():
    'a concentration spell kept over the end of a fight: is the caster still concentrating in the next?'
    t=Table('A07-26b'); t.start(1); print(t.tcast('Vela','haste',3,['Brasa'])[0],'conc',t.cb('Vela').get('concentrationSpell')); t(t.M,'EndEncounter'); print('casts between',J(t.M('ListSpellCasts',campaignId=t.c),600)); t.start(1,at={'Goblin':(6,8)}); t.show('Vela','Brasa'); t.to('Goblin'); r=t.dmg('Goblin','basic:0','Vela',19,sum=6); print(r['ap'][0],'windows',[w['kind'] for w in t.wins()]); 
    for w in t.wins(): t.ans(w,d20Face=1)
    t.show('Vela','Brasa'); t.nxt('Vela'); print('web',t.tcast('Vela','web',2,origin={'col':15,'row':12})[0]); t.show('Vela','Brasa'); t.logs(4); t.save('A07-26b.json')
def s13():
    'hidden goblin attacks, reveals'
    t=Table('A07-13'); t.start(1,hidden=1,faces={'Goblin 2':20,'Goblin 1':3}); t.show(); g=[c for c in t.enc()['combatants'] if c.get('hidden')][0]; print(g['label'],t.turn()); L=g['label']
    r=t.try_(t.M,'RollAttack',attackerId=g['id'],attackKey='basic:1',targetId=t.id('Musgo'),d20Face=18); print(why(r[1]) if not r[0] else J(r[1]['roll'])); r=t.try_(t.M,'RollAttack',attackerId=g['id'],attackKey='basic:1',targetId=t.id('Musgo'),d20Faces=[18,2]); print(J(r[1].get('roll') or why(r[1]))); t.show(L); t.logs(2,('M','Musgo','Vela')); print('still hidden',t.cb(L).get('hidden')); print('shows',t.try_(t.M,'SetCombatantHidden',combatantId=g['id'],hidden=False)[0]); t.show(L); t.logs(2,('M','Musgo')); print('hide again',t.try_(t.M,'SetCombatantHidden',combatantId=g['id'],hidden=True)[0]); t.show(L); t.logs(3,('Musgo',))
def s29():
    'double taps and two at once'
    t=Table('A07-29'); t.start(2); v=t.P['Vela']; pt=t.part(); r=both(lambda:t.try_(v,'EndTurn',**pt),lambda:t.try_(v,'EndTurn',**pt),lambda:t.try_(t.M,'EndTurn',**pt)); print([why(x[1]) for x in r],t.turn()); 
    b=t.P['Brasa']; r=both(*[lambda:t.try_(b,'RollAttack',attackerId=t.id('Brasa'),attackKey='spell:eldritch-blast',targetId=t.id('Goblin 1'),d20Face=15) for _ in range(4)]); print([x[0] or why(x[1])[1] for x in r]); print(len(t.opt('Brasa').get('pendingDamages',[]))); r=both(*[lambda:t.try_(b,'MoveCombatant',combatantId=t.id('Brasa'),col=3,row=10) for _ in range(3)]); print([x[0] or why(x[1])[1] for x in r],brief(t.cb('Brasa')))
def s27():
    'fight starts while a player owes a check'
    t=Table('A07-27'); print(J(t.M('RequestGroupCheck',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),skillKey='skill:perception',dc=12,characterIds=list(t.ch.values())),300)); t.start(1); v=t.P['Vela']; g=v('GetGroupCheck',campaignId=t.c); print('vela reads',J(g,500)); gid=(g.get('check') or g.get('groupCheck') or {}).get('id'); print('rolls in the fight',why(v.try_('RollGroupCheck',campaignId=t.c,groupCheckId=gid,characterId=t.ch['Vela'],roll={'d20Faces':{'faces':[12]}},idempotencyKey=str(uuid.uuid4()))[1])); print('M',J(t.M('GetGroupCheck',campaignId=t.c),500)); print('new check in combat',why(t.M.try_('RequestGroupCheck',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),skillKey='skill:perception',dc=12,characterIds=[t.ch['Vela'],t.ch['Brasa']])[1]))

def s13b():
    'hidden goblin attacks on its own turn'
    t=Table('A07-13b'); t.start(1,hidden=1,faces={'Goblin 1':20,'Goblin 2':3}); L=t.turn(); print('turn of',L); t.show(); r=t.try_(t.M,'RollAttack',attackerId=t.id(L),attackKey='basic:1',targetId=t.id('Musgo'),d20Face=18); print(J(r[1].get('roll') or why(r[1]),1200)); t.show(L); t.logs(3); d=r[1].get('pendingDamage')
    if d: t(t.M,'RollDamage',pendingDamageId=d['id'],rollInApp=True); print(t.try_(t.M,'ApplyPendingDamage',pendingDamageId=d['id'])[0]); t.logs(2,('Musgo','Vela'))
    print('now hidden?',t.cb(L).get('hidden')); u=t.undo(); print('undo',u[0]); print('after undo hidden?',t.cb(L).get('hidden')); t.logs(3,('M','Musgo','Vela')); print('move seen?',t.mv(L,10,10)); t.show(L)
def s02b():
    'reorder a tie'
    t=Table('A07-02b'); t.start(1,faces={'Goblin':20,'Vela':20,'Brasa':18},begin=False); e=t.enc(); ids=[c['id'] for c in e['combatants']]; print([(c['label'],c.get('initiative')) for c in e['combatants']]); g=[c['id'] for c in e['combatants'] if c.get('tieUnresolved')]; print('ties',len(g)); print(why(t.try_(t.M,'SetInitiativeOrder',combatantIds=ids[::-1])[1])); print(why(t.try_(t.M,'SetInitiativeOrder',combatantIds=ids)[1]))
def s14b():
    'dodge and a dexterity save'
    t=Table('A07-14b'); t.start(1); t.to('Vela'); t.nxt('Musgo'); print(t.act('Musgo','dodge')); t.nxt('Vela'); r=t.tcast('Vela','fireball',3,origin={'col':6,'row':13}); print(r[0],str(r)[:400]); print([(w['kind'],J(w,900)) for w in t.wins()]); print(J(t.opt('Musgo').get('pendingSaves') or [k for k in t.opt('Musgo')],900)); t.logs(3,('M','Musgo','Brasa')); t.show('Musgo','Vela')
def s22():
    'shove: prone, push'
    t=Table('A07-22'); t.start(1,at={'Goblin':(6,8)}); v=t.P['Vela']
    ok,j=t.try_(v,'StartContest',initiatorId=t.id('Vela'),targetId=t.id('Goblin'),purpose='CONTEST_PURPOSE_SHOVE',shoveEffect='SHOVE_EFFECT_PRONE',kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_ATHLETICS',roll={'d20Faces':{'faces':[20]}}); print('prone',ok,ok or why(j)); c=t.M('GetContestState',campaignId=t.c,encounterId=t.e); cc=[x for x in c.get('contests',[]) if x.get('youAnswer')]; print(J(c,500)); print(t.try_(v,'EndTurn',**t.part())[1].get('message')); 
    if cc: print(t.try_(t.M,'RespondContest',contestId=cc[0]['id'],skill='CONTEST_SKILL_ATHLETICS',roll={'d20Faces':{'faces':[2]}})[0]); 
    t.show('Goblin','Vela'); t.logs(3)

def s26c():
    'a concentration spell cast before the fight begins: damage in the fight'
    t=Table('A07-26c'); ok,j=t.P['Musgo'].try_('CastSpellOutsideCombat',campaignId=t.c,casterCharacterId=t.ch['Musgo'],spellKey='spell:barkskin',slot={'level':2},targetIds=[t.ch['Musgo']],rollInApp=True,idempotencyKey=str(uuid.uuid4())); print('cast outside',ok,ok or why(j))
    t.start(1,at={'Goblin':(6,12)}); t.show('Musgo'); t.to('Goblin'); r=t.dmg('Goblin','basic:0','Musgo',19,sum=6); print('hit',r.get('ap',[None])[0],'windows',[w['kind'] for w in t.wins()]); 
    for w in t.wins(): t.ans(w,d20Face=1)
    t.show('Musgo'); t.set('Musgo',0); t.show('Musgo'); t.save('A07-26c.json')
def s26d():
    'haste over two fights, the caster drops to 0'
    t=Table('A07-26d'); t.start(1); print(t.tcast('Vela','haste',3,['Brasa'])[0],'conc',t.cb('Vela').get('concentrationSpell')); t(t.M,'EndEncounter'); t.start(1); t.set('Vela',0); t.show('Vela','Brasa'); t.save('A07-26d.json')
def s26e():
    'control: one fight, the same hit asks the save'
    t=Table('A07-26e'); t.start(1,at={'Goblin':(6,8)}); t.tcast('Vela','haste',3,['Brasa']); t.to('Goblin'); t.dmg('Goblin','basic:0','Vela',19,sum=6); print('windows',[w['kind'] for w in t.wins()])
if __name__=='__main__': run(globals())
