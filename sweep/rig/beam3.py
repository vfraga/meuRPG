from a09 import *
from pk import T0
t=T0(open('/tmp/o/last.c').read().strip()); print(t.undo()); e=t.enc(); print('zones',len(e.get('zones',[])),[w['kind'] for w in t.wins()]); print(J(t.cb('Musgo'),500))
