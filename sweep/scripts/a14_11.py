from fight import *
evidence('A14-early-turn')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
f.vit('Pavio',hitPointsCurrent=30); M.e('SetCombatantConditions',combatantId=f.id('Pavio'),conditions=dict(keys=[]))
f.end(); f.win(); f.to('Breu'); say(f.cur(),f.e().get('round')); say('Breu ends by mistake, nothing done',R(B.e('EndTurn',expectedCombatantId=f.id('Breu')))); f.win(); say('now',f.cur()); f.undo()
a=dict(attackerId=f.id('Breu'),attackKey='spell:eldritch-blast',targetId=f.id('Ogro'),rollInApp=True)
say('J3 attacks after all',R(B.e('RollAttack',**a))); x=M.e('RollAttack',**a); say('master for Breu',R(x))
if 'ERR' in x: 
    rs=x['details'][0].get('rules',[]) if x['details'] else []; y=M.e('RollAttack',**a,confirmedRules=rs); say('confirmed',rs,R(y)); say('A',f.c('Breu').get('actionUsed')); log(U,M.enc,1)
say('moves',R(M.e('MoveCombatant',combatantId=f.id('Breu'),col=14,row=12)))
say('### initiative: out and in again'); say(R(M.e('RemoveCombatant',combatantId=f.id('Breu')))); say(R(M.t('AddCombatants',encounterId=M.enc,participants=[dict(characterId=f.st['pcs'][2])]))); say(R(M.e('SubmitInitiative',combatantId=f.id('Breu'),d20Face=18))); c=f.c('Breu'); say(c.get('initiative'),c.get('placed'),c.get('col'),f.cur()); short(f.e())
say('### dead by decree'); say('MarkCharacterDead',R(M.t('MarkCharacterDead',characterId=f.st['pcs'][4])))
