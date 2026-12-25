from fight import *
e=enc(); ENC[0]=e['id']
def cur(): 
    e=enc(); return next(x for x in e['combatants'] if x['id']==e['currentCombatantId'])
def end():
    c=cur(); r=E_('mestre','EndTurn',idempotencyKey=key(),expectedCombatantId=c['id'],discardPendingDamage=True); 
    if err(r): print('end',c['label'],short(r,200))
who={'Ferro':'art1'}
am=lambda: G('art1','art1')['sheet']['full'].get('ammunition')
print('ammo',am()); shots=0
for _ in range(24):
    c=cur()
    if c['label']=='Ferro':
        g=[x for x in enc()['combatants'] if x['label'].startswith('Goblin') and x['state']!='COMBATANT_STATE_DEFEATED'][0]
        r=E_('art1','RollAttack',attackerId=c['id'],attackKey='equipment:crossbow-light',targetId=g['id'],idempotencyKey=key(),d20Face=3); shots+=1; print('shot',shots,short(r,160) if err(r) else 'ok',am())
        r=E_('art1','RollAttack',attackerId=c['id'],attackKey='equipment:crossbow-light',targetId=g['id'],idempotencyKey=key(),d20Face=3); print('second attack (loading?)',short(r,300) if err(r) else 'ok',am())
        if shots==3: break
    end()
r=M('EndEncounter',campaignId=C,encounterId=ENC[0],idempotencyKey=key()); print('end fight',short(r,100) if err(r) else 'ok')
