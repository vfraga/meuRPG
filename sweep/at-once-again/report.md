# Six people press at the same moment, once more

Base `f3d2a6c56`; the first run played `b809c4735` ([its report](first-report.md)). Six signed-in pages (master, Brisa, Pensa and Bruma at 1280 px, Folha and Brasa at 390 px), native stack, party of levels 3 to 5. Findings are in [findings.json](findings.json), the evidence of what is new in [evidence](evidence/).

**In 100 repeats no hit point, slot, hit die, reaction, square or log line was lost or counted twice.** The ten findings of the first run are all still there, none is gone and none changed. One finding is new: 0 `stuck`, 1 `false`, 0 `confusing`.

| # | Moment | Repeats, now / first | Overlapped | Right | Findings now | Findings first |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Five initiatives | 10 / 10 | 10 / 10 | 10 / 10 | none | none |
| 2 | Two reactions to one thing | 10 / 10 | 10 / 10 | 4 / 2 | 1, 2, 3, 4 | 1, 2, 3 |
| 3 | Five saving throws, one area | 10 / 10 | 10 / 10 | 10 / 10 | none | none |
| 4 | Two damages on one creature | 10 / 10 | 10 / 10 | 10 / 10 | none | none |
| 5 | The master answers for the player | 10 / 10 | 10 / 10 | 7 / 7 | 4, 5 | 4, 5 |
| 6 | Turn ended or undone while a player rolls | 10 / 10 | 10 / 10 | 3 / 3 | 6, 7, 8, 9, 11 | 6, 7, 8, 9 |
| 7 | Two heals on one character | 10 / 10 | 10 / 10 | 10 / 10 | none | none |
| 8 | Two characters to one square | 10 / 10 | 10 / 10 | 10 / 10 | 10 | 10 |
| 9 | Five hit dice in one short rest | 10 / 10 | 10 / 10 | 10 / 10 | none | none |
| 10 | A double tap (5 buttons), a reload half-way (5 actions) | 10 / 10 | 10 / 10 | 10 / 10 | none | none |

Finding 4 shows in moment 2 in both runs; the first table listed it under moment 5 only.
"Right" is counted as the first time: the three conditions of the brief. Finding 2 (a wrong "errou" on the bard's own page) and finding 10 do not break one of them, so those repeats still count as right.
One repeat (6 of moment 6) was played again because its presses did not overlap.

## Who pressed first

| # | Orders seen |
| --- | --- |
| 1 | 6 orders, 1 or 2 times each |
| 2 | attack: Brasa first 3, Brisa first 2; spell: Pensa first 3, Bruma first 2 |
| 3 | 6 orders, 1 or 2 times each |
| 4 | 7 orders of 5 pairs, 1 or 2 times each |
| 5 | master first 6, player first 4 |
| 6 | master first 6, player first 4 |
| 7 | Folha first 6, Brisa first 4 |
| 8 | 6 orders of 3 pairs, 1 or 2 times each |
| 9 | 5 orders, 2 times each |
| 10 | one hand: the second tap or the reload came before the answer |

In moment 5, repeats 7 and 9 overlap with the same help as the first time: the master's automatic pass is held on its way until the player's answer has left.
In moment 6 two orders did not come up in the ten: the damage before the undo, and the undo of the walk before the d20. Each was played once more, outside the table. The first was right; the second is finding 11.

## Moments whose result differs from the first run

- **Moment 2:** 4 right instead of 2. In 4 of the 5 attacks both reactions were accepted, because Brisa's answer was through before Brasa's arrived, also twice when Brasa's press left first. When it was not (1 attack, all 5 spells), the refusal and its words are the first run's. The luck of the milliseconds differs, not the page.
- **Moment 6:** the same count, and one finding more (11). The first run's evidence shows its words too (repeat 8), so it is new in the list and not surely new in the app.

The other eight moments gave the first run's result. In moment 6 the right ones are now repeats 3, 7 and 9: a sheet that waits for a damage the server also waits for is right.

## The two pages and our clock (moment 5)

"passa sozinho em N s" on each page, read at the same instant. Our clock starts when the question was on the player's page.

| Repeat | At 12 s: master / player | At 20 s | At 28 s | The pass left the master's page | Loaded again at 15 s |
| --- | --- | --- | --- | --- | --- |
| 6 | 18 / 18 | 10 / 10 | 2 / 2 | 30.7 s | nobody |
| 7 | 18 / 18 | 10 / 10 | 2 / 2 | 30.7 s | the player's page |
| 8 | 18 / 18 | 11 / 10 | 3 / 2 | 30.9 s | the master's page |
| 9 | 17 / 17 | 9 / 9 | 1 / 1 | 30.3 s | nobody |
| 10 | 18 / 18 | 10 / 10 | 2 / 2 | 30.6 s | nobody |

The two pages are never more than 1 s apart, no count started again after a reload, and no pass came before 30 s. The time of the pass is counted from the server's opening of the question. In repeat 9 the question reached the player's page 1.7 s after the opening instead of 0.8 s, so both pages read 1 s less.

## By hand

Every finding was repeated on fresh pages, one hand after the other: 1, 2, 3, 5, 6, 7, 8, 9 and 11 three times each, 4 eleven times with nothing else running on the machine. Finding 10 is read from the ten repeats. None failed to repeat.

## What changed in the scripts

No page changed in a way that stopped a script, and no check was made looser. What changed:

- The results go to `~/at-once-again-notes` (`rig.mjs`, `table.py`).
- The last repeat of each moment is photographed too (`m1` to `m10`). Moments 1 and 2 had already begun, so their last repeat was played once more for the pictures.
- `m6-master-moves-on.mjs`: `FIRST=0` or `FIRST=1` says whose press leaves first (0 the master, 1 the player); without it nothing differs.
- `by-hand.mjs`: a new case, `unmoved`, for finding 11.

The ten moments ran two at a time on one machine; the readings of finding 4 ran alone.

## Not run

Nothing. The five taps, the five reloads and the limits of moment 6 are the first run's.

## To play it again

With the stack up (`make up LOCAL_STACK=native DEVIDP_EXTRA_USERS=7`) and `npm ci` in `e2e/`: `node m1-initiative.mjs 1 10` (first and last repeat; `m2` to `m10` the same), then `python3 table.py`. `node by-hand.mjs queued 3` repeats one finding on fresh pages; the cases are in the file. `table.py` counts strictly: a page's message or an open sheet that still has its roll to make is a difference there, so moments 5, 6 and 10 were read by eye from its lines. Results go to `~/at-once-again-notes/runs`, never here.
