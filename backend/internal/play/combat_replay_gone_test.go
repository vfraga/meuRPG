package play

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpcerr"
	"github.com/PuraFome/meuRPG/backend/internal/play/contestrule"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// An action held by a reaction window ends when the windows are answered, whatever changed meanwhile (RN-31; SRD 5.1, "Reactions":
// a reaction answers its trigger, and what cannot happen any more does not). The last answer goes through, the window closes, the
// action that cannot be made is dropped with a line only the master reads, and the turn can end. A check the table changed the dice of
// is rolled with the dice the rules ask at that moment (SRD 5.1, "Advantage and Disadvantage").

// droppedWords are in the master's line of an action that was dropped.
const droppedWords = "não pôde acontecer"

// strikeOffer is RollAttack with an opportunity offer.
func (a *armed) strikeOffer(t *testing.T, u *user, e *playv1.Encounter, attacker, key, target, offerID string, roll func(*playv1.RollAttackRequest)) (*playv1.RollAttackResponse, error) {
	t.Helper()
	req := &playv1.RollAttackRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), AttackerId: a.id(t, attacker), AttackKey: key, TargetId: a.id(t, target),
		IdempotencyKey: newKey(), OpportunityOfferId: offerID,
	}
	roll(req)
	res, err := u.combat.RollAttack(t.Context(), connect.NewRequest(req))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// offerStrikeTable is a combat on the Goblin's turn with an offer the master made by hand: Pipo, a halfling fighter of Caio's, may
// attack the Goblin that leaves his reach. The foe of the table may hold Pipo's attack with a reaction window: "Guarda", a fighter of
// the Goblin's side with the Protection style, or "Bardo", a lore bard of its side who may cut the roll; "" is no foe.
type offerStrikeTable struct {
	*armed
	e       *playv1.Encounter
	offerID string
	// reactor names the creature whose window answers the attack, "" for none.
	reactor string
}

func newOfferStrikeTable(t *testing.T, foe string) *offerStrikeTable {
	t.Helper()
	fighter := &rulesv1.AbilityScores{Strength: 16, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 10}
	var other *charactersv1.Character
	table := &offerStrikeTable{reactor: foe}
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Pipo", "class:fighter", "race:halfling", 2, fighter, []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, fighter, []string{battleaxe}, nil)
		a.bri = a.bia.hero(t, a.campaignID, "Orla", "class:fighter", "race:human", 2, fighter, []string{battleaxe}, nil)
		switch foe {
		case "Guarda":
			other = guardEnemy(t, a)
		case "Bardo":
			other = loreBardEnemy(t, a)
		}
	})
	table.armed = a
	p := plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{20}, // the Goblin goes first: the offer is made on the mover's turn
		players:  map[string]int32{"Pipo": 5, "Toren": 4, "Orla": 3},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Goblin": {3, 3}, "Pipo": {4, 3}, "Toren": {10, 3}, "Orla": {8, 8}},
	}
	if other != nil {
		p.npcs = append([]*playv1.Participant{{CharacterId: other.GetId()}}, p.npcs...)
		p.npcRolls = []int{1, 20}
		p.reveal = append(p.reveal, foe)
		p.at[foe] = [2]int32{3, 4}
	}
	table.e = a.passTo(t, a.start(t, p), "Goblin")
	table.offerID = a.mustOffer(t, table.e, "Goblin", "Pipo").GetOpportunityOfferId()
	return table
}

// guardEnemy is an enemy with the Protection style, a shield and a sword.
func guardEnemy(t *testing.T, a *armed) *charactersv1.Character {
	t.Helper()
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Guarda", Sheet: protector().sheet(),
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Guarda) error = %v", err)
	}
	return res.Msg.GetCharacter()
}

