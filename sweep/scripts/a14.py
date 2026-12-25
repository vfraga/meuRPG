"""play one normal action: atk who key target face [dmg] | end | st | log [who] | hp name dmg | undo | cond name a,b"""
from fight import *
a=sys.argv[2:]; e=enc(); ENC[0]=e['id'] if e else None; I=lambda n: byname(enc(),n)['id']
def st():
    e=enc()
    if not e: return print('no fight')
    cur=[x['label'] for x in e['combatants'] if x['id']==e.get('currentCombatantId')]
    print(flush=True); print('round',e.get('round'),'turn',cur,[(x['label'],x.get('hitPointsCurrent',0),x.get('conditions') or '',x.get('col',0),x.get('row',0)) for x in e['combatants']])
if a[0]=='atk':
    who,k,t,f=a[1:5]; n={'art1':'Ferro','druida':'Urze','bruxo':'Cinza','maga':'Sálvia','art2':'Latão'}.get(who,who); w=who if who in P else 'mestre'; n=n if n in [x['label'] for x in enc()['combatants']] else n
    r=E_(w,'RollAttack',attackerId=I(n),attackKey=k,targetId=I(t),idempotencyKey=key(),d20Face=int(f),**({} if w!='mestre' else dict(rollMode='ROLL_MODE_NORMAL',modeReason='mesa')))
    print('atk',short(r,350) if err(r) else {x:r.get(x) for x in ('outcome','attackTotal','hit','pendingDamageId')} or list(r))
    if len(a)>5 and not err(r):
        pid=r.get('pendingDamageId') or (r.get('pendingDamage') or {}).get('id') or (r.get('attack') or {}).get('pendingDamageId')
        if not pid: print(short(r,900))
        else: r=E_(w,'RollDamage',pendingDamageId=pid,idempotencyKey=key(),typedSum=int(a[5])); print('dmg',short(r,200) if err(r) else 'ok')
elif a[0]=='end':
    for _ in range(int(a[1]) if len(a)>1 else 1):
        c=enc()['currentCombatantId']; r=E_('mestre','EndTurn',idempotencyKey=key(),expectedCombatantId=c,discardPendingDamage=True); 
        if err(r): print('end',short(r,300))
elif a[0]=='log':
    w=a[1] if len(a)>1 else 'mestre'; r=E_(w,'ListCombatLog'); print(json.dumps(r,ensure_ascii=False)[-2500:])
elif a[0]=='ball':
    r=E_('maga','CastSpell',casterId=I('Sálvia'),spellKey='spell:'+a[1],slot={'level':3},**({'direction':{'dx':int(a[2]),'dy':int(a[3])}} if a[1]=='lightning-bolt' else {'aim':{'col':int(a[2]),'row':int(a[3])}}),idempotencyKey=key()); print('cast',short(r,700))
elif a[0]=='hold':
    r=E_('bruxo','CastSpell',casterId=I('Cinza'),spellKey='spell:hold-person',slot={'level':3,'pact':True},targets=[{'combatantId':I(a[1])}],idempotencyKey=key()); print('hold',short(r,300) if err(r) else 'ok')
elif a[0]=='eb':
    r=E_('bruxo','CastSpell',casterId=I('Cinza'),spellKey='spell:eldritch-blast',targetIds=[I(a[1])],idempotencyKey=key(),d20Faces=[int(x) for x in a[2].split(',')]); print('eb',short(r,300) if err(r) else 'ok')
elif a[0]=='mv':
    r=E_(a[1] if a[1] in P else 'mestre','MoveCombatant',combatantId=I(a[2]),idempotencyKey=key(),col=int(a[3]),row=int(a[4])); print('mv',short(r,250) if err(r) else 'ok')
elif a[0]=='hp': print(short(E_('mestre','AdjustCombatantHitPoints',combatantId=I(a[1]),idempotencyKey=key(),damage=int(a[2])),150))
st()
