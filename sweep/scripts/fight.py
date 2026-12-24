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
