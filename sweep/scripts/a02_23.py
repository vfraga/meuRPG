from base import *
x=G('mestre','druida'); f=copy.deepcopy(x['sheet']['full']); f['magicItems'].append({'key':'item:staff-of-the-magi'})
r=M('UpdateCharacter',campaignId=C,characterId=ids['druida'],revision=x['revision'],name=x['name'],sheet={'full':f}); print(short(r,300) if err(r) else [(m['namePt'],m.get('restrictionPt'),m.get('restriction')) for m in r['character']['sheet']['full']['magicItems']])
rest('SHORT')
