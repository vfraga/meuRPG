"""A08 batch 25: the smith's cannon in the fight; the warlock's longsword with one and with two hands."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-25-cannon-versatile'); end_any(); rest('LONG',_quiet=True); f=Fight([R,I],[('monster:gargoyle',1),(S['shell'],1)],order=['Runa','Ivo'],name='Canhão'); K='Canhão Rúnico'; at(f,G,9,7); at(f,C,11,9); at(f,'Runa',4,6); at(f,K,5,7); at(f,'Ivo',9,8); f.to('Runa'); o=f.opts(K,r); log('   cannon',str({k:v for k,v in f.c(K,r).items() if k not in('id',)})[:700]); log(str([(a['attack']['key'],a['attack'].get('namePt'),a['attack'].get('attackBonus'),a.get('enabled'),a.get('reason')) for a in o['options']['attacks']])); log([(q.get('key'),q.get('labelPt') or q.get('namePt'),q.get('enabled')) for q in o['options'].get('featureActions',[])]); log([(q.get('key'),q.get('labelPt') or q.get('namePt'),q.get('enabled')) for q in f.opts('Runa',r)['options'].get('featureActions',[])])
    f.end(r); f.to('Ivo'); 
    for h in (None,): 
        a=[a for a in f.opts('Ivo',i)['options']['attacks'] if 'longsword' in a['attack']['key']][0]; log('   both weapons in hand',a); eq(I,'equipment:dagger',False,i); a=[a for a in f.opts('Ivo',i)['options']['attacks'] if 'longsword' in a['attack']['key']][0]; log('   dagger away',a)
    hit(f,'Ivo',G,'equipment:longsword',17,typed=10); 
