from party import *
def item(key,**k): return {'key':key}|k
def give(cid,items,ammo=None):
    """The master adds magic items to a sheet."""
    c=M('GetCharacter',characterId=cid,_quiet=True)['character']; s=c['sheet']; s['full'].setdefault('magicItems',[]).extend(item(k) for k in items)
    r=M.t('UpdateCharacter',characterId=cid,name=c['name'],sheet=s,revision=c['revision'],_quiet=True)
    if isinstance(r,Err): log('   give refused',str(r)[:700]); return []
    return items_of(cid)
def items_of(cid,who=M): return who('GetCharacter',characterId=cid,_quiet=True)['character']['sheet']['full'].get('magicItems',[])
def entry(cid,key): return [i for i in items_of(cid) if i['key']==key][0]['id']
def rest(kind,who=M,**k): return who.t('TakeRest',kind='REST_KIND_'+kind,**k)
def vitals(cid,**k): return M.t('AdjustCharacterVitals',characterId=cid,expectedRevision=(vit(cid) or {}).get('revision',0),**k)
