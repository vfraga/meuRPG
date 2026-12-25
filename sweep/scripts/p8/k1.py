from table import *
"""Ray of Enfeeblement: the effect whole, and the save that ends it"""
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.nt('W'); 
for i in range(5):
    c('W','ray-of-enfeeblement',['Og'],lvl=2)
    if t.cb('Og').get('effectLabels'): break
    t.nt('W')
e=[e for e in t.cb('Og').get('effects',[])]; print(json.dumps(e,ensure_ascii=False)[:1500])
for i in range(8):
    t.nt('Og'); t.settle(); t.nt('K'); print('Og', t.cb('Og').get('effectLabels'), 'W concentrates on', t.cb('W').get('concentrationSpell'))
    if not t.cb('Og').get('effectLabels'): break
show(t,'after','WB')
