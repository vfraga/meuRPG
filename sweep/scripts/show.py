from party import *
def short(e,who=''):
    say(who,e['status'][17:],'r',e.get('round'),'cur',next((c['label'] for c in e.get('combatants',[]) if c['id']==e.get('currentCombatantId')),'mestre' if e.get('masterTurn') else None))
    for c in e.get('combatants',[]):
        say('  ',c['label'],'HID' if c.get('hidden') else '',f"({c.get('col',0)},{c.get('row',0)})" if c.get('placed') else 'unplaced',f"PV {c.get('hitPointsCurrent')}/{c.get('hitPointsMax')} t{c.get('hitPointsTemporary')} CA {c.get('armorClass')}+{c.get('armorClassBonus',0)} ini {c.get('initiative')}",c.get('state','')[16:],c.get('conditionNamesPt',[]),c.get('concentrationSpellNamePt',''),'A' if c.get('actionUsed') else '','B' if c.get('bonusActionUsed') else '','R' if c.get('reactionUsed') else '',f"mov {c.get('movementLeftFt',0)}",[x.get('namePt') or x.get('labelPt') for x in c.get('effectLabels',[])] if c.get('effectLabels') else '')
def log(p,enc,n=8):
    r=[e for R in p('ListCombatLog',quiet=True,encounterId=enc).get('rounds',[]) for e in R.get('entries',[])]; r.sort(key=lambda e:e['at'])
    for e in r[-n:] if n else r:
        say('   log',e.get('kind','')[16:],e.get('actorLabel',''),'>',e.get('targetLabel',''),{k:v for k,v in e.items() if k in('keyNamePt','outcome','hitPointsDelta','hitPointsAfter','hidden','undoable','byMaster','reason')},{k:v for k,v in (e.get('damage') or {}).items() if k in('amount','appliedAmount')})
def cid(e,label): return next(c['id'] for c in e['combatants'] if c['label']==label)
if __name__=='__main__':
    ps,st=table(sys.argv[1])
    for i in map(int,sys.argv[2].split(',')): short(ps[i].en(),ps[i].name); 
    if len(sys.argv)>3: log(ps[int(sys.argv[2].split(',')[0])],st['enc'],int(sys.argv[3]))
