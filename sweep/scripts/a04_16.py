from fight import *
evidence('A04-corridor-fight-2')
f=F('a'); M,J=f.M,f.J
say(f.cur()); og=f.id('Ogro')
a=M.e('RollAttack',attackerId=og,attackKey='basic:0',targetId=f.id('Sálvia'),rollInApp=True,confirmedRules=['MASTER_RULE_REACH']); say('confirmed',R(a))
def l(n=1):
    for e in f.last()[-n:]: say({k:v for k,v in e.items() if k in('kind','actorLabel','targetLabel','outcome','attackRoll','hidden','undoable','rollModes','modeReasons','breaks','distanceFt','hitPointsDelta','brokenRules','mode')})
l(3); say('ogre hidden after attacking',f.c('Ogro').get('hidden')); short(J[0].en(),'J1'); say('J1 log'); log(J[0],J[0].enc,4)
f.undo(); l(2); say('hidden after undo',f.c('Ogro').get('hidden')); say('J1 after undo',[x['label'] for x in J[0].en()['combatants']])
f.undo(); c=f.c('Ogro'); say('after 2nd undo',c.get('col'),c.get('row'),c.get('movementLeftFt'),c.get('squeezed'))
say('## the party flees'); say(R(M.e('EndEncounter'))); 
bat=f.st['bat']; say('kept',M('GetBattleEncounter',mapPointId=bat).get('encounter')); 
f.start('Corredor do ogro',[],mapPointId=bat); short(M.en(),'M'); say(R(M.e('EndEncounter')))
f.start('Corredor do ogro 2',[dict(creatureKey='monster:ogre',count=1),dict(creatureKey='monster:goblin',count=2,name='Batedor')],mapPointId=bat,monstersHidden=True); short(M.en(),'M'); og=f.id('Ogro')
say('hurt from last time: 20 HP',R(M.e('AdjustCombatantHitPoints',combatantId=og,hitPoints=20)),f.c('Ogro').get('hitPointsCurrent'))
say([ (c['name'],c['kind']) for c in M('ListCharacters',quiet=True)['characters'] if c['kind']!='CHARACTER_KIND_PLAYER'])
