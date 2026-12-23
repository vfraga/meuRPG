# pk.py <campaign>: what the server says of the open windows and the turn, now
from rig import *
import sys
class T0(Table):
    def __init__(t,c):
        t.c=c; t.M,*ps=people(); t.P=dict(zip(['Vela','Brasa','Musgo'],ps)); e=t.enc(); t.e=e['id']; t.ch={c['label']:c.get('characterId') for c in e['combatants'] if c.get('kind')=='COMBATANT_KIND_PLAYER'}
if __name__=='__main__':
    t=T0(sys.argv[1]); print(J(t.wins(),1500)); t.show('Vela','Goblin 1'); t.logs(3)
