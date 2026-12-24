# Which features and traits need a word at the table

A count, not a change: the app reads nothing here.
[reminders.tsv](reminders.tsv) has one row for each SRD 5.1 class feature and race trait of the app with no shown reminder.
From the repository's root, `python3 census/census.py` with `population`, `check` or `counts` lists the rows, checks the table and prints the counts.
`check` also reads the SRD's text, from `git show origin/sweep/rules-text:srd51.txt`.

## The counts

The app has 445 features and traits; 398 show no reminder: 189 have no entry in the effects, 77 only a blank note, and 132 effects that write no line.
The count of 30/11 had the same 445 and 398, with about 188, 85 and 125.
On the content of 29/11 this script gives 189, 80 and 129: since then `eldritch-spear`, `repelling-blast` and `halfling-nimbleness` went from a blank note to effects.
The rest of the difference is in how the two counts sort the rows.
**164 rows need a word**: 99 need nothing else, and 65 have another part that the app or a choice covers.
A row with two labels counts in both columns.

| Class | Rows | `number` | `acted` | `needs-word` | `story` | `choice` |
| --- | --- | --- | --- | --- | --- | --- |
| barbarian | 24 | 3 | 5 | 10 | 0 | 9 |
| bard | 29 | 2 | 9 | 6 | 0 | 15 |
| cleric | 31 | 10 | 3 | 12 | 0 | 10 |
| druid | 33 | 6 | 4 | 8 | 1 | 18 |
| fighter | 27 | 7 | 7 | 4 | 0 | 14 |
| monk | 32 | 4 | 12 | 15 | 0 | 9 |
| paladin | 28 | 8 | 4 | 12 | 0 | 10 |
| ranger | 41 | 3 | 4 | 21 | 0 | 20 |
| rogue | 25 | 1 | 5 | 13 | 0 | 12 |
| sorcerer | 39 | 6 | 7 | 14 | 0 | 23 |
| warlock | 54 | 6 | 3 | 37 | 0 | 17 |
| wizard | 17 | 1 | 1 | 8 | 0 | 11 |
| races | 18 | 9 | 5 | 4 | 0 | 5 |
| **all** | 398 | 66 | 69 | 164 | 1 | 173 |

## The rules for the hard cases

1. **Told** means a line under "Lembretes", a number that already has it in, or an offer, a question, a refusal or a source of the roll in play.
   The SRD's text and the option's line folded under the feature's name excuse no row: they are not there at the moment they matter.
2. **A row is its own key.** A later tier is labelled by what it adds. An option that repeats its parent's words is `choice`, and the reminder is on the parent.
   A row that opens a pick, or announces features with rows of their own, is `choice`, also when the pick then puts a number or a spell on the sheet.
3. **A counted use is a `number`; what the use does is another part.** A button that spends only the action is no part.
4. **A spell the feature lets the character cast** is a `number` only when the sheet's granted or prepared spells have it.
5. **A product rule that keeps the app out** (RN-10, RN-45, RN-46, RN-47) is a reason to apply nothing, not to say nothing: `needs-word`.
6. **Two parts, two labels.** When the app leaves out a clause that changes a roll, a cost, a time or who may do what, or applies it only in a combat, the sentence says only that part.
7. **An example, a colour or a limit the app already refuses** is no part.
8. **`who`** is `player` when only the player's own roll or choice changes, `master` when only the master must remember, else `both`.
9. **`story`** has no roll, cost, time, immunity or language in it.
10. **A pick kept as text** (a favored enemy, a terrain) is `choice` for the pick and `needs-word` for what it gives.
11. **Where the app departs from the SRD**, the label says what the app does and the note says where it departs.
12. **Evidence.** A `number` names the field and an `acted` the call, in a file that was opened.
13. **The SRD's section decides**, not the content's text: the content keeps only the first lines of each Spellcasting feature.

