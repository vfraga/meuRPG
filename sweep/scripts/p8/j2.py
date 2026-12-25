from table import *
import art
t = load('x', who='WAZK', content=art.content); c = lambda *a, **k: tr(t.cast, *a, **k)
sp1,sp2=t.keys['spark'],t.keys['tune']

t.fight([('ogre','Og',(8,9)),('orc','O1',(14,9))], first=['A','Z','K','W','Og','O1'], pos={'W':(1,1),'A':(4,10),'Z':(4,7),'K':(4,8)})
print('A slots', t.vit('A')['spellSlots'], 'spells', [(s['spell']['key'],[x['level'] for x in s.get('slots',[])]) for s in t.opts('A','A')['options']['spells']])
r=c('A',sp1,['Og'],lvl=2); show(t,'28 the spark, level 2 slot','AK'); print(short(t.pend(),500)); t.dmg(); show(t,'28 damage','AK'); 
t.nt('A'); r=c('A',sp2,['K'],lvl=1); t.nt('Z'); r=c('Z',sp2,['K'],lvl=1); show(t,'27 both tune K','K'); print([(e['sourceNamePt'],e.get('originPt')) for e in t.cb('K').get('effects',[])])
t.nt('K'); r=tr(t.hit,'K','Og',10,'spell:eldritch-blast'); print(short(r and r['roll'],900)); t.dmg()
t.nt('A'); t.do('A','EndConcentration',combatantId=t.id('A')); print('after A stops', [(e['sourceNamePt'],e.get('originPt')) for e in t.cb('K').get('effects',[])]); t.nt('Z'); t.do('Z','EndConcentration',combatantId=t.id('Z')); print('after Z stops', [(e['sourceNamePt'],e.get('originPt')) for e in t.cb('K').get('effects',[])])
r=c('A','cure-wounds',['K'],lvl=1); r=c('A','faerie-fire',['Og'],lvl=1)
