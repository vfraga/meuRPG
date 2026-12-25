"""A08 batch 3: the crossbow (ammunition, near, far, loading), the thrown javelin, the shield, two weapons."""
from a08_1 import *
def mode(f,w,k,t): 
    o=f.opts(w,CL[w]); T=[q for q in o.get('attackTargets',[]) if q.get('attackKey')==k]
    tid=f.c(t)['id']; z=[u for q in T for u in q.get('targets',[]) if u.get('combatantId',u.get('targetId'))==tid]; log(f'   {w} reads for {k} on {t}:',{a:b_ for a,b_ in (z[0] if z else {}).items() if a not in('combatantId','targetId')} if z else str(T)[:500])
def eq(cid,k,on,who): x=who.t('SetEquipped',characterId=cid,key=k,equipped=on,_quiet=True); log('   equip',k,on,str(x)[:260] if isinstance(x,Err) else 'ok'); return x
def ammo(cid,who): log('   ammunition',str([ (k,v) for k,v in M('GetCharacter',characterId=cid,_quiet=True)['character']['sheet']['full'].items() if 'mmo' in k])[:300])
if __name__=='__main__':
    open_log('A08-03-crossbow-thrown-shield'); end_any(); rest('LONG',_quiet=True); XB='equipment:crossbow-light'; J='equipment:javelin'
    x=M.t('SetAmmunition',characterId=N,ammoKey='equipment:crossbow-bolt',quantity=3); ammo(N,n)
    f=Fight([R,N],[(S['shell'],1),('monster:gargoyle',1)],order=['Nilo','Runa'],name='Tiro'); at(f,C,15,7); at(f,G,1,1); at(f,'Nilo',5,7); at(f,'Runa',5,9); f.to('Nilo'); atk(f,'Nilo',n)
    log('## 3 near, twice in one Attack action (loading)'); mode(f,'Nilo',XB,C); hit(f,'Nilo',C,XB,18,typed=6,extras=[]); hit(f,'Nilo',C,XB,18,typed=6,extras=[]); ammo(N,n)
    log('## 3 the enemy beside him'); f.end(n); at(f,G,6,7); f.to('Nilo'); mode(f,'Nilo',XB,C); hit(f,'Nilo',C,XB,18); x=f.attack(n,'Nilo',C,XB,0,d20Faces=[18,17],_quiet=True); log('two dice typed',str(x)[:260] if isinstance(x,Err) else x['roll']); f.settle(); [f.dmg(n,p['id'],typedSum=6,_quiet=True) for p in f.pend('Nilo')]; ammo(N,n)
    log('## 4 the javelin: beside, 6 squares away, 13 away'); f.end(n); f.to('Nilo'); mode(f,'Nilo',J,G); mode(f,'Nilo',J,C); at(f,G,1,1); mode(f,'Nilo',J,C); hit(f,'Nilo',C,J,19,typed=6,extras=[],d20Faces=None) if False else None
    at(f,C,9,7); mode(f,'Nilo',J,C); hit(f,'Nilo',C,J,19,typed=6,extras=[]); log('again the same javelin'); hit(f,'Nilo',C,J,19,typed=6,extras=[]); atk(f,'Nilo',n)
