from fight import *
r=M('StartEncounter',campaignId=C,idempotencyKey=key(),name='Poço',participants=[{'characterId':ids[w]} for w in ('druida','maga','art1')],monsters=[{'creatureKey':'monster:goblin','count':2},{'creatureKey':'monster:hobgoblin','count':1,'hidden':True}],monstersHidden=False,mode='ENCOUNTER_MODE_MAP')
if err(r): r=M('StartEncounter',campaignId=C,idempotencyKey=key(),name='Poço',participants=[{'characterId':ids[w]} for w in ('druida','maga','art1')],monsters=[{'creatureKey':'monster:goblin','count':3}],monstersHidden=True,mode='ENCOUNTER_MODE_MAP')
print(short(r,150)); e=r['encounter']; print([(x['label'],x.get('hidden')) for x in e['combatants']]); init(e)
print('player sees',[x['label'] for x in (P['maga']('GetEncounter',campaignId=C)['encounter']['combatants'])])
def cur(): 
    e=enc(); return next(x for x in e['combatants'] if x['id']==e['currentCombatantId'])
done=set()
for _ in range(8):
    c=cur()
    if c['label']=='Urze' and 1 not in done: done.add(1); print('shape',short(E_('druida','UseWildShape',combatantId=c['id'],idempotencyKey=key(),creatureKey='monster:wolf'),200) if 0 else short(P['druida']('EnterWildShape',campaignId=C,characterId=ids['druida'],creatureKey='monster:wolf',idempotencyKey=key()),200) if 'EnterWildShape' in mp.SVC else [k for k in mp.SVC if 'Shape' in k])
    if c['label'].startswith('Sálvia') and 2 not in done: done.add(2); print('web',short(E_('maga','CastSpell',casterId=c['id'],spellKey='spell:web',slot={'level':2},aim={'col':12,'row':3},idempotencyKey=key()),300))
    E_('mestre','EndTurn',idempotencyKey=key(),expectedCombatantId=c['id'],discardPendingDamage=True)
