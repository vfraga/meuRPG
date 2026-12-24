from mesa import *
import sys
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
LOW={'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1}
def c1(): # ready an attack, a move
    T=Table(EV+'A07-14-ready.txt')
    T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,5),'Goblin 2':(12,8)},{'Rebite':20,'Musgo':16,'Goblin 1':10,'Goblin 2':7,'Pena':3,'Faisca':2,'Cinza':1})
    T.t('Rebite','ReadyAction',combatantId=T.id('Rebite'),triggerText='quando um goblin chegar perto de mim',kind='READIED_KIND_ATTACK',actionKey='equipment:warhammer'); T.show(['Mestre','Rebite','Musgo']); T.end('Rebite'); T.log('Musgo',n=3); T.log('Rebite',n=3)
    T.t('Musgo','ReadyAction',combatantId=T.id('Musgo'),triggerText='se o goblin vier, eu recuo',kind='READIED_KIND_MOVE'); T.end('Musgo'); T.upto('Goblin 1')
    T.move('Mestre','Goblin 1',7,5); T.show(['Mestre','Rebite'])
    rd=T.c('Rebite')['readied']['id']; T.t('Mestre','FireReadied',readiedId=rd); T.show(['Mestre','Rebite','Musgo'])
    r=T.ans('Rebite',True,'READIED',d20Faces=[14]); T.say(T.sub({k:v for k,v in r.items() if k!='encounter'})[:900] if not isinstance(r,Err) else ''); T.show(['Mestre','Rebite'])
    [T.dmg('Rebite',p['id'],2) for p in T.pend()]
    T.apply(); T.end(); T.show(['Mestre'])
    T.say('== desfazer'); T.undo(); 
    T.upto('Goblin 2') ; rm=T.c('Musgo')['readied']['id']; T.t('Mestre','FireReadied',readiedId=rm); T.show(['Mestre','Musgo']); 
    w=T.wins('Musgo'); r=T.move('Musgo','Musgo',1,8,releaseReadied=True); T.show(['Mestre','Musgo']); T.upto('Rebite'); T.show(['Mestre','Rebite']); T.log('Pena',n=12); T.close()
def c2(): # join, leave
    T=Table(EV+'A07-15-16-join-leave.txt')
    party=[dict(characterId=T.char[n],count=1) for n in ('Faisca','Rebite','Musgo','Pena')]
    T.fight([('goblin',2,'Goblin')],{k:v for k,v in {**POS,'Goblin 1':(9,5),'Goblin 2':(12,8)}.items() if k!='Cinza'},{'Musgo':18,'Goblin 1':10,'Goblin 2':9,'Pena':5,'Faisca':3,'Rebite':1},parts=party)
    T.show(['Mestre','Cinza'])
    r=T.cast('Musgo','Musgo','entangle',1,[],origin={'col':14,'row':8}); T.say('entangle', 'ok' if not isinstance(r,Err) else 'erro'); T.show(['Mestre'])
    T.t('Mestre','AddCombatants',participants=[dict(characterId=T.char['Cinza'],count=1)]); T.show(['Mestre','Cinza','Pena'])
    T.t('Cinza','SubmitInitiative',combatantId=T.id('Cinza'),d20Face=11); T.show(['Mestre','Cinza','Pena']); T.m('MoveCombatant',combatantId=T.id('Cinza'),col=4,row=10)
    T.say('== reforços'); T.t('Mestre','AddMonsters',creatureKey='monster:orc',count=2,name='Orc',hidden=False); T.show(['Mestre','Pena'])
    T.say('== Musgo foge na própria vez'); T.t('Mestre','RemoveCombatant',combatantId=T.id('Musgo')); T.show(['Mestre','Musgo','Pena'])
    T.end(); T.t('Mestre','RemoveCombatant',combatantId=T.id('Musgo')); T.say('== goblin da vez foge'); T.show(['Mestre']); e=T.e(); T.t('Mestre','RemoveCombatant',combatantId=e['currentCombatantId']); T.show(['Mestre','Pena']); T.undo(); T.show(['Mestre']); T.log('Pena',n=9); T.close()
def c3(): # grapple and drag past ogre, escape
    T=Table(EV+'A07-21-drag.txt')
    T.fight([('goblin',1,'Goblin'),('ogre',1,'Ogro')],{**POS,'Goblin':(7,5),'Ogro':(8,6)},{'Rebite':20,'Goblin':12,'Ogro':8,'Pena':5,'Faisca':3,'Musgo':2,'Cinza':1})
    r=T.t('Rebite','StartContest',initiatorId=T.id('Rebite'),targetId=T.id('Goblin'),purpose='CONTEST_PURPOSE_GRAPPLE',kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_ATHLETICS',roll={'d20Faces':{'faces':[18]}}); T.con('Mestre'); T.con('Rebite'); T.con('Musgo')
    c=T.t('Mestre','GetContestState')['contests'][0]['id']; T.t('Mestre','RespondContest',contestId=c,skill='CONTEST_SKILL_ACROBATICS',roll={'d20Faces':{'faces':[5]}}); T.show(['Mestre','Rebite','Musgo'])
    T.move('Rebite','Rebite',6,8); T.show(['Mestre','Rebite']); T.skip(); T.move('Rebite','Rebite',6,9); T.end('Rebite'); T.say('== goblin escapa'); T.con('Rebite'); T.move('Mestre','Goblin',9,2); T.show(['Mestre'])
    r=T.t('Mestre','StartContest',initiatorId=T.id('Goblin'),targetId=T.id('Rebite'),purpose='CONTEST_PURPOSE_ESCAPE',kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_ACROBATICS',roll={'d20Faces':{'faces':[19]}})
    cs=[x for x in T.t('Rebite','GetContestState').get('contests',[]) if x.get('youAnswer')]; T.say(T.sub(cs)[:700]); 
    if cs: T.t('Rebite','RespondContest',contestId=cs[0]['id'],skill='CONTEST_SKILL_ATHLETICS',roll={'d20Faces':{'faces':[3]}})
    T.show(['Mestre','Rebite']); T.log('Musgo',n=9); T.close()
def c4(): # master plays for an absent player; end with things open; next fight
    T=Table(EV+'A07-17-18-away-end.txt')
    T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,9),'Goblin 2':(8,8)},{'Pena':20,'Goblin 1':12,'Goblin 2':6,**LOW})
    T.say('== mestre joga por Pena'); r=T.hit('Mestre','Pena','equipment:dagger','Goblin 1',17,2); T.move('Mestre','Pena',7,9,mode='MOVE_MODE_UNSPECIFIED'); T.show(['Mestre','Pena']); T.skip(); T.end(); T.show(['Pena'])
    r=T.t('Mestre','ReadyAction',combatantId=T.id('Goblin 1'),triggerText='quando o mago conjurar',kind='READIED_KIND_ATTACK',actionKey='basic:1'); T.end()
    T.say('== combate acaba com um escudo na janela'); T.move('Mestre','Goblin 2',8,9); T.hit('Mestre','Goblin 2','basic:0','Pena',13); T.show(['Mestre','Pena','Musgo']); T.t('Mestre','EndEncounter'); T.show(['Mestre','Pena','Musgo'])
    T.ans('Pena',True,'SHIELD',slot={'level':1}); T.res('Pena'); T.say('== novo combate logo depois'); T.fight([('goblin',1,'Goblin')],{'Goblin':(9,9)},{'Pena':20,'Goblin':12,**LOW}); T.show(['Mestre','Pena']); T.close()
globals()[sys.argv[1]]()
