from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('knight','Kn',(9,10)),('orc','O1',(17,10))], first=['D','W','B','K','Kn','O1'], pos={'D':(4,10),'B':(9,14),'W':(6,8),'K':(5,9)})
so=tr(t.D if hasattr(t,'D') else t.P['D'],'characters.v1.CharacterService','GetSummonOptions',campaignId=t.camp,characterId=t.ch['D'],spellKey='spell:conjure-animals'); print(json.dumps(so,ensure_ascii=False)[:1200])
r=c('D','conjure-animals',lvl=3,summon=dict(option=4,creatureKeys=['monster:wolf']*8)) or c('D','conjure-animals',lvl=3,summon=dict(option=3,creatureKeys=['monster:wolf']*8)); show(t,'24/S47 conjure animals','DB'); ids=(r or {}).get('summonedCombatantIds',[])
print([{k:v for k,v in x.items() if k in ('label','initiative','placed','col','row','masterId','ownerCharacterId')} for x in t.E('D')['combatants'] if x['id'] in ids]); print({k:v for k,v in t.E('D').items() if k not in('combatants','map')} .keys(), t.E('D').get('turnGroupIds'))
if ids:
  t.nt('W')
  for _ in range(9):
    g=t.E().get('turnGroupIds',[]); print(t.E().get('currentCombatantId'), len(g))
    if ids[0] in g or t.E().get('currentCombatantId')==ids[0]: break
    t.settle(); t.endturn(); t.settle()
  show(t,'the wolves have the turn','DB')
  for i,wid in enumerate(ids[:3]): tr(t.do,'D','MoveCombatant',combatantId=wid,col=8+i%3,row=11)
  o=t.do('D','GetTurnOptions' ,combatantId=ids[0]) if 0 else tr(t.P['D'],C,'GetTurnOptions',campaignId=t.camp,encounterId=t.enc,combatantId=ids[0]); print(short(o,700))
  E_=t.E('D'); print([ (c['label'],c.get('col'),c.get('row')) for c in E_['combatants']])
  for wid in ids[:3]:
    r=tr(t.do,'D','RollAttack',combatantId=wid,attackerId=wid,targetId=t.id('Kn'),attackKey='monster:wolf#bite',d20Face=17) 
  show(t,'three wolves bite the knight','DB'); print('player rolls', tr(t.do,'D','RollDamage',pendingDamageId=tr(t.P['D'],C,'GetTurnOptions',campaignId=t.camp,encounterId=t.enc,combatantId=ids[0])['pendingDamages'][0]['id'],rollInApp=True) and 1); [tr(t.do,'M','RollDamage',pendingDamageId=p['id'],rollInApp=True) for p in tr(t.M,C,'GetTurnOptions',campaignId=t.camp,encounterId=t.enc,combatantId=ids[1])['pendingDamages']]; show(t,'dmg','DB'); win(t); t.settle()
  t.do('D','EndConcentration',combatantId=t.id('D')); show(t,'concentration ends: the wolves go','DB')
