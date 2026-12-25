"""A08 batch 51: the net on the smith's own turn, the damage left waiting for the phone."""
from a08_50 import *
if __name__=='__main__':
    open_log('A08-51-net-waits'); end_any(); edit(N,lambda s:s.update(weaponKeys=['equipment:net','equipment:mace'])); f=Fight([N,B],[('monster:goblin',1)],order=['Nilo','Bela'],name='Rede 3'); GB=[q['label'] for q in f.e()['combatants'] if 'oblin' in q['label']][0]; at(f,'Nilo',6,7); at(f,GB,7,7); at(f,'Bela',12,12); clear(f); f.to('Nilo'); x=f.do(n,'RollAttack',attackerId=f.c('Nilo')['id'],targetId=f.c(GB)['id'],attackKey='equipment:net',d20Faces=[17,18],_quiet=True); log('NET',str(x)[:200] if isinstance(x,Err) else x['roll'].get('outcome'))
