"""A03 batch 10: an extra of another damage type on a creature that is weak to the weapon's type; what the player reads."""
from a03_7 import *
if __name__=='__main__':
    open_log('A03-13-damage-types'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,N],[('monster:skeleton',1),('monster:ogre',1)],order=['Nilo','Runa','Bela']); f.to('Nilo'); g=f.c('Esqueleto'); nl=f.c('Nilo')
    f.do(M,'MoveCombatant',combatantId=nl['id'],col=8,row=6); f.end(); f.to('Esqueleto'); f.do(M,'MoveCombatant',combatantId=g['id'],col=9,row=6); f.to('Nilo'); f.show('Esqueleto','',(M,))
    f.attack(n,'Nilo','Esqueleto','equipment:mace',16); P=f.pend('Nilo')[0]; ex=[x['key'] for x in P['parts'] if x.get('choosable')]
    x=f.dmg(n,P['id'],typedParts=[{'partKey':'weapon','sum':3},{'partKey':ex[0],'sum':2}],selectedExtras=[{'key':ex[0]}],extrasChosen=True); 
    if isinstance(x,Err): log(str(x))
    f.show('Esqueleto','3-1=2 bludgeoning doubled + 2 force = 6 expected',(M,n)); f.tail(1); f.tail(1,n)