// holdTheStrike attacks on the offer as Pipo's player (15 + 5 on the d20) and returns the window it waits in.
func (table *offerStrikeTable) holdTheStrike(t *testing.T) *playv1.ReactionWindow {
	t.Helper()
	held, err := table.strikeOffer(t, table.caio, table.e, "Pipo", battleaxe, "Goblin", table.offerID, d20(15))
	if err != nil || !held.GetRoll().GetHeldForReaction() {
		t.Fatalf("the offer's attack = %v, %v; want it held for %s", held.GetRoll(), err, table.reactor)
	}
	return table.reactorWindow(t)
}

// reactorWindow is the one window of table.reactor the master reads. His list also has the offer still open, as a window whose
// reactor is Pipo.
func (table *offerStrikeTable) reactorWindow(t *testing.T) *playv1.ReactionWindow {
	t.Helper()
	all := table.windows(t, table.master)
	var w []*playv1.ReactionWindow
	for _, one := range all {
		if one.GetReactorLabel() == table.reactor {
			w = append(w, one)
		}
	}
	if len(w) != 1 {
		t.Fatalf("the master's windows = %v, want one of %s", all, table.reactor)
	}
	return w[0]
}

// lastAnswer is the answer of the last window, with its key: the bard's die 3, or the guard's Protection (the app rolls the second d20).
func (table *offerStrikeTable) lastAnswer(t *testing.T, windowID string) *playv1.AnswerReactionRequest {
	t.Helper()
	req := &playv1.AnswerReactionRequest{CampaignId: table.campaignID, EncounterId: table.e.GetId(), WindowId: windowID, IdempotencyKey: newKey()}
	if table.reactor == "Guarda" {
		useAnswer(0)(req)
		table.h.roller.queue(4)
		return req
	}
	cutWith(3)(req)
	return req
}

