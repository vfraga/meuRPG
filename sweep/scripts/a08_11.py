"""A08 batch 11: a young dragon's breath (an area that is no spell) on the party: preview, saves, one damage each, resistance and undo."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-11-breath'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,N,I],[('monster:white-dragon-wyrmling',1)],order=['Nilo','Runa','Ivo'],name='Sopro'); D=[q['label'] for q in f.e()['combatants'] if q['label'] not in('Nilo','Runa','Ivo')][-1]; at(f,D,10,8); at(f,'Nilo',8,8); at(f,'Runa',8,9); at(f,'Ivo',7,8); f.to(D); log(f.cur()['label'])
    o=f.opts(D); s=M('GetTurnOptions',encounterId=f.id,combatantId=f.c(D)['id'],_quiet=True) if 0 else o; A=[q for q in json.loads(json.dumps(o)).get('options',{}).get('creatureActions',[])] ; log(list(o),str([{k:v for k,v in q.items() if k in('key','namePt','usage','area','save')} for q in A])[:900])
    K='monster:white-dragon-wyrmling#cold-breath'; ids=lambda *w:[f.c(q)['id'] for q in w]; HPs=lambda l: log('  ',l,[(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']])
    x=f.do(M,'UseCreatureAction',combatantId=f.c(D)['id'],actionKey=K,direction={'dx':-1,'dy':0},_quiet=True); log(str(x)[:300] if isinstance(x,Err) else str(x.get('result'))[:1500])
