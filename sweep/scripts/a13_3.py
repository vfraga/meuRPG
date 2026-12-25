from mesa import *
import sys
EV='/root/p6/sweep/evidence/'
POS={'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(8,9)}
LOW={'Faisca':4,'Rebite':3,'Musgo':2,'Cinza':1}
def k0():
    T=Table(EV+'A13-21-trap.txt')
    r=T.M.call('ListTrapPresets',campaignId=T.cid)
    for p in r['presets']: T.say(p['key'],p['namePt'],p.get('fallFt'),json.dumps(p.get('effect'),ensure_ascii=False)[:160])
    T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(20,15)},{'Pena':20,'Goblin':14,**LOW})
    trap(T,r,'simple-pit')
    for w in T.wins('Pena'): T.t('Pena','AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE',slot={'level':1},creatureIds=[T.id('Pena')])
    T.show(['Mestre','Pena','Musgo']); T.say(T.sub(T.t('Mestre','ListTrapDamages'))[:700]); T.res('Pena'); T.log('Pena',n=4); T.log('Musgo',n=4); T.close()
def trap(T,r,key):
    p=[p for p in r['presets'] if key in p['key']][0]
    q=T.M.call('CreateMapPoint',campaignId=T.cid,mapId=T.map,kind='MAP_POINT_KIND_TRAP',name=p['namePt'],xBp=int(8.5/28*10000),yBp=int(9.5/20*10000),trap={k:p[a] for k,a in (('presetKey','key'),('noticeDc','noticeDc'),('findDc','findDc'),('areaSize','areaSize'),('trigger','trigger'),('effect','effect')) if a in p})
    f=T.t('Mestre','FireTrap',mapId=T.map,pointId=q['point']['id'],targetIds=[T.id('Pena')]); T.say(T.sub(f)[:1500]); T.show(['Mestre','Pena','Musgo'])
def k1():
    T=Table(EV+'A13-21-darts.txt'); r=T.M.call('ListTrapPresets',campaignId=T.cid)
    T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(20,15)},{'Pena':20,'Goblin':14,**LOW}); trap(T,r,'poison-darts')
    D=[d for d in T.t('Mestre','ListTrapDamages')['damages']]; T.say([(d['trapPointId'][:4],d['characterName'],d['amount'],d['damageTypePt']) for d in D])
    for d in D: T.t('Mestre','ApplyTrapDamage',trapDamageId=d['id'])
    T.pv('Pena'); T.show(['Pena','Musgo']); T.log('Pena',n=4); T.log('Musgo',n=4); T.close()
def s9(which):
    T=Table(EV+'A13-09-counter-limits-%s.txt'%which); pos={**POS,'Mago':(16,9)}
    if which=='far': pos['Mago']=(22,9)
    T.fight([('mage',1,'Mago')],pos,{'Mago':20,'Pena':8,**LOW})
    if which=='hidden': T.t('Mestre','SetCombatantHidden',combatantId=T.id('Mago'),hidden=True)
    if which=='wall': T.M.call('PaintMapCells',campaignId=T.cid,mapId=T.map,layer='MAP_LAYER_WALL',value=1,squares=[{'col':12,'row':r} for r in range(20)])
    T.say(which); T.cast('Mestre','Mago','misty-step',2,[],**({'destination':{'col':pos['Mago'][0],'row':12}})); T.show(['Mestre','Pena','Cinza']); T.log('Pena',n=2); T.close()
def c1(): # chain: a round of reactions
    T=Table(EV+'A13-28-chain-round.txt'); T.fight([('ogre',1,'Ogro'),('mage',1,'Mago')],{**POS,'Ogro':(9,9),'Mago':(16,9)},{'Ogro':20,'Mago':14,'Pena':8,**LOW})
    T.say('1 ogro acerta Pena; escudo'); T.hit('Mestre','Ogro','basic:0','Pena',10); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre']); T.end()
    T.say('2 mago: bola de fogo; Pena sem reação, Cinza deixa passar'); T.cast('Mestre','Mago','fireball',3,[],origin={'col':6,'row':8}); T.show(['Pena','Cinza']); T.ans('Cinza',False,'COUNTER')
    for p in T.pend():
        if 'AWAITING_ROLL' in p['status']: T.t('Mestre','RollDamage',pendingDamageId=p['id'],rollInApp=True); break
    T.say('3 aplica; Cinza repreende'); n=0
    while n<12:
        n+=1; W=T.wins('Mestre')
        if W:
            w=W[0]
            if w.get('secondStep'): T.t('Mestre','AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE',typed=5)
            elif 'REBUKE' in w['kind']: T.ans('Cinza',True,'REBUKE',slot={'level':3,'pact':True})
            else: T.say('outra janela',w['kind']); break
            continue
        P=T.pend()
        if not P: break
        T.t('Mestre','ApplyPendingDamage',pendingDamageId=P[0]['id'])
    T.show(['Mestre','Pena','Cinza','Musgo']); T.pv(); T.end(); T.show(['Mestre']); T.say('4 roda a rodada; reações voltam'); 
    for _ in range(6): T.end()
    T.show(['Mestre']); T.res('Pena'); T.res('Cinza'); T.log('Pena',n=7); T.log('Musgo',n=7); T.close()
