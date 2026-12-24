from mesa import *
import sys
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
def s2():  # surprise and Shield before/after
    T=Table(EV+'A07-02-surprise-shield.txt')
    T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,9),'Goblin 2':(8,8)},{'Goblin 1':20,'Pena':15,'Goblin 2':6,'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1},begin=False)
    T.m('SetSurprised',combatantId=T.id('Pena'),surprised=True); T.m('BeginCombat'); T.show(['Mestre','Pena','Musgo'])
    r=T.t('Musgo','GetContestState'); T.say('Musgo contest',T.sub(r)[:400]); r=T.t('Pena','GetContestState'); T.say('Pena contest',T.sub(r)[:400])
    T.say('-- antes da vez dela'); T.hit('Mestre','Goblin 1','basic:0','Pena',13,3); T.show(['Mestre','Pena']); T.end()
    T.opts('Pena','Pena'); T.move('Pena','Pena','Pena' and 10,11); T.t('Pena','TakeAction',combatantId=T.id('Pena'),actionKey='standard:dodge'); T.move('Mestre','Pena',7,9); T.show(['Mestre','Pena'])
    T.end('Pena'); T.say('-- depois da vez dela'); T.hit('Mestre','Goblin 2','basic:0','Pena',13,3); T.show(['Mestre','Pena','Musgo']); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre','Pena']); T.pv('Pena'); T.end(); T.log('Musgo',n=9); T.close()
def s10(): # disengage, misty step, thunderwave, reach + ogre, drop
    T=Table(EV+'A07-10-11-leaving-reach.txt')
    T.fight([('goblin',2,'Goblin'),('ogre',1,'Ogro')],{**POS,'Goblin 1':(9,9),'Goblin 2':(8,8),'Ogro':(9,10)},{'Pena':20,'Goblin 1':10,'Goblin 2':9,'Ogro':8,'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1})
    T.say('== passo nebuloso'); r=T.cast('Pena','Pena','misty-step',2,[],destination={'col':4,'row':5}); T.show(['Mestre','Pena']); 
    T.t('Mestre','UndoLastAction',expectedEventId=T.m('ListCombatLog').get('undoableEventId')); T.show(['Mestre'])
    T.say('== desengajar'); T.t('Pena','TakeAction',combatantId=T.id('Pena'),actionKey='standard:disengage'); T.move('Pena','Pena',5,11); T.show(['Mestre'])
    for _ in range(2): T.t('Mestre','UndoLastAction',expectedEventId=T.m('ListCombatLog').get('undoableEventId'))
    T.show(['Mestre'])
    T.say('== onda trovejante'); r=T.cast('Pena','Pena','thunderwave',1,[],direction={'dx':1,'dy':0}); T.say(T.sub(r)[:1200] if not isinstance(r,Err) else ''); T.show(['Mestre','Pena','Musgo'])
    for p in T.pend(): T.dmg('Pena',p['id'],2)
    T.apply(); T.show(['Mestre','Pena'])
    T.say('== três ameaçam, cai no primeiro golpe'); T.m('MoveCombatant',combatantId=T.id('Ogro'),col=9,row=10); T.m('MoveCombatant',combatantId=T.id('Goblin 1'),col=9,row=9); T.m('AdjustCombatantHitPoints',combatantId=T.id('Pena'),hitPoints=3)
    T.move('Pena','Pena',4,6); T.show(['Mestre','Pena','Faisca'])
    o=T.e().get('opportunityOffers',[]); T.say('ofertas',len(o))
    if o:
        T.hit('Mestre',o[0]['reactorLabel'],'basic:0','Pena',19,6,asReaction=True,opportunityOfferId=o[0]['id']); T.show(['Mestre','Pena']); T.ans('Pena',False,'SHIELD'); T.apply(); T.show(['Mestre','Pena','Faisca'])
    T.log('Faisca',n=8); T.end('Pena'); T.show(['Mestre']); T.close()
def s9(): # player's OA kills, player away, prone
    T=Table(EV+'A07-09-22-oa-player-prone.txt')
    T.fight([('goblin',3,'Goblin')],{**POS,'Goblin 1':(7,5),'Goblin 2':(8,8),'Goblin 3':(5,4)},{'Goblin 1':20,'Goblin 3':18,'Cinza':15,'Musgo':14,'Pena':9,'Faisca':4,'Rebite':3,'Goblin 2':2})
    T.move('Mestre','Goblin 1',12,3); T.show(['Mestre','Rebite','Faisca','Musgo'])
    o=[x for x in T.e('Rebite').get('opportunityOffers',[]) if x.get('forYou')]
    r=T.t('Rebite','RollAttack',attackerId=T.id('Rebite'),attackKey='equipment:warhammer',targetId=T.id('Goblin 1'),d20Face=15,asReaction=True,opportunityOfferId=o[0]['id']); T.say(T.sub(r)[:600] if not isinstance(r,Err) else '')
    T.dmg('Rebite',r['pendingDamage']['id'],8); T.apply(); T.show(['Mestre','Rebite','Musgo'])
    T.say('== goblin 1 caiu: vez passa?'); T.end(); T.show(['Mestre']); T.say('== goblin 3 sai de Faisca e Rebite (Rebite sem reação)')
    T.move('Mestre','Goblin 3',5,1); T.show(['Mestre','Faisca','Rebite']); T.t('Mestre','EndTurn',expectedCombatantId=T.id('Goblin 3'),expectedRound=1)
    o=T.e().get('opportunityOffers',[])
    if o: T.t('Mestre','SkipOpportunity',opportunityOfferId=o[0]['id']); T.show(['Mestre','Faisca'])
    T.end(); T.say('== caído: levantar e andar'); T.m('SetCombatantConditions',combatantId=T.id('Cinza'),conditions={'keys':['condition:prone']}); T.show(['Cinza'])
    T.move('Cinza','Cinza',4,12); T.show(['Cinza']); T.t('Cinza','StandUp',combatantId=T.id('Cinza')); T.show(['Mestre','Cinza','Musgo'])
    T.move('Cinza','Cinza',3,12); T.move('Cinza','Cinza',2,12); T.show(['Cinza']); T.log('Musgo',n=8); T.close()
def s18(): # end, double tap, undo end turn, hidden turn
    T=Table(EV+'A07-18-19-20-end-undo.txt')
    T.fight([('goblin',2,'Goblin'),('ogre',1,'Ogro',True)],{**POS,'Goblin 1':(9,9),'Goblin 2':(12,8),'Ogro':(16,12)},{'Pena':20,'Goblin 1':10,'Goblin 2':9,'Ogro':12,'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1})
    T.move('Pena','Pena',7,8); T.say('== o mago encerra cedo demais'); r=T.end('Pena'); T.show(['Mestre','Pena'])
    L=T.m('ListCombatLog'); T.say('undoable',L.get('undoableEventId')); T.t('Mestre','UndoLastAction',expectedEventId=L.get('undoableEventId',''))
    T.t('Pena','MoveCombatant',combatantId=T.id('Pena'),col=6,row=8); T.show(['Mestre','Musgo'])
    T.say('== toque duplo no encerrar'); e=T.e(); b=dict(expectedCombatantId=e['currentCombatantId'],expectedRound=1)
    import concurrent.futures as f
    with f.ThreadPoolExecutor(2) as x: list(x.map(lambda _:T.t('Mestre','EndTurn',**b),range(2)))
    T.show(['Mestre','Pena']); T.log('Pena',n=6)
    T.cast('Pena','Pena','shield',1,[]); 
    T.say('== dano, e o combate acaba com dano pendente'); r=T.atk('Mestre','Goblin 1','basic:0','Pena',16); T.show(['Mestre','Pena']); T.t('Mestre','EndEncounter'); T.show(['Mestre','Pena']); 
    r=T.t('Pena','AnswerReaction',windowId='x',answer='REACTION_CHOICE_USE')
    T.t('Mestre','EndEncounter'); L=T.m('ListCombatLog'); T.t('Mestre','UndoLastAction',expectedEventId=L.get('undoableEventId',''))
    T.t('Mestre','BeginCombat'); T.close()
globals()[sys.argv[1]]()
