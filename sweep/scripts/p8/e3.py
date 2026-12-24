from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(6,9)),('ogre','Og',(8,11)),('goblin','G1',(6,4)),('knight','Kn',(9,8))], first=['W','K','B','D','O1','Og','G1','Kn'], pos={'B':(9,13),'W':(5,9),'K':(2,6),'D':(6,7)})
# armour before, fly, falls
t.to('K'); r=c('K','fly',['B'],lvl=3,pact=True); show(t,'S48 warlock casts fly','KB'); 
t.nt('W'); r=c('W','fly',['B'],lvl=3); show(t,'S48 fly','WB'); print({k:v for k,v in t.cb('B','B').items() if 'peed' in k or 'titude' in k}, short(t.opts('B','B').get('options',{}).get('economy',{}).get('movement')))
t.nt('B'); r=tr(t.walk,'B',(9,12),mode='MOVE_MODE_FLY'); show(t,'B flies','B'); print({k:v for k,v in t.cb('B','B').items() if k in ('airborne','flying','moveMode','altitudeDft','movementLeftFt')})
t.nt('W'); t.do('W','EndConcentration',combatantId=t.id('W')); show(t,'S48 fly ends in the air','WB'); print(short(t.pend(),400)); win(t)
t.settle(); t.nt('W'); r=c('W','web',lvl=2,at=(8,11)); t.nt('W'); r=tr(t.hit,'W','Og',12,'spell:fire-bolt'); print('fire bolt on the webbed ogre', r and (r['roll']['mode'], r['roll']['outcome'], r['roll']['d20'])); t.dmg(); show(t,'fire bolt','W')
r=c('W','misty-step',lvl=2,destination=dict(col=12,row=9)); show(t,'34 misty step','WB')
t.nt('Og'); t.settle(); print('ogre in web', t.cb('Og').get('conditions'), [k for k in t.opts('Og') ], short(t.opts('Og').get('effectActions') or t.opts('Og').get('escapes'),500))
t.nt('W'); r=c('W','blur',lvl=2); show(t,'web gone','WB'); 
