"""A08 batch 49: a net, a lance and a greatsword: the net's condition and its one attack, the lance near by, a heavy weapon in a gnome's hands; the last blow of a mace."""
from a08_40 import *
import copy
from a08_0 import edit,atk
CL['Bela']=b if 'b' in globals() else PL[1]
if __name__=='__main__':
    open_log('A08-49-odd-weapons'); end_any(); old={}
    def put(cid,ks):
        def fn(s): old[cid]=list(s['weaponKeys']); s['weaponKeys']=ks
        edit(cid,fn)
    put(N,['equipment:net','equipment:mace']); put(R,['equipment:lance','equipment:greatsword']); put(B,['equipment:greatsword','equipment:dagger'])
    try:
        f=Fight([N,R,B],[('monster:goblin',1),('monster:gargoyle',1)],order=['Nilo','Runa','Bela'],name='Rede'); GB=[q['label'] for q in f.e()['combatants'] if 'oblin' in q['label']][0]
        at(f,'Nilo',6,7); at(f,GB,7,7); at(f,G,10,10); at(f,'Runa',10,11); at(f,'Bela',11,10); clear(f)
        for w in ('Nilo','Runa','Bela'): log('   attacks of',w,[{k:v for k,v in a.items() if k!='properties'} for a in f.opts(w,M)['options']['attacks']])
        f.to('Nilo'); mode(f,'Nilo','equipment:net',GB); x=f.attack(n,'Nilo',GB,'equipment:net',17,_quiet=True); log('NET',str(x)[:300] if isinstance(x,Err) else x['roll']); f.settle(); log('   goblin',conds(f,GB),'pending',f.pend('Nilo')); f.tail(1,M); mode(f,'Nilo','equipment:net',GB); x=f.attack(n,'Nilo',GB,'equipment:net',17,_quiet=True); log('second attack of the action',str(x)[:200] if isinstance(x,Err) else x['roll'].get('outcome')); f.settle()
        f.to('Runa'); mode(f,'Runa','equipment:lance',G); mode(f,'Runa','equipment:greatsword',G); f.to('Bela'); mode(f,'Bela','equipment:greatsword',G); mode(f,'Bela','equipment:dagger',G)
    finally:
        for c,k in old.items(): edit(c,lambda s:s.update(weaponKeys=k))
