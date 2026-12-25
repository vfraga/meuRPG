from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
# 26 range and the master's warning; 38 double tap; 40 ritual; 41 silence and stun; 43 charm person; 44 rests
t.fight([('goblin','G1',(26,9)),('orc','O1',(8,9)),('bandit','Ba',(6,12))], first=['W','D','K','B','G1','O1','Ba'], pos={'W':(3,8),'D':(4,10),'K':(4,7),'B':(1,3)}); s0=t.vit('W')['spellSlots']
r=c('W','magic-missile',[('G1',3)],lvl=1); r=c('W','charm-person',['O1'],lvl=1); r=c('D','charm-person',['Ba'],lvl=1); r=tr(t.hit,'W','G1',15,'spell:ray-of-frost'); print('slots',t.vit('W')['spellSlots']==s0)
r=c('W','hold-person',['G1'],lvl=2,by='M'); 
import concurrent.futures as cf
k=idk(); body=dict(campaignId=t.camp,encounterId=t.enc,casterId=t.id('W'),spellKey='spell:fireball',slot=dict(level=3),origin=dict(col=9,row=9),rollInApp=True)
with cf.ThreadPoolExecutor(3) as ex: rs=list(ex.map(lambda key: t.P['W'].raw(C,'CastSpell',dict(body,idempotencyKey=key)),[k,k,idk()]))
print('38', [(s,j.get('code'),j.get('message'),(j.get('cast') or {}).get('castId','')[:6]) for s,j in rs], t.vit('W')['spellSlots']); show(t,'38','WB'); t.dmg()
t.nt('W'); r=c('W','detect-magic',[],lvl=1); r and print(short(r['cast'],300)); 
t.nt('D'); r=c('D','charm-person',['Ba'],lvl=1); show(t,'43 charm person in a fight','DB'); print(short(r and r['cast']['targets'],700))
t.nt('W'); tr(t.do,'M','SetCombatantConditions',combatantId=t.id('W'),conditions=dict(keys=['condition:stunned'])); r=c('W','misty-step',lvl=2,destination=dict(col=6,row=6)); r=c('W','fire-bolt',['Ba']); tr(t.do,'M','SetCombatantConditions',combatantId=t.id('W'),conditions=dict(keys=[])); 
t.nt('K'); r=c('K','shatter',at=(6,12),lvl=3,pact=True); t.dmg(); show(t,'S35 shatter by K','K'); print(t.vit('K')['pactSlots'], t.vit('W')['spellSlots']); t.end()
r=tr(t.M,'play.v1.ResourceService','TakeRest',campaignId=t.camp,kind='REST_KIND_SHORT',idempotencyKey=idk()); print('44 after a short rest K',t.vit('K')['pactSlots'],'W',t.vit('W')['spellSlots'],'D',t.vit('D')['spellSlots'])
r=tr(t.P['W'],'play.v1.ResourceService','UseArcaneRecovery',campaignId=t.camp,characterId=t.ch['W'],slots=[dict(level=3,count=1)],idempotencyKey=idk()); print(short(r,300), t.vit('W')['spellSlots'])
