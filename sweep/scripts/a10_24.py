"""A10 extra batch 24: temporary hit points and rests; a healing word on a creature of a character; the master heals for an absent player."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-39-temporary-hp'); end_any(); rest('LONG',_quiet=True)
    def T(l): 
        for n,c in ((R,r),(B,b)): v=vit(n,c) if 'vit' in globals() else c('GetCharacterVitals',characterId=n,_quiet=True); log(l,str({k:q for k,q in (v.get('vitals',v) or {}).items() if 'emp' in k or 'hitPointsC' in k}))
    vitals(R,hitPointsTemporary=8); vitals(B,hitPointsTemporary=5); T('given by the master'); vitals(R,hitPointsTemporary=3); T('a smaller number by hand')
    rest('SHORT',_quiet=True); T('after a short rest'); rest('LONG',_quiet=True); T('after a long rest')
    r.t('SpendHitDice',characterId=R,faces=8,typedFace=7); 
    vitals(R,hitPointsCurrent=10,_quiet=True); rest('SHORT',_quiet=True); x=r.t('SpendHitDice',characterId=R,faces=8,typedFace=9); x=r.t('SpendHitDice',characterId=R,faces=8,typedFace=8); T('after one die typed 10'); x=M.t('SpendHitDice',characterId=R,faces=8,typedFace=1); T('the master spends for the absent player'); x=b.t('SpendHitDice',characterId=R,faces=8,typedFace=1); T('end')
