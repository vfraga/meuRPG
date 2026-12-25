from table import *
"""41: cantrips with an attack roll from inside the silence"""
t = load('z')
t.fight([('ogre','Mg',(13,9)),('orc','O1',(14,11))], first=['P','W','Mg','B','O1'], pos={'P':(3,8),'W':(10,9),'B':(3,12)}); t.nt('P'); tr(t.cast,'P','silence',lvl=2,at=(12,9)); t.nt('W'); print(t.cb('W').get('conditions'))
import inspect; print(inspect.getsource(T.hit)[:900])
for k in ('spell:fire-bolt','fire-bolt'): print(k, tr(t.hit,'W','Mg',face=17,key=k) is not None, t.cb('W').get('actionUsed'))
show(t,'fire bolt in silence','WB')
