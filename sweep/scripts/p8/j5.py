from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
for x in t.M('play.v1.LastingEffectService','ListCharacterEffects',campaignId=t.camp).get('effects',[]): print('left over', x['characterName'], x['titlePt'], tr(t.M,'play.v1.LastingEffectService','EndLastingEffect',campaignId=t.camp,effectId=x['id'],scope='EFFECT_END_SCOPE_THIS',idempotencyKey=idk()) is not None)
# C3 the druid drops with a spell on, comes back; S44 vampiric touch heals; S36; S20; S8
t.fight([('ogre','Og',(6,9)),('orc','O1',(9,14))], first=['D','K','W','B','Og','O1'], pos={'W':(2,6),'D':(5,10),'K':(5,8),'B':(5,12)})
c('D','spike-growth',lvl=2,at=(12,12)); show(t,'C3 spikes','W'); t.hp('D',3); t.hp('K',10)
t.nt('K'); r=c('K','vampiric-touch',['Og'],lvl=3); print(short(r and r['cast'],700)); t.dmg(); show(t,'S44 vampiric touch','KB'); 
t.nt('W'); r=c('W','ray-of-enfeeblement',['Og'],lvl=2); show(t,'S36 ray of enfeeblement','WB'); r=c('W','inflict-wounds',['Og'],lvl=1)
t.nt('Og'); r=tr(t.hit,'Og','D',18,by='M'); t.settle(); print(short(t.pend(),500)); t.dmg(); show(t,'C3 the ogre fells D','DW'); zones(t)
t.nt('B'); print('D death due', t.cb('D').get('deathSaveDue')); 
t.nt('D') if t.cur()!='D' else 0; print('turn', t.cur()); r=tr(t.do,'D','RollDeathSave',combatantId=t.id('D'),rollInApp=True); print(short(r,400)); r=c('D','produce-flame'); t.endturn()
t.nt('K'); r=c('K','vampiric-touch',['Og'],lvl=3); r=tr(t.hit,'K','Og',15,'spell:vampiric-touch'); show(t,'S44 the next turn','K')
t.hp('D',9); show(t,'C3 the master heals D','D'); t.nt('D'); print('D', t.cb('D').get('conditions'), t.cb('D').get('concentrating')); r=c('D','produce-flame'); show(t,'S8 produce flame, no target','D'); r=tr(t.hit,'D','O1',15,'spell:produce-flame'); t.dmg(); show(t,'S8 thrown','D')
