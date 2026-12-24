from tab import *
t = Tab('~/T1.json', 'a06-8-setup.txt'); C = t.T['ch']; T = t.T
t.ck('Folha', 'PCastingService/CastSpellOutsideCombat', casterCharacterId=C['Folha'], spellKey='spell:guidance', targetIds=[C['Vela']], rollInApp=True)
t.ck('MESTRE', 'PContestService/RequestGroupCheck', skillKey='skill:religion', dc=12, showDc=False, characterIds=[C['Vela']], group=False)
t.ck('MESTRE', 'PPlayService/SendSessionMessage', speakerKind='SESSION_MESSAGE_SPEAKER_KIND_NARRATOR', text='Vela, você sente frio.', readerUserIds=[T['u']['Vela']])
