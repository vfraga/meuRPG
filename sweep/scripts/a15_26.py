from fight import *
e=start(['bruxo','maga'],[('goblin',1)],name='Queda'); init(e); e=enc(); ENC[0]=e['id']
print('down',adj('maga',hitPointsCurrent=0))
for x in e['combatants']:
    if x['label']=='Goblin': print(short(E_('mestre','AdjustCombatantHitPoints',combatantId=x['id'],idempotencyKey=key(),hitPoints=0),50))
M('EndEncounter',campaignId=C,encounterId=ENC[0],idempotencyKey=key()); print('after',hp()['Sálvia'], {k:v for k,v in V('mestre','maga').items() if 'eath' in k or 'life' in k.lower() or 'cond' in k.lower()})
