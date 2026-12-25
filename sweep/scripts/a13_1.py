from mesa import *
import sys,threading
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
LOW={'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1}
ALL=['Mestre','Pena','Cinza','Musgo']
def g1(): # magic missile against shield; crit; 21
    T=Table(EV+'A13-05-missile.txt'); T.fight([('mage',1,'Mago'),('goblin',1,'Goblin')],{**POS,'Mago':(16,9),'Goblin':(9,9)},{'Mago':19,'Goblin':14,'Pena':8,**LOW})
    T.opts('Mestre','Mago'); r=T.cast('Mestre','Mago','magic-missile',1,[('Pena',2),('Musgo',1)]); T.show(ALL); T.res('Pena'); T.ans('Pena',False,'COUNTER'); T.ans('Cinza',False,'COUNTER'); T.show(ALL); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre','Pena','Musgo']); T.apply(); T.pv(); T.res('Pena'); T.log('Musgo',n=5); T.end()
    T.say('== crítico'); T.upto('Pena'); T.end('Pena'); T.upto('Goblin'); T.hit('Mestre','Goblin','basic:0','Pena',20); T.show(['Mestre','Pena']); T.close()
def g2(): # counterspell fireball; higher; two at once
    T=Table(EV+'A13-06-counterspell.txt'); T.fight([('mage',1,'Mago')],{**POS,'Mago':(16,9)},{'Mago':19,'Pena':8,**LOW})
    T.cast('Mestre','Mago','fireball',3,[],origin={'col':6,'row':7}); T.show(ALL); 
    def a(w,n): 
        for x in T.wins(w): 
            if 'COUNTER' in x['kind']: T.say(w,T.sub(T.t(w,'AnswerReaction',windowId=x['id'],answer='REACTION_CHOICE_USE',slot={'level':3,'pact':w=='Cinza'}))[:300]); return
    th=[threading.Thread(target=a,args=(w,0)) for w in ('Pena','Cinza')]; [x.start() for x in th]; [x.join() for x in th]
    T.show(ALL); T.res('Pena'); T.res('Cinza'); T.pv(); T.log('Musgo',n=6); T.log('Mestre',n=4)
    T.say('== rodada 2: magia de 4º'); T.upto('Pena'); T.end('Pena'); T.upto('Mago'); T.cast('Mestre','Mago','ice-storm',4,[],origin={'col':6,'row':7}); T.show(ALL); T.ans('Cinza',False,'COUNTER'); r=T.ans('Pena',True,'COUNTER',slot={'level':3},typed=2) ; T.show(ALL); T.res('Pena'); T.pv(); T.say('== desfazer'); T.undo(); T.show(['Mestre']); T.close()
def g3(): # rebuke
    T=Table(EV+'A13-10-rebuke.txt'); T.fight([('goblin',2,'Goblin'),('mage',1,'Mago')],{**POS,'Goblin 1':(13,10),'Goblin 2':(5,10),'Mago':(18,15)},{'Goblin 1':19,'Goblin 2':14,'Mago':11,'Pena':4,**LOW})
    T.hit('Mestre','Goblin 1','basic:1','Cinza',15,3); T.show(ALL); T.pv('Cinza'); r=T.ans('Cinza',True,'REBUKE',slot={'level':3,'pact':True}); T.say(T.sub({k:v for k,v in (r or {}).items() if k!='encounter'})[:900] if isinstance(r,dict) else ''); T.show(['Mestre','Cinza','Musgo']); T.res('Cinza'); w=T.wins('Mestre')[0]; T.say(T.sub(w)[:500]); T.t('Mestre','AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE',typed=17); T.show(['Mestre']); T.log('Musgo',n=4); T.end(); T.show(['Mestre'])
    T.say('== S11 cai a 0'); T.upto('Goblin 2'); T.upto('Cinza'); T.end('Cinza'); T.hp('Cinza',4); T.upto('Goblin 2'); T.hit('Mestre','Goblin 2','basic:0','Cinza',15,5); T.show(ALL); T.close()
def g4(): # counter the counter
    T=Table(EV+'A13-08-counter-counter.txt'); T.fight([('mage',1,'Mago')],{**POS,'Mago':(14,9)},{'Cinza':20,'Mago':12,'Pena':8,'Faisca':4,'Rebite':3,'Musgo':2})
    T.cast('Cinza','Cinza','hold-person',3,['Mago'],pact=True); T.show(ALL); T.ans('Mestre',True,'COUNTER',slot={'level':3}); T.show(ALL); T.ans('Pena',True,'COUNTER',slot={'level':3}); T.show(ALL); T.res('Pena'); T.res('Cinza'); T.log('Musgo',n=6); T.close()
def g5(): # parry
    T=Table(EV+'A13-25-parry.txt'); T.fight([('bandit-captain',1,'Capitão')],{**POS,'Capitão':(7,5)},{'Rebite':20,'Capitão':12,'Pena':8,'Faisca':4,'Cinza':3,'Musgo':2})
    T.say(T.sub(T.c('Capitão'))[:900]); T.atk('Rebite','Rebite','equipment:warhammer','Capitão',10); T.show(['Mestre','Rebite','Musgo']); T.ans('Mestre',True,'PARRY'); T.show(['Mestre','Rebite']); T.log('Rebite',n=3); T.log('Mestre',n=3); T.close()
def g6(): # shocking grasp, spent reaction
    T=Table(EV+'A13-27-grasp-spent.txt'); T.fight([('ogre',1,'Ogro'),('goblin',1,'Goblin')],{**POS,'Ogro':(9,9),'Goblin':(8,8)},{'Pena':20,'Ogro':14,'Goblin':10,'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1})
    T.atk('Pena','Pena','spell:shocking-grasp','Ogro',15,6); T.show(['Mestre','Pena']); T.move('Pena','Pena',4,9); T.show(['Mestre']); T.skip(); T.end('Pena'); T.move('Mestre','Ogro',5,9); T.hit('Mestre','Ogro','basic:0','Pena',11); T.show(['Pena']); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre']); T.end(); T.move('Mestre','Goblin',5,8); T.hit('Mestre','Goblin','basic:0','Pena',17); T.show(['Mestre','Pena']); T.close()
globals()[sys.argv[1]]()
