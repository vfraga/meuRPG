"""A08 batch 27: how many times the cannon shoots in one turn of Runa's; what the page of the cannon says between."""
from a08_9 import *
CL['Canhão Rúnico']=r
if __name__=='__main__':
    open_log('A08-27-cannon-many'); K='Canhão Rúnico'; RR='creature:canhao-runico@mesa#raio-r-nico'; end_any(); rest('LONG',_quiet=True); f=Fight([R,I],[('monster:gargoyle',1)],order=['Runa','Ivo'],name='Canhão 2'); at(f,G,9,7); at(f,'Runa',4,6); at(f,K,5,7); f.to('Runa')
    for k in range(4): log('   shot',k+1); hit(f,K,G,RR,18,typed=3,show=False); log('  ',{q:v for q,v in f.c(K,r).items() if 'Used' in q or 'left' in q.lower() or 'ttack' in q},{q:v for q,v in f.c('Runa',r).items() if 'Used' in q},f.c(G)['hitPointsCurrent'],[(a['attack']['namePt'],a.get('enabled'),(a.get('reason')or{}).get('code')) for a in f.opts(K,r)['options']['attacks']])
    m=M('GetTableContent',_quiet=True) if 0 else None
