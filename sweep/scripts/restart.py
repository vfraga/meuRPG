# Restarts only the API of the local stack, with the environment it had (read in memory, never written down).
import os,sys,time,signal,subprocess,urllib.request
R=os.path.expanduser('~/.meurpg/run/'); p=int(open(R+'api.pid').read()); env=dict(x.split(b'=',1) for x in open(f'/proc/{p}/environ','rb').read().split(b'\0') if b'=' in x); cwd=os.readlink(f'/proc/{p}/cwd')
os.kill(p,signal.SIGKILL if 'hard' in sys.argv else signal.SIGTERM); t=time.time()
while os.path.exists(f'/proc/{p}') and open(f'/proc/{p}/stat').read().split(')')[1].split()[0]!='Z' and time.time()-t<20: time.sleep(.05)
print('stopped after %.1f s'%(time.time()-t)); time.sleep(float(sys.argv[1])); q=subprocess.Popen([R+'bin/api'],env=env,cwd=cwd,stdout=open(R+'api.log','ab'),stderr=subprocess.STDOUT,start_new_session=True); open(R+'api.pid','w').write(str(q.pid))
while time.time()-t<40:
    try: urllib.request.urlopen('http://localhost:8080/readyz',timeout=1); break
    except Exception: time.sleep(.1)
print('ready after %.1f s'%(time.time()-t))
