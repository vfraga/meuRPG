"""A08 batch 29: the same table creature as the master's own monster: the added ranged attack, twice in one action."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-29-npc-cannon'); end_any(); rest('LONG',_quiet=True); f=Fight([R,I],[('creature:canhao-runico@mesa',1)],order=['Runa','Ivo'],name='Canhão inimigo'); K=[q['label'] for q in f.e()['combatants'] if 'Canh' in q['label'] and q.get('ownerCharacterId') is None][0]; at(f,K,9,7); at(f,'Runa',4,6); at(f,'Ivo',7,9); f.to(K); log(K,[(a['attack']['key'],a['attack']['namePt'],a['attack'].get('attackBonus')) for a in f.opts(K)['options']['attacks']])
    A=[a['attack']['key'] for a in f.opts(K)['options']['attacks'] if 'Raio' in a['attack']['namePt']][0]
    for k in range(3):
        x=f.attack(M,K,'Ivo',A,5,_quiet=True); log('   shot',k+1,str(x)[:230] if isinstance(x,Err) else x['roll'].get('outcome'))
