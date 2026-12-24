import mp, sys
from lib import *
P=mp.people(); st=mp.load(); tag=sys.argv[1]; c=st['camps'][tag]; C=c['id']; ck,sk=c['class'],c['sub']; lv=int(sys.argv[2]) if len(sys.argv)>2 else 3
sheets={
 'art1':('Ferro',full('race:human',ck,lv,(8,14,14,15,12,10),('arcana','investigation'),sub=sk,cantrips=('fire-bolt','mending'),prep=('cure-wounds','faerie-fire','grease'),armorKey='equipment:chain-shirt',shield=True,weaponKeys=['equipment:mace','equipment:crossbow-light'],coins={'gold':30,'silver':5}),('defesa','arma','foco')),
 'art2':('Latão',full('race:human',ck,lv,(10,14,13,15,12,8),('history','perception'),sub=sk,cantrips=('ray-of-frost','light'),prep=('cure-wounds','identify'),armorKey='equipment:scale-mail',shield=True,weaponKeys=['equipment:handaxe','equipment:spear']),('defesa','lanterna','bumerangue')),
 'druida':('Urze',full('race:dwarf','class:druid',lv,(10,13,14,8,15,12),('nature','perception'),sub='subclass:land',subrace='subrace:hill-dwarf',cantrips=('produce-flame','shillelagh'),prep=('cure-wounds','healing-word','entangle','moonbeam','heat-metal'),armorKey='equipment:hide-armor',shield=True,weaponKeys=['equipment:scimitar','equipment:quarterstaff']),('forest',)),
 'bruxo':('Cinza',full('race:tiefling','class:warlock',lv,(8,14,13,12,10,15),('arcana','deception'),sub='subclass:fiend',cantrips=('eldritch-blast','minor-illusion'),known=('hellish-rebuke','charm-person','hold-person','misty-step'),armorKey='equipment:leather-armor',weaponKeys=['equipment:dagger','equipment:quarterstaff']),('agonizing','devils-sight','tome','guidance','shillelagh','light')),
 'maga':('Sálvia',full('race:elf','class:wizard',lv,(8,14,14,15,12,10),('arcana','investigation'),sub='subclass:evocation',subrace='subrace:high-elf',cantrips=('fire-bolt','mage-hand','light'),known=('mage-armor','magic-missile','shield','sleep','detect-magic','identify','burning-hands','scorching-ray','misty-step','web'),prep=('mage-armor','magic-missile','shield','sleep','scorching-ray','misty-step'),weaponKeys=['equipment:dagger','equipment:quarterstaff']),('ray-of-frost','elvish','dwarvish')),
}
only=sys.argv[3].split(',') if len(sys.argv)>3 else sheets
for who in only:
    n,f,pref=sheets[who]
    print('==',who); fill(P[who],C,f,pref,verbose=True)
    r=create(P[who],C,n,f)
    if err(r): print(short(r,900)); continue
    c['chars'][who]=r['character']['id']; mp.save(st); print(short(brief(r['character']),2500))
