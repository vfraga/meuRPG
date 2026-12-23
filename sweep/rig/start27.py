from rig import *
import sys
from pk import *
class T1(Table):
    def __init__(t,c):
        t.c=c; t.M,*ps=people(); t.P=dict(zip(['Vela','Brasa','Musgo'],ps)); L=t.M('ListCharacters',campaignId=c)['characters']; t.ch={x['name']:x['id'] for x in L if x['name'] in t.P}; t.npc={x['name']:x['id'] for x in L if x['name']=='Goblin'}
t=T1(sys.argv[1]); print(t.ch,t.npc); t.start(1); print(t.turn())
