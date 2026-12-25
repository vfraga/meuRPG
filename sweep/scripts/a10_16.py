"""A10 batch 16: Bela, who keeps haste on Runa from before the fight, joins it late, is hurt, and loses the concentration."""
from a10_14 import *
open_log('A10-27b-joins'); f=F2(); f.do(M,'AddCombatants',participants=[{'characterId':B}]); c=f.c('Bela'); log({k:c.get(k) for k in('label','initiative','state')}); 
if 'initiative' not in c: x=f.do(b,'SubmitInitiative',combatantId=c['id'],d20Face=10); 
f.show('Bela','joined',(M,b,r)); f.to('Goblin'); f.attack(M,'Goblin','Bela','basic:0',19,confirmedRules=['MASTER_RULE_REACH']); f.settle(); P=f.pend('Goblin'); 
if P: f.dmg(M,P[0]['id'],typedSum=6); M.t('ApplyPendingDamage',encounterId=f.id,pendingDamageId=P[0]['id'],_quiet=True)
w=[q for q in f.e().get('reactionWindows',[]) if not q.get('closedReason')]; log('windows',str(w)[:400])
for q in w:
    if 'concentrationSave' in q: b.t('ResolveConcentrationSave',encounterId=f.id,windowId=q['id'],d20Face=2)
f.show('Bela','failed',(M,b)); f.show('Runa','haste gone?',(M,r)); f.tail(3,r); f.close(); E_('after'); V(R,r); V(B,b)
