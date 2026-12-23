from pk import *
t=T0(open('/tmp/o/last.c').read().strip()); print([(c['label'],c.get('col'),c.get('row')) for c in t.enc()['combatants'] if 'Lobo' in c['label'] or 'Gob' in c['label']]); o=t.opt('Lobo 3',t.P['Musgo']); print([(x['label'],x.get('distanceFt'),x.get('inReach')) for x in o['attackTargets'][0]['targets']][:5]); t.logs(3,('M',))
