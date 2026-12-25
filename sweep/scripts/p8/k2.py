from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','Og',(6,9)),('orc','O1',(13,14))], first=['D','W','K','B','Og','O1'], pos={'W':(4,9),'D':(4,11),'K':(5,8),'B':(5,12)})
who=[k for k in 'WK' if any('vampiric' in s['spell']['key'] for s in (tr(t.opts,k,'M') or {'options':{'spells':[]}})['options'].get('spells',[]))]; print('vampiric', who)
t.hp('W',10); t.hp('B',5); c('D','cure-wounds',['B'],lvl=1); t.settle(); t.dmg(); show(t,'33 D heals B within reach','B')
t.nt('W')
for i in range(4):
    r=c('W','vampiric-touch',['Og'],lvl=3); t.dmg()
    if t.cb('W').get('hitPointsCurrent',0)!=10: break
    t.nt('W')
show(t,'S44 vampiric touch hits: W heals half','WB')
t.nt('D'); c('D','conjure-animals',lvl=3,by='M'); 
# joining: a creature and a character added while it runs; then the area on them
r=tr(t.M,C,'AddMonsters',campaignId=t.camp,encounterId=t.enc,idempotencyKey=idk(),monsters=[dict(creatureKey='monster:goblin',count=2)],monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE'); print(short(r,500)); show(t,'joined','B')
