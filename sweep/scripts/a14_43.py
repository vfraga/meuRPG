from undodiff import *
evidence('A14-undo-react-rebuke-2'); f=F('b'); M,J=f.M,f.J; B=J[2]
w=[w for w in f.e().get('reactionWindows',[]) if 'REBUKE' in w['kind']]; say('open',[(x['kind'],x.get('reactorLabel'),x.get('status'),x.get('reactorId')==f.id('Breu')) for x in w], 'undoable now?',uid(f))
for x in w: say('ogre save',R(M.e('AnswerReaction',windowId=x['id'],rollInApp=True)))
for e in f.last():
    d=e.get('damage') or {}
    if d.get('status','').endswith('AWAITING_ROLL'): say('roll',R(B.e('RollDamage',pendingDamageId=d['id'],rollInApp=True)))
say([(w['kind'],w.get('status')) for w in f.e().get('reactionWindows',[])],f.hp('Breu','Ogro 2')); log(M,M.enc,4)
for i in range(6):
    u=uid(f)
    if not u: say('nothing undoable',f.hp('Breu','Ogro 2')); break
    say(R(M.e('UndoLastAction',expectedEventId=u)),f.hp('Breu','Ogro 2'),f.c('Breu').get('reactionUsed'),[v.get('used') for v in next(v for v in M('GetLiveSession',quiet=True)['vitals'] if v['name']=='Breu').get('pactSlots',{}).items()] if 0 else '')
