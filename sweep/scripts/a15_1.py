from fight import *
e=enc(); ENC[0]=e['id']
W={'Ferro':'art1','Latão':'art2','Urze':'druida','Cinza':'bruxo','Sálvia':'maga'}
def cur(): 
    e=enc(); return next(x for x in e['combatants'] if x['id']==e['currentCombatantId'])
def end():
    c=cur(); r=E_('mestre','EndTurn',idempotencyKey=key(),expectedCombatantId=c['id'],discardPendingDamage=True); print('end',c['label'],short(r,200) if err(r) else 'ok')
end(); end()
c=cur(); print(c['label'],[ (s.get('spell',s).get('namePt'),s.get('enabled'),s.get('spell',s).get('alwaysPrepared')) for s in E_('druida','GetTurnOptions',combatantId=c['id'])['options'].get('spells',[])]); end()
c=cur(); r=E_('bruxo','CastSpell',casterId=c['id'],spellKey='spell:hold-person',slot={'level':2,'pact':True},targetIds=[byname(e,'Hobgoblin')['id']],idempotencyKey=key()); print('hold',short(r,300) if err(r) else 'ok'); 
end(); c=cur(); r=E_('maga','CastSpell',casterId=c['id'],spellKey='spell:magic-missile',slot={'level':2},targetIds=[byname(e,'Goblin 2')['id']]*4,idempotencyKey=key(),rollInApp=True); print('mm',short(r,300) if err(r) else 'ok'); end()
for n in ('Hobgoblin','Goblin 1','Goblin 2','Goblin 3','Goblin 4'):
    r=E_('mestre','AdjustCombatantHitPoints',combatantId=byname(e,n)['id'],idempotencyKey=key(),hitPoints=0); 
    if err(r): print(n,short(r,200))
for n,h in (('Urze',12),('Sálvia',5),('Latão',0)):
    r=E_('mestre','AdjustCombatantHitPoints',combatantId=byname(e,n)['id'],idempotencyKey=key(),hitPoints=h); 
    if err(r): print(n,short(r,200))
print(hp())
