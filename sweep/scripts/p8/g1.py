from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
def heal(): [t.hp(k, 30) for k in t.ch]
t.fight([('goblin','G1',(13,13)),('goblin','G2',(15,14)),('orc','O1',(14,15)),('ogre','Og',(16,12)),('zombie','Z',(12,16))], pos={'B':(13,14)})
r = c('W','fireball',lvl=3,at=(14,14)); show(t,'4 fireball, friend inside; ogre 2x2'); win(t); dm(t); show(t,'its damage'); print(t.vit('W')['spellSlots'])
for _ in range(3): print('undo', bool(tr(t.undo)))
show(t,'37 undone'); print(t.vit('W')['spellSlots'], t.vit('B')['hitPointsCurrent'])
# 42 ogre with one square inside; burning hands
t.put('W',(12,12)); r = c('W','burning-hands',lvl=1,dir=(1,1)); show(t,'S11 burning hands SE'); dm(t); show(t,'damage'); tr(t.undo); tr(t.undo)
r = c('W','thunderwave',lvl=1,dir=(1,1)); show(t,'S12 thunderwave SE (B inside)'); dm(t); show(t,'damage'); win(t)
t.to('W'); heal()
r = c('W','sleep',lvl=1,at=(14,15)); show(t,'21 sleep'); print(short(r,1200))
t.to('W'); 
r = c('W','lightning-bolt',lvl=3,dir=(1,1)); show(t,'S38 lightning bolt'); dm(t); show(t,'damage')
