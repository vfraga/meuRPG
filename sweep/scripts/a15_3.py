from base import *
print(hp())
f=G('mestre','druida')['sheet']['full']; print({k:f.get(k) for k in ('experiencePoints','level')}, [s for s in f['spells']] if 'spells' in f else list(f.keys()))
print('derived prep', short({k:v for k,v in derived(G('mestre','druida')).items() if 'repar' in k or 'issue' in k or 'hint' in k},900))
print('ListLevelUps',short(M('ListLevelUps',campaignId=C,characterId=ids['druida']),700))
print('undo last award (Dragão)',short(M('UndoLastXPAward',campaignId=C,idempotencyKey=key(),expectedAwardId=M('ListXPAwards',campaignId=C)['awards'][0]['id']),500))
print({x['name']:(x.get('experiencePoints',0),x['level'],x.get('canLevelUp')) for x in M('GetCampaignExperience',campaignId=C)['characters']})
