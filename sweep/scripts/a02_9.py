from base import *
r=P['maga']('ListSpellCasts',campaignId=C); L=r.get('casts',r); 
for x in (L if isinstance(L,list) else []):
    if 'CASTING' in x['status']: print(short(M('ConfirmCastTimePassed',campaignId=C,castId=x['id'],idempotencyKey=key()),200))
print(short(cast('maga','maga','mage-armor',slot={'level':1},targetIds=[ids['maga']]),100)); print('vit base AC',V('maga','maga').get('armorClassBase'))