// wantTheStrikeDropped checks what a dropped opportunity attack leaves: no window, the hold dropped, one line for the master and
// none for the players, the window's reactor's reaction spent and Pipo's not.
func (table *offerStrikeTable) wantTheStrikeDropped(t *testing.T) {
	t.Helper()
	if n := table.countOf(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`); n != 0 {
		t.Errorf("%d window(s) are open, want none", n)
	}
	if n := table.countOf(t, `SELECT count(*) FROM reaction_holds WHERE state = 'dropped'`); n != 1 {
		t.Errorf("%d dropped hold(s), want one", n)
	}
	table.wantTheDroppedLineForTheMasterAlone(t)
	if !table.reactionUsedBy(t, table.reactor) {
		t.Errorf("%s's reaction is not spent", table.reactor)
	}
	if table.reactionUsedBy(t, "Pipo") {
		t.Error("Pipo's reaction is spent by an attack that did not happen")
	}
	if table.reactor != "Bardo" {
		return
	}
	// The bard's use of Bardic Inspiration is counted on the combatant.
	if n := table.countOf(t, `SELECT COALESCE((slots_used->>'res:bardic_inspiration')::int, 0) FROM combatants WHERE id = $1`, table.id(t, "Bardo")); n != 1 {
		t.Errorf("Bardo's Bardic Inspiration uses spent = %d, want 1", n)
	}
}

func (table *offerStrikeTable) wantTheDroppedLineForTheMasterAlone(t *testing.T) {
	t.Helper()
	for who, u := range map[string]*user{"the master": table.master, "Caio": table.caio, "Ana": table.ana, "Bia": table.bia} {
		want := 0
		if u == table.master {
			want = 1
		}
		got := table.droppedLines(t, u)
		if got != want {
			t.Errorf("%s reads %d dropped line(s), want %d", who, got, want)
		}
	}
}

// droppedLines counts the lines of a dropped action in the log u reads.
func (table *offerStrikeTable) droppedLines(t *testing.T, u *user) int {
	t.Helper()
	var n int
	for _, l := range table.logEntries(t, u, table.e) {
		if strings.Contains(l.GetReactionTextPt(), droppedWords) {
			n++
		}
	}
	return n
}

// sendTheAnswerTwice sends the last answer twice with one key; each send must be accepted and leave the attack dropped once.
func (table *offerStrikeTable) sendTheAnswerTwice(t *testing.T, windowID string) {
	t.Helper()
	req := table.lastAnswer(t, windowID)
	for n := range 2 {
		if _, err := table.master.combat.AnswerReaction(t.Context(), connect.NewRequest(req)); err != nil {
			t.Fatalf("AnswerReaction() number %d error = %v, want it accepted", n+1, err)
		}
		table.wantTheStrikeDropped(t)
	}
}

func TestAHeldOpportunityAttackWhoseOfferEndsIsDroppedByTheLastAnswer(t *testing.T) {
	t.Parallel()
	toZero := func(t *testing.T, table *offerStrikeTable) {
		t.Helper()
		if _, err := table.adjustHP(t, table.e, "Goblin", damageHP(100)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints(Goblin) error = %v", err)
		}
	}
	remove := func(t *testing.T, table *offerStrikeTable) {
		t.Helper()
		if _, err := table.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
			CampaignId: table.campaignID, EncounterId: table.e.GetId(), CombatantId: table.id(t, "Goblin"), IdempotencyKey: newKey(),
		})); err != nil {
			t.Fatalf("RemoveCombatant(Goblin) error = %v", err)
		}
	}
	cases := []struct {
		name string
		foe  string
		end  func(t *testing.T, table *offerStrikeTable)
	}{
		{"Cutting Words, the mover is removed", "Bardo", remove},
		{"Cutting Words, the mover falls to 0 hit points", "Bardo", toZero},
		{"Protection, the mover falls to 0 hit points", "Guarda", toZero},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			table := newOfferStrikeTable(t, tc.foe)
			w := table.holdTheStrike(t)
			tc.end(t, table)
			table.sendTheAnswerTwice(t, w.GetId())
			if n := table.countOf(t, `SELECT count(*) FROM session_events WHERE payload->'reaction'->>'kind' = $1`, reactionHeldDropped); n != 1 {
				t.Errorf("%d held_dropped event(s), want one for two sends of the answer", n)
			}
			if _, err := table.endTurn(t, table.master, table.e, true); err != nil {
				t.Errorf("EndTurn() after the drop error = %v", err)
			}
		})
	}
}

// One offer is one attack: a second one while the first waits is refused, holds nothing, and the first lands.
func TestASecondAttackOnAnOfferIsRefusedWhileTheFirstIsHeld(t *testing.T) {
	t.Parallel()
	table := newOfferStrikeTable(t, "Bardo")
	w := table.holdTheStrike(t)

	_, err := table.strikeOffer(t, table.caio, table.e, "Pipo", battleaxe, "Goblin", table.offerID, d20(15))
	wantBlockedBy(t, "a second attack on a held offer", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_PENDING)
	if n := table.countOf(t, `SELECT count(*) FROM reaction_holds WHERE state = 'held'`); n != 1 {
		t.Errorf("%d held action(s), want the first alone", n)
	}
	if n := table.countOf(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`); n != 1 {
		t.Errorf("%d open window(s), want the first alone", n)
	}

	table.mustAnswer(t, table.master, table.e, w.GetId(), passAnswer)
	table.wantTheStrikeLanded(t)
}

// wantTheStrikeLanded checks the held attack was made once on the offer.
func (table *offerStrikeTable) wantTheStrikeLanded(t *testing.T) {
	t.Helper()
	var state string
	if err := table.h.pool.QueryRow(t.Context(), `SELECT state FROM opportunity_offers WHERE id = $1`, table.offerID).Scan(&state); err != nil {
		t.Fatalf("read the offer: %v", err)
	}
	if state != offerAttacked {
		t.Errorf("the offer is %q, want attacked", state)
	}
	if n := table.countOf(t, `SELECT count(*) FROM session_events WHERE kind = $1 AND NOT COALESCE((payload->'reaction'->>'hold')::bool, false)`, eventAttackRolled); n != 1 {
		t.Errorf("%d attack(s) rolled, want one", n)
	}
}

// --- a check whose dice changed while it waited ---

