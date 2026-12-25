from a08_9 import *
if __name__=='__main__':
    open_log('A08-14-breath-end'); f=F2(); D='Filhote de dragão branco'; HPs=lambda l: log('  ',l,'round',f.e().get('round'),f.cur()['label'],[(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']])
    w=f.e()['reactionWindows'][0]['id']; log(str(f.do(i,'AnswerReaction',windowId=w,answer='REACTION_CHOICE_PASS',_quiet=True))[:80])
    for p in [p for p in f.pend(D) if p['status'].endswith('ROLLED')]: y=f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True); log('   the third:',str(y)[:200] if isinstance(y,Err) else 'applied')
    HPs('all three'); f.settle()
    for k in range(6):
        f.end(M); f.to(D); HPs('turn'); x=f.do(M,'UseCreatureAction',combatantId=f.c(D)['id'],actionKey='monster:white-dragon-wyrmling#cold-breath',direction={'dx':-1,'dy':0},_quiet=True); log('   round',f.e().get('round'),'breath',str(x)[:130] if isinstance(x,Err) else 'used',[q for q in f.e().get('combatants') if q['label']==D][0].get('rechargingActions'))
        if not isinstance(x,Err): break
    r_=M('ListCombatLog',encounterId=f.id,_quiet=True); log([ (q['round'],q['kind'][16:],q.get('recharge') or q.get('creatureRecharge')) for z in r_['rounds'] for q in z['entries'] if 'RECH' in q['kind']])
