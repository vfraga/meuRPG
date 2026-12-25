from table import *
"""a fight ready for the browser on table t: the druid's turn"""
t = load(sys.argv[1]); t.fight([('orc','O1',(12,9)),('goblin','G1',(13,10)),('knight','Kn',(6,11))], first=(sys.argv[2] if len(sys.argv)>2 else 'DWKB'), pos={'W':(3,8),'D':(4,10),'K':(2,6),'B':(5,11)}) if 0 else t.fight([('orc','O1',(12,9)),('goblin','G1',(13,10)),('knight','Kn',(6,11))], first=list(sys.argv[2] if len(sys.argv)>2 else 'DWKB')+['O1','G1','Kn'], pos={'W':(3,8),'D':(4,10),'K':(2,6),'B':(5,11)})
print(t.cur())
