from fight import *
e=enc(); 
if e: M('EndEncounter',campaignId=C,encounterId=e['id'],idempotencyKey=key())
print(hp()['Urze']); e=start(['druida','maga'],[('goblin',1)],name='Águias'); init(e); e=enc(); ENC[0]=e['id']; print([(x['label'],x['kind'][15:]) for x in e['combatants']])
for x in e['combatants']:
    if x['label'].startswith('Goblin') or x['label'].startswith('Águia') and x['label'].endswith('1'): print(x['label'],short(E_('mestre','AdjustCombatantHitPoints',combatantId=x['id'],idempotencyKey=key(),hitPoints=0),60))
M('EndEncounter',campaignId=C,encounterId=ENC[0],idempotencyKey=key())
print('creatures after',short(P['druida']('ListCharacterCreatures',campaignId=C,characterId=ids['druida']),700))
