from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','Og',(6,9)),('orc','O1',(13,14))], first=['W','D','K','B','Og','O1'], pos={'W':(5,9),'D':(4,11),'K':(5,6),'B':(5,12)})
t.hp('W',10)
for i in range(3):
    r=c('W','vampiric-touch',['Og'],lvl=3); t.dmg()
    if t.cb('W').get('hitPointsCurrent',0)!=10: break
    t.nt('W')
show(t,'S44 vampiric touch','WB'); print('W', t.cb('W').get('hitPointsCurrent')); t.nt('W'); print('ways', [a.get('key') or a.get('attackKey') for a in t.opts('W','W')['options'].get('attacks',[])]); 
if t.vit('W')['spellSlots'][2].get('used',0)<2: r=tr(t.hit,'W','Og',15,'spell:vampiric-touch')
# joining: goblins added while it runs, then the fireball of the next round takes them
import inspect; print([m for m in open('../../../proto/meurpg/play/v1/combat.proto').read().split() if m.startswith('Add') and m.endswith('Request')][:8])
