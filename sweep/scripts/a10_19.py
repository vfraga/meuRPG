"""A10 extra batch 19: a poison needle outside a fight on the concentrating wizard, the long rest before the master applies it; the same needle in a fight."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-33-trap-and-rest'); end_any(); vitals(I,hitPointsCurrent=20,_quiet=True); vitals(B,hitPointsCurrent=32,_quiet=True); rest('LONG',_quiet=True)
    pr=[q for q in M('ListTrapPresets',_quiet=True)['presets'] if q['key']=='trap:poison-needle'][0]
    pt=M.t('CreateMapPoint',mapId=S['map'],kind='MAP_POINT_KIND_TRAP',name='Baú com agulha',description='Uma agulha na fechadura.',xBp=6000,yBp=5000,trap={'presetKey':pr['key'],'findDc':20,'areaSize':1,'trigger':pr['trigger'],'effect':pr['effect'],'state':'TRAP_STATE_ARMED'}); pid=pt['point']['id']
    def V2(l): V(B,b,l); V(B,M,l); E_(l); log('casts',[(c['spellNamePt'],c['status']) for c in (M('ListSpellCasts',_quiet=True).get('active') or [])]); log('waiting',json.dumps(M('ListTrapDamages',_quiet=True).get('damages',[]),ensure_ascii=False)[:500])
    log('## 32 outside a fight'); b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:haste',slot={'level':3},targetIds=[R],_quiet=True); x=M.t('FireTrap',mapId=S['map'],pointId=pid,targetIds=[B]); log(json.dumps(x.get('firing',{}).get('caught') if not isinstance(x,Err) else str(x),ensure_ascii=False)[:1200]); V2('fired')
    log('the master forgets it and gives a long rest'); rest('LONG',_quiet=True); V2('next morning')
    for dm in M('ListTrapDamages',_quiet=True).get('damages',[]):
        y=M.t('ApplyTrapDamage',trapDamageId=dm.get('id') or dm.get('damageId')); log(str(y)[:300])
    V2('applied after the rest'); log('activity read by J2',str(b('ListTrapActivity',_quiet=True))[:300]); S['trap']=pid; save()
