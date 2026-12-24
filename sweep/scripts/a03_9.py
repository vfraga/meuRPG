"""A03 batch 9: level 5: two attacks, +1d8 once a turn, typed; the creature given at a level; undo of the second hit."""
from a03_7 import *
if __name__=='__main__':
    open_log('A03-09-level5'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,N],[('monster:ogre',1),('monster:zombie',1)],order=['Nilo','Runa','Bela']); f.to('Nilo'); g=f.c('Ogro')
    M.t('MoveCombatant',encounterId=f.id,combatantId=g['id'],col=f.c('Nilo')['col'],row=f.c('Nilo')['row']+1,_quiet=True)
    o=f.opts('Nilo',n)['options']; log('economy',o['economy'].get('attacksPerAction'),json.dumps(o['attacks'][0],ensure_ascii=False)[:900])
    g=f.c('Ogro'); nl=f.c('Nilo')
    f.do(n,'MoveCombatant',combatantId=nl['id'],col=g['col']-1,row=g['row']) if abs(g['col']-nl['col'])>1 or abs(g['row']-nl['row'])>1 else None
    log([(c['label'],c['col'],c['row']) for c in f.e()['combatants']])
    for face in (15,16):
        x=f.attack(n,'Nilo','Ogro','equipment:mace',face); P=f.pend('Nilo'); log('pending',json.dumps(P,ensure_ascii=False)[:1200]); 
        for z in P: f.dmg(n,z['id'],rollInApp=True)
        f.tail(1)
    f.show('Ogro','two hits',(M,n)); f.undo(); f.undo(); f.show('Ogro','second hit undone',(M,)); f.show('Nilo','',(n,))
    f.attack(n,'Nilo','Ogro','equipment:mace',17); log('extra again after the undo?',json.dumps(f.pend('Nilo'),ensure_ascii=False)[:900])
