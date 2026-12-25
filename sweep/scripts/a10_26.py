"""A10 extra batch 26: one needle, two damages, on a caster who concentrates: how many concentration saves, in a fight and outside."""
from a10_14 import *
def needle(t,**k):
    pr=[q for q in M('ListTrapPresets',_quiet=True)['presets'] if q['key']=='trap:poison-needle'][0]
    pt=M('CreateMapPoint',mapId=S['map'],kind='MAP_POINT_KIND_TRAP',name='Agulha',description='x',xBp=6000,yBp=5000,trap={'presetKey':pr['key'],'findDc':20,'areaSize':1,'trigger':pr['trigger'],'effect':pr['effect'],'state':'TRAP_STATE_ARMED'},_quiet=True)['point']['id']
    return M('FireTrap',mapId=S['map'],pointId=pt,targetIds=[t],_quiet=True)['firing']['caught'][0]
def clean():
    for q in M('ListTrapDamages',_quiet=True).get('damages',[]): M.t('DiscardTrapDamage',trapDamageId=q['id'],_quiet=True)
if __name__=='__main__':
    open_log('A10-41-needle-and-concentration'); end_any(); clean(); rest('LONG',_quiet=True)
    log('## in a fight'); f=Fight([R,B],[('monster:goblin',1)],order=['Bela','Runa'],name='Agulha'); f.to('Bela'); f.cast(b,'Bela','spell:haste',['Runa'],3,_quiet=True); x=needle(f.c('Bela')['id']); log([(q['amount'],q['damageTypePt']) for q in x['damages']])
    ds=[q for q in M('ListTrapDamages',_quiet=True).get('damages',[])]; log('waiting',len(ds),'in the fight',str(f.e().get('trapDamages'))[:200])
    for q in ds:
        y=M.t('ApplyTrapDamage',trapDamageId=q['id'],_quiet=True); log('applied',q['amount'],q['damageTypePt'],str(y) if isinstance(y,Err) else y.get('concentrationDc'))
        for w in f.e().get('reactionWindows',[]):
            if not w.get('closedReason'): log('  window',{k:w[k] for k in w if k in('kind','concentrationSave','id')}); b.t('ResolveConcentrationSave',encounterId=f.id,windowId=w['id'],d20Face=12) if 'concentrationSave' in w else None
    f.tail(5,b); f.show('Bela','after',(M,)); f.close(); 
    log('## outside a fight, left for the screen'); rest('LONG',_quiet=True); b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:haste',slot={'level':3},targetIds=[R],_quiet=True); x=needle(B); log([(q['amount'],q['damageTypePt']) for q in x['damages']])
