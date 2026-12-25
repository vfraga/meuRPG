"""A08 batch 46: a red dragon's breath (Dexterity): the warlock stands right behind the smith; the same line for a spell of the wizard; fire resistance of the warlock."""
from a08_40 import *
if __name__=='__main__':
    open_log('A08-46-breath-cover'); end_any(); rest('LONG',_quiet=True); f=Fight([N,I],[('monster:red-dragon-wyrmling',1)],order=['Nilo','Ivo'],name='Fogo'); D=[q['label'] for q in f.e()['combatants'] if 'rag' in q['label']][0]; at(f,'Ivo',6,8); at(f,'Nilo',7,8); at(f,D,9,8); clear(f); f.to(D); ts=[(u['label'],u.get('cover'),u.get('coverSource')) for T in f.opts(D).get('attackTargets',[]) for u in T['targets']]; log('   an attack of the dragon reads cover',ts); M.t('SetTargetCover',_quiet=True) if 0 else None
    x=f.do(M,'UseCreatureAction',combatantId=f.c(D)['id'],actionKey='monster:red-dragon-wyrmling#fire-breath',direction={'dx':-1,'dy':0},_quiet=True)
    if isinstance(x,Err): log(str(x)[:300])
    else:
        for t in x['result']['targets']: log('  ',[q['label'] for q in f.e()['combatants'] if q['id']==t['combatantId']],{k:v for k,v in t.items() if k in('cover',)},t['save'])
        P=[p for p in f.pend(D)]; f.do(M,'RollDamage',pendingDamageId=P[0]['id'],typedSum=20,_quiet=True); [f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend(D)]; f.settle(); [f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend(D)]; f.settle(); log([(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']]); f.tail(1,M)
