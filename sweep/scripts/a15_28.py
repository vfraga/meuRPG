from fight import *
p=G('maga','maga'); f=p['sheet']['full']; keys=f['preparedSpellKeys']
alt=[k for k in f['knownSpellKeys'] if k not in keys][0]
def prep(ks): return P['maga']('SetPreparedSpells',campaignId=C,characterId=ids['maga'],revision=G('maga','maga')['revision'],preparedSpellKeys=ks)
r=prep(keys[1:]+[alt]); print('first change',short(r,200)); r=prep(keys); print('second change',short(r,200))
print(adj('maga',hitPointsCurrent=0)); print('long rest',short(rest('LONG'),200)); print(hp()['Sálvia'])
r=prep(keys[1:]+[alt]); print('change after a rest at 0 HP',short(r,200))
