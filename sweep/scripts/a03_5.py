"""A03 batch 5: the commanded shot, Têmpera and concentration, Vapor Tóxico and immunity, Solda Viva, the edit in mid fight."""
from a03_4 import *
if __name__=='__main__':
    open_log('A03-05-spells'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,D,I,N],[('monster:goblin',1),(S['automaton'],1),('monster:zombie',1),('monster:commoner',1)],order=['Runa','Bela','Sálvia','Nilo','Ivo'])
    A='Autômato de Cobre'; f.to('Runa')
    f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=K,grantedBy=GB,summon={'creatureKeys':[S['cannon']]}); f.to('Bela'); f.to('Runa'); cl=creature(f)[0]['label']; ray=[a['attack']['key'] for a in f.opts(cl)['options']['attacks'] if a['attack']['namePt']=='Raio Rúnico'][0]
    f.attack(r,cl,A,ray,14); log('pending cannon',[(x['id'],x.get('diceCount'),x.get('critical')) for x in f.pend(cl)]); allp(f,cl,r,typedSum=9); f.show(A,'shot',(M,r,b)); f.show('Runa','bonus spent?',(M,r)); f.tail(1); f.tail(1,b)
    log('second shot'); f.attack(r,cl,A,ray,3); f.attack(r,cl,A,ray,14)
    log('## 8 Têmpera on Bela'); f.cast(r,'Runa',S['temper'],['Bela']); f.show('Bela','',(M,b)); f.show('Runa','',(M,r,b)); f.end(r); f.to('Bela')
    log(json.dumps([(a['attack']['namePt'],a['attack'].get('attackBonus')) for a in f.opts('Bela',b)['options']['attacks']],ensure_ascii=False))
    x=f.do(b,'RollAttack',attackerId=f.c('Bela')['id'],targetId=f.c(A)['id'],attackKey='spell:fire-bolt',d20Face=9); 
    x=f.do(b,'RollAttack',attackerId=f.c('Bela')['id'],targetId=f.c(A)['id'],attackKey='spell:fire-bolt',d20Face=9,extraDieFaces=[4]); allp(f,'Bela',b,rollInApp=True); f.tail(1)
    log('master hurts Runa for 12; save'); f.hp('Runa',12)
    f.to(A); f.attack(M,A,'Runa',f.opts(A)['options']['attacks'][-1]['attack']['key'],19); 
    log('windows',[{k:v for k,v in w.items() if k in('id','kind','closedReason','concentrationSave')} for w in f.e(r).get('reactionWindows',[])]); 
    M.t('AskConcentrationSave',encounterId=f.id,combatantId=f.c('Runa')['id'],damage=12)
    ws=[w for w in f.e(r).get('reactionWindows',[]) if 'concentrationSave' in w and not w.get('closedReason')]; log('ask',ws)
    if ws: f.do(r,'ResolveConcentrationSave',windowId=ws[-1]['id'],d20Face=2)
    f.show('Bela','bonus over?',(M,b)); f.show('Runa','',(M,r,b)); f.tail(1,b)
    log('## 20 vapor'); f.to('Runa'); f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=S['fumes'],targets=[{'combatantId':f.c('Zumbi')['id']}],slot={'level':1},rollInApp=True); f.show('Zumbi','immune',(M,r)); f.tail(1); f.tail(1,r)
    f.to('Bela'); f.to('Runa'); f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=S['fumes'],targets=[{'combatantId':f.c('Plebeu')['id']}],slot={'level':1},rollInApp=True); f.show('Plebeu','commoner',(M,r)); f.tail(1)
