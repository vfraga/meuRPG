from table import *
t=load('y'); t.end()
r=t.P['K']('play.v1.LastingEffectService','ListCharacterEffects',campaignId=t.camp,characterId=t.ch['K']); print('K asks', short(r,1500))
print({k:v[:8] for k,v in t.ch.items()})
