from base import *
# spend gold: the player and the master through the API; two at once
from concurrent.futures import ThreadPoolExecutor as T
x=G('art1','art1'); f=copy.deepcopy(x['sheet']['full']); print('coins',f.get('coins'))
f['coins']={'gold':10}; print('player spends',short(P['art1']('UpdateCharacter',campaignId=C,characterId=ids['art1'],revision=x['revision'],name=x['name'],sheet={'full':f}),160))
def w(q): 
    g=copy.deepcopy(f); g['coins']=q; r=M('UpdateCharacter',campaignId=C,characterId=ids['art1'],revision=x['revision'],name=x['name'],sheet={'full':g}); return short(r,120) if err(r) else r['character']['sheet']['full'].get('coins')
with T(2) as t: print('two at once',list(t.map(w,[{'gold':10},{'gold':50}])))
print('negative',w({'gold':-5}))
