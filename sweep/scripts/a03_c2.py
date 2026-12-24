"""Chain C2: set the fight for the screens: Nilo's turn next to an ogre."""
from a03_7 import *
open_log('A03-11-c2-setup'); end_any(); rest('LONG',_quiet=True); vitals(N,resources=[],_quiet=True)
f=Fight([R,B,N],[('monster:ogre',1),('monster:zombie',1)],order=['Nilo','Runa','Bela']); f.to('Nilo'); g=f.c('Ogro'); nl=f.c('Nilo')
f.do(M,'MoveCombatant',combatantId=nl['id'],col=8,row=6); f.end(); f.to('Ogro'); f.do(M,'MoveCombatant',combatantId=g['id'],col=9,row=6); f.to('Nilo')
log([(c['label'],c['col'],c['row']) for c in f.e()['combatants']])
