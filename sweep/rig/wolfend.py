from pk import *
t=T0(open('/tmp/o/last.c').read().strip()); t.set('Musgo',0); print([c['label'] for c in t.enc()['combatants']],t.turn(),t.enc().get('turnGroupIds')); print([ (c['label'],c.get('conditions')) for c in t.enc()['combatants'] if 'Gob' in c['label']]); t.logs(5,('M','Vela'))
