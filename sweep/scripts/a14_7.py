from fight import *
import time
evidence('A14-undo-and-shield-wait-2')
f=F('b'); M,J=f.M,f.J
ue=lambda: M('ListCombatLog',quiet=True,encounterId=M.enc).get('undoableEventId') and 'undo offered' or 'NO undo'
def pend(): 
    r=M('GetTurnOptions',quiet=True,encounterId=M.enc,combatantId=f.id('Goblin 1')); return [str(v)[:300] for k,v in r.items() if 'ending' in k]
say(pend()); say([k for k in f.e() if 'pend' in k.lower()])
# finish: next turn, then a fresh one next round
f.end(); f.win(); say(f.cur()); f.to('Breu'); f.to('Goblin 1'); f.put('Goblin 1',11,8); say(f.cur())
pid=None
for i in range(12):
    x=M.e('RollAttack',attackerId=f.id('Goblin 1'),attackKey='basic:0',targetId=f.id('Sálvia'),rollInApp=True)
    if [w for w in f.e().get('reactionWindows',[]) if 'SHIELD' in w['kind']]: pid=x['pendingDamage']['id']; break
    if 'ERR' in f.undo(): break
t=time.time(); say('fresh window',ue())
for i in range(9):
    w=f.e().get('reactionWindows',[]); say(round(time.time()-t),'s',ue(),[(x.get('status','')[23:],x.get('unanswered')) for x in w])
    if w and w[0].get('unanswered'): break
    time.sleep(5)
f.win(); say('passed',ue()); say('damage',R(M.e('RollDamage',pendingDamageId=pid,rollInApp=True)),ue()); say('apply',R(M.e('ApplyPendingDamage',pendingDamageId=pid)),f.hp('Sálvia'),ue()); f.win()
for i in range(4):
    x=f.undo(); say(f.hp('Sálvia'),ue(),(f.last()[-1].get('damage') or {}).get('status'))
    if 'ERR' in x: break
