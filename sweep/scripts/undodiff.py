from fight import *
VOL={'revision','updatedAt','undoEventId','undoableEventId','serverTime','version','at','expiresAt','logRevision','lastEventId','etag'}
def flat(x,p=''):
    if isinstance(x,dict):
        r={}
        for k,v in x.items():
            if k not in VOL: r.update(flat(v,p+'.'+k))
        return r
    if isinstance(x,list):
        r={}
        for i,v in enumerate(x):
            k=(v.get('label') or v.get('name') or v.get('id') or v.get('key') or i) if isinstance(v,dict) else i
            r.update(flat(v,f'{p}[{k}]'))
        return r
    return {p:x}
def snap(f): 
    a=flat(f.e(),'E'); a.update(flat(f.M('GetLiveSession',quiet=True)['vitals'],'V')); a.update(flat(f.J[1]('GetEncounter',quiet=True,encounterId=f.M.enc)['encounter'],'J2')); return a
def uid(f): return f.M('ListCombatLog',quiet=True,encounterId=f.M.enc).get('undoableEventId')
def check(f,name,act):
    a=snap(f); u0=uid(f); r=act(); err=[x for x in (r if isinstance(r,list) else [r]) if isinstance(x,dict) and 'ERR' in x]
    if err: say('NOT RUN',name,err[0]['msg'],err[0].get('details')); 
    m=snap(f); ch=sorted(k for k in set(a)|set(m) if a.get(k)!=m.get(k)); n=0
    while n<8:
        u=uid(f)
        if not u or u==u0: break
        x=f.M.e('UndoLastAction',expectedEventId=u); 
        if 'ERR' in x: say('  undo',R(x)); break
        n+=1
    b=snap(f); d=sorted(k for k in set(a)|set(b) if a.get(k)!=b.get(k))
    if not err or ch: say('SAME ' if not d else 'DIFF ',name,'| changed',len(ch),'| undos',n,'|',[k[-38:] for k in ch][:5],'|',[(k,str(a.get(k))[:60],str(b.get(k))[:60]) for k in d][:12])
