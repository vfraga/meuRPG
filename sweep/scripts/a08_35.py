"""A08 batch 35: the quasit's claw until a save fails: the poison damage, the condition, the smith's page; then the same on the one immune to poison."""
from a08_33 import *
if __name__=='__main__':
    open_log('A08-35-quasit-fail'); CF=['MASTER_RULE_ACTION_USED','MASTER_RULE_ATTACKS_USED']; f=F2(); f.hp('Nilo',38); f.to('Quasit')
    def claw(t):
        x=f.attack(M,'Quasit',t,'basic:0',19,confirmedRules=CF,_quiet=True); f.settle(); [f.dmg(M,p['id'],typedSum=2,_quiet=True) for p in f.pend('Quasit')]; [f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend('Quasit')]; return str(x)[:200] if isinstance(x,Err) else [h['id'] for h in f.e().get('hitRiders',[]) if h['targetId']==f.c(t)['id']]
    for k in range(14):
        h=claw('Nilo')
        if not isinstance(h,list) or not h: log('   no rider',h); break
        f.do(M,'UseHitRider',riderId=h[0],choice='HIT_RIDER_CHOICE_APPLY',_quiet=True); r_=M('ListCombatLog',encounterId=f.id,_quiet=True); es=sorted([q for z in r_['rounds'] for q in z['entries'] if 'RIDER' in q['kind']],key=lambda q:q['at']); 
        if 'SAVED' not in es[-1]['hitRider']['result']: log(str(es[-1]['hitRider'])); break
        f.hp('Nilo',38)
    log('   pending',[(p['status'][15:],p.get('diceCount'),p.get('diceSides'),p.get('damageTypePt')) for p in f.pend('Quasit')],conds(f,'Nilo'),f.c('Nilo')['hitPointsCurrent'])
    y=f.do(M,'MoveCombatant',combatantId=f.c(C)['id'],col=8,row=4,_quiet=True); log('## the immune one',claw(C),'reminder',str({k:v for k,v in f.e().items() if 'emind' in k})[:300]); f.tail(1,M)
