from f06 import f, E, F, json
import f12
L = json.loads(F.read_text())
n = f('p5-A06-12','A06',25,'A class written by the table gives expertise with a tool, and the sheet shows only the tool\'s name, with no expertise and no bonus.','confusing','each session',
  ['The master writes a class whose feature gives "expertise" with thieves\' tools.','A player makes a character of it at level 5.','Read "Proficiências" on the full sheet.'],
  '"Ferramentas de ladrão", the same as for a plain proficiency; no number and no word that the bonus is doubled.','"especialização", or the bonus to add to the die.',
  'What the content declares: level "expertise", accepted by the editor. How a table plays: the player needs the number, since p5-A06-4 leaves the roll to free dice.',E+'a06-tina-full-sheet.png, a06-40-own-tool.txt','The player remembers it and types the doubled bonus in "Dados".','yes, seen on the page and in the sheet the server sends')
for x in L:
    if x['id'] == 'p5-A12-3':
        x['title'] = 'Bless, or a table\'s aura of +2 to saves, does not count in a death saving throw: the bonus the player\'s own page announces is not rolled, asked or mentioned.'
        x['steps'].append('At another table Brasa lies within the aura "+2 on saves" of an ally of the table\'s own class: she types 8.')
        x['got'] += ' With the aura: "8, falha", total 8, while the same Brasa\'s Dexterity save against Chama Sagrada adds 4, her 2 and the aura\'s 2.'
        x['evidence'] += ', sweep/evidence/a12-34-own-class-b.txt, a12-35-own-class-c.txt'
    if x['id'] == 'p5-A12-5':
        x['evidence'] += ', a12-37-own-class-e.txt'
L = [x for x in L if x['id'] != n['id']]; i = max(k for k, x in enumerate(L) if x['area'] == 'A06') + 1; L.insert(i, n)
F.write_text(json.dumps(L, ensure_ascii=False, indent=1) + '\n'); print(len(L))
m = f('p5-A12-12','A12',34,'The sheet puts "Texto do SRD 5.1" over the features the table wrote itself.','false','now and then',
  ['Make a character of a class the master wrote.','Open the full sheet and read "Características e traços".'],
  '"Características e traços", "Texto do SRD 5.1", and right under it "Remendo rápido" and "Mola de segurança", which are the table\'s own.','The line only over what comes from the SRD, or "da mesa" on the table\'s own.',
  'The SRD 5.1 has no such class or feature; how a table plays: the line tells the player where to look a rule up.',E+'a06-tina-full-sheet.png','none; the player asks the master','yes for this class; other pages of own content were not compared')
L = [x for x in L if x['id'] != m['id']] + [m]; F.write_text(json.dumps(L, ensure_ascii=False, indent=1) + '\n'); print(len(L))
