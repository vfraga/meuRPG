from fight import *
e=enc(); ENC[0]=e['id']
def cur(): 
    e=enc(); return next(x for x in e['combatants'] if x['id']==e['currentCombatantId'])
for _ in range(8):
    c=cur()
    if c['label']=='Urze': break
    E_('mestre','EndTurn',idempotencyKey=key(),expectedCombatantId=c['id'],discardPendingDamage=True)
print('wolf',short(P['druida']('AssumeWildShape',campaignId=C,characterId=ids['druida'],beastKey='monster:wolf',idempotencyKey=key()),150))
for n in ('Goblin 1',): print(short(E_('mestre','AdjustCombatantHitPoints',combatantId=byname(e,n)['id'],idempotencyKey=key(),hitPoints=0),60))
r=M('EndEncounter',campaignId=C,encounterId=ENC[0],idempotencyKey=key()); print('end',short(r,60))
print('casts',[(x['spellNamePt'],x['casterName'],x['status']) for x in P['maga']('ListSpellCasts',campaignId=C).get('casts',[])][:3])
print('shape',short(P['druida']('GetCharacterWildShape',campaignId=C,characterId=ids['druida']),500)); print(hp())
for w in ('mestre','maga'): 
    s=P[w]('GetEncounterSummary',campaignId=C,encounterId=ENC[0]) if 'GetEncounterSummary' in mp.SVC else {}; print(w,short(s,500))
