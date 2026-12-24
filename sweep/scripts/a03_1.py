"""A03 batch 1: the sheets made with the table's content (1, 2, 4, 5, 10)."""
from a10 import *
open_log('A03-01-sheets')
for k,w in(('runa',PL[0]),('nilo',PL[4])):
    c=w('GetCharacter',characterId=S['p'][k],_quiet=True)['character']; d=c['derived']
    log('##',k,c['state'],c.get('review')); 
    for x in d:
        if x in('traits','features'): log(x,[f.get('namePt') for f in d[x]])
        elif x in('skills','spellcastingNotes','carriedOptions'): continue
        else: log(' ',x,json.dumps(d[x],ensure_ascii=False)[:700])
log('J2 reads the sheet of Runa:',{a:b for a,b in PL[1].t('GetCharacter',characterId=S['p']['runa'],_quiet=True)['character'].items() if a in('name','sheet','derived')} if not isinstance(PL[1].t('GetCharacter',characterId=S['p']['runa'],_quiet=True),Err) else 'refused')
