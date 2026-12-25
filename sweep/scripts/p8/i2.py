from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
import concurrent.futures as cf
t.fight([('goblin','G1',(28,9)),('orc','O1',(8,9)),('ogre','Ba',(7,12))], first=['W','D','K','B','G1','O1','Ba'], pos={'W':(3,8),'D':(4,10),'K':(4,7),'B':(1,3)})
def twice(title,mk):
    k=idk()
    with cf.ThreadPoolExecutor(3) as ex: rs=list(ex.map(lambda key: t.P['W'].raw(C,'CastSpell',dict(campaignId=t.camp,encounterId=t.enc,casterId=t.id('W'),rollInApp=True,idempotencyKey=key,**mk)),[k,k,idk()]))
    print('38',title,[(s,j.get('code'),j.get('message'),(j.get('cast') or {}).get('castId','')[:6]) for s,j in rs], t.vit('W')['spellSlots']); show(t,'38 '+title,'WB')
twice('fireball',dict(spellKey='spell:fireball',slot=dict(level=3),origin=dict(col=9,row=9))); p=t.pend()
with cf.ThreadPoolExecutor(2) as ex: print('roll twice',[(s,j.get('code')) for s,j in ex.map(lambda _: t.P['W'].raw(C,'RollDamage',dict(campaignId=t.camp,encounterId=t.enc,pendingDamageId=p[0]['id'],rollInApp=True,idempotencyKey=idk())),[1,2])]); t.dmg(); show(t,'rolled','W')
t.nt('W'); s0=t.vit('W')['spellSlots']; print('26'); r=c('W','hold-person',['G1'],lvl=2); r=c('W','fireball',at=(29,19),lvl=3); r=c('W','web',at=(28,9),lvl=2); print('same slots', s0==t.vit('W')['spellSlots']); r=c('W','hold-person',['G1'],lvl=2,by='M'); r=c('W','hold-person',['G1'],lvl=2,by='M',confirmedRules=['MASTER_RULE_SPELL_RANGE']); show(t,'26 the master goes ahead','WB')
t.nt('D'); r=c('D','detect-magic',[],lvl=1); show(t,'40 detect magic in a fight','D'); print(short(r and r['cast'],300)); r=c('D','fog-cloud',at=(8,9),lvl=1); print('silence'); 
