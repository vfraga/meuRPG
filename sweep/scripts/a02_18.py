from base import *
def st_(t): d=derived(G('mestre','druida')); print(t,{a['namePt']:a['score'] for a in d['abilities']}['Constituição'],d['hitPointsMax'],hp()['Urze'][:3])
print(adj('druida',hitPointsCurrent=15)); st_('attuned, CON own')
x=G('mestre','druida'); f=copy.deepcopy(x['sheet']['full']); print({k:v for k,v in f.items() if 'cor' in k.lower() or 'verride' in k.lower()})
f['itemAbilityScores']={'constitution':19}
r=M('UpdateCharacter',campaignId=C,characterId=ids['druida'],revision=x['revision'],name=x['name'],sheet={'full':f}); print(short(r,100)); st_('value typed')
r=att('mestre','druida','m4',False); print(r if 'AC' not in r else 'ended'); st_('attunement ended, value still typed')
x=G('mestre','druida'); f=copy.deepcopy(x['sheet']['full']); f.pop('itemAbilityScores',None); r=M('UpdateCharacter',campaignId=C,characterId=ids['druida'],revision=x['revision'],name=x['name'],sheet={'full':f}); st_('value cleared')