The moments are `check`, `save`, `attack`, `initiative`, `rest`, `always`, and also `damage`, `cast`, `turn` (an action or a move) and `downtime`.

## How often the two passes differed

Two helpers labelled every row, neither seeing the other's work: **34 of 398 labels differed (9%)**, and the moment or who in 45 of the 158 rows where both saw a word to say.
The settling also changed 28 labels on which both agreed: families labelled unevenly, and ten rows where both missed a clause.
The final review found five of those ten: a weapon thrown at range keeps what the SRD gives to a melee weapon attack only.
Four of the 25 rows done first by hand changed as well. The `note` of each row says what differed and why it was settled so.

## Not sure

- Both helpers had the same guide, so they can share a mistake. The rows with `number` or `acted` and no `needs-word` are the ones to sample.
- The code was read, not run.
- `spellcasting-cleric`, `-druid` and `-paladin` need a word only for the time it takes to prepare; it may be too small to show.
- The spellcasting focus, which replaces cheap material components, is counted nowhere: it reads as a rule of equipment.
- The metamagic options show their line when picked at the cast. `empowered`, `extended` and `subtle` count as `needs-word` all the same, since the app only spends the points.
- A domain, circle or oath spell off the class's list counts as the class's own. With a second class that has it, the app may cast it with that class's ability; those rows stay `number`, since one class alone is right.
- Some rows need a word only because the app acts in a combat and not outside it; acting there too would remove the word.

## `needs-word`, levels 1 to 5

**Druid**

- 1, `druidic` (check, always; both): Você sabe Druídico e pode deixar mensagens ocultas nele: quem sabe a língua as nota automaticamente; os outros só as notam com Sabedoria (Percepção) CD 15 e não as decifram sem magia.
- 1, `spellcasting-druid` (rest; player): Trocar as magias preparadas, depois de um descanso longo, leva pelo menos 1 minuto por nível de cada magia da nova lista.
- 2, `wild-shape-cr-1-4-or-below-no-flying-or-swim-speed` (turn, always; both): Só vale fera que você já viu; na forma, suas características só funcionam se o corpo dela permitir, e o equipamento cai, se funde à forma (sem efeito) ou é usado por ela, se o mestre aceitar.

**Warlock**

- 2, `armor-of-shadows` (cast; player): Você pode conjurar Armadura Arcana em si à vontade, sem gastar espaço de magia nem componentes materiais.
- 2, `beast-speech` (cast; player): Você pode conjurar Falar com Animais à vontade, sem gastar espaço de magia.
- 2, `eldritch-sight` (cast; player): Você pode conjurar Detectar Magia à vontade, sem gastar espaço de magia.
- 2, `eyes-of-the-rune-keeper` (always; both): Você lê qualquer escrita.
- 2, `fiendish-vigor` (cast; player): Você pode conjurar Vitalidade Falsa em si à vontade, como magia de 1º nível, sem gastar espaço de magia nem componentes materiais.
- 2, `gaze-of-two-minds` (turn; both): Com uma ação, toque um humanoide voluntário e perceba pelos sentidos dele (com os sentidos especiais dele) até o fim do seu próximo turno, mantendo com sua ação enquanto ele estiver no mesmo plano; nesse tempo você fica cego e surdo ao seu redor.
- 2, `mask-of-many-faces` (cast; player): Você pode conjurar Disfarçar-se à vontade, sem gastar espaço de magia.
- 2, `misty-visions` (cast; player): Você pode conjurar Imagem Silenciosa à vontade, sem gastar espaço de magia nem componentes materiais.
- 2, `thief-of-five-fates` (cast; player): Uma vez por descanso longo, você pode conjurar Perdição usando um espaço de magia de bruxo.
- 3, `book-of-ancient-secrets` (cast, downtime; both): Os rituais escolhidos exigem o Livro das Sombras em mãos; outros rituais achados podem ser copiados nele, com nível até metade do nível de bruxo (para cima), por 2 horas e 50 po por nível da magia.
- 3, `voice-of-the-chain-master` (always; both): Com o familiar no mesmo plano, você fala com ele por telepatia e percebe pelos sentidos dele; enquanto percebe, pode falar por ele com sua própria voz.
- 3, `pact-of-the-blade` (turn, attack, rest; both): Com uma ação, cria na mão vazia uma arma corpo a corpo, com que é proficiente e que conta como mágica; ela some se ficar 1 minuto a mais de 1,5 m, for recriada ou dispensada, ou se você morrer. Um ritual de 1 hora vincula uma arma mágica.
- 3, `pact-of-the-tome` (cast, rest; both): Você só conjura os truques do livro com ele em sua posse; se o perder, uma cerimônia de 1 hora num descanso curto ou longo traz outro e destrói o anterior; o livro vira cinzas se você morrer.
- 5, `mire-the-mind` (cast; player): Uma vez por descanso longo, você pode conjurar Lentidão usando um espaço de magia de bruxo.
- 5, `one-with-shadows` (turn; both): Em penumbra ou escuridão, você pode usar sua ação para ficar invisível até se mover ou usar uma ação ou reação.
- 5, `sign-of-ill-omen` (cast; player): Uma vez por descanso longo, você pode conjurar Rogar Maldição usando um espaço de magia de bruxo.
- 5, `thirsting-blade` (attack; player): Na ação Atacar, no seu turno, você pode atacar duas vezes com a arma do pacto.

