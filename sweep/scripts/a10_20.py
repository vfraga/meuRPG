"""A10 extra batch 20: the needle's poison of one hour in a fight, then a short rest; then one outside a fight that waits."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-34-needle-in-a-fight'); end_any(); rest('LONG',_quiet=True); pr=[q for q in M('ListTrapPresets',_quiet=True)['presets'] if q['key']=='trap:poison-needle'][0]
    def fire(t):
        pt=M('CreateMapPoint',mapId=S['map'],kind='MAP_POINT_KIND_TRAP',name='Agulha',description='x',xBp=6000,yBp=5000,trap={'presetKey':pr['key'],'findDc':20,'areaSize':1,'trigger':pr['trigger'],'effect':pr['effect'],'state':'TRAP_STATE_ARMED'},_quiet=True)['point']['id']
        x=M.t('FireTrap',mapId=S['map'],pointId=pt,targetIds=[t],_quiet=True); log('needle',str(x) if isinstance(x,Err) else (x['firing']['caught'][0]['save']['outcome'],x['firing']['caught'][0].get('conditionKeys'),[(q['amount'],q['status']) for q in x['firing']['caught'][0]['damages']]))
    f=Fight([R,B,I],[('monster:goblin',1)],order=['Bela','Runa','Ivo'],name='Agulha')
    for w in ('Ivo','Bela','Ivo','Bela'):
        if not f.c(w).get('conditions'): fire(f.c(w)['id'])
    for w in ('Ivo','Bela'): f.show(w,'after the needle',(M,b))
    log(str(M('ListLastingEffects',encounterId=f.id,_quiet=True))[:500])
    f.close(); E_('after the fight'); rest('SHORT',_quiet=True); E_('after the hour'); 
    f=Fight([R,B,I],[('monster:goblin',1)],order=['Bela','Runa','Ivo'],name='Depois'); [f.show(w,'next fight',(M,)) for w in ('Ivo','Bela')]; f.close()
    fire(B); log('waiting outside',len(M('ListTrapDamages',_quiet=True).get('damages',[])))
