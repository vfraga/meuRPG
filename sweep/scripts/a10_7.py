"""A10 batch 7: the same fight: critical at 0, stabilise, Lesser Restoration, wand, Healing Word and potion at once, one-minute effect past the fight."""
from a10_5 import *
class F2(Fight):
    def __init__(s): s.id=M('GetEncounter',_quiet=True)['encounter']['id']
if __name__=='__main__':
    open_log('A10-10-fight3'); end_any(); rest('LONG',_quiet=True); 
    f=Fight([R,B,D,I,N],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo','Runa','Nilo'],name='Ogro'); O='Ogro'
    c=f.c('Sálvia'); f.hp('Ivo',0); io=f.c('Ivo'); log('Ivo at',io.get('col'),io.get('row'))
    m=M.t('MoveCombatant',encounterId=f.id,combatantId=f.c(O)['id'],col=io.get('col',0)+1,row=io.get('row',0)+1,freePlacement=True) if False else None
    log('## 7 crit at 0'); f.to(O); M.t('AddCharacterEffect',characterIds=[N],catalogKey='condition:poisoned',durationKind='EFFECT_DURATION_KIND_SECONDS',seconds=3600)
    x=f.attack(M,O,'Ivo','basic:1',20); log(str(x)[:400])
    if isinstance(x,Err): x=f.attack(M,O,'Ivo','basic:1',20,d20Face2=19); log(str(x)[:400])
    P=f.pend(O); log('pending',str(P)[:500])
    if P: f.dmg(M,P[0]['id'],rollInApp=True)
    f.show('Ivo','after an ogre critical',(M,i,b)); f.tail(2,b)
    log('## 8 stabilise'); f.to('Bela'); f.hp('Ivo',5); f.hp('Ivo',0); f.show('Ivo','down anew',(M,)); 
    f.to('Sálvia'); o=f.opts('Sálvia',d)['options']; log('player actions',[q['action'].get('namePt') for q in o['standardActions']+o.get('featureActions',[])])
    log('## 17 Lesser Restoration on a poisoned Nilo'); f.show('Nilo','',(M,n)); x=f.cast(d,'Sálvia','spell:lesser-restoration',['Nilo'],2); 
    if not isinstance(x,Err): log(json.dumps(x.get('cast'),ensure_ascii=False)[:600])
    f.show('Nilo','',(M,n)); E_('now'); f.tail(2,b)
    log('## 20 wand'); f.to('Bela'); w=[q for q in items_of(B) if 'wand' in q['key']][0]; log(str(w)[:300]); log(json.dumps([q for q in f.opts('Bela',b)['options']['spells'] if q.get('itemEntryId') or 'item' in json.dumps(q).lower()],ensure_ascii=False)[:700])
