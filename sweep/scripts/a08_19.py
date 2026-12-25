"""A08 batch 19: the table's other critical rule (maximum plus a roll) with a typed critical of two damage types; then the rule goes back."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-19-critical-max'); x=M('GetTableRules',_quiet=True); ru=x.get('rules',x); log(ru.get('critical')); y=M.t('SetTableRules',rules=ru|{'critical':'CRITICAL_RULE_MAX_PLUS_ROLL'},_quiet=True); log(str(y)[:150] if isinstance(y,Err) else 'set')
    try:
        end_any(); rest('LONG',_quiet=True); f=Fight([N],[('monster:gargoyle',1)],order=['Nilo'],name='Máximo'); at(f,G,8,7); at(f,'Nilo',7,7); f.to('Nilo'); hit(f,'Nilo',G,HX,20,extras=[GC],parts=[{'partKey':'weapon','sum':4},{'partKey':GC,'sum':5}]); f.show(G,'',(M,))
        hit(f,'Nilo',G,'equipment:mace',20,typed=6,extras=[]); f.show(G,'',(M,))
    finally: M('SetTableRules',rules=ru,_quiet=True); log('back',M('GetTableRules',_quiet=True).get('rules',{}).get('critical'))
