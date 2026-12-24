from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('knight','Kn',(9,10)),('orc','O1',(17,10))], first=['D','B','W','K','Kn','O1'], pos={'D':(7,10),'B':(9,14),'W':(6,8)})
def sp(k): return [(s['economy'],s.get('enabled'),s.get('reason'),s.get('slots')) for s in t.opts('D','D')['options']['spells'] if s['spell']['key']=='spell:'+k]
r=c('D','heat-metal',['Kn'],lvl=2); t.dmg(); t.nt('D'); print('heat metal next turn', short(sp('heat-metal'),700)); print(short({k:v for k,v in t.opts('D','D').items() if k!='options'},1500))
r=c('D','heat-metal',['Kn'],lvl=2); show(t,'22 again by casting','D'); print(t.vit('D')['spellSlots'])
t.nt('D'); r=c('D','call-lightning',lvl=3,at=(9,12)); show(t,'31 call lightning beside','DB'); t.dmg(); t.settle(); t.nt('D'); t.settle(); print('CL next turn', t.cb('D').get('concentrating'), short(sp('call-lightning'),700)); 
r=c('D','call-lightning',at=(17,10)); show(t,'31 a second bolt','D'); print(t.vit('D')['spellSlots'])
r=c('D','call-lightning',at=(17,10),lvl=3); show(t,'31 a second bolt with a slot','D'); print(t.vit('D')['spellSlots'])
t.dmg(); t.settle(); t.nt('D'); r=c('D','flaming-sphere',lvl=2,at=(10,12)); t.nt('D'); z=t.E()['zones'][0]['id']; t.put('Kn',(14,10))
print(short(tr(t.do,'D','MoveSpellZone',zoneId=z,origin=dict(col=14,row=10),byCaster=True),500)); win(t); t.settle(); show(t,'39 ram the knight','DB'); t.dmg(); show(t,'dmg','DB'); zones(t); print('econ', short(t.opts('D')['options']['economy'],200))
t.put('W',(8,9)); t.hp('W',0); r=c('D','cure-wounds',['W'],lvl=2); t.put('D',(7,10)); r=c('D','cure-wounds',['W'],lvl=2); show(t,'33 cure wounds level 2 on a fallen','DW'); dm(t); show(t,'33 heals','DWB')
