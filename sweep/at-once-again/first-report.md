# Six people press at the same moment

Base `b809c4735`. Six signed-in pages (master, Brisa, Pensa and Bruma at 1280 px, Folha and Brasa at 390 px), native stack, party of levels 3 to 5. Findings are in [findings.json](findings.json), the evidence in [evidence](evidence/).

**10 findings: 0 `stuck`, 7 `false`, 3 `confusing`.** In 100 repeats no hit point, slot, hit die, reaction, square or log line was lost or counted twice. What goes wrong is what the pages say when somebody is second.

| # | Moment | Repeats | Overlapped | Each order | Right | Findings |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Five initiatives | 10 | 10 | 5 orders, 2 times each | 10 | none |
| 2 | Two reactions to one thing | 10 | 10 | attack: Brisa first 3, Brasa first 2; spell: Pensa first 3, Bruma first 2 | 2 | 1, 2, 3 |
| 3 | Five saving throws, one area | 10 | 10 | 6 orders: 4 of them 2 times, 2 once | 10 | none |
| 4 | Two damages on one creature | 10 | 10 | 7 orders of 5 pairs, 1 or 2 times each | 10 | none |
| 5 | The master answers for the player | 10 | 10 | master first 6, player first 4 | 7 | 4, 5 |
| 6 | Turn ended or undone while a player rolls | 10 | 10 | master first 7, player first 3 | 3 | 6, 7, 8, 9 |
| 7 | Two heals on one character | 10 | 10 | 5 and 5 | 10 | none |
| 8 | Two characters to one square | 10 | 10 | 6 orders of 3 pairs, 1 or 2 times each | 10 | 10 |
| 9 | Five hit dice in one short rest | 10 | 10 | 5 orders, 2 times each | 10 | none |
| 10 | A double tap (5 buttons), a reload half-way (5 actions) | 10 | 10 | one hand: the second tap or the reload came before the answer | 10 | none |

"First" is whose request left first. "Right" is all three conditions of the brief. In moment 5, repeats 7 and 9 count as overlapped with a help: the master's automatic pass was held on its way until the player's answer had left, as a slow network would, because without it the player's answer either came back before the pass left or left after it.

## What each moment taught

1. Initiatives at one instant are safe in every order: five lines, five numbers, the same list on six pages.
2. The questions are asked together and answered in line, and the pages do not say so: whoever is second is refused, misled or left without a reason, though the count of slots and reactions is always right.
3. Five saves at one instant leave five lines, and the right ones are held by the plants.
4. Two damages add up, also when the first one already brought the creature down (repeats 8 to 10).
5. The first answer wins and the other reads "Já respondido"; the 30 s are kept to the second, but the open page of the master learns of the 10 s late.
6. The server always takes one order and keeps the fight whole; the sheet of the player who lost the race stays open and asks for what is over.
7. Two heals add up and stop at the maximum, with one slot from each healer.
8. Both characters arrive and the six maps agree, but only one token is seen.
9. Five dice are spent once each, with the bard's Song of Rest counted for each.
10. A second tap sends nothing. A reload either finds the action done once (hit die, heal, initiative) or not done at all, with nothing spent and the button there again (attack, Shield).

## The two pages and our clock (moment 5)

"passa sozinho em N s" on each page, read at the same instant. Our clock starts when the question was on the player's page.

| Repeat | At 12 s: master / player | At 20 s | At 28 s | The pass left the master's page | Loaded again at 15 s |
| --- | --- | --- | --- | --- | --- |
| 6 | 18 / 18 | 10 / 10 | 2 / 2 | 30.7 s | nobody |
| 7 | 18 / 18 | 10 / 10 | 2 / 2 | 30.4 s | the player's page |
| 8 | 19 / 18 | 10 / 10 | 2 / 2 | 30.2 s | the master's page |
| 9 | 18 / 18 | 10 / 10 | 2 / 2 | 30.7 s | nobody |
| 10 | 18 / 18 | 10 / 10 | 2 / 2 | 30.2 s | nobody |

The two pages are never more than 1 s apart, no count started again after a reload, and no pass came before 30 s. No finding here; the late "10 s sem resposta" is finding 4. The time of the pass is counted from the server's opening of the question.

## Not run

Nothing. What was chosen: the five taps are the attack's d20, the damage, the hit die, a heal outside a fight and "Próximo turno"; the five reloads are the attack's d20, the hit die, the heal, the initiative and Escudo Arcano. In moment 6 the turn is ended against the d20 only: once a hit waits for its damage, "Próximo turno" is off.

## To play it again

With the stack up (`make up LOCAL_STACK=native DEVIDP_EXTRA_USERS=7`) and `npm ci` in `e2e/`: `node m1-initiative.mjs 1 10` (first and last repeat; `m2` to `m10` the same), then `python3 table.py`. `node by-hand.mjs queued 2` repeats one finding on fresh pages; the cases are in the file. `table.py` counts strictly: a page's message or an open sheet that still has its roll to make is a difference there, so moments 5, 6 and 10 were read by eye from its lines. Results go to `~/at-once-notes/runs`, never here.
