from undodiff import *
evidence('A14-undo-rebuke-half'); f=F('b'); M,J=f.M,f.J; B=J[2]
f.win(); f.end(); say(R(f.vit('Breu',hitPointsCurrent=38,pactSlotsUsed=0))); f.to('Ogro 2'); say(f.cur(),'round',f.e()['round'])
pos=lambda *l:{x:(f.c(x)['col'],f.c(x)['row']) for x in l}
def lines(): return [(e['kind'][16:],e.get('actorLabel'),(e.get('damage') or {}).get('amount'),bool(e.get('undoable'))) for e in f.last()[-6:]]
say('start',pos('Breu','Ogro 2'),f.hp('Breu')); f.put('Breu',16,7); f.put('Ogro 2',14,6); say('moved by hand',pos('Breu','Ogro 2'))
for i in range(20):
    x=f.att('Ogro 2','basic:0','Breu')
    if 'ERR' in x or any('REBUKE' in w['kind'] for w in f.e().get('reactionWindows',[])): break
    f.undo()
for t in range(1):
    for w in f.e().get('reactionWindows',[]): say('rebuke',R((B if t==0 else M).e('AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE',rollInApp=True,**({'slot':dict(level=3,pact=True)} if t==0 else {}))))
w=f.e().get('reactionWindows',[]); say('open',[(x['kind'][14:],x.get('secondStep')) for x in w]); say('question for the master',M('ListCombatLog',quiet=True,encounterId=M.enc).get('undoableEventId'))
say('after hit, rebuke half-way',f.hp('Breu','Ogro 2'),pos('Breu','Ogro 2'),lines())
for i in range(5):
    u=uid(f)
    if not u: say('nothing undoable'); break
    r=M.e('UndoLastAction',expectedEventId=u); say('undo',i,R(r),f.hp('Breu','Ogro 2'),pos('Breu','Ogro 2'),lines()[-3:])
