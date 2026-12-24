from fight import *
evidence('A04-treasure-found-unread')
f=F('a'); M,J=f.M,f.J; m1=f.st['m1']
say('master:',[(p['name'],p['kind'],p.get('xBp',0)*20//10000,p.get('yBp',0)*14//10000,p.get('revealed'),p.get('treasureFoundAt') or p.get('foundAt')) for p in M('GetMap',quiet=True,mapId=m1)['points'] if 'TREAS' in p['kind']])
for j in J: say(j.name,'reads treasures',[p['name'] for p in j('GetMap',quiet=True,mapId=m1).get('points',[]) if 'TREAS' in p['kind']])
