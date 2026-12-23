# the concentration save is failed with a mistyped die: can the master take it back? also with the damage the app applies
from a09 import *
t=go('conc-undo',n=1,at={'Goblin 1':(12,9),'Goblin':(12,9)}); G=[c['label'] for c in t.enc()['combatants'] if 'Goblin' in c['label']][0]; t.to('Musgo'); print(t.tcast('Musgo','moonbeam',2,origin={'col':6,'row':3})[0]); t.nxt(G)
r=t.atk(G,'basic:1','Musgo',17,t.M)
for x in pds(t): t.try_(t.M,'RollDamage',pendingDamageId=x['id'],typedSum=6); t.try_(t.M,'ApplyPendingDamage',pendingDamageId=x['id'])
print('undoable while the save waits:',bool(t.log().get('undoableEventId')))
print([r_(t.ans(w,d20Face=2,p=t.P['Musgo']),200) for w in t.wins()]); print('zones',len(t.enc().get('zones',[])),'undoable after the save:',bool(t.log().get('undoableEventId')),t.undo()); print('HP',t.cb('Musgo')['hitPointsCurrent']); t.logs(3); t.save('A09-07-lost-concentration-no-undo.json')
