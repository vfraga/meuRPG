"""A10 extra batch 27: the needle's two damages applied in a fight: the saves asked; three runs."""
from a10_26 import *
if __name__=='__main__':
    open_log('A10-42-needle-in-fight-saves'); end_any(); clean(); 
    for run in (1,2):
        rest('LONG',_quiet=True); log('## run',run); f=Fight([R,B],[('monster:goblin',1)],order=['Bela','Runa'],name='Agulha'); f.to('Bela'); f.cast(b,'Bela','spell:haste',['Runa'],3,_quiet=True); x=needle(f.c('Bela')['id']); log([(q['amount'],q['damageTypePt']) for q in x['damages']])
        for q in x['damages']:
            y=f.do(M,'ApplyPendingDamage',pendingDamageId=q['damageId'],_quiet=True); log('applied',q['amount'],q['damageTypePt'],str(y)[:200] if isinstance(y,Err) else 'ok')
            if run==2: continue
            for w in f.e().get('reactionWindows',[]):
                if not w.get('closedReason') and 'concentrationSave' in w: log('  window for the player',str(w['concentrationSave'])[:200]); b.t('ResolveConcentrationSave',encounterId=f.id,windowId=w['id'],d20Face=12)
        if run==2: 
            ws=[w for w in f.e().get('reactionWindows',[]) if not w.get('closedReason')]; log('both applied before any answer: windows open',len(ws)); 
            for w in ws: log(str(w.get('concentrationSave'))[:200]); y=b.t('ResolveConcentrationSave',encounterId=f.id,windowId=w['id'],d20Face=2)
        f.tail(3,b); f.show('Bela','after',(M,)); f.close()