def c2(): # chain: mistake, undo two, reroll with typed advantage
    T=Table(EV+'A13-29-chain-undo.txt'); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(9,9),'Goblin 2':(14,14)},{'Goblin 1':20,'Goblin 2':14,'Pena':8,**LOW})
    T.hit('Mestre','Goblin 1','basic:0','Pena',13); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre']); T.res('Pena'); T.move('Mestre','Goblin 1',9,10); T.show(['Mestre'])
    for _ in range(3): T.undo(); T.show(['Mestre','Pena']); T.res('Pena')
    T.hit('Mestre','Goblin 1','basic:0','Pena',None,5,d20Faces=[13,18],rollMode='ROLL_MODE_ADVANTAGE',modeReason='flanco'); T.show(['Mestre','Pena']); T.ans('Pena',False,'SHIELD'); 
    for p in T.pend(): T.dmg('Mestre',p['id'],5)
    T.apply(); T.show(['Mestre','Pena','Musgo']); T.res('Pena'); T.log('Pena',n=4); T.close()
def h8(): # hidden attacker vs shield prompt
    T=Table(EV+'A13-24-hidden.txt'); T.fight([('goblin',1,'Goblin')],{**POS,'Goblin':(14,9)},{'Goblin':20,'Pena':8,**LOW}); T.t('Mestre','SetCombatantHidden',combatantId=T.id('Goblin'),hidden=True)
    T.hit('Mestre','Goblin','basic:1','Pena',None,d20Faces=[13,12]) ; T.hit('Mestre','Goblin','basic:1','Pena',13) if not T.wins('Pena') else None
    T.show(['Mestre','Pena','Musgo']); T.ans('Pena',True,'SHIELD',slot={'level':1}); T.show(['Mestre','Pena','Musgo']); T.log('Pena',n=2); T.log('Musgo',n=2); T.close()
BARD=dict(n='Musgo',race='race:human',sub='',cls='class:bard',subc='subclass:lore',lv=5,sc=scores(8,14,14,10,12,16),armor='equipment:leather-armor',shield=False,w=['equipment:rapier'],sk=['skill:performance','skill:persuasion','skill:perception'],c=['spell:vicious-mockery','spell:light','spell:mage-hand'],k=['spell:'+x for x in 'healing-word faerie-fire cure-wounds thunderwave heroism sleep hold-person invisibility'.split()])
def b1():
    T=Table(EV+'A13-15-bard.txt',extra_party=[None,None,BARD]); T.fight([('goblin',2,'Goblin')],{**POS,'Goblin 1':(5,8),'Goblin 2':(14,14)},{'Musgo':20,'Goblin 1':14,'Pena':12,'Faisca':4,'Rebite':3,'Cinza':1})
    T.t('Musgo','GiveBardicInspiration',actorId=T.id('Musgo'),targetId=T.id('Pena')); T.show(['Mestre','Pena']); T.end('Musgo')
    T.say('16 palavras cortantes'); r=T.t('Mestre','RollAttack',attackerId=T.id('Goblin 1'),attackKey='basic:0',targetId=T.id('Musgo'),d20Face=12); T.show(['Mestre','Musgo','Pena']); r=T.ans('Musgo',True,'CUTTING',typed=6); T.show(['Mestre','Musgo']); T.log('Pena',n=3)
    for q in T.pend(): T.dmg('Mestre',q['id'],3)
    T.apply(); T.pv('Musgo'); T.upto('Pena'); T.show(['Mestre'])
    T.say('15 inspiração num ataque'); T.t('Pena','RollAttack',attackerId=T.id('Pena'),attackKey='spell:fire-bolt',targetId=T.id('Goblin 2'),d20Face=5); T.show(['Mestre','Pena']); h=T.t('Pena','ListHeldRolls'); T.say(T.sub(h)[:500]); 
    if h.get('offers'): T.say(T.sub(T.t('Pena','AnswerHeldRoll',holdId=h['offers'][0]['holdId'],die={'use':True,'typedFace':8}))[:500])
    T.show(['Mestre','Pena']); T.log('Pena',n=2); T.close()
if __name__=="__main__": globals()[sys.argv[1]](*sys.argv[2:])
