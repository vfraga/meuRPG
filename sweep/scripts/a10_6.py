"""A10 batch 6 (fight): cure and undo two later; damage at 0; stabilise; Lesser Restoration; wand; one-minute effect past the fight; potion and Healing Word at once."""
from a10_5 import *
open_log('A10-09-fight2'); end_any(); rest('LONG',_quiet=True); give(R,['item:potion-of-healing-common'])
f=Fight([R,B,D,I,N],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo','Runa','Nilo'],name='Ogro')
O=[c['label'] for c in f.e()['combatants'] if 'Ogr' in c['label']][0]; f.hp('Ivo',2)
log('## 6 cure, then undo two later'); f.to('Sálvia')
x=f.cast(d,'Sálvia','spell:cure-wounds',['Ivo'],1); P=f.pend('Sálvia'); 
if P: f.dmg(d,P[0]['id'],typedSum=8)
f.show('Ivo','healed',(M,i,b)); f.do(d,'MoveCombatant',combatantId=f.c('Sálvia')['id'],col=4,row=6); f.undo(); f.undo(); f.undo(); f.show('Ivo','after undos',(M,i)); V(D,d)
log('## 7 damage at 0'); f.hp('Ivo',0); f.show('Ivo','at 0',(M,i,b)); 
M.t('AdjustCombatantHitPoints',encounterId=f.id,combatantId=f.c('Ivo')['id'],damage=4); f.show('Ivo','hurt by hand at 0',(M,i,b))
f.to(O); a=f.opts(O).get('attacks',[]); log('ogre attacks',[(q.get('key'),q.get('namePt')) for q in a]); 
k=a[0]['key']; w=[t for q in a for t in q.get('targets',[]) if t.get('combatantId')==f.c('Ivo')['id']]; log('target Ivo?',str(w)[:300])
x=f.attack(M,O,'Ivo',k,20); log(str(x)[:300]); P=f.pend(O); 
if P: f.dmg(M,P[0]['id'],rollInApp=True)
f.show('Ivo','after an ogre critical',(M,i,b)); f.tail(3,b)
log('## 8 stabilise'); f.hp('Ivo',5); f.hp('Ivo',0); f.to('Sálvia'); o=f.opts('Sálvia',d); log('actions',[(q.get('key'),q.get('namePt'),q.get('available',q.get('enabled'))) for q in o.get('actions',[])])
