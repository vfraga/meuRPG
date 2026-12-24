from show import *
evidence('A04-trap-in-fight')
ps,st=table('a'); M,J=ps[0],ps[1:]; enc=st['enc']
def lg(p): return [e for R in p('ListCombatLog',quiet=True,encounterId=enc).get('rounds',[]) for e in R.get('entries',[])]
for p in (M,J[0],J[1]): say(p.name,[e['trap'] for e in lg(p) if 'trap' in e])
d=M('ListTrapDamages'); say(d)
for x in d.get('damages',d.get('trapDamages',[])):
    say('apply',M.t('ApplyTrapDamage',trapDamageId=x['id'],damageId=x['id']))
for p in (M,J[0],J[1]): say(p.name,p('GetLiveSession')['vitals'])
