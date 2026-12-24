import sys
from a03_7 import *
open_log(sys.argv[1]); f=Fight.__new__(Fight); f.id=M('GetEncounter',_quiet=True)['encounter']['id']; log('turn of',f.cur()['label'])
for x in sys.argv[2:]: f.show(x,'',(M,r,b))
f.tail(4); f.tail(2,b)
