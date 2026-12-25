from a10_7 import *
f=F2(); open_log('A10-13-restoration-key'); f.to('Sálvia'); f.show('Nilo','before',(M,n)); 
x=f.cast(d,'Sálvia','spell:lesser-restoration',['Nilo'],2,conditionKey='condition:poisoned'); f.show('Nilo','after',(M,n)); f.tail(1,b)
