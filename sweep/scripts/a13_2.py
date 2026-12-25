from mesa import *
import sys,threading
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
LOW={'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1}
def h1(): # lucky typed + app, attack and concentration
    T=Table(EV+'A13-14-lucky.txt'); T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(6,6)},{'Faisca':20,'Goblin':12,'Pena':8,'Rebite':3,'Musgo':2,'Cinza':1})
    T.opts('Faisca','Faisca'); a=[x for x in T.t('Faisca','ListTurnOptions',combatantId=T.id('Faisca')).get('attacks',[])] if 0 else None
    r=T.t('Faisca','RollAttack',attackerId=T.id('Faisca'),attackKey='equipment:shortsword',targetId=T.id('Goblin'),d20Face=1); T.say(str(r)[:500]); T.show(['Mestre','Faisca','Pena']); T.say(T.sub(T.t('Mestre','ListHeldRolls'))[:600]); T.close()
def h2(): # rebuke kills; rebuke when dropped; own-turn
    T=Table(EV+'A13-11-rebuke-zero.txt'); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(13,10),'Goblin 2':(5,10)},{'Goblin 1':19,'Goblin 2':14,'Pena':4,**LOW}); T.hp('Cinza',4)
    T.hit('Mestre','Goblin 1','basic:1','Cinza',15,5); T.show(['Mestre','Cinza']); T.log('Musgo',n=2); T.hp('Cinza',20); T.end(); T.hit('Mestre','Goblin 2','basic:0','Cinza',None,5,d20Faces=[15,14]); T.ans('Cinza',True,'REBUKE',slot={'level':3,'pact':True}); w=T.wins('Mestre'); 
    if w: T.t('Mestre','AnswerReaction',windowId=w[0]['id'],answer='REACTION_CHOICE_USE',typed=3)
    for p in T.pend(): T.dmg('Cinza',p['id'],20)
    T.show(['Mestre','Cinza','Musgo']); T.log('Musgo',n=4); T.end(); T.show(['Mestre']); T.close()
def h3(): # readied magic missile held, concentration broken
    T=Table(EV+'A13-18-readied-spell.txt'); T.fight([('goblin',1,'Goblin'),('ogre',1,'Ogro')],{**POS,'Goblin':(9,9),'Ogro':(20,10)},{'Pena':20,'Goblin':14,'Ogro':8,**LOW})
    T.cast('Pena','Pena','detect-magic',1,[]) if 0 else None
    T.t('Pena','ReadyAction',combatantId=T.id('Pena'),triggerText='quando o ogro aparecer',kind='READIED_KIND_SPELL',spellKey='spell:magic-missile',slotLevel=2); T.show(['Mestre','Pena','Musgo']); T.res('Pena'); T.end('Pena')
    T.hit('Mestre','Goblin','basic:0','Pena',15); T.ans('Pena',False); 
    for p in T.pend(): T.dmg('Mestre',p['id'],4)
    T.apply(); T.show(['Mestre','Pena','Musgo']); w=T.wins('Pena'); 
    if w: T.t('Pena','ResolveConcentrationSave',windowId=w[0]['id'],d20Face=4)
    T.show(['Mestre','Pena','Musgo']); T.res('Pena'); T.log('Pena',n=4); T.log('Musgo',n=3); T.say('== desfazer'); T.undo(); T.show(['Mestre']); T.undo(); T.show(['Mestre']); T.close()
def h4(): # guard feature
    T=Table(EV+'A13-13-guard.txt',guard=True); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,5),'Goblin 2':(12,12)},{'Goblin 1':19,'Goblin 2':14,'Pena':8,**LOW})
    T.show(['Mestre','Rebite']); T.move('Mestre','Goblin 1',7,5); T.show(['Mestre','Faisca','Rebite','Musgo']); T.ans('Faisca',True); T.ans('Rebite',True); T.show(['Mestre','Rebite','Musgo']); T.log('Musgo',n=4); T.close()
def h5(): # trap dart, falling outside combat
    pass
def h6(): # one save or two: ice storm on a concentrating druid; feature that halves; crit shield repeated
    T=Table(EV+'A13-28-storm-concentration.txt'); T.fight([('mage',1,'Mago')],{**POS,'Mago':(16,9)},{'Musgo':20,'Mago':12,'Pena':8,'Faisca':4,'Rebite':3,'Cinza':2})
    T.cast('Musgo','Musgo','faerie-fire',1,['Mago']); T.ans('Mestre',False,'COUNTER'); T.show(['Mestre']); T.end('Musgo'); T.cast('Mestre','Mago','ice-storm',4,[],origin={'col':5,'row':8})
    for w in ('Pena','Cinza'): T.ans(w,False,'COUNTER')
    n=0
    for k in range(40):
        ps=[p for p in T.pend() if p['targetId']==T.id('Musgo')]; ws=[(w,x) for w in ('Musgo','Cinza') for x in T.wins(w) if x.get('forYou')]
        if ws:
            w,x=ws[0]
            if 'CONC' in x['kind']: n+=1; T.say('TESTE DE CONCENTRACAO',n,T.sub(x)[:420]); T.t(w,'ResolveConcentrationSave',windowId=x['id'],d20Face=15)
            else: T.ans(w,False)
            continue
        if not ps: break
        p=ps[0]
        if 'AWAITING_ROLL' in p['status']: T.t('Mestre','RollDamage',pendingDamageId=p['id'],rollInApp=True)
        else: T.t('Mestre','ApplyPendingDamage',pendingDamageId=p['id']); T.pv('Musgo')
    T.say('testes:',n); T.log('Mestre',n=6); T.close()
def h7(): # shield with 21; crit
    T=Table(EV+'A13-04-crit.txt'); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,9),'Goblin 2':(8,8)},{'Goblin 1':20,'Goblin 2':14,'Pena':8,**LOW})
    T.atk('Mestre','Goblin 1','basic:0','Pena',20); T.show(['Mestre','Pena']); T.dmg('Mestre',T.pend()[0]['id'],8); T.apply(); T.end(); T.hit('Mestre','Goblin 2','basic:0','Pena',17); T.show(['Mestre','Pena']); T.close()
globals()[sys.argv[1]]()
