from rig import *
t=Table('Teste'); print(why(t.M.try_('RequestGroupCheck',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),skillKey='skill:perception',dc=12,characterIds=list(t.ch.values()))[1])); print(t.c)
