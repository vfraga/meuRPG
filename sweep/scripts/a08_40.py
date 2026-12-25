"""A08 batch 40: one single short sword and nothing else light in hand: the bonus attack; the bolt of an undone shot; the once-a-turn dice taken out of a damage by the master, then the next hit."""
from a08_9 import *
clear=lambda f:[f.do(M,'DeclineOpportunity',opportunityOfferId=q['id'],_quiet=True) for q in f.e().get('opportunityOffers',[])]
bolts=lambda c:[(a.get('ammunition') or a['attack'].get('ammunition')) for a in []]
if __name__=='__main__':
    open_log('A08-40-single-sword-extra-out'); end_any(); rest('LONG',_quiet=True); [eq(R,k,False,r) for k in ('equipment:handaxe','equipment:crossbow-light',HM)]; eq(N,'equipment:crossbow-light',True,n); M.t('SetAmmunition',characterId=N,ammoKey='equipment:crossbow-bolt',quantity=5,_quiet=True); f=Fight([R,N],[('monster:gargoyle',1)],order=['Runa','Nilo',G],name='Uma espada'); at(f,'Runa',7,7); at(f,'Nilo',4,4); at(f,G,8,7); clear(f); f.to('Runa')
    hit(f,'Runa',G,'equipment:shortsword',18,typed=3,show=False); log([(a['attack']['key'],a.get('enabled'),a.get('bonusRule')) for a in f.opts('Runa',r)['options']['attacks']]); hit(f,'Runa',G,'equipment:shortsword',18,typed=3,show=False); f.end(r); f.to('Nilo'); am=lambda: [q.get('itemUse',{}).get('left') for z in M('ListCombatLog',encounterId=f.id,_quiet=True)['rounds'] for q in z['entries'] if 'AMMUN' in q['kind']]
    log('## the bolt'); hit(f,'Nilo',G,'equipment:crossbow-light',2,show=False); log('   left',am()); f.undo(); log('   after undo',am()); hit(f,'Nilo',G,'equipment:crossbow-light',18,extras=[GC],parts=[{'partKey':'weapon','sum':4},{'partKey':GC,'sum':5}],show=False); log('   left',am(),f.c(G)['hitPointsCurrent'])
    P=[p for p in f.pend('Nilo')]; ids=[p['id'] for p in P] ; 
    L=M('ListCombatLog',encounterId=f.id,_quiet=True); q=[x for z in L['rounds'] for x in z['entries'] if x['kind'].endswith('ATTACK') and x.get('damage',{}).get('parts')][0]; log('   the damage',str(q.get('damage'))[:700]); print('IDS',ids,q['id'],q.get('damage',{}).get('id'))
