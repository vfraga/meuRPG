from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(8,10)),('ogre','Og',(12,12)),('goblin','G1',(6,4)),('orc','O2',(14,4))], first=['K','W','B','D','O1','Og','G1','O2'], pos={'B':(3,5),'W':(2,5),'K':(2,6)})
r=c('K','invisibility',['W'],lvl=3,pact=True); show(t,'24 invisibility','KWB')
t.to('W'); r=tr(t.hit,'W','G1',8,'spell:ray-of-frost'); print(short(r and r['roll'],600)); t.dmg(); show(t,'24 the invisible W attacks','WKB'); print('K conc', t.cb('K').get('concentrating')); 
r=c('W','misty-step',lvl=2,destination=dict(col=5,row=9)); show(t,'34 misty step after a cantrip','WB')
t.to('W'); r=c('W','mirror-image',lvl=2); show(t,'S32 mirror image','WB'); print(short(t.cb('W','B').get('effectLabels')))
t.to('O1'); t.put('O1',(6,9)); r=tr(t.hit,'O1','W',14,by='M'); print(short(r and {k:v for k,v in r.items() if k!='encounter'},900)); show(t,'S32 orc attacks W','WB'); t.settle(); dm(t); show(t,'','WB')
t.to('W'); t.settle(); r=c('W','blur',lvl=2); show(t,'S33 blur','WB'); t.to('O1'); r=tr(t.hit,'O1','W',14,by='M'); print(short(r and r['roll'],700)); t.settle(); dm(t); t.settle()
t.to('W'); t.settle(); r=c('W','slow',['O1','O2','Og','G1'],lvl=3); show(t,'S41 slow on creatures far apart','WB'); print(short(t.cb('O1').get('effects'),900))
t.to('O1'); show(t,'orc slowed turn'); r=tr(t.walk,'O1',(6,6),by='M'); t.endturn(); win(t,'MW'); t.settle(); show(t,'S41 save at the end','WB')
t.to('W');  r=c('W','hypnotic-pattern',['O1','O2'],lvl=3); show(t,'S42 hypnotic (replaces slow)','WB')
