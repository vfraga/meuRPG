from a10_7 import *
if __name__=='__main__':
    open_log('A10-12-restoration-wand'); end_any(); vitals(I,hitPointsCurrent=5,_quiet=True); rest('LONG',_quiet=True)
    log('Nilo is poisoned for one hour before the fight'); M.t('AddCharacterEffect',characterIds=[N],catalogKey='condition:poisoned',durationKind='EFFECT_DURATION_KIND_SECONDS',seconds=3600,playerVisible=True); E_()
    f=Fight([R,B,D,I,N],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo','Runa','Nilo'],name='Ogro'); O='Ogro'
    f.show('Nilo','joins',(M,n,b)); f.to('Sálvia'); nn=f.c('Nilo'); c=f.c('Sálvia'); log('druid',c.get('col'),c.get('row'),'nilo',nn.get('col'),nn.get('row'))
    M.t('MoveCombatant',encounterId=f.id,combatantId=c['id'],col=nn['col']-1,row=nn['row']+1)
    x=f.cast(d,'Sálvia','spell:lesser-restoration',['Nilo'],2); 
    if not isinstance(x,Err): log(json.dumps(x.get('cast'),ensure_ascii=False)[:500])
    f.show('Nilo','',(M,n,b)); E_('after'); f.tail(2,b); V(D,d)
    log('## 20 wand'); f.to('Bela'); w=entry(B,'item:wand-of-magic-missiles'); o=f.opts('Bela',b); 
    log([ (q.get('spellKey') or q.get('spell',{}).get('key'),str(q)[:200]) for q in o['options']['spells'] if 'missile' in str(q)][:3])
    x=b.t('SpendCharges',characterId=B,entryId=w,amount=2) ; log(str(x)[:200])
    f.tail(2,i); log('economy',f.opts('Bela',b)['options']['economy']['action']); x=f.cast(b,'Bela','spell:magic-missile',['Ogro'],2); log(str(x)[:200]) if isinstance(x,Err) else None; V(B,b)
