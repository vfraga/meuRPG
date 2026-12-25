"""A08 batch 28: the cannon's turn on Runa's phone: after the first shot, what the page offers (its base has a Multiattack of two melee attacks)."""
from a08_9 import *
CL['Canhão Rúnico']=r
if __name__=='__main__':
    open_log('A08-28-cannon-page'); K='Canhão Rúnico'; RR='creature:canhao-runico@mesa#raio-r-nico'; end_any(); rest('LONG',_quiet=True); f=Fight([R,I],[('monster:gargoyle',1),('monster:animated-armor',1)],order=['Runa','Ivo'],name='Canhão 3'); at(f,G,9,7); at(f,'Runa',4,6); at(f,K,5,7); f.to('Runa'); hit(f,K,G,RR,18,typed=3,show=False)
