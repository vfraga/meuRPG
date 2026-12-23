# mk.py [start|none] [hidden]: a table ready for the browser; prints its campaign id
from rig import *
import sys
t=Table('Salao'); 
if len(sys.argv)<2 or sys.argv[1]=='start': t.start(2,at={'Goblin 1':(6,8)})
print(t.c)
