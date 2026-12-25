from fight import *
import time
evidence('A14-undo-shield-answers')
f=F('b'); M,J=f.M,f.J
ue=lambda: M('ListCombatLog',quiet=True,encounterId=M.enc).get('undoableEventId') and 'undo offered' or 'NO undo'
if f.cur()!='Goblin 1' or f.c('Goblin 1').get('actionUsed'): f.end(); f.win(); f.to('Goblin 1')
f.put('Goblin 1',11,8); say(f.cur())
def shield():
    for i in range(12):
        x=M.e('RollAttack',attackerId=f.id('Goblin 1'),attackKey='basic:0',targetId=f.id('Sálvia'),rollInApp=True)
        if 'ERR' in x: say(R(x)); return
        w=[w for w in f.e().get('reactionWindows',[]) if 'SHIELD' in w['kind']]
        if w: return w[0]['id'],x['pendingDamage']['id']
        if 'ERR' in f.undo(): return
def slots(): return [v.get('spellSlots') for v in M('GetLiveSession',quiet=True)['vitals'] if v['name']=='Sálvia'][0][0]
w=shield(); say('J1 uses Shield',R(J[0].e('AnswerReaction',windowId=w[0],answer='REACTION_CHOICE_USE',slot=dict(level=1))),ue(),slots(),f.c('Sálvia').get('armorClassBonus')); f.undo(); say(slots(),f.c('Sálvia').get('armorClassBonus'),[x['kind'] for x in f.e().get('reactionWindows',[])],ue()); f.undo(); say(ue())
w=shield(); say('J1 passes at once',R(J[0].e('AnswerReaction',windowId=w[0],answer='REACTION_CHOICE_PASS')),ue()); f.undo(); say([x['kind'] for x in f.e().get('reactionWindows',[])],ue()); 
if f.e().get('reactionWindows'): f.undo()