// rolledCheck is the d20 faces and the total of the roll the cut held, read by the master after the last answer.
type rolledCheck struct {
	faces    []int32
	modifier int32
	total    int32
}

// heldCheck is a contest or Hide held by a Cutting Words with one typed d20, its roller poisoned meanwhile.
type heldCheck struct {
	c *cx
	// roller is who is given the condition with disadvantage on ability checks.
	roller string
	// answer answers the bard's window.
	answer func(t *testing.T)
	// roll reads the roll after it is settled, and finishes whatever the check left waiting.
	roll func(t *testing.T) rolledCheck
	// typed is the face of the d20 typed.
	typed int32
}

// wantTwoDice settles the check and checks the typed die first, the app's second (5), the lower kept and the die 4 off it:
// total = min(typed, 5) + modifier - 4 = 5 + modifier - 4 for a typed d20 above 5.
func (h heldCheck) wantTwoDice(t *testing.T) {
	t.Helper()
	h.c.setConditions(t, h.c.e, h.roller, "condition:poisoned")
	h.c.h.roller.queue(5)
	h.answer(t)
	roll := h.roll(t)
	if !slices.Equal(roll.faces, []int32{h.typed, 5}) {
		t.Errorf("the faces = %v, want the typed %d and then the app's 5", roll.faces, h.typed)
	}
	if want := 5 + roll.modifier - 4; roll.total != want {
		t.Errorf("the total = %d, want 5 + %d - 4 = %d", roll.total, roll.modifier, want)
	}
	if n := h.c.countOf(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`); n != 0 {
		t.Errorf("%d window(s) are open, want none", n)
	}
	if _, err := h.c.endTurn(t, h.c.master, h.c.e, true); err != nil {
		t.Errorf("EndTurn() after the check error = %v", err)
	}
}

// bardAnswers answers the player bard's window with a die of 4.
func (c *cx) bardAnswers(t *testing.T) {
	t.Helper()
	w := c.cutWindow(t)
	if w == nil {
		t.Fatalf("the bard has no Cutting Words window: %v", c.windows(t, c.master))
	}
	c.mustAnswer(t, c.bia, c.e, w.GetId(), typedAnswer(4))
}

// respondTyped is the master's answer to a contest with a typed d20.
func (c *cx) respondTyped(t *testing.T, contestID string, face int32) {
	t.Helper()
	if _, err := c.master.contests.RespondContest(t.Context(), connect.NewRequest(&playv1.RespondContestRequest{
		CampaignId: c.campaignID, EncounterId: c.e.GetId(), IdempotencyKey: newKey(), ContestId: contestID,
		Skill: playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, Roll: faces(face),
	})); err != nil {
		t.Fatalf("RespondContest() error = %v", err)
	}
}

func initiatorRollOf(t *testing.T, c *cx) rolledCheck {
	t.Helper()
	all := c.contestsOf(t)
	if len(all) != 1 {
		t.Fatalf("contests = %v, want one", all)
	}
	r := all[0].GetInitiatorRoll()
	return rolledCheck{r.GetFaces(), r.GetModifier(), r.GetTotal()}
}

// heldContestStart is the Hobgoblin's grapple of Toren, typed by the master.
func heldContestStart(t *testing.T) heldCheck {
	t.Helper()
	c := cuttingArena(t, charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL)
	c.advance(t, c.hob)
	c.mustStart(t, c.master, func(r *playv1.StartContestRequest) {
		r.InitiatorId, r.TargetId, r.Purpose, r.Roll = c.id(t, c.hob), c.id(t, "Toren"), playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, faces(12)
	})
	return heldCheck{c: c, roller: c.hob, typed: 12, answer: c.bardAnswers, roll: func(t *testing.T) rolledCheck {
		t.Helper()
		roll := initiatorRollOf(t, c)
		c.mustRespond(t, c.caio, c.contestsOf(t)[0].GetId(), playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, 10)
		return roll
	}}
}

// heldContestAnswer is the Hobgoblin's answer to Toren's grapple, typed by the master.
func heldContestAnswer(t *testing.T) heldCheck {
	t.Helper()
	c := cuttingArena(t, charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL)
	if _, err := c.grapple(t, c.caio, "Toren", c.hob, 10); err != nil {
		t.Fatalf("StartContest(Toren) error = %v", err)
	}
	c.respondTyped(t, c.contestsOf(t)[0].GetId(), 15)
	return heldCheck{c: c, roller: c.hob, typed: 15, answer: c.bardAnswers, roll: func(t *testing.T) rolledCheck {
		t.Helper()
		all := c.contestsOf(t)
		if len(all) != 1 {
			t.Fatalf("contests = %v, want one", all)
		}
		r := all[0].GetDefenderRoll()
		return rolledCheck{r.GetFaces(), r.GetModifier(), r.GetTotal()}
	}}
}

// heldHideCheck is the Goblin's Hide, typed by the master.
func heldHideCheck(t *testing.T) heldCheck {
	t.Helper()
	c := cuttingArena(t, charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL)
	c.advance(t, "Goblin")
	if _, err := c.master.contests.Hide(t.Context(), connect.NewRequest(&playv1.HideRequest{
		CampaignId: c.campaignID, EncounterId: c.e.GetId(), IdempotencyKey: newKey(), CombatantId: c.id(t, "Goblin"), ActionKey: contestrule.ActionHide, Roll: faces(14),
	})); err != nil {
		t.Fatalf("Hide() error = %v", err)
	}
	return heldCheck{c: c, roller: "Goblin", typed: 14, answer: c.bardAnswers, roll: func(t *testing.T) rolledCheck {
		t.Helper()
		all := c.state(t, c.master).GetHideAttempts()
		if len(all) != 1 {
			t.Fatalf("hide attempts = %v, want one", all)
		}
		r := all[0].GetRoll()
		return rolledCheck{r.GetFaces(), r.GetModifier(), r.GetTotal()}
	}}
}

// heldContestWithADie is Toren's grapple of an enemy bard, typed by his player while he holds a Bardic Inspiration die: the replay of
// the cut roll asks about the die, and that answer settles the check.
func heldContestWithADie(t *testing.T) heldCheck {
	t.Helper()
	var bard *charactersv1.Character
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, scores16(), []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, scores16(), []string{rapier}, nil)
		res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
			CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Bardo",
			Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
				BaseScores: abilities(10, 14, 12, 10, 16), RaceKey: "race:human", Classes: []*charactersv1.ClassLevel{classLevel("class:bard", 3, "subclass:lore")},
				WeaponKeys: []string{rapier}, CuttingWordsAsk: charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL,
			}}},
		}))
		if err != nil {
			t.Fatalf("CreateCharacter(Bardo) error = %v", err)
		}
		bard = res.Msg.GetCharacter()
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: bard.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Toren": 20, "Pensantus": 10, "Brisa": 1}, reveal: []string{"Bardo"},
		at: map[string][2]int32{"Toren": {3, 3}, "Bardo": {4, 3}, "Pensantus": {3, 6}, "Brisa": {8, 8}},
	})
	c := &cx{armed: a, e: e}
	a.giveCombatantDie(t, "Toren", e)
	a.setPhysical(t, a.caio)
	c.mustStart(t, c.caio, func(r *playv1.StartContestRequest) {
		r.InitiatorId, r.TargetId, r.Purpose, r.Roll = c.id(t, "Toren"), c.id(t, "Bardo"), playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, faces(15)
	})
	return heldCheck{c: c, roller: "Toren", typed: 15, answer: func(t *testing.T) {
		t.Helper()
		w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
		if w == nil {
			t.Fatalf("Bardo has no Cutting Words window: %v", c.windows(t, c.master))
		}
		c.mustAnswer(t, c.master, c.e, w.GetId(), typedAnswer(4))
		offers := c.listHeldRolls(t, c.caio)
		if len(offers) != 1 || offers[0].GetDie() == nil {
			t.Fatalf("Toren's questions after the window = %v, want the die's", offers)
		}
		if _, err := c.answerHeldRoll(t, c.caio, offers[0].GetHoldId(), dieAnswer(false)); err != nil {
			t.Fatalf("AnswerHeldRoll() error = %v", err)
		}
	}, roll: func(t *testing.T) rolledCheck {
		t.Helper()
		roll := initiatorRollOf(t, c)
		c.mustRespond(t, c.master, c.contestsOf(t)[0].GetId(), playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, 10)
		return roll
	}}
}

func TestAHeldCheckIsRolledWithTheDiceTheRulesAskWhenTheWindowIsAnswered(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		hold func(t *testing.T) heldCheck
	}{
		{"StartContest", heldContestStart},
		{"RespondContest", heldContestAnswer},
		{"Hide", heldHideCheck},
		{"StartContest with a Bardic die", heldContestWithADie},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.hold(t).wantTwoDice(t)
		})
	}
}

// --- what drops a held action, and what asks to try again ---

// A refusal that no later try can pass drops the held action; one that only asks to try again (the combat kept changing, a stale
// turn) does not.
func TestRefusalTellsARefusalThatDropsFromATryAgain(t *testing.T) {
	t.Parallel()
	_, modeChanged := (&Service{}).rollCheck(checkInput{faces: []int{12}}, combat.CheckDisadvantage, 0, "", nil, false, rollFloor{})
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"the combat keeps changing", connect.NewError(connect.CodeAborted, errors.New("the combat keeps changing: try again")), false},
		{"a stale turn", errStaleTurnPart(), false},
		{"the offer is gone", errOfferGone(), true},
		{"the roll's mode changed", modeChanged, true},
		{"the combat keeps changing, through the service", (&Service{}).dbError(t.Context(), "replay", connect.NewError(connect.CodeAborted, errors.New("the combat keeps changing: try again"))), false},
		{"the offer is gone, through the service", (&Service{}).dbError(t.Context(), "replay", errOfferGone()), true},
		{"the roll's mode changed, through the service", (&Service{}).dbError(t.Context(), "replay", modeChanged), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.err == nil {
				t.Fatal("the case made no error")
			}
			if got := rpcerr.Refusal(tc.err); got != tc.want {
				t.Errorf("Refusal(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// A conflict of serialization inside a release is retried with the whole change and drops nothing, also when the query layer wraps it.
func TestAConflictDuringAReleaseDropsNothing(t *testing.T) {
	t.Parallel()
	w := newHintTable(t)
	ctx := t.Context()
	attempts := 0
	var first error
	err := w.h.svc.tx(ctx, w.sessionID, func(tx pgx.Tx, h *hints) error {
		attempts++
		c := &combatTx{tx: tx, q: playdb.New(tx), hints: h}
		g, err := guardReplay(ctx, c)
		if err != nil {
			return err
		}
		if attempts == 1 {
			conflict := fmt.Errorf("release a held action: %w", &pgconn.PgError{Code: "40001", Message: "restart transaction"})
			_, first = w.h.svc.settleReplay(ctx, c, playdb.ReactionHold{Kind: "attack"}, nil, &replayState{}, g, conflict)
			return first
		}
		return g.keep(ctx)
	})
	var pg *pgconn.PgError
	if !errors.As(first, &pg) || pg.Code != "40001" {
		t.Fatalf("settleReplay(a wrapped 40001) = %v, want the error untouched", first)
	}
	if err != nil || attempts != 2 {
		t.Fatalf("tx() = %v after %d attempt(s), want the retry and success", err, attempts)
	}
	var n int
	if err := w.h.pool.QueryRow(ctx, `SELECT count(*) FROM session_events WHERE game_session_id = $1 AND payload->'reaction'->>'kind' = $2`, w.sessionID, reactionHeldDropped).Scan(&n); err != nil || n != 0 {
		t.Errorf("held_dropped events = %d, %v; want none", n, err)
	}
}
