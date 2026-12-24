from table import *
t = load()
t.fight([('goblin','Gob1',(8,4)),('skeleton','Esq',(4,8)),('goblin','Gob2',(9,4)),('goblin','Gob3',(14,14)),('orc','Orc1',(14,15)),('ogre','Ogro',(8,8))])
c = lambda *a, **k: tr(t.cast, *a, **k)
# S7 acid splash, two targets 5 ft apart; and two far apart
print('far apart', short(c('W','acid-splash',['Gob1','Ogro'])))
r = c('W','acid-splash',['Gob1','Gob2']); print(short(r, 1500)); t.dmg(); show(t,'S7 acid splash','WB'); st(t)
print('UNDO', tr(t.undo) and 'ok'); st(t, only=['Pensa','Goblin'])
# 37: fireball at the wrong square with an ally inside, 4: friend and foes
t.put('B',(13,14))
r = c('W','fireball',lvl=3,at=(14,14)); print(short(r, 3000)); show(t,'S37 fireball','WB'); st(t)
print('pend', short(t.pend())); print(t.dmg()and'dmg ok'); show(t,'after damage','WB',2); st(t); print(t.vit('W')['spellSlots'])
for i in range(4): print('UNDO', bool(tr(t.undo))); 
st(t); print(t.vit('W')['spellSlots'])
