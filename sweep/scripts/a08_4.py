"""A08 batch 4: the same with the phone: first shot by request, then the phone's card for the second one."""
from a08_3 import *
if __name__=='__main__':
    open_log('A08-04-second-shot'); end_any(); rest('LONG',_quiet=True); M.t('SetAmmunition',characterId=N,ammoKey='equipment:crossbow-bolt',quantity=2,_quiet=True); f=Fight([R,N],[(S['shell'],1)],order=['Nilo','Runa'],name='Tiro'); at(f,C,13,7); at(f,'Nilo',5,7); f.to('Nilo'); hit(f,'Nilo',C,'equipment:crossbow-light',18,typed=6,extras=[])
