from fight import *
evidence('A14-typed-early-turn-death')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
ue=lambda: M('ListCombatLog',quiet=True,encounterId=M.enc).get('undoableEventId') and 'undo offered' or 'NO undo'
say('### S24 typed 18 instead of 8'); f.end(); f.to('Breu'); f.put('Ogro',12,4); say(f.cur())
f.att('Breu','equipment:crossbow-light','Goblin 1',who=B,face=18,sum_=6); say(f.hp('Goblin 1'),'A',f.c('Breu').get('actionUsed'))
f.undo(); f.undo(); f.undo(); say(f.hp('Goblin 1'),'A',f.c('Breu').get('actionUsed'),ue()); f.att('Breu','equipment:crossbow-light','Goblin 1',who=B,face=8); say('A',f.c('Breu').get('actionUsed')); log(U,M.enc,2)
say('### S7 the master takes Breu: moves; Breu finds it'); say(R(M.e('MoveCombatant',combatantId=f.id('Breu'),col=13,row=11))); say('J3 page',[(c['col'],c['row'],c.get('movementLeftFt'),c.get('actionUsed')) for c in B.en()['combatants'] if c.get('mine')]); log(U,M.enc,1)
say('J3 moves on',R(B.e('MoveCombatant',combatantId=f.id('Breu'),col=14,row=11)))
say('### S14 the turn passed too early'); say(R(B.e('EndTurn',expectedCombatantId=f.id('Breu')))); say(f.cur(),ue()); f.undo(); say(R(M.e('SetInitiativeOrder',combatantIds=[c['id'] for c in f.e()['combatants']])))
say('J3 tries after its turn',R(B.e('RollAttack',attackerId=f.id('Breu'),attackKey='equipment:dagger',targetId=f.id('Goblin 1'),rollInApp=True)))
say('master plays the lost attack for Breu',R(M.e('RollAttack',attackerId=f.id('Breu'),attackKey='spell:eldritch-blast',targetId=f.id('Goblin 1'),rollInApp=True)))
say('### S15 initiative wrong'); say(R(M.e('SubmitInitiative',combatantId=f.id('Breu'),d20Face=18)))
say('### S13 wrong amount: resistance forgotten'); f.win(); x=M.e('AdjustCombatantHitPoints',combatantId=f.id('Goblin 2'),damage=4); say(R(x),f.hp('Goblin 2'),ue()); say(R(M.e('AdjustCombatantHitPoints',combatantId=f.id('Goblin 2'),heal=2)),f.hp('Goblin 2')); log(U,M.enc,2)
say('### S16 kill by decree'); say(R(M.e('AdjustCombatantHitPoints',combatantId=f.id('Goblin 2'),hitPoints=0)),f.c('Goblin 2').get('state')); f.undo(); say(f.c('Goblin 2').get('state'),f.hp('Goblin 2'))
say('Pavio to 0 and dead',R(f.vit('Pavio',hitPointsCurrent=0)),f.c('Pavio').get('conditionNamesPt'),f.c('Pavio').get('state')); say('ConfirmDeath',R(M.e('ConfirmDeath',combatantId=f.id('Pavio')))); say('revive 1',R(f.vit('Pavio',hitPointsCurrent=1)),f.c('Pavio').get('conditionNamesPt'),f.c('Pavio').get('state'))
