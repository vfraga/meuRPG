from table import *
"""how close the targets of one spell must stand: hold person (30 ft of each other), slow (a 40 ft cube), hypnotic pattern (a 30 ft cube), faerie fire (a 20 ft cube), by the player"""
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('bandit','A1',(15,1)),('bandit','A2',(15,17))], first=['W','K','D','B','A1','A2'], pos={'W':(9,9),'D':(8,9),'K':(9,8),'B':(3,14)})
print('the two bandits stand 80 ft apart, each 40 ft from the casters')
for w,s,l in (('W','hold-person',3),('W','slow',3),('W','hypnotic-pattern',3),('D','faerie-fire',1)):
    if t.cur()!=w: t.nt(w)
    r=c(w,s,['A1','A2'],lvl=l); print(s, 'taken' if r else 'refused', [x['save']['outcome'][13:] for x in (r or {}).get('cast',{}).get('targets',[])]); t.undo() if r else 0
