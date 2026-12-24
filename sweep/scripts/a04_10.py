from show import *
import zipfile
evidence('A04-package-roundtrip')
ps,st=table('a'); M,J=ps[0],ps[1:]; m1,m2=st['m1'],st['m2']
bat=[p['id'] for p in M('GetMap',mapId=m1)['points'] if p['kind'].endswith('BATTLE')][-1]; st['bat']=bat
M('SaveBattleEncounter',mapPointId=bat,encounter=dict(monsters=[dict(creatureKey='monster:ogre',count=1),dict(creatureKey='monster:goblin',count=4,name='Batedor')],hitPoints='MONSTER_HIT_POINTS_ROLLED',hidden=True))
M('UpdateMasterNotes',characterId=st['npc'],notes='Serve ao culto Qwyz') if 0 else None

M('StartCampaignExport')
for _ in range(60):
    x=M('GetCampaignExport',quiet=True)['export']
    if x['state'].endswith('DONE'): break
    time.sleep(.3)
z=M.req('GET',x['downloadPath']).content
i=M.t('BeginCampaignImport',_k=False,fileName='minas.meurpg.zip',totalBytes=len(z),fingerprint=__import__('hashlib').sha256(z).hexdigest()); say(i); i=i['upload']
for n in range(i['partCount']): #parts count from 1
    r=M.req('PUT',f"/uploads/campaign-imports/{i['id']}/parts/{n+1}",data=z[n*i['partSize']:(n+1)*i['partSize']]); say('part',n,r.status_code,r.text[:200])
say(M.t('PreviewCampaignImport',_k=False,importId=i['id']))
c=M.t('CreateCampaignFromImport',importId=i['id']); say(c); c2=M.t('CreateCampaignFromImport',importId=i['id']); say('second tap',c2)
nc=(c.get('campaign') or {}).get('id') or c.get('campaignId'); st['copy']=nc
N=P('M-copy','devidp-mesa-1'); N.camp=nc
for m in N('ListMaps')['maps']:
    g=N('GetMap',mapId=m['id']); say(m['name'],m.get('revealed'),[(p['kind'][15:],p['name'],p.get('hooks'),len(p.get('clues',[])),len(p.get('sceneActions',[])),(p.get('targetMap') or {}).get('name'),p.get('treasureFoundAt')) for p in g.get('points',[])],'tokens',len(g.get('tokens',[])))
say(N('ListBattleEncounters')); say([(c['name'],c['kind'],c.get('state')) for c in N('ListCharacters')['characters']])
say([c['name'] for c in M('ListMyCampaigns',campaignId=None)['campaigns']] if 0 else '')
save(st,'a')
