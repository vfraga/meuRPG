from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('knight','Kn',(9,10)),('orc','O1',(17,10)),('mage','Ma',(12,16))], first=['D','W','B','K','Kn','O1','Ma'], pos={'D':(7,10),'B':(9,14),'W':(6,8),'K':(5,9)})
r=c('D','heat-metal',['Kn'],lvl=2); t.dmg()
t.nt('W'); r=c('W','dispel-magic',['Kn'],lvl=3); show(t,'32 dispel magic on the knight held by heat metal','WD'); t.settle(); print(short(r and r.get('cast'),600))
t.nt('D'); t.put('O1',(9,13)); r=c('D','charm-person',['Ma'],lvl=1); show(t,'S22 charm person','DB')
t.nt('W'); t.put('Kn',(6,9)); r=c('W','vampiric-touch',['Kn'],lvl=3); show(t,'S44 vampiric touch','WB'); t.dmg(); show(t,'dmg','WB')
t.nt('W'); print('later turn', t.vit('W')['spellSlots'], [ (s['economy'],s.get('slots')) for s in t.opts('W','W')['options']['spells'] if 'vampiric' in s['spell']['key']])
t.nt('K'); print([s['spell']['key'] for s in t.opts('K','K')['options']['spells']]); r=tr(t.hit,'K','Kn',15,'spell:chill-touch'); t.dmg(); show(t,'S2 chill touch','KB'); print(short(t.cb('Kn').get('effects'),500))
t.nt('D'); print([ {k:v for k,v in s.items() if k!='slots'} for s in t.opts('D','D')['options']['spells'] if s['spell']['key'].split(':')[1] in ('conjure-animals','produce-flame','shillelagh')])
r=c('D','conjure-animals',lvl=3,summon=dict(option=4,creatureKeys=['monster:wolf']*8)); show(t,'24/S47 conjure animals','DB'); print(short(r,300)); ids=(r or {}).get('summonedCombatantIds',[]); print(ids)
for w in 'DM':
  print(w, [ {k:v for k,v in x.items() if k in ('id','label','initiative','placed','col','row','ownerCharacterId','turnGroupId')} for x in t.E(w)['combatants'] if x['id'] in ids])
