import os
from fight import *
evidence('A04-letter')
f=F('a'); M,J=f.M,f.J; uid=[(x.get('user') or x)['id'] for x in (p('GetMe',quiet=True) for p in f.ps)]
im=upload(M,png(6,8),'Carta do corvo.png')[1]['id']
say('close scene',R(M.t('CloseScene',_k=False)))
r=M.t('SetShownImage',_k=False,imageId=im,audience=dict(kind='IMAGE_AUDIENCE_KIND_CHOSEN_PLAYERS',userIds=[uid[2]]),keep=True); say(R(r))
def see():
    for j in J[:3]:
        g=j('GetLiveSession',quiet=True); say(j.name,'shown',g.get('shownImage'),'left',j.t('ListLeftImages',_k=False).get('images'))
see(); os.system('~/play-4-notes/b < ~/play-4-notes/let.js'); say('now all',R(M.t('SetShownImageAudience',_k=False,audience=dict(kind='IMAGE_AUDIENCE_KIND_WHOLE_TABLE')))); see()
say('stop',R(M.t('SetShownImage',_k=False))); see()
