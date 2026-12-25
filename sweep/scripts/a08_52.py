"""A08 batch 52: the gnome's greatsword on her own turn, ready for the phone."""
from a08_50 import *
if __name__=='__main__':
    open_log('A08-52-heavy'); end_any(); edit(B,lambda s:s.update(weaponKeys=['equipment:greatsword','equipment:dagger'])); f=Fight([N,B],[('monster:goblin',1)],order=['Bela','Nilo'],name='Pesada'); GB=[q['label'] for q in f.e()['combatants'] if 'oblin' in q['label']][0]; at(f,'Bela',6,7); at(f,GB,7,7); at(f,'Nilo',12,12); clear(f); f.to('Bela'); mode(f,'Bela','equipment:greatsword',GB); log('   her race',M('GetCharacter',characterId=B,_quiet=True)['character']['sheet']['full'].get('raceKey'))
