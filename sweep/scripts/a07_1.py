# A07: 1,2,3,6,9,10,22 -- start, surprise, a turn, opportunity
from mesa import *
EV='/root/p6/sweep/evidence/'
def run1():
    T=Table(EV+'A07-01-start-surprise.txt')
    T.say('== S1/S4/S5: setup, tie, typed initiative')
    T.fight([('goblin',3,'Goblin')],{'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(5,9),'Goblin 1':(6,9),'Goblin 2':(7,6),'Goblin 3':(16,9)},{'Faisca':18,'Rebite':15,'Goblin 1':14,'Goblin 2':3,'Goblin 3':2},begin=False)
    T.show(['Mestre','Musgo','Pena'])
    T.t('Musgo','SubmitInitiative',combatantId=T.id('Musgo'),d20Face=13)
    T.t('Musgo','SubmitInitiative',combatantId=T.id('Musgo'),d20Face=3)   # corrects it
    T.t('Cinza','SubmitInitiative',combatantId=T.id('Cinza'),d20Face=21)  # typo
    T.t('Cinza','SubmitInitiative',combatantId=T.id('Cinza'),rollInApp=True)
    T.t('Mestre','BeginCombat')
    T.t('Pena','SubmitInitiative',combatantId=T.id('Pena'),d20Face=1)
    T.m('SubmitInitiative',combatantId=T.id('Musgo'),d20Face=12)
    T.show(['Mestre','Cinza'])
    r=T.t('Mestre','GetSurpriseSuggestion'); T.say(T.sub(r) if not isinstance(r,Err) else '')
    for l in ('Pena','Rebite'): T.m('SetSurprised',combatantId=T.id(l),surprised=True)
    T.t('Mestre','BeginCombat'); T.show(['Mestre','Pena','Faisca'])
    T.say('== S2/S3: turns until the goblin by the wizard; the surprised wizard is hit')
    for _ in range(9):
        e=T.e(); cur=next((c for c in e['combatants'] if c['id']==e['currentCombatantId']),None)
        if not cur: break
        l=cur['label']; T.say('-- vez de',l, [c['label'] for c in e['combatants'] if c['id'] in e.get('turnGroupIds',[])])
        if l in('Pena','Rebite'):
            T.opts(l,l); T.move(l,l,cur['col']-1,cur['row']); T.t(l,'TakeAction',combatantId=cur['id'],actionKey='standard:dash')
            T.move('Mestre',l,cur['col']-1,cur['row'])
            T.end(l)
        elif l=='Goblin 1':
            r=T.atk('Mestre',l,'basic:0','Pena',15); 
            if isinstance(r,Err): T.opts('Mestre',l); 
            T.show(['Mestre','Pena','Musgo'])
            for p in T.pend(): T.dmg('Mestre',p['id'],3)
            T.log('Pena',n=3); T.end()
        else: T.end(l if l in T.char else 'Mestre')
        if T.e()['round']>=2: break
    T.show(['Mestre','Pena'])
    g=T.id('Goblin 1'); 
    T.close()
def run2():
    T=Table(EV+'A07-06-turn-opportunity.txt')
    T.fight([('goblin',2,'Goblin'),('ogre',1,'Ogro')],{'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9),'Goblin 1':(7,5),'Goblin 2':(8,8),'Ogro':(16,10)},{'Cinza':20,'Faisca':16,'Pena':13,'Goblin 1':10,'Goblin 2':6,'Ogro':5,'Rebite':2,'Musgo':1})
    T.say('== S6 warlock: move 3, blast, move 3, a fourth'); 
    T.move('Cinza','Cinza',7,10); r=T.cast('Cinza','Cinza','eldritch-blast',0,['Ogro']); T.say(T.sub(r)[:400] if not isinstance(r,Err) else ''); T.show(['Mestre','Cinza','Musgo'])
    T.move('Cinza','Cinza',4,10); T.move('Cinza','Cinza',3,10); T.show(['Cinza']); T.end('Cinza')
    T.say('== S10a wizard leaves with Disengage? first plain'); 
    T.end('Faisca')
    T.move('Pena','Pena',10,11); T.show(['Mestre','Pena','Musgo'])
    o=T.e().get('opportunityOffers',[])
    if o: 
        T.t('Pena','EndTurn',expectedCombatantId=T.id('Pena'),expectedRound=1)
        r=T.atk('Mestre','Goblin 2','basic:0','Pena',16,None,asReaction=True,opportunityOfferId=o[0]['id'])
        T.show(['Mestre','Pena']); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre','Pena','Musgo'])
    for p in T.pend(): T.dmg('Mestre',p['id'],3)
    T.end('Pena')
    T.say('== S9 goblin runs from Rebite and Faisca'); e=T.show(['Mestre'])
    T.move('Mestre','Goblin 1',12,3); T.show(['Mestre','Faisca','Rebite','Pena'])
    T.log(n=8); T.log('Musgo',n=8); T.close()
import sys
{'1':run1,'2':run2}[sys.argv[1]]()
