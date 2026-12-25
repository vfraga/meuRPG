from table import *
import table
t=load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
def eff(tag):
    print(tag, t.enc[:8]); 
    for x in t.E()['combatants']:
        if x.get('effects') or x.get('conditions'): print('   ', x['label'], x.get('conditions'), [(e['sourceNamePt'],e.get('originPt'),e.get('durationKind','')[21:],e.get('clockTextPt')) for e in x.get('effects',[])])
P=dict(pos={'W':(4,8),'D':(4,10),'K':(5,10),'B':(5,8)}, first=['Dr','W','D','K','B','O1','Wo'])
# clean the leftovers of the fight that runs, as the master
for x in t.E()['combatants']:
    for e in x.get('effects',[]): tr(t.M,'play.v1.LastingEffectService','EndLastingEffect',campaignId=t.camp,encounterId=t.enc,effectId=e['id'],idempotencyKey=idk())
eff('cleaned')
t.fight([('druid','Dr',(9,14)),('orc','O1',(3,9)),('wolf','Wo',(15,3))], **P); eff('fight 1, begun')
for i in range(5):
    c('Dr','entangle',lvl=1,at=(4,9),by='M',pact=False); eff(f'entangle {i}')
    if t.cb('W').get('conditions') and t.cb('O1').get('conditions'): break
    t.nt('Dr')
t.end(); print('--- the fight ended; the druid and the orc stay behind'); print('sheet conditions', {k:t.vit(k).get('conditions') for k in t.ch})
print('casts/effects outside', [(k,[ (e['sourceNamePt'] if 'sourceNamePt' in e else e.get('titlePt')) for e in t.M('play.v1.LastingEffectService','ListCharacterEffects',campaignId=t.camp,characterId=t.ch[k]).get('effects',[])]) for k in t.ch])
table.rest0=True
if len(sys.argv)>1: t.rested=None
t.fight([('orc','O1',(12,14)),('wolf','Wo',(15,3))], pos=P['pos'], first=['W','D','K','B','O1','Wo']); eff('fight 2, begun'); 
r=tr(t.walk,'W',(4,6)); print('W walks', bool(r)); t.end()
