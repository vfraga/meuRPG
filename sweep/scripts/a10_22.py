"""A10 extra batch 22: the sting's save offered to the master, on Sálvia; and what of the poison is left after the fight."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-37-sting-rider'); end_any(); f=Fight([R,D],[('monster:pseudodragon',1)],order=['Runa','Sálvia'],name='Ferrão'); O='Pseudodragão'; f.to(O); f.attack(M,O,'Sálvia','basic:1',19,confirmedRules=['MASTER_RULE_REACH'],_quiet=True); f.settle(); P=f.pend(O); f.dmg(M,P[0]['id'],typedSum=2); f.do(M,'ApplyPendingDamage',pendingDamageId=P[0]['id'],_quiet=True); e=f.e(); log('encounter keys',list(e)); 
    for k in e:
        if 'ider' in k or 'emind' in k or 'ffer' in k: log(k,json.dumps(e[k],ensure_ascii=False)[:1500])
    log('windows',json.dumps([q for q in e.get('reactionWindows',[]) if not q.get('closedReason')],ensure_ascii=False)[:1500])
    r=e['hitRiders'][0]; x=f.do(M,'UseHitRider',riderId=r['id'],choice='HIT_RIDER_CHOICE_APPLY'); f.settle(); f.show('Sálvia','after the offer',(M,d)); f.tail(1,d)
    n=0
    while not f.c('Sálvia').get('conditions') and n<7:
        n+=1; f.hp('Sálvia',24); f.end(M); f.to(O); f.attack(M,O,'Sálvia','basic:1',19,confirmedRules=['MASTER_RULE_REACH'],_quiet=True); f.settle(); P=f.pend(O); f.dmg(M,P[0]['id'],typedSum=2,_quiet=True); f.do(M,'ApplyPendingDamage',pendingDamageId=P[0]['id'],_quiet=True); f.do(M,'UseHitRider',riderId=f.e()['hitRiders'][0]['id'],choice='HIT_RIDER_CHOICE_APPLY',_quiet=True); f.settle(); f.tail(1,M)
    f.show('Sálvia','poisoned',(M,d)); log('effects in the fight',json.dumps([(q['targetLabels'],q['sourceNamePt'],q.get('clockTextPt'),q['durationKind']) for q in M('ListLastingEffects',encounterId=f.id,_quiet=True).get('effects',[])],ensure_ascii=False))
    f.close(); E_('after the fight')
