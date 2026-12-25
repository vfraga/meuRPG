from fight import *
e=start(['druida'],[('goblin',1)],name='Toca'); init(e); print(adj('druida',hitPointsCurrent=9)); print(short(M('EndEncounter',campaignId=C,encounterId=enc()['id'],idempotencyKey=key()),40))
print('no rest since the fight:',short(P['druida']('SpendHitDice',campaignId=C,characterId=ids['druida'],idempotencyKey=key(),faces=8,typedFace=4),300)); print(hp()['Urze'])
