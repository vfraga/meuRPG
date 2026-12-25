from fight import *
import time
evidence('A14-undo-and-shield-wait')
f=F('b'); M,J=f.M,f.J
ue=lambda: M('ListCombatLog',quiet=True,encounterId=M.enc).get('undoableEventId') and 'undo offered' or 'NO undo'
def shield():
    for i in range(12):
        f.M.e('RollAttack',attackerId=f.id('Goblin 1'),attackKey='basic:0',targetId=f.id('Sálvia'),rollInApp=True)
        if [w for w in f.e().get('reactionWindows',[]) if 'SHIELD' in w['kind']]: return True
        if 'ERR' in f.undo(): return False
say('old window:',ue()); f.win(); say('after the pass:',ue()); x=f.undo(); say(ue())
if 'ERR' in x: say('the hit cannot be undone; discard', R(M.e('DiscardPendingDamage',pendingDamageId=(f.e().get('x') or '')))) if 0 else None
if shield():
    t=time.time(); say('fresh window',ue())
    for i in range(9):
        w=[w for w in f.e().get('reactionWindows',[])]; say(round(time.time()-t),'s',ue(),[(x.get('status','')[23:],x.get('unanswered')) for x in w]); 
        if w and w[0].get('unanswered'): break
        time.sleep(5)
