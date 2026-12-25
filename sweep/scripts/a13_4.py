from a13_3 import *
def wall():
    T=Table(EV+'A13-09-wall-check.txt'); T.fight([('mage',1,'Mago'),('goblin',1,'Goblin')],{**POS,'Mago':(16,9),'Goblin':(16,10)},{'Goblin':20,'Mago':14,'Pena':8,**LOW})
    T.M.call('PaintMapCells',campaignId=T.cid,mapId=T.map,layer='MAP_LAYER_WALL',value=1,squares=[{'col':12,'row':r} for r in range(20)])
    T.say('muro entre os dois: o arco do goblin'); T.hit('Mestre','Goblin','basic:1','Pena',13); T.move('Mestre','Goblin',11,10); T.end(); T.show(['Mestre'])
    T.cast('Mestre','Mago','misty-step',2,[],destination={'col':16,'row':12}); T.show(['Mestre','Pena']); T.close()
def dart():
    T=Table(EV+'A13-21-darts2.txt'); r=T.M.call('ListTrapPresets',campaignId=T.cid)
    T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(20,15)},{'Pena':20,'Goblin':14,**LOW}); trap(T,r,'poison-darts')
    D=T.t('Mestre','ListTrapDamages')['damages']; print(D[0]); 
    try: print(T.M.call('ApplyTrapDamage',campaignId=T.cid,trapDamageId=D[0]['id'],idempotencyKey=str(__import__('uuid').uuid4())))
    except Exception as e: print('ERR',e)
    T.pv('Pena'); T.close()
def fog():
    "same wall, fog on"
    T=Table(EV+'A13-09-wall-fog.txt'); T.fight([('mage',1,'Mago')],{**POS,'Mago':(16,9)},{'Mago':20,'Pena':8,**LOW})
    T.M.call('PaintMapCells',campaignId=T.cid,mapId=T.map,layer='MAP_LAYER_WALL',value=1,squares=[{'col':12,'row':r} for r in range(20)])
    print(T.t('Mestre','SetMapFog',mapId=T.map,fogEnabled=True))
    T.show(['Pena']); T.cast('Mestre','Mago','misty-step',2,[],destination={'col':16,'row':12}); T.show(['Mestre','Pena']); T.close()
def rebuke_wall():
    "ogre behind a wall? the mage hits the warlock with a missile, then a wall stands between"
    T=Table(EV+'A13-09-wall-opportunity.txt'); T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(8,8)},{'Goblin':20,'Pena':8,**LOW})
    T.M.call('PaintMapCells',campaignId=T.cid,mapId=T.map,layer='MAP_LAYER_WALL',value=1,squares=[{'col':c,'row':8} for c in (6,7,9,10)])
    T.show(['Pena']); T.close()
def cw(mode):
    T=Table(EV+'A13-16-undo-%s.txt'%mode,extra_party=[None,None,BARD] if mode!='nobard' else [None]*3); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(5,8),'Goblin 2':(12,9)},{'Musgo':20,'Pena':14,'Goblin 1':10,'Goblin 2':8,'Faisca':4,'Rebite':3,'Cinza':1})
    if mode=='inspire':
        T.t('Musgo','GiveBardicInspiration',actorId=T.id('Musgo'),targetId=T.id('Pena')); T.upto('Pena')
        T.t('Pena','RollAttack',attackerId=T.id('Pena'),attackKey='spell:fire-bolt',targetId=T.id('Goblin 2'),d20Face=5); h=T.t('Pena','ListHeldRolls')['offers'][0]; T.t('Pena','AnswerHeldRoll',holdId=h['holdId'],die={'use':True,'typedFace':1})
    else:
        T.upto('Goblin 1'); face=5 if mode=='nobard' else 12
        T.hit('Mestre','Goblin 1','basic:0','Musgo',face)
        if mode=='used': T.ans('Musgo',True,'CUTTING',typed=8)
        if mode=='usedhit': T.ans('Musgo',True,'CUTTING',typed=1)
        if mode=='passed': T.ans('Musgo',False,'CUTTING')
    T.show(['Mestre']); T.say('desfazer 1'); T.undo(); T.say('desfazer 2'); T.undo(); T.show(['Mestre','Musgo']); T.close()
def cs(mode):
    T=Table(EV+'A13-08-undo-counter-%s.txt'%mode); T.fight([('mage',1,'Mago')],{**POS,'Mago':(16,9)},{'Mago':20,'Pena':8,**LOW})
    spell=('fireball',3,dict(origin={'col':7,'row':9})) if 'ball' in mode else ('misty-step',2,dict(destination={'col':16,'row':12}))
    T.cast('Mestre','Mago',spell[0],spell[1],[],**spell[2])
    for w in ('Pena','Cinza'):
        if 'used' in mode and T.wins(w): T.ans(w,True,'COUNTER',slot={'level':3,'pact':True} if w=='Cinza' else {'level':3}); break
        if T.wins(w): T.ans(w,False,'COUNTER')
    T.show(['Mestre'])
    for i in (1,2,3): T.say('desfazer',i); T.undo()
    T.show(['Mestre']); T.res('Pena'); T.res('Cinza'); T.close()
