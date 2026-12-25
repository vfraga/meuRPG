"""A10 extra batch 30: heal and correction at once; two dice at once while the master gives the next rest; a ten-minute cast and a running haste; Revivify waiting over a long rest; a druid in a form through the night."""
from a10_14 import *
from concurrent.futures import ThreadPoolExecutor as X
def par(*fs):
    with X(len(fs)) as p: return [q.result() for q in [p.submit(g) for g in fs]]
s_=lambda y: str(y) if isinstance(y,Err) else 'ok'
if __name__=='__main__':
    open_log('A10-45-at-once'); end_any(); rest('LONG',_quiet=True)
    log('## the druid heals while the master corrects the same number'); 
    for t in (1,2,3):
        vitals(R,hitPointsCurrent=10,_quiet=True); rv=vit(R)['revision']
        y=par(lambda:d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:healing-word',slot={'level':1},targetIds=[R],typedSum=4,_quiet=True),lambda:M.t('AdjustCharacterVitals',characterId=R,expectedRevision=rv,hitPointsCurrent=20,_quiet=True)); log([s_(q) for q in y],'hp',vit(R)['hitPointsCurrent'],'druid slots',short(vit(D))['slots'])
    log('## a player spends a die while the master gives a long rest'); 
    for t in (1,2):
        rest('SHORT',_quiet=True); vitals(R,hitPointsCurrent=10,_quiet=True); y=par(lambda:r.t('SpendHitDice',characterId=R,faces=8,typedFace=5,_quiet=True),lambda:rest('LONG',_quiet=True)); v=vit(R); log(s_(y[0]),'hp',v['hitPointsCurrent'],'dice',v['hitDice'])
    log('## haste, then a cast of ten minutes'); rest('LONG',_quiet=True); b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:haste',slot={'level':3},targetIds=[R],_quiet=True); E_('hasted'); M.t('AdvanceGameTime',seconds=60,_quiet=True); E_('one minute later'); log([(c['spellNamePt'],c['status']) for c in (M('ListSpellCasts',_quiet=True).get('active') or [])])
    log('## the wolf form through the night'); y=d.t('TransformCharacter',characterId=D,_quiet=True); 
    log('## Revivify'); x=M('GetCharacter',characterId=D,_quiet=True)['character']; log('who has revivify',[nm for nm,cid in S['p'].items() if 'spell:revivify' in str(M('GetCharacter',characterId=cid,_quiet=True))])
