from mesa import *
import sys
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
LOW={'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1}
def b1():
    T=Table(EV+'A07-03-shield-after-surprise.txt')
    T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,9),'Goblin 2':(8,8)},{'Pena':20,'Goblin 1':12,'Goblin 2':6,**LOW},begin=False)
    T.m('SetSurprised',combatantId=T.id('Pena'),surprised=True); T.m('BeginCombat'); T.end('Pena'); T.con('Pena')
    T.say('-- a vez dela acabou'); T.hit('Mestre','Goblin 1','basic:0','Pena',13,3); T.show(['Mestre','Pena','Musgo']); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre','Pena']); T.end(); T.log('Musgo',n=5)
    T.say('-- CA ainda vale para o segundo goblin: 14+4=18 acerta, 13+4=17 erra'); T.hit('Mestre','Goblin 2','basic:0','Pena',13,3); T.pv('Pena'); T.upto('Pena'); T.show(['Mestre']); T.close()
def b2():
    T=Table(EV+'A07-11-three-threats-drop.txt')
    T.fight([('goblin',2,'Goblin'),('ogre',1,'Ogro')],{**POS,'Goblin 1':(9,9),'Goblin 2':(8,8),'Ogro':(9,10)},{'Pena':20,'Goblin 1':10,'Goblin 2':9,'Ogro':8,**LOW})
    T.hp('Pena',3); T.move('Pena','Pena',4,6); T.show(['Mestre','Pena','Faisca'])
    o=T.e().get('opportunityOffers',[]); T.say('ofertas',[(x['reactorLabel'],x['leftCol'],x['leftRow']) for x in o])
    T.t('Pena','DeclineOpportunity',opportunityOfferId=o[0]['id'])
    T.hit('Mestre',o[0]['reactorLabel'],'basic:0','Pena',19,6,asReaction=True,opportunityOfferId=o[0]['id']); T.ans('Pena',False,'SHIELD'); T.show(['Mestre','Pena']); T.apply(); T.show(['Mestre','Pena','Faisca'])
    T.log('Faisca',n=8); T.end('Pena'); T.show(['Mestre']); T.say('== S24 volta: teste de morte'); T.upto('Pena'); T.show(['Mestre','Pena','Musgo'])
    T.t('Pena','MoveCombatant',combatantId=T.id('Pena'),col=8,row=11); T.end('Pena'); T.t('Pena','RollDeathSave',combatantId=T.id('Pena'),d20Face=11); T.show(['Mestre','Pena','Musgo']); T.end('Pena')
    T.skip(); T.upto('Musgo'); r=T.cast('Musgo','Musgo','healing-word',1,['Pena']); T.show(['Mestre','Pena']); T.upto('Pena'); T.show(['Mestre','Pena']); T.t('Pena','StandUp',combatantId=T.id('Pena')); T.show(['Pena']); T.close()
def b3():
    T=Table(EV+'A07-22-prone-crawl.txt')
    T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(5,10),'Goblin 2':(16,8)},{'Cinza':20,'Pena':15,'Goblin 1':10,'Goblin 2':9,'Musgo':3,'Faisca':2,'Rebite':1})
    for l in('Cinza','Pena'): T.m('SetCombatantConditions',combatantId=T.id(l),conditions={'keys':['condition:prone']})
    T.t('Cinza','StandUp',combatantId=T.id('Cinza')); T.show(['Mestre','Cinza','Musgo']); T.move('Cinza','Cinza',3,14); T.move('Cinza','Cinza',4,12); T.skip(); T.show(['Mestre','Cinza'])
    T.end('Cinza'); T.say('== rasteja'); T.move('Pena','Pena',8,13); T.move('Pena','Pena',8,12); T.show(['Pena','Mestre']); T.t('Pena','StandUp',combatantId=T.id('Pena'))
    T.undo(); T.t('Pena','StandUp',combatantId=T.id('Pena')); T.show(['Pena']); T.end('Pena')
    T.say('== S20 Pena acabou cedo; o goblin ainda nao agiu'); T.undo(); T.show(['Mestre','Pena']); T.m('SetInitiativeOrder',combatantIds=[]) if False else None
    T.say('== mestre joga por ela fora da vez'); T.t('Mestre','RollAttack',attackerId=T.id('Pena'),attackKey='spell:fire-bolt',targetId=T.id('Goblin 2'),d20Face=12); T.cast('Mestre','Pena','magic-missile',1,[('Goblin 2',3)]); T.close()
def b4(): # hide
    T=Table(EV+'A07-12-13-hide.txt')
    T.fight([('goblin',2,'Goblin'),('ogre',1,'Ogro',True)],{**POS,'Goblin 1':(9,5),'Goblin 2':(12,8),'Ogro':(7,6)},{'Faisca':20,'Goblin 1':10,'Goblin 2':9,'Ogro':8,'Pena':5,'Rebite':3,'Musgo':2,'Cinza':1})
    r=T.t('Faisca','Hide',combatantId=T.id('Faisca'),actionKey='standard:hide',roll={'d20Faces':{'faces':[15,17]}}); T.say(T.sub(r)[-700:] if not isinstance(r,Err) else '')
    T.con('Mestre'); T.con('Faisca'); T.con('Rebite'); T.show(['Mestre','Faisca'])
    r=T.t('Mestre','GetContestState'); a=r.get('hideAttempts',[])
    if a: T.t('Mestre','ResolveHide',attemptId=a[0]['id']); T.con('Mestre'); T.con('Faisca'); T.con('Rebite')
    T.end('Faisca'); T.log('Rebite',n=4); T.say('== o goblin ataca quem se escondeu?'); T.atk('Mestre','Goblin 1','basic:1','Faisca',10); T.show(['Mestre','Faisca'])
    T.apply(); T.upto('Ogro'); T.say('== ogro oculto: sai do alcance de Faisca e Rebite'); T.show(['Mestre','Rebite','Pena']); T.move('Mestre','Ogro',9,12); T.show(['Mestre','Rebite','Faisca']); T.skip(); T.end(); T.log('Rebite',n=5)
    T.upto('Faisca'); T.con('Faisca'); r=T.t('Faisca','RollAttack',attackerId=T.id('Faisca'),attackKey='equipment:crossbow-light',targetId=T.id('Goblin 1'),rollInApp=True); T.say(T.sub(r.get('roll'))[:700] if not isinstance(r,Err) else ''); T.con('Faisca'); T.close()
globals()[sys.argv[1]]()
