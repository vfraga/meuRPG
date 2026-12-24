from table import *
t = load()
t.fight([('goblin','Gob1',(8,4)),('goblin','Gob2',(9,4)),('orc','Orc1',(8,8)),('ogre','Ogro',(12,8))])
print(t.line())
for k in 'WKD':
    o = t.opts(k); print(k, [(s['spell']['key'][6:], 'on' if s.get('enabled') else s.get('reason')) for s in o['options']['spells']])
r = t.cast('W','fire-bolt',['Gob1']); print(short(r)); print(t.line())
