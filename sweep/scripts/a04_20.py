from fight import *
import threading
evidence('A04-double-start-and-slots')
f=F('a'); M,J=f.M,f.J; bat=f.st['bat']; res=[None,None]
def go(i): res[i]=M.t('StartEncounter',name='Duas vezes',mapPointId=bat,mode='ENCOUNTER_MODE_GRID',participants=[dict(characterId=c) for c in f.st['pcs']],monsters=[dict(creatureKey='monster:mage',count=1)],monstersHidden=True)
T=[threading.Thread(target=go,args=(i,)) for i in (0,1)]; [t.start() for t in T]; [t.join() for t in T]; say('two starts at once',[ (r.get('msg') or r['encounter']['id'][:8]) for r in res])
f.st['enc']=next(r['encounter']['id'] for r in res if 'encounter' in r); save(f.st,'a'); 
for p in f.ps: p.enc=f.st['enc']
f.begin([]); f.to('Mago')
def slots(): return [ (s['spell']['namePt'],s.get('slots')) for s in M('GetTurnOptions',quiet=True,encounterId=M.enc,combatantId=f.id('Mago'))['options'].get('spells',[]) if s['spell']['key']=='spell:fireball']
say('before',slots()); f.put('Mago',12,8)
c=M.e('CastSpell',casterId=f.id('Mago'),spellKey='spell:fireball',slot=dict(level=3),origin=dict(col=10,row=10),rollInApp=True); say(R(c)); say('after',slots())
e=f.last()[-1]; say([(t['targetLabel'],t['save']['outcome'],t['save'].get('dc'),t.get('damage')) for t in e.get('spell',{}).get('targets',[])])
for i in (1,2,3): say(f.ps[i].name,'log',json.dumps([{k:v for k,v in x.items() if k in('kind','actorLabel','keyNamePt','spell','damage','targetLabel')} for x in [e for R_ in f.ps[i]('ListCombatLog',quiet=True,encounterId=M.enc).get('rounds',[]) for e in R_.get('entries',[])][-1:]],ensure_ascii=False)[:900])
