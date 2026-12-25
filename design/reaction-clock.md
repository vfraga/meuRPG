# Who keeps the 30 seconds of a reaction (#1092)

A design note for a decision; no code goes with it.
A *window* is a question to a creature's player, "use your reaction?", which holds the fight until it is answered.
Product rule RN-31 says a player's optional reaction passes by itself after 30 s.
The server keeps no timer: the master's browser counts, then sends the "Deixar passar" he could have tapped.

**In short.** The problem is bigger than the issue says: with the master's page open and in front, most windows left alone never pass, because two product rules contradict each other. I would settle that first (half a day), then let the server keep the deadline (about 2.5 days).

## 1. What happens today

Measured on the local native stack with Chromium: a goblin hits a wizard who can cast Shield, and nobody answers.

| Master's page | Window | Result |
| --- | --- | --- |
| Open, in front; page re-reads the fight 5 or 8 s after the opening | Shield | Passes at 31 s (6 of 6) |
| Open, in front; page re-reads it 13 or 20 s after | Shield | **Never** (6 of 6, watched 120 s); the page says "Esperando você · 10 s sem resposta" |
| Reloaded at 4 s / at 20 s | Shield | Passes at 35 s / **never** (150 s) |
| Closed at 5 s, opened again at 3 min | Shield | **Never**, and not in the 90 s after it reopened. The player reads "passa sozinho em 0 s" |
| On another page of the app (the campaign's) | Shield | **Never** (120 s) |
| Hidden for 10 to 16 s before the opening | Shield, readied | Passes at 30 to 31 s |
| Hidden for 150 s before the opening | Readied | **Never** while hidden (330 s); passes 31 s after the tab is back |
| Hidden for 150 s before the opening | Shield | **Never** (200 s), nor in the 90 s after the tab is back |
| Open; player marks "rolando" at 4 s / at 14 s | Shield | **Never** (200 s); the rule says 120 s |
| Open; the pass is undone by the master | Readied | First pass at 31 s; the reopened window **never** passes (120 s) and stays at "0 s" |

Rows with no count are one to three runs, all alike. There are three causes; the issue names only part of the second.

1. **After 10 s the window changes hands.**
   The server marks a player's window `unanswered` once it is 10 s old (`combat_reaction_view.go`, `unanswered`), and the page then stops counting it (`reaction-autopass.ts`, `autoPasses`).
   The mark arrives only when the page reads the fight again, and the first heartbeat after any write makes it do so (`live-stream.ts`, `heartbeat`).
   Heartbeats come every 25 s, so a window opened at a random moment has about a 60% chance (15 of 25 s) of losing its clock.
   Both behaviours are written down: `docs/product/rules.md` says "passes after 30 seconds"; `docs/design/combat.md` (C8-04) says that after 10 s "nothing passes it by itself".
2. **A hidden tab goes deaf before it goes slow.**
   The page closes its stream after 2 minutes hidden (`HIDDEN_CLOSE_MS`), so it never hears of a later window. The once-a-minute timers of the issue are real (I saw 60 s gaps) but start at 5 minutes, when the page is already deaf.
3. **A second pass of one window repeats the first one's key** (`autoPassKey`), so the server takes it for a retry: it answers 200 and closes nothing.

**What can pass by itself:** the eleven of the issue, plus the Parry manoeuvre (`MANEUVER_REDUCE`) and opportunity attacks. Two of these escape cause 1: a readied action (exempt by name) and an opportunity attack (it has no such mark).
**What never does, by design:** saving throws, contests, the master's checks, any NPC's window, a hidden creature's window, and second steps (Hellish Rebuke's save, Deflect Missiles' throw back).

**How the tab was hidden.** Playwright keeps every page "visible", so I started a headed Chromium under `xvfb` with its default timer rules, opened the session, disconnected the debugger, and put a new tab in front. The page logged its own `visibilitychange` and timer gaps:

```ts
const b = await chromium.connectOverCDP(url);           // sign in, open the session page
await b.close();                                        // disconnects only; the browser runs on
await fetch(`${url}/json/new?about:blank`, { method: 'PUT' });  // the session's tab is now hidden
```

## 2. What a table feels

Most player windows open because the master has just acted for a monster, so his page is usually open and in front. The ordinary failure is therefore cause 1: a player is slow or away, the count vanishes, and the fight waits for a tap that the rules say is not needed. The master does see a card asking for it.

The silent stops are rarer: he opened a character's full sheet, his phone locked, or he has read a PDF in another tab for over 2 minutes while the players' turns ran. Then nobody at the table is told why the fight stopped, and the player's prompt says "0 s".

The reactor's player can always answer, and the master can pass the window or end the fight. No other player can free the table.

## 3. The ways

- **A. Server deadline and timer.** Each window stores when it passes. The one instance arms a timer and closes it. A due window is also looked for when a stream opens and on each heartbeat, because a timer dies with its process.
- **B. Server deadline, no timer.** The same column, closed only by the next heartbeat or call of any page after it is due.
- **C. The master's page goes on counting.** Its timer moves to a worker, its stream stays open while hidden, and the table reads "o mestre está fora" when no master's stream is open.

## 4. The questions

| | A. Deadline and timer | B. Deadline, no timer | C. Master's page |
| --- | --- | --- | --- |
| **Restart or release** | The deadline survives; the first page to reconnect closes what is due | Same | The page reconnects and counts on from memory; a reload starts again |
| **Two instances for a moment** | Both may try. The write locks the session's row, so one wins and the other finds the window closed. Pages on the other instance learn at their next heartbeat | Same | No change |
| **Answer at the 30th second** | First commit wins, as today; the loser reads "Já respondido". The server would close 2 s after the count shows 0, to forgive a slow phone | Same, with a longer and uneven grace | As today |
| **How late it passes** | About 2 s | Up to 25 s with one page open, about 4 s on average with five | 0 to 1 s, or never |
| **Undone pass** | A new deadline, 30 s from the undo, and a new key | Same | Needs the new key too |
| **Nobody's page open** | Waits; the next page to open closes it. Nobody was there to be held up | Same | Never passes |
| **Lines in `internal/play`** | About 180 | About 140 | About 20 |
| **Size** | 2.5 session-days | 2 | 1 to 1.5 |

**Lines.** `play` is at its cap (115,552 of 115,552), so nothing fits without moving something out. The rule (which windows, how long) and the timer can go to the existing `play/autopass`. The lines above are the glue that has to stay, by my estimate.

**CPU.** Cloud Run gives CPU only during a request. An open session page is one long request, so the timer of A runs whenever somebody is at the table.

**The longer waits.** I found no control called "aguardar" and no table rule that sets a time; the only other wait is the 2 minutes of a player who is rolling or on the map. In A and B, `MarkReactionRolling` moves the deadline to 120 s after the first mark. Today, while the master is answering a readied action himself, his page holds the pass; the server would need to be told, with a mark that expires.

**The eleven, where one differs** (in A and B):

| Reaction | Difference |
| --- | --- |
| Shield, Uncanny Dodge, Protection | None |
| Hellish Rebuke | Only the cast has a deadline; the save is the master's |
| Counterspell, Cutting Words | The pass runs the held cast or roll in the same write, which may open further windows with their own deadlines. Cutting Words outside a fight is not a window and has no clock |
| Deflect Missiles | The reduction has a deadline; the throw back has none, today or after |
| Feather Fall, Slow Fall | They share a queue, and the deadline starts when a window's turn to be answered comes. Today, by the code, a second window in any queue is over 10 s old by then and never passes |
| Readied action | No deadline while its attack waits for another window. Passing loses a held spell and its slot, so the 2 s of grace matter most here |
| Reaction feature | None, except that a hidden creature's window is the master's and gets no deadline |

**What each reader sees.** The master and the reactor's player get the milliseconds left, worked out by the server, so both screens agree. Everyone else, the TV included, gets the wait line of today with no number. NPC and hidden windows carry no deadline for anyone. The leak tests need a row proving that no other reader is sent a deadline, and one proving that the length of a wait tells a reader nothing about a creature they do not see.

**How it is proved.** Go tests with the server's clock moved by hand: each kind; the mark; the queue; the undo; an answer and a pass at once (on CockroachDB too); a new `Service` over an open window, for the restart. One Playwright row with the master's page closed, and one with a heartbeat after 10 s. C could prove its worker in a hidden Chromium tab, but not on a locked phone.

## 5. What I would do

1. **Now, half a day, in the page:** let the clock run on after 10 s, and give each reopening its own key. This repairs the common case and is right whichever way is chosen.
2. **Then A.** It keeps the promise the player reads on their prompt, whatever the master's browser does. B saves about half a day but makes a 30 s promise wait up to 25 s more, longest at the smallest table. C cannot work on a locked phone, and keeping hidden streams open gives up the cost guard of ADR-0005.

In A the pass would be written as the master's, with today's "Passou sozinho" record, so every reaction's existing answer code is reused. The database gains one nullable column on each of two tables (windows and opportunity offers). A page from before the release that still sends its own pass is harmless: the first answer wins.

**What would change my mind.** If you prefer C8-04 (after 10 s the master decides), only readied actions and opportunity attacks need a clock; then I would correct the 30 s in the rules and in the player's prompt, and not build A. If more than one instance is coming soon, a Cloud Tasks delivery per deadline could replace the timer.

**For you to decide**
1. After 10 s with no answer, does the reaction still pass at 30 s, or does it become the master's? I would say: both may answer from 10 s, and it passes at 30 s.
2. A, B or C? I would say A.
3. May the server wait 2 s past zero before it closes? I would say yes.

**What I could not find out.** How often this happens at real tables: nothing counts it. How phones behave: I expect a locked one to suspend the page at once, but measured only desktop Chromium. Whether a worker's timer escapes the slowing. How Cloud Run overlaps two instances in practice: read in the runbook, not seen. The line and day figures are estimates.
