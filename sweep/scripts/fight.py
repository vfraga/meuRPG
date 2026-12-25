from show import *
R=lambda x:{k:x[k] for k in x if k in('ERR','code','msg','details')} or 'ok'
class F:
    def __init__(s,state): s.name=state; s.ps,s.st=table(state); s.M,s.J=s.ps[0],s.ps[1:]
    def start(s,name,mons,parts=None,**kw):
        r=s.M.t('StartEncounter',name=name,mode=kw.pop('mode','ENCOUNTER_MODE_GRID'),participants=[dict(characterId=c) for c in (parts or s.st['pcs'])],monsters=mons,monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE',**kw)
        if 'ERR' in r: say(r); raise SystemExit
        s.st['enc']=r['encounter']['id']; save(s.st,s.name)
        for p in s.ps: p.enc=s.st['enc']
    def e(s): return s.M('GetEncounter',quiet=True,encounterId=s.M.enc)['encounter']
    def id(s,l): return cid(s.e(),l)
    def c(s,l): return next(c for c in s.e()['combatants'] if c['label']==l)
    def put(s,l,c,r): 
        x=s.M.t('MoveCombatant',encounterId=s.M.enc,combatantId=s.id(l),col=c,row=r,forced=True)
        if 'ERR' in x: say('put',l,x['msg'])
    def begin(s,order,**put):
        for i,p in enumerate(s.J): 
            for c in s.e()['combatants']:
                if c.get('characterId')==s.st['pcs'][i] and c.get('initiative') is None: p.t('SubmitInitiative',encounterId=p.enc,combatantId=c['id'],rollInApp=True)
        for l,(c,r) in put.items(): s.put(l.replace('_',' '),c,r)
        x=s.M.e('BeginCombat'); 
        if 'ERR' in x: say('begin',x['msg'])
        s.turnorder(order)
    def turnorder(s,order):
        ids=[s.id(l) for l in order]; rest=[c['id'] for c in s.e()['combatants'] if c['id'] not in ids]
        x=s.M.e('SetInitiativeOrder',combatantIds=ids+rest); 
        if 'ERR' in x: say('order',x['msg'],x['details'])
    def cur(s): e=s.e(); return next((c['label'] for c in e['combatants'] if c['id']==e.get('currentCombatantId')),None)
    def vit(s,l,**k):
        
        cid_=s.c(l)['characterId']; v=next(v for v in s.M('GetLiveSession',quiet=True)['vitals'] if v['characterId']==cid_)
        return s.M.t('AdjustCharacterVitals',characterId=cid_,expectedRevision=v.get('revision',0),**k)
    def end(s,discard=True):
        e=s.e(); x=s.M.e('EndTurn',expectedCombatantId=e.get('currentCombatantId'),expectedRound=e.get('round'),discardPendingDamage=discard)
        if 'ERR' in x: say('EndTurn',x['msg'],x['details'])
        return x
    def to(s,l,n=20):
        while s.cur()!=l and n: 
            if 'ERR' in s.end(): break
            n-=1
        return s.cur()==l
    def last(s): 
        r=[e for R_ in s.M('ListCombatLog',quiet=True,encounterId=s.M.enc).get('rounds',[]) for e in R_.get('entries',[])]; r.sort(key=lambda e:e['at']); return r
    def undo(s,who=None):
        e=s.e(); k=e.get('undoEventId') or next((x['id'] for x in reversed(s.last()) if x.get('undoable')),None)
        x=(who or s.M).e('UndoLastAction',expectedEventId=k); say('UNDO',R(x)); return x
    def three(s,*who):
        for i in who or (0,1,3): short(s.ps[i].en(),s.ps[i].name)
def _und(s,who=None):
    k=(who or s.M)('ListCombatLog',quiet=True,encounterId=s.M.enc).get('undoableEventId')
    x=(who or s.M).e('UndoLastAction',expectedEventId=k or '00000000-0000-4000-8000-000000000000'); say('UNDO',(who or s.M).name,R(x)); return x
F.undo=_und
def _hp(s,*ls): return {l:(s.c(l).get('hitPointsCurrent'),s.c(l).get('hitPointsTemporary')) for l in ls}
F.hp=_hp
def _att(s,a,key,t,who=None,dmg=True,apply=True,face=None,sum_=None,**kw):
    x=(who or s.M).e('RollAttack',attackerId=s.id(a),attackKey=key,targetId=s.id(t),**({'d20Face':face} if face else {'rollInApp':True}),**kw)
    if 'ERR' in x: say(a,'attacks',t,R(x)); return x
    e=[z for z in s.last() if z['kind'].endswith('ATTACK')][-1]; d=e.get('damage') or {}; pid=(x.get('pendingDamage') or d).get('id'); say(a,'>',t,e.get('outcome','')[15:],e['attackRoll'].get('faces'),e['attackRoll'].get('total'),d.get('status'))
    if any('SHIELD' in w['kind'] and 'OPEN' in w.get('status','') for w in s.e().get('reactionWindows',[])) and getattr(s,'noshield',1): s.win()
    if dmg and pid and d.get('status','').endswith('AWAITING_ROLL'):
        y=(who or s.M).e('RollDamage',pendingDamageId=pid,**({'typedSum':sum_} if sum_ else {'rollInApp':True})); 
        if 'ERR' in y: say('RollDamage',R(y))
        if apply:
            z=s.M.e('ApplyPendingDamage',pendingDamageId=pid); say('apply',R(z)) if 'ERR' in z else 0
    s.pid=pid; return x
F.att=_att
def _cast(s,p,who,key,lv=None,targets=(),dmg=True,roll=None,**kw):
    x=p.e('CastSpell',casterId=s.id(who),spellKey=key,**({'slot':lv if isinstance(lv,dict) else dict(level=lv)} if lv else {}),targets=[t if isinstance(t,dict) else dict(combatantId=s.id(t)) for t in targets],**(roll or {'rollInApp':True}),**kw)
    if 'ERR' in x: say(who,'casts',key,R(x)); return x
    c=x.get('cast') or {}; say(who,'casts',key,[(t.get('targetLabel') or t.get('targetId','')[:4],(t.get('save') or {}).get('outcome','')[13:],(t.get('attack') or {}).get('outcome','')) for t in c.get('targets',[])],{k:str(v)[:200] for k,v in x.items() if k not in('encounter','cast')})
    ids=[ (t.get('pendingDamage') or t.get('damage') or {}).get('id') for t in c.get('targets',[])]; s.casted=c
    if dmg:
        for i in [i for i in ids if i]:
            y=p.e('RollDamage',pendingDamageId=i,rollInApp=True); z=s.M.e('ApplyPendingDamage',pendingDamageId=i); say(' dmg',R(y),R(z))
    return x
F.cast=_cast
def _win(s,answer=True):
    for w in s.e().get('reactionWindows',[]):
        if 'OPEN' not in w.get('status',''): continue
        k=w['kind'][14:]; say('  window',k,w.get('reactorLabel'))
        if not answer: continue
        if k=='EFFECT_SAVE': x=s.M.e('RollEffectSave',windowId=w['id'],rollInApp=True)
        elif 'CONCENTRATION' in k: x=s.M.e('ResolveConcentrationSave',windowId=w['id'],rollInApp=True)
        else: x=s.M.e('AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_PASS')
        say('   master answers',R(x))
F.win=_win
def _to(s,l,n=20):
    while s.cur()!=l and n:
        if 'ERR' in s.end():
            s.win()
            if 'ERR' in s.end(): break
        n-=1
    s.win(); return s.cur()==l
F.to=_to
