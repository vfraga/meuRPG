# shield.py <seconds>: the goblin hits Vela, nobody answers; what the server says each 10 s
from rig import *
import sys,time
t=Table('A07-shield'); t.start(1,at={'Goblin':(6,8)}); t.to('Goblin'); print(t.c,flush=True)
time.sleep(float(sys.argv[2]) if len(sys.argv)>2 else 0)
t.atk('Goblin','basic:0','Vela',15); a=time.time()
while time.time()-a<float(sys.argv[1]):
    w=t.wins(); print(round(time.time()-a),[(x['kind'][14:],x['status'][23:],x.get('unanswered'),x.get('passesAt') or x.get('expiresAt')) for x in w],flush=True)
    if not w: break
    time.sleep(8)
t.logs(3)
t.save('A07-shield-unanswered.json')