def oa(mode):
    T=Table(EV+'A13-22-undo-%s.txt'%mode,guard=mode.startswith('guard')); T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(8,8)},{'Goblin':20,'Pena':8,**LOW})
    if mode.startswith('guard'):
        T.move('Mestre','Goblin',6,6); T.hit('Mestre','Goblin','basic:0','Rebite',14); T.show(['Mestre'])
        for w in ('Faisca','Rebite'):
            for _ in T.wins(w): T.ans(w,'used' in mode)
    else:
        T.t('Mestre','ReadyAction',combatantId=T.id('Goblin'),kind='READIED_KIND_ATTACK',triggerText='x') if 0 else None
        T.move('Mestre','Goblin',12,8); T.show(['Mestre'])
        if T.wins('Pena'): print(T.wins('Pena')[0]['kind'])
    T.show(['Mestre'])
    for i in (1,2,3): T.say('desfazer',i); T.undo()
    T.show(['Mestre']); T.close()
def ctl(mode):
    T=Table(EV+'A13-08-undo-control-%s.txt'%mode)
    if mode=='far':
        T.fight([('mage',1,'Mago')],{**POS,'Mago':(24,9)},{'Mago':20,'Pena':8,**LOW}); T.cast('Mestre','Mago','misty-step',2,[],destination={'col':24,'row':12})
    if mode=='player':
        T.fight([('mage',1,'Mago'),('ogre',1,'Ogro')],{**POS,'Mago':(12,9),'Ogro':(9,11)},{'Cinza':20,'Mago':14,'Ogro':9,'Pena':8,'Faisca':4,'Rebite':3,'Musgo':2})
        T.cast('Cinza','Cinza','hold-person',3,['Mago'],pact=True); T.show(['Mestre']); 
        for w in T.wins('Mestre'):
            if 'COUNTER' in w['kind']: T.t('Mestre','AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_PASS'); break
    if mode=='playerfree':
        T.fight([('ogre',1,'Ogro')],{**POS,'Ogro':(9,11)},{'Cinza':20,'Ogro':9,'Pena':8,'Faisca':4,'Rebite':3,'Musgo':2}); T.t('Cinza','RollAttack',attackerId=T.id('Cinza'),attackKey='spell:eldritch-blast',targetId=T.id('Ogro'),d20Face=10)
    T.show(['Mestre']); T.res('Cinza')
    for i in (1,2): T.say('desfazer',i); T.undo()
    T.show(['Mestre']); T.res('Cinza'); T.close()
def squeeze():
    T=Table(EV+'A07-28-squeeze.txt'); T.fight([('ogre',1,'Ogro'),('goblin',1,'Goblin')],{**POS,'Ogro':(12,9),'Goblin':(20,15),'Pena':(5,9)},{'Ogro':20,'Pena':8,'Goblin':6,**LOW})
    T.M.call('PaintMapCells',campaignId=T.cid,mapId=T.map,layer='MAP_LAYER_WALL',value=1,squares=[{'col':10,'row':r} for r in range(20) if r!=9])
    T.say('fresta de 1 quadrado'); T.move('Mestre','Ogro',10,9); T.show(['Mestre']); T.move('Mestre','Ogro',7,9); T.show(['Mestre','Pena'])
    r=T.t('Mestre','RollAttack',attackerId=T.id('Ogro'),attackKey='basic:0',targetId=T.id('Pena'),d20Face=12); T.undo(); T.undo(); T.undo(); T.show(['Mestre']); T.close()
def forced():
    "the master pushes the wizard out of the ogre's reach by hand: no opportunity; a jump over a gap"
    T=Table(EV+'A07-10-forced-jump.txt'); T.fight([('ogre',1,'Ogro')],{**POS,'Ogro':(9,9)},{'Pena':20,'Ogro':9,**LOW})
    T.move('Mestre','Pena',4,3,forced=True); T.show(['Mestre']); T.undo(); T.show(['Mestre'])
    T.move('Pena','Pena',6,9); T.show(['Mestre','Pena']); T.undo(); T.show(['Mestre']); T.close()
def joint():
    from threading import Thread
    T=Table(EV+'A07-25-joint-both-end.txt'); T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(20,15)},{'Goblin':3,'Pena':15,'Musgo':12,'Faisca':9,'Cinza':18,'Rebite':20}); T.show(['Mestre'])
    for _ in range(6):
        e=T.e(); g=[c['label'] for c in e['combatants'] if c.get('initiative')==next(x for x in e['combatants'] if x['id']==e['currentCombatantId']).get('initiative')]
        if len(g)>1: break
        T.end()
    T.say('grupo',g); th=[Thread(target=lambda n=n: T.t(n if n!='Goblin' else 'Mestre','EndTurn',expectedCombatantId=T.id(n),expectedRound=T.e()['round'])) for n in g for _ in (1,2)]
    [t.start() for t in th]; [t.join() for t in th]; T.show(['Mestre','Pena']); T.close()
def endhit():
    T=Table(EV+'A07-18-end-with-hit.txt'); T.fight([('ogre',1,'Ogro')],{**POS,'Ogro':(5,8)},{'Ogro':20,'Musgo':8,'Pena':6,'Faisca':4,'Rebite':3,'Cinza':1}); T.say('ogro ao lado')
    T.hit('Mestre','Ogro','basic:0','Musgo',12); P=T.pend(); T.say('dano esperando',[(p['status'],p.get('amount')) for p in P]); 
    r=T.t('Mestre','EndEncounter'); T.say(T.sub(r)[:300]); c=T.do('Musgo','GetCharacter',characterId=T.c('Musgo')['characterId']); T.say('Musgo PV',json.dumps(c['character'].get('vitals',c['character'].get('hitPoints')))[:200]); T.close()
if __name__=="__main__": globals()[sys.argv[1]](*sys.argv[2:])
