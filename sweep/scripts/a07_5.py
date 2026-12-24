from mesa import *
import sys
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
LOW={'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1}
def d1(): # bonus action spell then levelled, cantrip
    T=Table(EV+'A07-07-bonus.txt'); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,5),'Goblin 2':(12,8)},{'Musgo':20,'Pena':18,'Goblin 1':10,'Goblin 2':9,'Faisca':4,'Rebite':3,'Cinza':1})
    T.hp('Faisca',10); r=T.cast('Musgo','Musgo','healing-word',1,['Faisca']); T.pv('Faisca'); T.show(['Mestre','Musgo']); T.opts('Musgo','Musgo')
    T.say('== segunda magia de nível'); r=T.cast('Musgo','Musgo','cure-wounds',1,['Rebite']); T.say('mestre avisa e deixa?'); 
    if isinstance(r,Err): T.cast('Mestre','Musgo','cure-wounds',1,['Rebite']); T.cast('Mestre','Musgo','cure-wounds',1,['Rebite'],confirmedRules=['MASTER_RULE_BONUS_ACTION_SPELL'])
    T.res('Musgo'); T.log('Pena',n=4); T.say('== undo'); T.undo(); T.res('Musgo'); T.show(['Mestre']); T.end('Musgo')
    T.say('== Pena: passo nebuloso (bônus) e depois truque, depois magia'); T.cast('Pena','Pena','misty-step',2,[],destination={'col':8,'row':12}); T.show(['Mestre']); T.atk('Pena','Pena','spell:fire-bolt','Goblin 2',4); T.show(['Mestre']); T.close()
def d2(): # dash, rubble, restrained
    T=Table(EV+'A07-08-dash-rubble.txt'); 
    try: T.M.call('PaintMapCells',campaignId=T.cid,mapId=T.map,terrain='CELL_TERRAIN_DIFFICULT',cells=[{'col':c,'row':r} for c in range(8,12) for r in range(3,8)])
    except Err as x: T.say('!! pintar',x)
    T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(20,15)},{'Faisca':20,'Goblin':10,'Pena':5,'Rebite':3,'Musgo':2,'Cinza':1})
    T.t('Faisca','TakeAction',combatantId=T.id('Faisca'),actionKey='standard:dash'); T.show(['Mestre']); T.move('Faisca','Faisca',7,4); T.show(['Mestre']); T.move('Faisca','Faisca',11,4); T.show(['Mestre']); T.t('Mestre','SetCombatantConditions',combatantId=T.id('Faisca'),conditionKeys=['condition:restrained']); T.move('Faisca','Faisca',12,4); T.show(['Mestre','Faisca','Pena']); T.undo(); T.undo(); T.show(['Mestre']); T.close()
def d3(): # hidden mover
    T=Table(EV+'A07-13-hidden-mover.txt'); T.fight([('goblin',2,'Goblin'),('ogre',1,'Ogro',True)],{**POS,'Goblin 1':(20,5),'Goblin 2':(21,8),'Ogro':(7,6)},{'Pena':20,'Ogro':15,'Goblin 1':8,'Goblin 2':6,**LOW})
    T.show(['Mestre','Rebite']); T.end(); T.show(['Mestre','Rebite','Pena']); T.move('Mestre','Ogro',12,6); T.show(['Mestre','Rebite','Faisca','Pena']); T.log('Rebite',n=4)
    T.say('== o ogro oculto ataca Pena'); T.move('Mestre','Ogro',10,9); T.hit('Mestre','Ogro','basic:0','Pena',12); T.show(['Mestre','Pena','Rebite']); T.ans('Pena',False); T.log('Pena',n=4); T.close()
def d4(): # squeeze + large through 1 wide; jump
    T=Table(EV+'A07-large-squeeze.txt'); T.fight([('ogre',1,'Ogro'),('goblin',1,'Goblin')],{**POS,'Ogro':(10,4),'Goblin':(20,15)},{'Ogro':20,'Rebite':18,'Goblin':6,'Pena':5,'Faisca':4,'Musgo':2,'Cinza':1})
    for c,r in ((7,6),(7,8),(6,6)): T.move('Mestre','Ogro',c,r); T.show(['Mestre'])
    r=T.t('Mestre','GetMoveOptions',combatantId=T.id('Ogro')); T.say(T.sub(r)[:500]); T.end(); T.end(); T.close()
def d5(): # joint turn and double tap
    T=Table(EV+'A07-15-reinforce.txt'); T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(9,8)},{'Pena':20,'Goblin':14,**LOW}); T.end(); T.show(['Mestre'])
    T.say('== reforços com iniciativa acima e abaixo'); T.t('Mestre','AddMonsters',creatureKey='monster:orc',count=2,name='Orc'); T.show(['Mestre','Pena']); T.move('Mestre','Orc 1',12,9); T.move('Mestre','Orc 2',12,11); e=T.e(); n=[c['label'] for c in e['combatants']]; T.say(n); T.upto('Orc 1'); T.show(['Mestre','Pena'])
    T.say('== orc da vez foge: tirar'); T.t('Mestre','RemoveCombatant',combatantId=T.id('Orc 1')); T.show(['Mestre','Pena']); T.undo(); T.show(['Mestre']); T.close()
globals()[sys.argv[1]]()
