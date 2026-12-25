"""A10 extra batch 31: a feature that heals, asked for outside a fight; the master's two corrections in its place."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-47-feature-outside'); end_any(); rest('LONG',_quiet=True); f=Fight([R,B],[('monster:goblin',1)],order=['Runa','Bela'],name='x'); f.to('Runa'); a=[(q['action']['key'],q['action'].get('namePt')) for q in f.opts('Runa',r)['options'].get('featureActions',[])]; log('in a fight she has',a); rc=f.c('Runa')['id']; bc=f.c('Bela')['id']; eid=f.id; f.close(); vitals(B,hitPointsCurrent=10,_quiet=True)
    k=[x for x in a if 'emendo' in str(x)][0][0]
    r.t('UseFeature',combatantId=rc,actionKey=k,targetIds=[bc]); r.t('UseFeature',encounterId=eid,combatantId=rc,actionKey=k,targetIds=[bc]); V(B,b)
    r.t('AdjustCharacterVitals',characterId=B,expectedRevision=vit(B)['revision'],hitPointsCurrent=16)
