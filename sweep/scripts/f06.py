import json, pathlib
F = pathlib.Path(__file__).parent.parent / 'findings.json'
def f(id, area, sit, title, kind, often, steps, got, should, source, ev, by, sure):
    return dict(id=id, area=area, situation=sit, title=title, kind=kind, often=often, steps=steps, got=got, should=should, source=source, evidence=ev, by_hand=by, sure=sure)
E = 'sweep/evidence/'
L = [
 f('p5-A06-1','A06',3,'The players asked in a check of two read that the master asked the whole group.','false','each session',
  ['Six characters. The master asks a group Stealth check of Folha and Pensa only.','Pensa opens the banner on the phone.','The same with Brasa and Pensa.'],
  '"O mestre pediu um teste de Furtividade de todo o grupo." on the banner and in the sheet, for two of six.','The sentence says who is asked, or at least not the whole group.',
  'RN-34: "Outside a combat the master asks living player characters ...: everyone (\\"Todos\\") or only those they pick."',E+'a06-pensa-two-of-six.png, a06-brasa-asked.png, a06-19-two-of-six.txt','The master says aloud who rolls.','yes'),
 f('p5-A06-2','A06',1,'When the master ends an asked check that was not a group check, the results leave his screen: only "Encerrado." is left.','confusing','each session',
  ['The master asks Insight, DC 12, of Pensa and Folha without "Teste em grupo".','Pensa answers 18, Folha 10: the card reads "18 Passou" and "10 Falhou".','"Encerrar o teste".'],
  '"Teste pedido: Intuição, CD 12 · Encerrado. · Dispensar", with no name, total or pass; "Rolagens da mesa" has no line of it either.','The master can still read who passed, to tell the scene from it.',
  'How a table plays. The server still has the rolls: GetGroupCheck answers them after the close.',E+'a06-m-asked-open.png, a06-m-asked-closed.png, a06-16.txt','He remembers or asks the players, each of whom still has the result.','yes'),
 f('p5-A06-3','A06',24,'The master cannot give advantage or disadvantage to a check he asks for, nor to one that a friend helps, outside a fight.','by-hand','each session',
  ['"Pedir teste em grupo": the form has who, which test, group, DC and "Mostrar a CD".','Folha says she helps Pensa with Arcana; the Help action exists only inside a fight.'],
  'No control for advantage or disadvantage; the player rolls one d20.','The one who is helped rolls with advantage; the master may give either by circumstance.',
  'SRD 5.1, "Working Together": the character leading the effort "can make an ability check with advantage, reflecting the help provided by the other characters. In combat, this requires the Help action."',E+'a06-m-form.png, a06-m-form2.png','The player rolls two real dice and types the higher (2 taps and the number); at a table forced to app dice, the free roller with 1d20, "Vantagem" and the bonus by hand (about 6 taps), and the DC is compared by eye.','yes'),
 f('p5-A06-4','A06',25,'A check with a tool, or a skill with another ability, cannot be asked: the thief with thieves\' tools gets no proficiency on a lock.','by-hand','each session',
  ['The master wants Dexterity with thieves\' tools of Rocha (proficient), and Strength (Intimidation).','The list has the 18 skills, six ability checks and six saves; the server refuses anything else.'],
  '"skill_key must be a skill, an ability check or a saving throw"; "Teste de Destreza" gives +3 with no proficiency.','The tool\'s proficiency bonus is added; the ability may be another.',
  'SRD 5.1, "Tools": "Proficiency with a tool allows you to add your proficiency bonus to any ability check you make using that tool."; "Variant: Skills with Different Abilities".',E+'a06-1-checks.txt (== 26, 25), a06-m-form.png','Ask "Teste de Destreza" with no DC, or with the DC lowered by the proficiency, and add it aloud.','yes'),
 f('p5-A06-5','A06',5,'There is no contest outside a fight: the master compares two rolls himself.','by-hand','now and then',
  ['A player holds a door against an NPC, or two players pull at the same ring, with no fight running.'],
  'The player\'s check and "Teste de um NPC" are two separate cards; between two players each reads only their own total.','Both roll, the higher total wins, a tie changes nothing, and both read who won.',
  'SRD 5.1, "Contests": "Both participants in a contest make ability checks appropriate to their efforts."; RN-34 builds contests as "actions of a combat".',E+'a06-3-scene.txt (== 5/6), a06-m-scene-open.png','Ask the player for the check with no DC, "Teste de um NPC" for the other, compare, say who won: about 10 taps.','yes'),
 f('p5-A06-6','A06',2,'A player cannot roll a skill on their own ("I search the desk") unless the master asked or put it in the scene: the dice roller knows no bonus.','by-hand','each session',
  ['Pensa, on the phone: "Ficha" in the session has no skills to tap; "Dados" asks for the die, the number and the modifier by hand.'],
  'A free roll "Jogador: 1d20 + 5", without the skill\'s name and with whatever number was typed.','The roll carries the skill and its bonus, and the master reads which.',
  'How a table plays (MR-015 gives this only for the scene\'s list).',E+'a06-pensa-ficha.png, a06-rocha-dados.png, a06-4-dice-notes.txt','The master asks the check (5 taps), or the player opens "Abrir a ficha completa", reads the bonus and types it.','yes'),
 f('p5-A06-7','A06',22,'On every page and on the TV the dice of anybody who set no display name say "Jogador rolou", so nobody knows who rolled.','confusing','each session',
  ['Six players joined and never opened "Escolher meu nome" (one line at the foot of the home page).','Three of them use "Dados".','One writes out of character.'],
  '"Rolagem livre · Jogador: 2d6 + 3 = 9" for all; the TV shows "Jogador rolou 5"; out of character the other players read "Jogador · fora do personagem", while the master reads "Pensa · fora do personagem".','The line tells who rolled or spoke, for instance by the character, as the master already reads it.',
  'MR-052: "the whole table reads \\"Rolagem livre · <name>: 2d6 + 3 = 11 (4, 4)\\""; Design, "labelled \\"Brisa rolou\\"".',E+'a06-tv-hidden.png, a06-m-other-rolled.png, a06-vela-conversa.png, a06-4-dice-notes.txt','Each player sets a name in "Minha conta".','yes'),
 f('p5-A06-8','A06',19,'A note open for editing on the phone and on the laptop: the second "Salvar" erases the first one\'s words without a warning.','stuck','now and then',
  ['Pensa opens the same note in "Editar" on both.','Phone: "CELULAR: a senha é lírio", "Salvar".','The laptop\'s editor still has the old text; "LAPTOP: o anel é de prata", "Salvar".'],
  'Only the laptop\'s text is kept; neither page said that the note had changed; the phone keeps showing the lost text until it is read again.','Nothing is lost: the second save is refused or asks, as the character\'s numbers do ("changed since you read them").',
  'The brief: "nothing is lost ... and everybody\'s page ends the same".',E+'a06-notes-lost.png, a06-4-dice-notes.txt (two tabs)','none: the first text is gone.','yes'),
 f('p5-A06-9','A06',1,'"Mostrar a CD aos jogadores" does not show the DC: the line under it says "a CD continua só sua".','confusing','each session',
  ['The master asks a check with DC 12 and marks "Mostrar a CD aos jogadores".','The player rolls and the master closes.'],
  'The player reads "Passou" and never the 12; the label promises the opposite.','A label that says what happens (the players read whether they passed).',
  'RN-34: "only when the master shows the DC, passed or failed"; in a scene the same words do show the DC (MR-015).',E+'a06-m-form2.png, a06-1-checks.txt (== 9)','The master says the DC.','yes'),
 f('p5-A06-10','A06',28,'Outside a fight, damage the master takes off a caster by "Ajustar" asks for no concentration save, and nothing reminds him.','by-hand','now and then',
  ['Pensa concentrates on Voo, outside a fight.','The master takes 12 hit points off (a fall, gas, a burning beam).','At 0 hit points the spell does end.'],
  'Voo stays, no question for anybody.','A Constitution save against 10 or half the damage, or a reminder.',
  'SRD 5.1, "Concentration": "Whenever you take damage while you are concentrating on a spell, you must make a Constitution saving throw".',E+'a06-20-damage-outside.txt','Ask "Teste de resistência de Constituição" with the DC worked out by hand, then end the spell from its list: about 8 taps.','yes, through the API; RN-02 calls it a correction, not a damage'),
 f('p5-A06-11','A06',27,'The master has no list of the party\'s passive Perceptions: he opens six full sheets.','by-hand','each session',
  ['A spy follows the party; the master wants to know who notices without asking.','"Grupo" shows hit points and slots; "Cena" shows nothing of it.'],
  'The number is only on each full sheet.','The master reads the passive values of the party at once.',
  'SRD 5.1, "Passive Checks": "can be used when the GM wants to secretly determine whether the characters succeed at something without rolling dice".',E+'a06-m-grupo.png','Open each sheet and scroll to "Percepção passiva": about 12 taps, once an evening if he writes them down.','yes for the session page'),
]
old = json.loads(F.read_text()) if F.exists() else []
old = [x for x in old if x['id'] not in {y['id'] for y in L}] + L
F.write_text(json.dumps(old, ensure_ascii=False, indent=1) + '\n')
