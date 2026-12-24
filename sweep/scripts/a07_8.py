from mesa import *
import sys
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
def f1():
    T=Table(EV+'A07-21-drag-ogre.txt'); T.fight([('goblin',1,'Goblin'),('ogre',1,'Ogro')],{**POS,'Goblin':(7,5),'Ogro':(7,6)},{'Rebite':20,'Goblin':12,'Ogro':8,'Pena':5,'Faisca':3,'Musgo':2,'Cinza':1})
    T.t('Rebite','StartContest',initiatorId=T.id('Rebite'),targetId=T.id('Goblin'),purpose='CONTEST_PURPOSE_GRAPPLE',kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_ATHLETICS',roll={'d20Faces':{'faces':[18]}})
    c=T.t('Mestre','GetContestState')['contests'][0]['id']; T.t('Mestre','RespondContest',contestId=c,skill='CONTEST_SKILL_ACROBATICS',roll={'d20Faces':{'faces':[5]}})
    T.move('Rebite','Rebite',6,3); T.show(['Mestre','Rebite']); T.log('Pena',n=2); T.undo(); T.show(['Mestre']); T.close()
def f2(): # down on own turn, heal, death save
    T=Table(EV+'A07-24-death-save.txt'); T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(9,9)},{'Pena':20,'Goblin':12,'Musgo':9,'Faisca':3,'Rebite':3,'Cinza':1}); T.hp('Pena',3)
    T.move('Pena','Pena',4,9); 
    for o in T.e()['opportunityOffers']: r=T.t('Mestre','RollAttack',attackerId=o['reactorId'],attackKey='basic:0',targetId=T.id('Pena'),d20Face=17,asReaction=True,opportunityOfferId=o['id'])
    T.ans('Pena',False)
    for p in T.pend(): T.dmg('Mestre',p['id'],5)
    T.ans('Pena',False); T.apply(); T.show(['Mestre','Pena','Musgo']); T.end('Pena'); T.end(); T.show(['Mestre'])
    T.say('== rodada 2 sem cura'); T.end(); T.end(); T.end(); T.end(); T.show(['Mestre','Pena','Musgo']); T.t('Pena','RollDeathSave',combatantId=T.id('Pena'),d20Face=20); T.show(['Mestre','Pena','Musgo']); T.log('Musgo',n=3); T.close()
def f3(): # hide against melee; pushes from hits; undo across reaction
    T=Table(EV+'A07-20-undo-shield.txt'); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,9),'Goblin 2':(8,8)},{'Goblin 1':20,'Goblin 2':14,'Pena':8,'Faisca':3,'Rebite':3,'Musgo':2,'Cinza':1})
    T.hit('Mestre','Goblin 1','basic:0','Pena',14); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre','Pena']); T.res('Pena')
    for _ in range(4): T.undo(); T.show(['Mestre']); T.res('Pena')
    T.close()
globals()[sys.argv[1]]()
