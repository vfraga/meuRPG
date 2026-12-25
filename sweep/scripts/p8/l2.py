from table import *
import concurrent.futures as cf
"""two at once: the druid's healing word and the wizard's own turn; the master undoes while the wizard casts"""
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(12,9)),('ogre','Og',(13,11))], first=['W','D','K','B','O1','Og'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(5,14)})
def a(): return t.P['W'].raw(C,'CastSpell',dict(campaignId=t.camp,encounterId=t.enc,casterId=t.id('W'),spellKey='spell:fireball',slot=dict(level=3),origin=dict(col=12,row=9),rollInApp=True,idempotencyKey=idk()))
def b(): return t.M.raw(C,'EndTurn',dict(campaignId=t.camp,encounterId=t.enc,expectedCombatantId=t.id('W'),expectedRound=t.E()['round'],idempotencyKey=idk(),discardPendingDamage=True))
with cf.ThreadPoolExecutor(2) as ex: r=[f.result() for f in (ex.submit(a),ex.submit(b))]
print('cast and end of turn at once', [(s,j.get('code'),j.get('message')) for s,j in r], t.cur(), t.vit('W')['spellSlots'], len(t.pend()), t.cb('W').get('actionUsed')); show(t,'after','')
