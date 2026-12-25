"""A03 extra batch 15: the cannon's hit points across rests; a table spell met by Counterspell; two of the same table buff."""
from a10_14 import *
def cr(l): log(l,[(q.get('name'),q.get('creature',{}).get('namePt') if isinstance(q.get('creature'),dict) else None,q.get('hitPointsCurrent'),q.get('hitPointsMax'),q.get('remainingSeconds') or q.get('durationTextPt')) for q in M('ListCharacterCreatures',characterId=R,_quiet=True).get('creatures',[])])
if __name__=='__main__':
    open_log('A03-28-cannon-counterspell'); end_any(); cr('cannon now'); rest('SHORT',_quiet=True); cr('after a short rest'); vitals(R,hitPointsCurrent=35,_quiet=True); rest('LONG',_quiet=True); cr('after a long rest with its owner on their feet')
    log('## counterspell on Têmpera, level 1'); f=Fight([R,B],[('monster:mage',1)],order=['Runa','Bela'],name='Contramágica'); f.to('Runa'); V(R,r); x=f.cast(r,'Runa',S['temper'],['Bela'],1)
    for w in f.e().get('reactionWindows',[]):
        if not w.get('closedReason'): log('window',w['kind'],w.get('reactorLabel')); y=f.do(M,'AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE',slot={'level':3}); log(str(y)[:200] if isinstance(y,Err) else 'answered')
    f.show('Bela','after',(M,b)); f.show('Runa','after',(M,r)); V(R,r); f.tail(3,r); f.tail(2,b)
    log('## the master takes it back'); f.undo(); f.tail(1,M); f.show('Bela','after the undo',(M,)); V(R,r); log('undo',str(f.undo())[:200]); f.show('Bela','after the second undo',(M,)); V(R,r); f.close()
