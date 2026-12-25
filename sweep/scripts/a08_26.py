"""A08 batch 26: the cannon shoots with Runa's bonus action: at the one immune to force, a second time, and after she already hit with the hammer."""
from a08_9 import *
CL['Canhão Rúnico']=r
if __name__=='__main__':
    open_log('A08-26-cannon-shots'); K='Canhão Rúnico'; f=F2(); RR='creature:canhao-runico@mesa#raio-r-nico'; mode(f,K,RR,C); hit(f,'Runa',C,HM,5,show=False); hit(f,K,C,RR,18,typed=9); log('   Runa',{k:v for k,v in f.c('Runa',r).items() if 'Used' in k}); hit(f,K,G,RR,18,typed=9); u=f.undo(); u=f.undo(); log('   after two undos Runa',{k:v for k,v in f.c('Runa',r).items() if 'Used' in k},f.c(C)['hitPointsCurrent']); hit(f,K,G,RR,18,typed=9)
