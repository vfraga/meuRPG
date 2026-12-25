"""A08 batch 7: two weapons (Runa); then grapple, drag and shove with one Attack action (Nilo, two attacks) on the goblin and the gargoyle; hits on a prone target near and far."""
from a08_5 import *
def con(f,w,t,pur,face,tface,skill='ATHLETICS',tskill='ACROBATICS',tw=M):
    who=CL.get(w,M); x=f.do(who,'StartContest',initiatorId=f.c(w)['id'],targetId=f.c(t)['id'],purpose='CONTEST_PURPOSE_'+pur,kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_'+skill,roll={'d20Faces':{'faces':[face]}},_quiet=True)
    if isinstance(x,Err): log(f'   {pur} {w} -> {t}: REFUSED',str(x)[:300]); return x
    c=x.get('contest',x); log(f'   {pur} {w} -> {t}',{k:c.get(k) for k in('status','initiatorTotal','outcome')}); cid=c['id']
    y=f.do(tw,'RespondContest',contestId=cid,skill='CONTEST_SKILL_'+tskill,roll={'d20Faces':{'faces':[tface]}},_quiet=True); log('   answered',str(y)[:200] if isinstance(y,Err) else {k:v for k,v in y.get('contest',{}).items() if k in('status','outcome','winnerId')}); return cid
def conds(f,w,who=M): return [q if isinstance(q,str) else (q.get('namePt') or q.get('key')) for q in f.c(w,who).get('conditions',[])]
if __name__=='__main__':
    open_log('A08-07-two-weapons-grapple-shove'); end_any(); rest('LONG',_quiet=True); eq(R,'equipment:crossbow-light',False,r)
    f=Fight([R,N],[('monster:gargoyle',1),('monster:goblin',1)],order=['Runa','Nilo'],name='Agarrar'); at(f,G,8,7); at(f,'Goblin',7,8); at(f,'Nilo',7,7); at(f,'Runa',9,8); f.to('Runa')
    log('## 14 two weapons'); hit(f,'Runa',G,'equipment:shortsword',18,typed=4,show=False); o=f.opts('Runa',r)['options']; log([(a['attack']['key'],a.get('enabled'),{k:v for k,v in a.items() if 'onus' in k},(a.get('reason')or{}).get('code')) for a in o['attacks']])
    hit(f,'Runa',G,'equipment:handaxe',18,typed=4,show=True); log('   and once more'); hit(f,'Runa',G,'equipment:handaxe',18); f.end(r); f.to('Nilo')
    log('## 9 grapple, then shove, with the two attacks'); con(f,'Nilo','Goblin','GRAPPLE',15,3); log('   goblin',conds(f,'Goblin'),conds(f,'Goblin',n)); con(f,'Nilo','Goblin','SHOVE',15,3); sid=[c for c in str(0)]
    s=n('GetContestState',encounterId=f.id,_quiet=True); log('   contest state',str(s)[:700])
