"""A03 extra batch 14: the cannon hurt, rests, its owner down, the druid's cure on it."""
from a10_14 import *
def cr():
    x=r('GetLiveSession',_quiet=True); return [q for k in x if 'reature' in k for q in x[k] if isinstance(q,dict)]
if __name__=='__main__':
    open_log('A03-27-cannon-rests'); 
    def cn(): return [c for c in f.e()['combatants'] if c['label']=='Canhão Rúnico'][0]
    f=Fight([R,D],[('monster:ogre',1)],order=['Runa','Sálvia'],name='Canhão'); log([(c['label'],c.get('hitPointsCurrent')) for c in f.e()['combatants']]); 
    if any(c['label']=='Canhão Rúnico' for c in f.e()['combatants']):
        f.hp('Canhão Rúnico',4); f.to('Sálvia'); x=f.cast(d,'Sálvia','spell:cure-wounds',['Canhão Rúnico'],1,confirmedRules=['MASTER_RULE_REACH']); x=f.cast(d,'Sálvia','spell:healing-word',['Canhão Rúnico'],1); log('cannon',cn().get('hitPointsCurrent'))
        f.hp('Runa',0); f.show('Runa','down',(M,)); f.show('Canhão Rúnico','owner down',(M,r)); f.to('Runa'); o=f.opts('Runa',r); log('owner down, his options',str(o.get('creatureActions') or list(o))[:400])
    f.close(); rest('SHORT',_quiet=True); g=lambda l: log(l,[(q.get('name') or q.get('label') or q.get('namePt'),q.get('hitPointsCurrent')) for q in cr()]); g('after a short rest'); rest('LONG',_quiet=True); g('after a long rest')
