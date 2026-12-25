"""A08 batch 16: the one magic handaxe thrown at 6 squares, then used beside him in the same turn; the second hit goes to the gargoyle next to him."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-16-thrown-axe'); end_any(); rest('LONG',_quiet=True); f=Fight([R,N],[('monster:gargoyle',1),('monster:goblin',1)],order=['Nilo','Runa'],name='Arremesso'); at(f,G,12,7); at(f,'Goblin',8,7); at(f,'Nilo',7,7); f.to('Nilo')
    at(f,'Goblin',13,12); mode(f,'Nilo',HX,G); hit(f,'Nilo',G,HX,[16,15],typed=3,extras=[]); at(f,'Goblin',8,7); mode(f,'Nilo',HX,'Goblin'); log('## the same axe, now at the goblin beside him'); hit(f,'Nilo','Goblin',HX,16,typed=3,extras=[]); f.tail(3,n)
