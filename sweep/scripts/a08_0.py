"""A08 set-up: the gear of the three, by the master, on their sheets; the infusion; the warlock's pact."""
from a10_14 import *
import content
def edit(cid,fn):
    c=M('GetCharacter',characterId=cid,_quiet=True)['character']; s=c['sheet']; fn(s['full'])
    r=M.t('UpdateCharacter',characterId=cid,name=c['name'],sheet=s,revision=c['revision'],_quiet=True); log('sheet',c['name'],str(r)[:600] if isinstance(r,Err) else 'saved'); return r
def atk(f,w,who=M):
    o=f.opts(w,who)['options']; log(f'   attacks of {w}, AC',f.c(w).get('armorClass'),[(a['attack']['key'],a['attack']['namePt'],a['attack'].get('attackBonus'),a['attack']['damage'],{k:v for k,v in a.items() if k not in('attack',)}) for a in o['attacks']])
if __name__=='__main__':
    open_log('A08-00-setup'); end_any()
    edit(R,lambda s:s.update(weaponKeys=['weapon:martelo-corrente@mesa','equipment:crossbow-light','equipment:handaxe','equipment:shortsword']))
    edit(N,lambda s:s.update(weaponKeys=['equipment:mace','equipment:crossbow-light','equipment:handaxe','equipment:javelin']))
    edit(I,lambda s:s.update(weaponKeys=['equipment:dagger','equipment:longsword'],featureChoiceKeys=['feature:eldritch-invocation-agonizing-blast','feature:eldritch-invocation-armor-of-shadows','feature:pact-of-the-blade']))
    for c,n in ((R,r),(N,PL[4])):
        x=n('ListCharacterInfusions',characterId=c,_quiet=True); log(str(x)[:1200])
    log(str(M('ListMagicItems',_quiet=True))[:300])
    S['shell']=content.add('tableCreature',{'namePt':'Couraça Vazia','baseKey':'monster:animated-armor','hitPoints':60,'armorClass':20,'attacks':[],'damageMods':[{'kind':'immune','damageTypes':['damage-type:force']}],'traits':[]}); save(); log('shell',S['shell'])
    for c,p_,k in ((R,r,'weapon:martelo-corrente@mesa'),(N,PL[4],'equipment:handaxe')):
        inf=p_('ListCharacterInfusions',characterId=c,_quiet=True); g=[q for q in inf['known'] if 'gume' in q['infusionKey']][0]['infusionKey']; t=p_('ListInfusionTargets',characterId=c,infusionKey=g,holderCharacterId=c,_quiet=True); log(str(t)[:900]); x=p_.t('InfuseItem',characterId=c,infusionKey=g,holderCharacterId=c,itemKey=k,revision=inf.get('revision',0))
    f=Fight([R,N,I],[(S['shell'],1),('monster:gargoyle',1)],order=['Runa','Nilo','Ivo'],name='Forja')
    for w in ('Runa','Nilo','Ivo'): atk(f,w)
    log([(c['label'],c.get('col'),c.get('row'),c.get('armorClass'),c.get('hitPointsMax')) for c in f.e()['combatants']]); f.close()
