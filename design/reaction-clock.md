# Who keeps the 30 seconds of a reaction (#1092)

When a player's character may react, a *window* opens: "use your reaction?". The fight waits for the answer.
The rules (RN-31) say a window nobody answers passes by itself after 30 s. The server has no timer: the master's browser counts, then sends the "Deixar passar" he could have tapped.

**In short.** The problem is wider than the issue says: with the master's page open and in front, most windows left alone never pass, because the rules and the screen design disagree about what happens after 10 s. Settle that first. If the 30 s stays, I would let the server keep the deadline: about 3 session-days.

## 1. What happens today

Measured on a local stack with Chromium: a goblin hits a wizard who may cast Shield, and nobody answers. "Readied" is a readied action the master fired. One to three runs a row, all alike, unless a count is given.

| Master's page | Window | Result |
| --- | --- | --- |
| In front; it re-reads the fight 5 or 8 s after the window opens | Shield | Passes at 31 s (6 of 6) |
| In front; it re-reads 13 or 20 s after | Shield | **Never** (6 of 6, watched 120 s); it says "10 s sem resposta" |
| Reloaded at 4 s / at 20 s | Shield | Passes at 35 s / **never** (150 s) |
| Closed at 5 s, reopened at 3 min | Shield | **Never**, nor in the 90 s after reopening; the player reads "passa sozinho em 0 s" |
| On another page of the app | Shield | **Never** (120 s) |
| Tab hidden 10 to 16 s before | Readied; Shield, with the re-read at 5 s | Passes at 30 to 31 s |
| Tab hidden 150 s before | Readied | **Never** while hidden (330 s); 31 s after the tab returns |
| Tab hidden 150 s before | Shield | **Never** (200 s), nor in the 90 s after it returns |
| In front; the player says they are rolling a die, at 4 or 14 s | Shield | **Never** (200 s); the rule gives 120 s |
| In front; the master undoes the pass | Readied | The reopened window **never** passes (120 s) |

**Three causes.**

1. **After 10 s the window becomes the master's.** The server then marks it `unanswered` (`combat_reaction_view.go`), and the page stops counting a marked window (`reaction-autopass.ts`, `autoPasses`). The page sees the mark when it next reads the fight. The server's 25 s heartbeat triggers such a read after any change (`live-stream.ts`), so a window has at least a 60% chance (15 s in 25) of losing its clock. `docs/product/rules.md` says it passes at 30 s; `docs/design/combat.md` (C8-04) says that after 10 s "nothing passes it by itself".
2. **A hidden tab goes deaf before it goes slow.** After 2 minutes hidden the page closes its live connection (`HIDDEN_CLOSE_MS`, `live-stream.ts`) and hears of no new window. The issue's slow timers are real (I saw 60 s gaps) but come later.
3. **A second pass looks like a retry.** The page builds the request's idempotency key from the window's id (`autoPassKey`), so after an undo the server answers 200 and closes nothing.

**Which can pass** (`OPTIONAL_KINDS`, `reaction-autopass.ts`): the issue's eleven, the Parry manoeuvre and, on a clock of its own, the opportunity attack (`auto-pass.ts`). Cause 1 spares the readied action and the opportunity attack.
**Which never do:** saving throws, contests, the master's checks, NPCs' windows, a hidden creature's window (the master's alone), the second question of Hellish Rebuke and Deflect Missiles, and the rider's Dismount.

**How the tab was hidden.** Playwright keeps every page "visible". I started a headed Chromium under `xvfb` with its normal timer rules, opened the session, disconnected the debugger and put another tab in front. The core of the program: `b = await chromium.connectOverCDP(url)`; sign in and open the page; `await b.close()`, which only disconnects; `fetch(url + '/json/new?about:blank', { method: 'PUT' })`.

## 2. What a table feels

Most windows open because the master has just acted for a monster, so his page is in front. The usual failure is cause 1: a player is slow, the count vanishes, and the fight waits for the master to tap a card.

The silent stops are rarer: he opened another page of the app, his phone locked, or he spent over 2 minutes in another tab while the players took their turns. Nothing tells the table that the clock has stopped. The player asked can still answer, and the master can pass the window or end the fight. No other player can free the table.

## 3. The ways

- **A. Server deadline and timer.** The window's row stores when it passes; the one server instance arms a timer and closes it. It also looks for overdue windows when a page connects and on every heartbeat, because a restart loses the timer.
- **B. Server deadline, no timer.** The same row, closed by the first heartbeat or call of any page after the deadline.
- **C. The master's page counts.** The count moves to a worker, the connection stays open while hidden, and the table reads "o mestre está fora" when no master's page is connected.
- **D. Server deadline and Cloud Tasks.** As A, with one scheduled task per window in place of the timer. It survives a restart, but every longer wait or undo needs another task, and it can close a window while nobody is connected. Worth it only with several instances.

