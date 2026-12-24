from show import *
evidence('A04-prep-while-playing')
ps,st=table('a'); M,J=ps[0],ps[1:]; m1,m2,bat=st['m1'],st['m2'],st['bat']
R=lambda x:{k:x[k] for k in x if k in('ERR','code','msg','details')} or 'ok'
say('## S18 delete what is in use')
say('delete NPC in fight: no RPC DeleteCharacter; MarkDead:','DeleteCharacter' in RPC)
say('delete the map of the fight',R(M.t('DeleteMap',_k=False,mapId=m1)))
say('delete the battle point of the fight',R(M.t('DeleteMapPoint',_k=False,mapId=m1,pointId=bat)))
say('archive the beast in the fight',R(M.t('ArchiveTableEntry',_k=False,key=st['beast'])))
short(M.en(),'M')
say('unarchive',R(M.t('UnarchiveTableEntry',_k=False,key=st['beast'])))
say('change beast HP meanwhile: 80->20')
say('delete image of map',[ (i['id'],i.get('name'),R(M.t('DeleteGalleryImage',_k=False,imageId=i['id']))) for i in M('ListGalleryImages').get('images',[])][:1])
say('## S24 wrong pictures')
say(upload(M,b'hello not an image','carta.png')); say(upload(M,b'%PDF-1.4 xx','mapa.pdf'))
import os as o
say('12 MB noise:',upload(M,b'\x89PNG\r\n\x1a\n'+o.urandom(12_000_000),'foto.png'))
from PIL import Image; b=io.BytesIO(); Image.effect_noise((9000,7000),50).save(b,'JPEG',quality=30); say('63 Mpx jpg',len(b.getvalue()),upload(M,b.getvalue(),'foto.jpg'))
b=io.BytesIO(); Image.effect_noise((4032,3024),40).convert('RGB').save(b,'JPEG',quality=70); say('phone 12 Mpx jpg',len(b.getvalue()),upload(M,b.getvalue(),'foto2.jpg'))
say('player uploads',upload(J[0],png(),'x.png'))
say('## S13 document')
d=M('GetCampaignDocument'); say(d); say('player:',J[0].t('GetCampaignDocument',_k=False))
