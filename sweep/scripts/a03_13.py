"""A03 extra batch 13: the table's spells outside a fight (buff, heal on two, a poison), and carried into a fight; the trap's poison on a table race."""
from a10_14 import *
if __name__=='__main__':
    open_log('A03-26-table-spells-outside'); end_any(); rest('LONG',_quiet=True); sm=lambda k:S[k]
    vitals(B,hitPointsCurrent=10,_quiet=True); vitals(D,hitPointsCurrent=10,_quiet=True)
    log('## Solda Viva on two, typed 4, level 1'); x=r.t('CastSpellOutsideCombat',casterCharacterId=R,spellKey=S['mender'],slot={'level':1},targetIds=[B,D],typedSum=4); V(B,b); V(D,d); V(R,r)
    x=r.t('CastSpellOutsideCombat',casterCharacterId=R,spellKey=S['mender'],slot={'level':1},targetIds=[B,D,I],typedSum=4)
    log('## Têmpera on Bela'); x=r.t('CastSpellOutsideCombat',casterCharacterId=R,spellKey=S['temper'],slot={'level':1},targetIds=[B]); E_('tempered')
    log('## Vapor Tóxico asks a save'); x=r.t('CastSpellOutsideCombat',casterCharacterId=R,spellKey=S['fumes'],slot={'level':1},targetIds=[I]); E_('fumes')
    f=Fight([R,B],[('monster:ogre',1)],order=['Bela','Runa'],name='Têmpera'); f.show('Bela','in the fight',(M,b)); log(json.dumps([(q['targetLabels'],q['sourceNamePt'],q.get('clockTextPt')) for q in M('ListLastingEffects',encounterId=f.id,_quiet=True).get('effects',[])],ensure_ascii=False))
    f.to('Bela'); o=f.opts('Bela')['options']['attacks'][0]['attack']; x=f.attack(b,'Bela','Ogro',o['key'],12); log(str(x)[:900] if not isinstance(x,Err) else ''); f.close(); V(R,r)
    log('## the needle on Nilo, whose table race resists poison'); pr=[q for q in M('ListTrapPresets',_quiet=True)['presets'] if q['key']=='trap:poison-needle'][0]
    pt=M('CreateMapPoint',mapId=S['map'],kind='MAP_POINT_KIND_TRAP',name='Agulha 2',description='x',xBp=6000,yBp=5000,trap={'presetKey':pr['key'],'findDc':20,'areaSize':1,'trigger':pr['trigger'],'effect':pr['effect'],'state':'TRAP_STATE_ARMED'},_quiet=True)['point']['id']
    who=R if 'resist' in str(M('GetCharacter',characterId=R,_quiet=True)['character']['derived']).lower() else N
    before=vit(who)['hitPointsCurrent']; M('FireTrap',mapId=S['map'],pointId=pt,targetIds=[who],_quiet=True)
    for q in M('ListTrapDamages',_quiet=True).get('damages',[]):
        if q['characterId']==who: log({k:q.get(k) for k in ('characterName','amount','damageTypePt','adjustments','steps','suggestedAmount','resistance')}); y=M.t('ApplyTrapDamage',trapDamageId=q['id'],_quiet=True); log(str(y)[-500:]); log('hp',before,'->',vit(who)['hitPointsCurrent'])
