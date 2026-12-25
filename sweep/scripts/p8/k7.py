from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(12,9))], first=['D','W','B','K','O1'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(5,9)})
t.hp('W',0); print('W', t.cb('W').get('state'), t.cb('W').get('hitPointsCurrent')); r=c('D','healing-word',['W'],lvl=1); print(short(r and r['cast'],700)); print(short(t.pend(),300)); t.dmg(); print('W', t.cb('W').get('state'), t.cb('W').get('hitPointsCurrent')); show(t,'33','W')
t.nt('D'); print({k:v for k,v in t.opts('D','D')['options'].items() if k not in('spells','attacks')}.keys())
o=[s for s in t.opts('D','D')['options']['spells'] if 'conjure' in s['spell']['key']][0]; print(json.dumps({k:v for k,v in o.items() if k!='spell'},ensure_ascii=False)[:700]); print(short(o['spell'],900))
# a creature joins the running fight, and moonbeam catches it
r=t.M(C,'AddMonsters',campaignId=t.camp,encounterId=t.enc,idempotencyKey=idk(),creatureKey='monster:goblin',count=1); g=[x for x in t.E()['combatants'] if x['label'].startswith('Goblin')][0]; t.lab['G9']=g['id']; t.put('G9',(8,8)); print('joined', g['label'], g.get('initiative')); c('D','moonbeam',lvl=2,at=(8,8)); 
if 'initiative' not in t.cb('G9'): tr(t.M,C,'SubmitInitiative',campaignId=t.camp,encounterId=t.enc,combatantId=g['id'],idempotencyKey=idk(),rollInApp=True)
print(t.cb('G9').get('col'),t.cb('G9').get('row')); t.put('G9',(12,12)); t.put('G9',(8,8)); t.nt('G9'); t.settle(); t.dmg(); show(t,'the goblin that joined begins its turn in the moonbeam','W')
