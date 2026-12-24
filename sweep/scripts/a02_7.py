from base import *
print('staff unattuned, 1 charge',short(P['druida']('SpendCharges',campaignId=C,characterId=ids['druida'],entryId='m6',amount=1,idempotencyKey=key()),500))
print('leave shape',short(P['druida']('LeaveWildShape',campaignId=C,characterId=ids['druida'],idempotencyKey=key()),200))
print(eq('maga','maga','leather-armor',False)); print(short(cast('maga','maga','mage-armor',slot={'level':1},targetIds=[ids['maga']]),160)); print('vit base AC',V('maga','maga').get('armorClassBase'),'sheet',derived(G('maga','maga'))['armorClass'])
print('put leather on with the spell running',eq('maga','maga','leather-armor',True),V('maga','maga').get('armorClassBase'),short(P['maga']('ListCharacterEffects',campaignId=C,characterId=ids['maga']),100)); print(eq('maga','maga','leather-armor',False),V('maga','maga').get('armorClassBase'))
print('S7 unprepared sleep',short(cast('maga','maga','sleep',slot={'level':1}),300)); print('S8 ritual',short(cast('maga','maga','detect-magic',asRitual=True),200))
print('S6-master CON curse', [short(brief(r['character']),200) if not err(r) else short(r,200) for r in [edit('maga',extraAbilityBonuses={'strength':-2})]]); print(hp())
