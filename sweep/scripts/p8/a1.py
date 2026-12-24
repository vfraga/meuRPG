from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
def F(**k): t.fight([('goblin','G1',(13,13)),('goblin','G2',(15,14)),('orc','O1',(14,15)),('ogre','Og',(16,12)),('zombie','Z',(12,16))], pos={'B':(13,14),'W':(12,12)}|k)
F()
r = c('W','thunderwave',lvl=1,dir=(1,1)); show(t,'S12 thunderwave SE (B inside)'); dm(t); show(t,'damage'); uncast(t); show(t,'undone')
r = c('W','sleep',lvl=1,at=(14,15)); show(t,'21 sleep'); print(short(r,900))
if any('spell' for _ in [0]):
    asleep=[k for k in ('G1','G2','O1','B') if 'condition:unconscious' in t.cb(k).get('conditions',[])]; print('asleep',asleep)
    if asleep:
        t.to('B'); print('B acts?', short(t.opts('B')['options']['economy']))
        x=[k for k in asleep if k!='B']
        if x and 'B' not in asleep:
            p=t.cb(x[0]); t.put('B',(p['col']+1,p['row'])) ; r=tr(t.hit,'B',x[0],10); print(short(r and r.get('roll'),700)); dm(t); show(t,'hit a sleeper (d20 10)')
F()
r = c('W','lightning-bolt',lvl=3,dir=(1,1)); show(t,'S38 lightning bolt SE'); dm(t); show(t,'damage')
t.to('W')
r = c('W','shatter',lvl=2,at=(16,12)); show(t,'S35 shatter on the ogre corner'); dm(t); show(t,'damage','W')
