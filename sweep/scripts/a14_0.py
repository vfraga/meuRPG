from fight import *
if not enc():
    m=[x for x in M('ListMaps',campaignId=C).get('maps',[])]; print([x['name'] for x in m]); print(short(M('SetCurrentMap',campaignId=C,mapId=m[0]['id']),150) if m else makemap())
    r=M('StartEncounter',campaignId=C,idempotencyKey=key(),name='Ponte',participants=[{'characterId':ids[w]} for w in ('art1','druida','bruxo','maga','art2')],monsters=[{'creatureKey':'monster:goblin','count':2},{'creatureKey':'monster:hobgoblin','count':1}],monstersHidden=False,mode='ENCOUNTER_MODE_MAP'); 
    if err(r): print(short(r,300))
e=enc(); ENC[0]=e['id']
print([(x['label'],x['kind'][15:],x.get('hidden')) for x in e['combatants']]); print(list(e)); print(json.dumps(e['combatants'][0])[:700])
