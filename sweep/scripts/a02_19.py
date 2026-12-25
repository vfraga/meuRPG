from base import *
print(short(cast('maga','maga','mage-armor',slot={'level':1},targetIds=[ids['maga']]),80)); print(adj('maga',hitPointsCurrent=7)); print(hp())
x=G('mestre','maga'); f=copy.deepcopy(x['sheet']['full']); print(f['skillProficiencyKeys'],f['preparedSpellKeys'])
print('player',short(P['maga']('UpdateCharacter',campaignId=C,characterId=ids['maga'],revision=x['revision'],name=x['name'],sheet={'full':f}),120))
f['skillProficiencyKeys']=['skill:arcana','skill:history']; f['preparedSpellKeys']=[k for k in f['preparedSpellKeys'] if k!='spell:web']+['spell:detect-magic']
r=M('UpdateCharacter',campaignId=C,characterId=ids['maga'],revision=x['revision'],name=x['name'],sheet={'full':f}); print('master',short(r,80)); print(hp(),V('maga','maga').get('armorClassBase')); print(G('maga','maga')['sheet']['full']['skillProficiencyKeys'])
print('rest'); print(not err(rest())); print(hp(),V('maga','maga').get('armorClassBase'))
