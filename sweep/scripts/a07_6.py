from mesa import *
import sys
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
LOW={'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1}
def e1():
    T=Table(EV+'A07-08-dash-rubble.txt'); T.M.call('PaintMapCells',campaignId=T.cid,mapId=T.map,layer='MAP_LAYER_DIFFICULT_TERRAIN',value=1,squares=[{'col':c,'row':r} for c in range(8,12) for r in range(3,8)])
    T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(20,15)},{'Faisca':20,'Goblin':10,'Pena':5,'Rebite':3,'Musgo':2,'Cinza':1})
    T.move('Faisca','Faisca',7,4); T.t('Faisca','TakeAction',combatantId=T.id('Faisca'),actionKey='standard:dash'); T.show(['Mestre']); T.move('Faisca','Faisca',10,4); T.show(['Mestre']); T.t('Mestre','SetCombatantConditions',combatantId=T.id('Faisca'),conditions={'keys':['condition:restrained']}); T.move('Faisca','Faisca',11,4); T.show(['Mestre','Faisca','Pena']); 
    for _ in range(4): T.undo()
    T.show(['Mestre']); T.close()
def e2(): # familiar
    T=Table(EV+'A07-23-familiar.txt',swap={'Pena':('feather-fall','find-familiar')}); p=T.by['Pena']
    r=None
    try: r=p.call('CastSummon',campaignId=T.cid,characterId=T.char['Pena'],spellKey='spell:find-familiar',ritual=True,summon={'creatureKeys':['monster:owl'],'names':['Pio']})
    except Err as x: T.say('  !! CastSummon',x)
    if r: T.say(T.sub(r)[:700])
    x=json.dumps(r or {}); 
    try:
        g=T.by['Mestre'].call('GetStartRoster',campaignId=T.cid); T.say('elenco',T.sub(g)[:1500])
    except Err as x: T.say(x)
    T.G=T; T.close()
def e3(): # chain C1 whole round
    T=Table(EV+'A07-25-chain-round.txt'); T.fight([('goblin',3,'Goblin')],{**POS,'Goblin 1':(7,5),'Goblin 2':(9,9),'Goblin 3':(11,7)},{'Pena':19,'Goblin 1':17,'Musgo':14,'Rebite':13,'Goblin 2':9,'Cinza':8,'Goblin 3':4,'Faisca':2})
    T.show(['Mestre']); T.say('== Pena teia/onda'); T.cast('Pena','Pena','thunderwave',1,['Goblin 2'],direction={'dx':1,'dy':0}); T.show(['Mestre','Musgo']); T.move('Pena','Pena',4,9); T.show(['Mestre']); T.skip(); T.end('Pena')
    T.say('== G1'); T.hit('Mestre','Goblin 1','basic:0','Rebite',14,3); T.pv('Rebite'); T.end()
    T.say('== Musgo'); T.cast('Musgo','Musgo','faerie-fire',1,[],origin={'col':9,'row':7}); T.show(['Mestre','Pena']); T.end('Musgo')
    T.say('== Rebite'); T.hit('Rebite','Rebite','equipment:warhammer','Goblin 1',12,8); T.show(['Mestre']); T.end('Rebite')
    T.say('== G2'); T.t('Mestre','TakeAction',combatantId=T.id('Goblin 2'),actionKey='standard:dodge'); T.end()
    T.say('== Cinza'); T.atk('Cinza','Cinza','spell:eldritch-blast','Goblin 3',12,5); T.atk('Cinza','Cinza','spell:eldritch-blast','Goblin 2',[12]) if False else None; T.show(['Mestre']); T.end('Cinza')
    T.say('== G3 e Faisca'); T.end(); T.t('Faisca','Help',combatantId=T.id('Faisca'),kind='HELP_KIND_ATTACK',allyId=T.id('Rebite'),targetId=T.id('Goblin 1')); T.end('Faisca'); T.show(); T.log('Cinza',n=20); T.close()
def e4(): # chain C2 undo back
    T=Table(EV+'A07-26-chain-undo.txt'); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(5,8),'Goblin 2':(5,9)},{'Musgo':20,'Goblin 1':12,'Goblin 2':8,'Pena':5,'Faisca':3,'Rebite':3,'Cinza':1})
    T.t('Musgo','TakeAction',combatantId=T.id('Musgo'),actionKey='standard:dodge'); T.end('Musgo'); T.hit('Mestre','Goblin 1','basic:0','Musgo',14,4); 
    r=T.atk('Mestre','Goblin 1','basic:0','Musgo',None,d20Faces=[14,3]) if False else None
    T.t('Mestre','RollAttack',attackerId=T.id('Goblin 1'),attackKey='basic:0',targetId=T.id('Musgo'),d20Faces=[14,13]); T.show(['Mestre','Musgo','Pena'])
    for p in T.pend(): T.dmg('Mestre',p['id'],4)
    T.apply(); T.pv('Musgo'); T.move('Mestre','Goblin 1',6,8); T.show(['Mestre']); T.skip(); T.move('Mestre','Goblin 1',7,8)
    for i in range(6): T.say('passo',i+1); T.undo(); T.pv('Musgo'); T.show(['Mestre'])
    T.log('Pena',n=8); T.close()
globals()[sys.argv[1]]()
