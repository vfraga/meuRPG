exec(open('a15_4.py').read().split("print(s(aw(")[0])
exec("def opts"+open('a15_4.py').read().split("def opts")[1].split("print('at 0")[0])
W='class:warlock'; ab={'abilityIncrease':{'charisma':2}}
f=G('mestre','bruxo')['sheet']['full']; print({k:f.get(k) for k in ('cantripKeys','knownSpellKeys','featureChoiceKeys')})
print('roll then average',up('bruxo',W,hitPoints=AV,**ab,cantripKeys=['spell:mage-hand' if 'spell:mage-hand' not in f['cantripKeys'] else 'spell:poison-spray'],knownSpellKeys=['spell:misty-step'] if 'spell:misty-step' not in f.get('knownSpellKeys',[]) else ['spell:darkness']))
print('Ferro 4',up('art1',eng,hitPoints={'method':'LEVEL_UP_HIT_POINTS_METHOD_ROLLED_PHYSICAL','value':8},abilityIncrease={'intelligence':1,'constitution':1}))
print(hp()); print(s(aw(reason='Senhor da mina',amount=20000,characterIds=[ids[w] for w in ('art1','art2','druida','bruxo','maga')])))
for w,k in (('art1',eng),('druida','class:druid'),('bruxo',W),('maga','class:wizard')):
    o=opts(w,k); print(w,short({k:v for k,v in o.items() if k not in('classChoices','invocationSwap') and v not in (False,[],0)},900))
