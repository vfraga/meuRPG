"""A03 batch 4: healing feature, the cannon's summon, command, reload, drop; concentration; immunity; a creature's own attack."""
from a03_3 import *
K='spell:feature-subclass-bombardeiro-67eae2--canhao-de-bolso@mesa'; GB=K.replace('spell:','')[0:0]+'feature:subclass-bombardeiro-67eae2--canhao-de-bolso@mesa'
def creature(f,who=M): return [c for c in f.e(who)['combatants'] if c.get('ownerCharacterId')]
if __name__=='__main__':
    open_log('A03-04-cannon'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,D,I,N],[('monster:goblin',1),(S['automaton'],1),('monster:zombie',1),('monster:commoner',1)],order=['Runa','Bela','Sálvia','Nilo','Ivo'])
    log([(c['label'],c.get('col'),c.get('row')) for c in f.e()['combatants']])
    A='Autômato de Cobre'; f.to('Runa')
    log('## 3 heal'); f.hp('Nilo',10); k=fk(f,'Runa','Remendo Rúnico')
    f.do(r,'TakeAction',combatantId=f.c('Runa')['id'],actionKey=k,healTargetCombatantId=f.c('Nilo')['id'],rollInApp=True); f.show('Nilo','other ally',(M,)); f.show('Runa','',(M,)); V(R,r)
    f.undo()
    f.hp('Runa',5); f.do(r,'TakeAction',combatantId=f.c('Runa')['id'],actionKey=k,typedSum=11); f.show('Runa','self',(M,r)); V(R,r); f.tail(1); f.tail(1,b)
    log('## 13 summon'); f.to('Bela'); f.to('Runa')
    x=f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=K,grantedBy=GB,summon={'creatureKeys':[S['cannon']]},slot={'level':1})
    if isinstance(x,Err): x=f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=K,grantedBy=GB,summon={'creatureKeys':[S['cannon']]})
    if isinstance(x,Err): x=f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=K,grantedBy=GB,summon={'option':0})
    if not isinstance(x,Err): log(json.dumps(x.get('cast'),ensure_ascii=False)[:500])
    for w in (M,r,b): log(w.name,'reads',[{k:v for k,v in c.items() if k in('label','col','row','placed','hitPointsCurrent','hitPointsMax','armorClass','side','controlledByMe','speedFt','ownerCharacterId','initiative')} for c in creature(f,w)])
    V(R,r)
    if creature(f):
        c=creature(f)[0]; cl=c['label']; log(json.dumps(f.opts(cl,r),ensure_ascii=False)[:1800])
        f.to('Bela'); f.to('Runa'); o=f.opts(cl,r); log('next turn: cannon may',json.dumps(o.get('options',{}).get('economy')),[(a['attack']['key'],a['attack']['namePt'],a['attack'].get('attackBonus'),a['attack'].get('damage'),a.get('enabled'),a.get('reason')) for a in o.get('options',{}).get('attacks',[])])
        at=[a['attack']['key'] for a in o['options'].get('attacks',[])]
        if at: f.attack(r,cl,A,at[0],14); allp(f,cl,r,rollInApp=True); allp(f,'Runa',r,rollInApp=True); f.show(A,'shot by the cannon',(M,r))
        f.show('Runa','bonus spent?',(M,)); f.tail(1); f.tail(1,b)
        f.attack(b,cl,A,(at or ['x'])[0],14)
        f.do(r,'MoveCombatant',combatantId=c['id'],col=c.get('col',0),row=c.get('row',0)+1)
        f.hp(cl,0); f.show(cl,'dropped',(M,r,b)); f.undo()
        f.hp(cl,3); f.show(cl,'master corrects',(M,r)); f.end(r); log('turn of',f.cur()['label'])
