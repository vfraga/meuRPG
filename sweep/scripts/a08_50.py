"""A08 batch 50: the net typed with two dice; the gnome's greatsword as rolled; left on for the phone."""
from a08_40 import *
from a08_0 import edit
import a08_49
if __name__=='__main__':
    open_log('A08-50-net'); end_any()
    for c,ks in ((N,['equipment:net','equipment:mace']),(R,['equipment:lance','equipment:greatsword']),(B,['equipment:greatsword','equipment:dagger'])): edit(c,lambda s:s.update(weaponKeys=ks))
    f=Fight([N,R,B],[('monster:goblin',1),('monster:gargoyle',1)],order=['Nilo','Bela','Runa'],name='Rede 2'); GB=[q['label'] for q in f.e()['combatants'] if 'oblin' in q['label']][0]
    at(f,'Nilo',6,7); at(f,GB,7,7); at(f,G,10,10); at(f,'Runa',10,11); at(f,'Bela',11,10); clear(f); f.to('Nilo')
    x=f.do(n,'RollAttack',attackerId=f.c('Nilo')['id'],targetId=f.c(GB)['id'],attackKey='equipment:net',d20Faces=[17,18],_quiet=True); log('NET',str(x)[:300] if isinstance(x,Err) else (x['roll'],x.get('damage'))); f.settle(); log('   goblin',conds(f,GB),f.c(GB).get('hitPointsCurrent'),'pending',f.pend('Nilo')); f.tail(1,M); log('   his economy',f.c('Nilo').get('economy')); f.to('Bela')
