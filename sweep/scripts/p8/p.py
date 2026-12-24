from table import *
t=load('u')
print(json.dumps([s for s in t.opts('D','D')['options']['spells'] if s['spell']['key']=='spell:conjure-animals'],ensure_ascii=False)[:3000])
try: print(short(t.E('D').get('summonChoices'),500))
except Exception as e: print(e)
