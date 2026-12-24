from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('knight','Kn',(9,10)),('orc','O1',(17,10)),('mage','Ma',(12,16))], first=['D','B','W','K','Kn','O1','Ma'], pos={'D':(7,10),'B':(9,14),'W':(6,8),'K':(5,9)})
def notes(r): print('  keys', list(r['cast'].keys()), short({k:v for k,v in r['cast'].items() if 'ote' in k or 'aster' in k},900)) if r else None
r=c('D','heat-metal',['Kn'],lvl=2); notes(r); t.dmg()
t.nt('W'); r=c('W','dispel-magic',['Kn'],lvl=3); show(t,'32 dispel magic on the knight','WD'); notes(r); t.settle()
t.nt('D'); r=c('D','charm-person',['O1'],lvl=1); show(t,'S22 charm person','DB'); notes(r)
t.nt('K'); t.put('Kn',(6,9)); r=c('K','vampiric-touch',['Kn'],lvl=3,pact=True); show(t,'S44 vampiric touch','KB'); notes(r); t.dmg(); show(t,'dmg','KB')
t.nt('K'); r=c('K','vampiric-touch',['Kn'],lvl=3,pact=True); show(t,'S44 again next turn','K'); print(t.vit('K')['pactSlots']); t.dmg()
t.nt('K'); r=c('K','chill-touch',['Kn']); r=tr(t.hit,'K','Kn',15,'spell:chill-touch'); t.dmg(); show(t,'S2 chill touch','KB'); print(short(t.cb('Kn').get('effects'),500))
t.nt('D'); t.put('O1',(9,13)); print([k for k in t.opts('D')['options'] ]); r=c('D','conjure-animals',lvl=3,summon=dict()); print([ (s['spell']['key'],{k:v for k,v in s.items() if k not in ('spell','slots')}) for s in t.opts('D')['options']['spells'] if 'conjure' in s['spell']['key']])
