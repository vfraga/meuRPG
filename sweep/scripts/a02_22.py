from base import *
l=P['mestre']('ListCharacters',campaignId=C); f=[c for c in l['characters'] if c['name']=='Fagulha'][0]
x=P['mestre']('GetCharacter',campaignId=C,characterId=f['id']); s=x['character']['sheet']['full']; d=x['character'].get('derived') or x.get('derived') or {}
print({k:s.get(k) for k in s if 'kill' in k or 'ackground' in k}); print([ (k.get('key') or k.get('skill'),k.get('proficient') or k.get('proficiency')) for k in d.get('skills',[]) if k.get('proficient') or k.get('proficiency')]); print('issues',d.get('issues'))
