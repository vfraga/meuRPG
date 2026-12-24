from base import *
print(short(cast('maga','maga','mage-armor',slot={'level':1},targetIds=[ids['maga']]),100)); print('vit base AC',V('maga','maga').get('armorClassBase'),'sheet',derived(G('maga','maga'))['armorClass'])
r=edit('maga',extraAbilityBonuses={},name='Sálvia da Torre'); print('rename',short(r,120) if err(r) else 'ok')
