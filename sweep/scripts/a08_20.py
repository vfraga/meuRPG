"""A08 batch 20: a monster's hit on the smith, his reaction window passed, the damage, and how far the master's undo goes back; the same on the warlock, who has no window."""
from a08_9 import *
def u1(f,l):
    U=M('ListCombatLog',encounterId=f.id,_quiet=True); z=U.get('undoableEventId'); u=M.t('UndoLastAction',encounterId=f.id,expectedEventId=z,_quiet=True) if z else 'nothing to undo'; log('  ',l,str(u)[:110] if isinstance(u,(Err,str)) else 'ok',[(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']],'gargoyle acted',f.c(G).get('actionUsed',False),'pending',[p['status'][15:] for p in f.pend(G)]); return z
if __name__=='__main__':
    open_log('A08-20-undo-after-window'); 
    for who,cl in (('Nilo',n),('Ivo',i)):
        end_any(); rest('LONG',_quiet=True); f=Fight([N,I],[('monster:gargoyle',1)],order=[G,'Nilo','Ivo'],name='Janela'); at(f,G,8,7); at(f,'Nilo',7,7); at(f,'Ivo',8,8); f.to(G); o=f.opts(G)['options']['attacks'][0]['attack']; log('##',who,o['key'],o.get('attackBonus'),[ (d.get('diceCount'),d.get('diceSides'),d.get('bonus')) for d in o.get('damage',[])] if isinstance(o.get('damage'),list) else str(o.get('damage'))[:200])
        x=f.attack(M,G,who,o['key'],18,_quiet=True); log('   windows',[(w['kind'],w['status'],w['reactorLabel']) for w in f.e().get('reactionWindows',[])]); f.settle()
        for p in f.pend(G): y=f.dmg(M,p['id'],typedSum=3,_quiet=True); log('   damage',str(y)[:200] if isinstance(y,Err) else y['pendingDamage'].get('status'))
        log('   windows',[(w['kind'],w['status']) for w in f.e().get('reactionWindows',[])]); f.settle(); log([(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']])
        for k in range(4):
            if not u1(f,f'undo {k+1}'): break
