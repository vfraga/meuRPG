from undodiff import *
evidence('A14-undo-react-rebuke-3'); f=F('b'); M,J=f.M,f.J; B=J[2]
def st(): 
    v=next(v for v in M('GetLiveSession',quiet=True)['vitals'] if v['name']=='Breu'); return f.hp('Breu','Ogro 2'),'reaction used',f.c('Breu').get('reactionUsed'),{k:x for k,x in v.items() if 'act' in k and k!='characterId'}
say(st(),[(w['kind'][14:],w.get('status'),{k:x for k,x in w.items() if k in('step','awaiting','saveRoll','answerNow','chosen','choice')}) for w in f.e().get('reactionWindows',[])])
for who,p in (('master',M),):
    for w in f.e().get('reactionWindows',[]): say('ogre save rolled',R(p.e('AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE',rollInApp=True)))
say([(w['kind'][14:],w.get('status')) for w in f.e().get('reactionWindows',[])],[(d.get('id')[:4],d.get('status')) for d in f.e().get('pendingDamages',[])]); 
E=f.last()[-5:]; say([(e['kind'][16:],e.get('actorLabel'),(e.get('damage') or {}).get('status'),e.get('undoable')) for e in E]); say(st())
