from base import *
x=G('mestre','maga'); f=copy.deepcopy(x['sheet']['full']); f['magicItems']=[{'key':'item:wand-of-the-war-mage-1'}]
r=M('UpdateCharacter',campaignId=C,characterId=ids['maga'],revision=x['revision'],name=x['name'],sheet={'full':f}); print(short(r,200) if err(r) else r['character']['sheet']['full']['magicItems'])
i=r['character']['sheet']['full']['magicItems'][0]['id']; b=lambda: ([s.get('attackBonus') for s in derived(G('maga','maga'))['spellcasting']],[(a['namePt'],a['attackBonus']) for a in derived(G('maga','maga'))['attacks']])
print('before',b()); print(att('maga','maga',i)); print('attuned',b())