## 4. The questions

| | A | B | C |
| --- | --- | --- | --- |
| Restart or release | The deadline survives. If it ran out while no server was watching, the window gets a fresh 30 s, so nobody loses a spell to an outage | Same | An open page counts on; a reloaded one starts again |
| Two instances for a moment | Both may try; the session's row lock lets one win. Pages on the other learn at their next heartbeat | Same | No change |
| Answer at the 30th second | First to commit wins; the other reads "Já respondido". The server waits 2 s past zero, for slow phones | Same, but the extra time varies | First to commit wins |
| How late it passes | About 2 s | Up to 25 s with one page open; about 4 s on average with five | Under 1 s, or never |
| Pass undone (readied, feature, opportunity) | A new 30 s and a new key | Same | Needs a new key, which the server must learn to accept |
| Longer waits | The player's "rolling" call moves the deadline to 120 s | Same | As today, once cause 1 is fixed |
| Who sees the count | The master and the player asked, from the server's clock | Same | Same two, each from their own clock; "o mestre está fora" says nothing of a creature |
| Proof | Go tests with a hand-moved clock: each kind, queue, undo, restart, answer against pass (CockroachDB too). Browser tests: master's page closed; heartbeat after 10 s | Same, without the timer | Browser tests in a really hidden tab; a locked phone cannot be tested |
| Lines in `internal/play` | About 180 | About 140 | About 20 |
| Session-days | 3 | 2.5 | 1.5 to 2 |

**Lines.** The package is exactly at its limit (115,552), so glue for A or B needs as many lines moved out, or the limit raised. The rule and the timer can live in the subpackage `play/autopass`.

**CPU.** The service has CPU only during a request. An open session page is one long request, so A's timer runs while any such page is connected. With none, the window waits.

**"Aguardar" and the table's rules.** I found no control with that name and no table rule that sets a time. The only longer wait is the 120 s above. One gap for A and B: while the master answers a readied action for a player, only his page knows it must not pass, so the server has to be told.

**The reactions, one by one.** In C they stay as they are. In A and B:

| Reaction | Difference |
| --- | --- |
| Shield, Uncanny Dodge, Protection, Parry manoeuvre | None |
| Hellish Rebuke, Deflect Missiles | Only the first question has a deadline |
| Counterspell | No deadline while its check waits for a player's bonus die: the player has already chosen |
| Cutting Words | Passing makes the held roll, which may open more windows. Outside a fight there is no window and no clock |
| Feather Fall, Slow Fall | They can queue; the deadline starts at the window's turn. Today, by the code, a second window loses its clock if the first took 10 s or more |
| Readied action | No deadline while its attack waits for another window. Passing loses a held spell and its slot |
| Reaction feature | No deadline when the creature is hidden: the window is the master's |
| Opportunity attack | In its own table, so it needs its own column; no deadline while its attack waits |

**What must not leak.** Other players and the TV keep today's waiting line, with no number. Windows of NPCs and hidden creatures never carry a deadline. Two tests must prove it: no other reader is sent a deadline, and the length of a wait says nothing of a creature the reader does not see.

## 5. What I would do

**Decide the 10 s question, then build A.** A keeps the promise on the player's prompt whatever the master's browser does. It also repairs causes 1 and 3, because the server knows a late window from a hidden creature's and can tell a new pass from a retry. B saves half a day, but its delay is longest at the smallest table. C cannot work on a locked phone, and it holds hidden connections open, which today's design avoids to save cost. If A has to wait, causes 1 and 3 can be repaired alone in about a day, on the page and the server.

**What would change my mind.** If after 10 s the reaction should be the master's, only the readied action and the opportunity attack need a clock. I would then correct the rules and the player's prompt, and build A for those two only if a closed page matters to you. If a second instance is coming, D replaces A's timer.

**For you to decide**

1. After 10 s, does the reaction still pass at 30 s, or does it wait for the master? I would let both answer from 10 s, and pass it at 30 s.
2. A, B, C or D? I would take A.
3. May the server wait 2 s past zero? I would say yes.

**What I could not find out.** How often this happens at real tables; nothing counts it. How phones behave: I measured desktop Chromium only, and expect a locked phone to stop the page. Whether a worker escapes the slow timers. How long two instances really overlap. Lines and days are estimates.
