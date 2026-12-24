"""A03 batch 2: the table's spells, features, creature and summon in a fight (situations 3, 6, 7, 8, 12, 19, 20, 23)."""
from a10 import *
p=S['p']; B,D,I,R,N=p['bela'],p['salvia'],p['ivo'],p['runa'],p['nilo']; r,b,d,i,n=PL
def gob(f,k=0): return [c['label'] for c in f.e()['combatants'] if c['kind']!='COMBATANT_KIND_PLAYER' and not c.get('ownerCharacterId')][k]
def feats(o): return [{k:v for k,v in x.items() if k!='descPt'} for x in o.get('features',[])]
if __name__=='__main__':
    open_log('A03-02-fight'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,D,I,N],[('monster:goblin',2),(S['automaton'],1),('monster:zombie',1)],order=['Runa','Bela','Sálvia','Nilo','Ivo'])
    log([(c['label'],c.get('col'),c.get('row'),c.get('initiative')) for c in f.e()['combatants']])
    f.to('Runa'); o=f.opts('Runa',r); log('Runa may do:',list(o.keys())); log('features',feats(o)); log('attacks',[(a.get('namePt'),a.get('attackKey') or a.get('key')) for a in o.get('attacks',[])]); log('spells',[(x.get('namePt'),x.get('spellKey')) for x in o.get('spells',[])])
    f.show('Autômato de Cobre','12')
    G=[c['label'] for c in f.e()['combatants'] if 'Goblin' in c['label']]
    log('## 6 the table attack spell, typed 15, on a goblin'); q=f.cast(r,'Runa',S['shard'],[G[0]],1,d20Face=15); P=f.pend('Runa'); log('pending',P)
    if P: log(json.dumps(f.dmg(r,P[0]['id'],typedSum=3),ensure_ascii=False)[:200])
    f.show(G[0],'hit'); f.tail(3); f.tail(2,b)
    log('undo by the master, all'); f.undo(); f.undo(); f.show(G[0],'undone'); V(R,r)
    f.show('Runa','',(M,r))
    json.dump(o,open(os.path.expanduser('~/play-3-notes/opts-runa.json'),'w'),ensure_ascii=False,indent=1)
