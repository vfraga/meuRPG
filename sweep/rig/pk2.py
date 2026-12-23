from a09 import *
from pk import T0
import sys
t=T0(sys.argv[1]); o=t.opt('Musgo',t.M); print(J(o.get('pendingDamages',[]),900)); o=t.opt('Musgo'); print(J(o.get('pendingDamages',[]),900)); print(t.hp(t,'Goblin 1') if 0 else ''); t.logs(2)