**Wizard**

- 1, `spellcasting-wizard` (rest, downtime; player): Copiar para o grimório uma magia de mago achada, de nível que você possa preparar, leva 2 horas e custa 50 po por nível da magia; trocar as preparadas, depois de um descanso longo, leva pelo menos 1 minuto por nível de cada uma.
- 2, `evocation-savant` (downtime; player): Copiar uma magia de evocação para o seu grimório custa metade do ouro e do tempo.
- 2, `sculpt-spells` (save, damage; both): Numa magia de evocação cuja área fica no mapa, como Muralha de Fogo, as criaturas poupadas também passam nos testes de resistência, no surgimento e depois, e não sofrem nada quando passar daria metade do dano.

**The others** (their sentences are in the table)

- barbarian: `frenzy`.
- bard: `bardic-inspiration-d6`, `jack-of-all-trades`, `cutting-words`.
- cleric: `spellcasting-cleric`, `channel-divinity-preserve-life`, `destroy-undead-cr-1-2-or-below`.
- fighter: `fighter-fighting-style-protection`.
- monk: `martial-arts`, `deflect-missiles`, `slow-fall`, `stunning-strike`.
- paladin: `divine-sense`, `fighting-style-protection`, `spellcasting-paladin`, `channel-divinity-sacred-weapon`, `channel-divinity-turn-the-unholy`, `divine-health`.
- ranger: `favored-enemy-1-type`, `natural-explorer-1-terrain-type`, `hunters-prey-giant-killer`, `hunters-prey-horde-breaker`, `primeval-awareness`.
- rogue: `rogue-expertise-1`, `thieves-cant`, `fast-hands`, `second-story-work`.
- sorcerer: `dragon-ancestor`, `flexible-casting-converting-spell-slot`, `flexible-casting-creating-spell-slots`, `metamagic-careful-spell`, `metamagic-distant-spell`, `metamagic-empowered-spell`, `metamagic-extended-spell`, `metamagic-heightened-spell`, `metamagic-quickened-spell`, `metamagic-subtle-spell`, `metamagic-twinned-spell`.
- races: `trance`, `naturally-stealthy`, `tinker`, `savage-attacks`.

## Credit

This work includes material taken from the System Reference Document 5.1 ("SRD 5.1") by Wizards of the Coast LLC and available at https://dnd.wizards.com/resources/systems-reference-document. The SRD 5.1 is licensed under the Creative Commons Attribution 4.0 International License available at https://creativecommons.org/licenses/by/4.0/legalcode.
