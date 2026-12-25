from fight import *
evidence('A14-after-the-end')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
say('### S19 last hit wrong, fight ended'); f.end(); f.win(); f.to('Breu'); f.put('Goblin 1',14,11)
for i in range(6):
    x=f.att('Breu','equipment:dagger','Goblin 1',who=B); 
    if f.hp('Goblin 1')['Goblin 1'][0]<7 or 'ERR' in x: break
    f.undo()
say(f.hp('Goblin 1')); d=f.vit('Sálvia',hitPointsCurrent=9); e=M.enc
say('end',R(M.e('EndEncounter'))); say('undo after the end:',R(f.undo())); x=M.e('AdjustCombatantHitPoints',combatantId=f.id('Goblin 1'),hitPoints=0) ; say('adjust NPC after the end',R(x))
say('correct a player after the end',R(M.t('AdjustCharacterVitals',characterId=f.st['pcs'][0],hitPointsCurrent=20,expectedRevision=[v for v in M('GetLiveSession',quiet=True)['vitals'] if v['name']=='Sálvia'][0].get('revision',0))))
say('### S23 rest given and taken back'); V=lambda:[(v['name'],v.get('hitPointsCurrent'),v.get('spellSlots'),v.get('pactSlotsUsed'),v.get('hitDiceUsed')) for v in M('GetLiveSession',quiet=True)['vitals']][:3]
say('before',V()); say(R(M.t('TakeRest',kind='REST_KIND_LONG'))); say('after',V()); say('J1 reads',[(v['name'],v.get('hitPointsCurrent')) for v in S('GetLiveSession',quiet=True)['vitals']])
say('second long rest right after',R(M.t('TakeRest',kind='REST_KIND_LONG')))
