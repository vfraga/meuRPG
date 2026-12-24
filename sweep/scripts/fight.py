"""Helpers of a fight: who is who, turns, attacks, and what each of the three reads."""
from base import *
def short(v): return {k:v.get(k) for k in ('name','hitPointsCurrent','hitPointsMax','hitPointsTemporary','hitPointsMaxBonus','exhaustionLevel','hitDiceUsed','armorClassBase') if v.get(k)}|{'slots':[f"{s['level']}:{s.get('total',0)-s.get('used',0)}/{s.get('total',0)}" for s in v.get('spellSlots',[])],'pact':v.get('pactSlots'),'res':{r['namePt']:f"{r.get('total',0)-r.get('used',0)}/{r.get('total',0)}" for r in v.get('resources',[])}}
def vit(cid,who=M):
    for v in who('GetLiveSession',_quiet=True).get('vitals',[]):
        if v['characterId']==cid: return v
def V(cid,who=M,label=''):
    v=vit(cid,who); log(f'   {label} vitals read by {who.name}:',short(v) if v else None); return v
def eff(who=M):
    e=who('ListCharacterEffects',_quiet=True).get('effects',[]); return e
class Fight:
    def __init__(s,parts=(),monsters=(),name='Luta',mode='ENCOUNTER_MODE_GRID',order=None,hidden=False,begin=True):
        s.id=M('StartEncounter',name=name,participants=[{'characterId':c} for c in parts],mode=mode,monsters=[{'creatureKey':k,'count':n} for k,n in monsters],monstersHidden=hidden,_quiet=True)['encounter']['id']
        if not begin: return
        order=order or []
        for c in s.e()['combatants']:
            if 'initiative' in c or c.get('ownerCharacterId'): continue
            face=20-3*order.index(c['label']) if c['label'] in order else 1
            r=M.t('SubmitInitiative',encounterId=s.id,combatantId=c['id'],d20Face=max(face,1),_quiet=True)
            if isinstance(r,Err): log('initiative',c['label'],str(r))
        by={}
        for c in s.e()['combatants']: by.setdefault((c.get('initiative'),c.get('initiativeBonus',0)),[]).append(c['id'])
        for ids in by.values():
            if len(ids)>1: M.t('SetInitiativeOrder',encounterId=s.id,combatantIds=ids,_quiet=True)
        M('BeginCombat',encounterId=s.id,_quiet=True)
    def e(s,who=M): return who('GetEncounter',_quiet=True).get('encounter',{})
    def c(s,x,who=M):
        for c in s.e(who).get('combatants',[]):
            if x in (c['id'],c.get('characterId'),c.get('label'),c.get('creatureId')): return c
    def cur(s): return s.c(s.e()['currentCombatantId'])
    def show(s,x,label='',whos=None):
        for w in whos or (M,PL[0],PL[1]):
            c=s.c(x,w)
            log(f'   {label} [{w.name} reads]',{k:c[k] for k in ('label','hitPointsCurrent','hitPointsMax','hitPointsTemporary','armorClass','armorClassBonus','conditions','concentrating','concentrationSpell','defeated','state','deathSuccesses','deathFailures','speedFt','movementLeftFt','actionUsed','bonusActionUsed','hidden') if k in c}|({'effects':[(e.get('sourceNamePt'),e.get('changesPt'),e.get('clockTextPt')) for e in c.get('effects',[])]} if c.get('effects') else {})|({'labels':c['effectLabels']} if c.get('effectLabels') else {}) if c else None)
    def end(s,who=M,**k): return who.t('EndTurn',encounterId=s.id,expectedCombatantId=s.e()['currentCombatantId'],**k)
    def to(s,x):
        t=s.c(x)['id']
        for _ in range(40):
            if s.e()['currentCombatantId']==t: return
            r=M.t('EndTurn',encounterId=s.id,expectedCombatantId=s.e()['currentCombatantId'],discardPendingDamage=True,_quiet=True)
            if isinstance(r,Err): log('   EndTurn blocked:',str(r)); s.settle()
    def settle(s):
        e=s.e()
        for w in e.get('reactionWindows',[]):
            if w.get('closedReason'): continue
            if 'concentrationSave' in w: M.t('ResolveConcentrationSave',encounterId=s.id,windowId=w['id'],rollInApp=True)
            elif 'effectSave' in w: M.t('RollEffectSave',encounterId=s.id,windowId=w['id'],rollInApp=True)
            else: M.t('AnswerReaction',encounterId=s.id,windowId=w['id'],answer='REACTION_CHOICE_PASS')
        for c in e['combatants']:
            if c.get('deathSaveDue'): M.t('RollDeathSave',encounterId=s.id,combatantId=c['id'],rollInApp=True)
    def opts(s,x,who=M): return who('GetTurnOptions',encounterId=s.id,combatantId=s.c(x)['id'],_quiet=True)
    def do(s,who,rpc,**b): return who.t(rpc,encounterId=s.id,**b)
    def hp(s,x,n):
        c=s.c(x)
        if c['kind']=='COMBATANT_KIND_PLAYER' or c.get('characterId') in (S.get('p') or {}).values(): return M.t('AdjustCharacterVitals',characterId=c['characterId'],expectedRevision=vit(c['characterId']).get('revision',0),hitPointsCurrent=n,_quiet=True)
        return M('AdjustCombatantHitPoints',encounterId=s.id,combatantId=s.c(x)['id'],hitPoints=n,_quiet=True)
    def attack(s,who,a,t,key,face=18,**k): return s.do(who,'RollAttack',attackerId=s.c(a)['id'],targetId=s.c(t)['id'],attackKey=key,d20Face=face,**k)
    def dmg(s,who,p,**k): return s.do(who,'RollDamage',pendingDamageId=p,**(k or {'rollInApp':True}))
    def pend(s,x): return s.opts(x).get('pendingDamages',[])
    def cast(s,who,a,spell,ts=(),lvl=1,**k): 
        b={'casterId':s.c(a)['id'],'spellKey':spell,'targets':[{'combatantId':s.c(t)['id']} for t in ts]}
        if lvl: b['slot']={'level':lvl}
        return s.do(who,'CastSpell',**(b|k))
    def undo(s,who=M):
        u=who('ListCombatLog',encounterId=s.id,_quiet=True).get('undoableEventId'); return s.do(who,'UndoLastAction',expectedEventId=u)
    def tail(s,n=3,who=M):
        r=who('ListCombatLog',encounterId=s.id,_quiet=True); es=[x for rr in r['rounds'] for x in rr['entries']]
        es=sorted(es,key=lambda x:x.get('at',''))
        for x in es[-n:]: log(f'   log for {who.name}:',{k:v for k,v in x.items() if k not in('id','at','seq','undoable','actorId','targetId')})
    def close(s): return M.t('EndEncounter',encounterId=s.id)
def end_any():
    e=M('GetEncounter',_quiet=True).get('encounter')
    if e and e.get('status')!='ENCOUNTER_STATUS_ENDED': M.t('EndEncounter',encounterId=e['id'],_quiet=True)
