from table import *
"""a hidden mage casts; what the players read"""
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('druid','Dr',(16,9)),('orc','O1',(9,16))], first=['Dr','W','D','K','B','O1'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(5,9)})
t.do('M','SetCombatantHidden',combatantId=t.id('Dr'),hidden=True); t.nt('Dr'); show(t,'',''); 
c('Dr','entangle',lvl=1,at=(4,9),by='M',pact=False); show(t,'a hidden druid entangles','WB'); zones(t,'W')
for k in 'WB':
    e=t.E(k); print(k, 'order', [x['label'] for x in e['combatants']], 'names druid:', 'ruid' in json.dumps(e,ensure_ascii=False).replace('class:druid','').replace('Druida 5',''), 'current', e.get('currentCombatantId','')[:8], t.id('Dr')[:8] in json.dumps(e))
    j=json.dumps(t.log(k),ensure_ascii=False); print(k,'log names the druid', 'Druida' in j, t.id('Dr') in j)
print('windows', [(w.get('kind'),w.get('actorLabel')) for w in t.windows('M')], 'conditions', [(k,t.cb(k).get('conditions')) for k in 'WDB']); t.settle(); show(t,'after the waiting saves','WB'); print([(k,t.cb(k).get('conditions')) for k in 'WDB']); print('zones M', len(t.E().get('zones',[])), 'W', len(t.E('W').get('zones',[]))); print('W effects', [(e['sourceNamePt'],e.get('originPt'),e.get('clockTextPt'),e.get('notePt')) for x in t.E('W')['combatants'] for e in x.get('effects',[])])
