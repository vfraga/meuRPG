package play

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Misty Step (SRD 5.1): a bonus action that teleports the caster up to 30 feet to a
// free space the caster sees. The caster's player picks the square in the cast. These
// tests need the database (MEURPG_TEST_DATABASE_URL). Fixture: the cave of the area
// tests, Pensantus (level 5) in the corridor at (12,7), Goblin 1 at (18,7), and a wall
// at (12,6).

const mistyStep = "spell:misty-step"

var (
	blockedTeleportTooFar = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TELEPORT_TOO_FAR
	blockedUnavailable    = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DESTINATION_UNAVAILABLE
	blockedOccupied       = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_SQUARE_OCCUPIED
	blockedWall           = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE
	blockedRequired       = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DESTINATION_REQUIRED
)

func newMistyCave(t *testing.T) *cave {
	t.Helper()
	return newCaveWith(t, 5, []string{mistyStep, burningHands})
}

// misty casts Misty Step as u with the square chosen (nil: no square).
func (c *cave) misty(t *testing.T, u *user, dest *playv1.SpellOrigin) (*playv1.CastSpellResponse, error) {
	t.Helper()
	return c.castArea(t, u, "Pensantus", mistyStep, slotOfLevel(2), nil, nil, func(r *playv1.CastSpellRequest) { r.Destination = dest })
}

func (c *cave) squareOf(t *testing.T, u *user, label string) [2]int32 {
	t.Helper()
	w := c.who(t, u, label)
	return [2]int32{w.GetCol(), w.GetRow()}
}

func TestMistyStepThePlayerPicksTheSquareAndNobodyGetsAnOpportunityAttack(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	c.areaFight(t)
	c.mustMove(t, c.master, "Goblin 1", 13, 7) // next to the caster: walking away would provoke
	before := c.who(t, c.ana, "Pensantus")
	if got := spellTargetsOf(c.mustOptions(t, c.ana, c.get(t, c.master), "Pensantus"), mistyStep).GetTeleportRangeFt(); got != 30 {
		t.Errorf("the turn options give a teleport reach of %d ft, want 30", got)
	}

	res, err := c.misty(t, c.ana, at(8, 7))
	if err != nil {
		t.Fatalf("CastSpell(Misty Step) error = %v", err)
	}
	if got := c.squareOf(t, c.ana, "Pensantus"); got != [2]int32{8, 7} {
		t.Fatalf("Pensantus is at %v, want [8 7]", got)
	}
	p := byLabel(t, res.GetEncounter(), "Pensantus")
	if !p.GetBonusActionUsed() || p.GetActionUsed() {
		t.Errorf("economy = action %v bonus %v, want only the bonus action", p.GetActionUsed(), p.GetBonusActionUsed())
	}
	if p.GetMovementUsedDft() != before.GetMovementUsedDft() {
		t.Errorf("movement used %d, was %d: a teleport spends none", p.GetMovementUsedDft(), before.GetMovementUsedDft())
	}
	if n := len(c.get(t, c.master).GetOpportunityOffers()); n != 0 {
		t.Errorf("%d opportunity offers after a teleport, want none", n)
	}

	c.undoLast(t)
	if got := c.squareOf(t, c.master, "Pensantus"); got != [2]int32{12, 7} {
		t.Errorf("after the undo Pensantus is at %v, want [12 7]", got)
	}
	if p := c.who(t, c.master, "Pensantus"); p.GetBonusActionUsed() {
		t.Error("the undo left the bonus action spent")
	}
}

func TestMistyStepWithoutASquareLeavesTheTokenToTheMaster(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	c.areaFight(t)
	if _, err := c.misty(t, c.master, nil); err != nil {
		t.Fatalf("CastSpell(Misty Step) as the master error = %v", err)
	}
	if got := c.squareOf(t, c.master, "Pensantus"); got != [2]int32{12, 7} {
		t.Errorf("Pensantus is at %v, want [12 7]: no square, no move", got)
	}
}

// A player's character picks the square: a cast without one is refused before anything is spent.
func TestMistyStepAPlayerMustPickTheSquare(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	c.areaFight(t)
	_, err := c.misty(t, c.ana, nil)
	wantBlockedBy(t, "a player without a square", err, blockedRequired)
	if p := c.who(t, c.ana, "Pensantus"); p.GetBonusActionUsed() {
		t.Error("a refused cast spent the bonus action")
	}
}

// A trap on the landing square fires for the caster as a move into it does, and the undo takes the firing
// back first, then the teleport.
func TestMistyStepOntoATrapFiresIt(t *testing.T) {
	t.Parallel()
	r := newTrapRigOn(t, newMistyCave(t))
	r.trap(t, "Fosso Dourado", 9, 7, pit("1d6"))
	r.areaFight(t)

	r.h.roller.queue(4)
	if _, err := r.misty(t, r.ana, at(9, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) error = %v", err)
	}
	if got := r.squareOf(t, r.ana, "Pensantus"); got != [2]int32{9, 7} {
		t.Fatalf("Pensantus is at %v, want [9 7]", got)
	}
	if n := len(r.trapDamages(t)); n != 1 {
		t.Fatalf("the trap damages = %d, want the pit to have fired for the caster", n)
	}

	r.undoLast(t) // the firing
	if n := len(r.trapDamages(t)); n != 0 {
		t.Errorf("after undoing the firing %d trap damages remain", n)
	}
	if got := r.squareOf(t, r.master, "Pensantus"); got != [2]int32{9, 7} {
		t.Errorf("undoing the firing moved Pensantus to %v, want her still on the square", got)
	}
	r.undoLast(t) // the teleport
	if got := r.squareOf(t, r.master, "Pensantus"); got != [2]int32{12, 7} {
		t.Errorf("after the second undo Pensantus is at %v, want [12 7]", got)
	}
	if p := r.who(t, r.master, "Pensantus"); p.GetBonusActionUsed() {
		t.Error("the undo left the bonus action spent")
	}
}

func TestMistyStepRefusesTheSquaresItMay(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	c.areaFight(t)
	cases := []struct {
		name string
		to   *playv1.SpellOrigin
		want playv1.EncounterBlockedReason
	}{
		{"seven squares away", at(5, 7), blockedTeleportTooFar},
		{"a wall", at(12, 6), blockedUnavailable},
		{"an enemy the player sees", at(11, 7), blockedUnavailable},
	}
	c.mustMove(t, c.master, "Goblin 2", 11, 7)
	for _, tc := range cases {
		_, err := c.misty(t, c.ana, tc.to)
		wantBlockedBy(t, tc.name, err, tc.want)
	}
	if _, err := c.misty(t, c.ana, at(40, 40)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("a square off the grid: error = %v, want invalid_argument", err)
	}
	if got := c.squareOf(t, c.ana, "Pensantus"); got != [2]int32{12, 7} {
		t.Errorf("a refused cast moved Pensantus to %v", got)
	}
	if p := c.who(t, c.ana, "Pensantus"); p.GetBonusActionUsed() {
		t.Error("a refused cast spent the bonus action")
	}
	// The master is told the reason, and is held to the same reach.
	_, err := c.misty(t, c.master, at(12, 6))
	wantBlockedBy(t, "master on a wall", err, blockedWall)
	_, err = c.misty(t, c.master, at(11, 7))
	wantBlockedBy(t, "master on a creature", err, blockedOccupied)
	// The field is a teleport's: another spell refuses it.
	_, err = c.castArea(t, c.ana, "Pensantus", burningHands, slotOfLevel(1), nil, toward(1, 0), func(r *playv1.CastSpellRequest) { r.Destination = at(11, 8) })
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("a destination on Burning Hands: error = %v, want invalid_argument", err)
	}
}

// TestRN10_MistyStepNeverSaysAHiddenCreatureStandsOnTheSquare: a cast onto a hidden NPC's square fails. It is
// spent and moves nobody, the caster's player reads no cause, and the master reads it. A wall the player knows
// is refused with nothing spent.
func TestRN10_MistyStepNeverSaysAHiddenCreatureStandsOnTheSquare(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	e := c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: c.goblins.GetId(), Count: 1}},
		npcRolls: []int{2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		at:       map[string][2]int32{"Pensantus": {12, 7}, "Toren": {21, 8}, "Brisa": {4, 7}, "Goblin": {10, 7}},
	})
	e = c.passTo(t, e, "Pensantus")
	_, wallErr := c.misty(t, c.ana, at(12, 6))
	wantBlockedBy(t, "a wall the player knows", wallErr, blockedUnavailable)
	_, err := c.misty(t, c.master, at(10, 7))
	wantBlockedBy(t, "master on the hidden NPC", err, blockedOccupied)
	if p := c.who(t, c.ana, "Pensantus"); p.GetBonusActionUsed() {
		t.Fatal("a refused cast spent the bonus action")
	}

	key := newKey()
	cast := func() *playv1.CastSpellResponse {
		res, err := c.castArea(t, c.ana, "Pensantus", mistyStep, slotOfLevel(2), nil, nil, func(r *playv1.CastSpellRequest) {
			r.Destination, r.IdempotencyKey = at(10, 7), key
		})
		if err != nil {
			t.Fatalf("CastSpell(Misty Step) onto the hidden NPC error = %v", err)
		}
		return res
	}
	first := cast()
	wantFailedCast(t, "the answer", first.GetCast().GetFailed(), first.GetCast().GetFailedWhyPt(), "")
	if again := cast(); !proto.Equal(again.GetCast(), first.GetCast()) {
		t.Errorf("the retried cast = %v, want %v", again.GetCast(), first.GetCast())
	}
	c.wantCasterSpent(t, [2]int32{12, 7})
	for who, u := range map[string]*user{"the caster's player": c.ana, "another player": c.caio} {
		line := c.spellLineOf(t, u, e)
		wantFailedCast(t, who, line.GetFailed(), line.GetFailedWhyPt(), "")
	}
	line := c.spellLineOf(t, c.master, e)
	wantFailedCast(t, "the master", line.GetFailed(), line.GetFailedWhyPt(), "Havia uma criatura no espaço escolhido.")
}

func wantFailedCast(t *testing.T, who string, failed bool, why, want string) {
	t.Helper()
	if !failed || why != want {
		t.Errorf("%s reads failed %v and why %q, want a failed cast and %q", who, failed, why, want)
	}
}

// wantCasterSpent wants Pensantus on the square, with the bonus action spent.
func (c *cave) wantCasterSpent(t *testing.T, sq [2]int32) {
	t.Helper()
	if got := c.squareOf(t, c.master, "Pensantus"); got != sq {
		t.Errorf("Pensantus is at %v, want %v", got, sq)
	}
	if !c.who(t, c.master, "Pensantus").GetBonusActionUsed() {
		t.Error("the cast left the bonus action unspent")
	}
}

// spellLineOf is the line of the last spell cast, as u reads the log.
func (c *cave) spellLineOf(t *testing.T, u *user, e *playv1.Encounter) *playv1.CombatLogSpell {
	t.Helper()
	var out *playv1.CombatLogSpell
	for _, r := range c.log(t, u, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST {
				out = en.GetSpell()
			}
		}
	}
	if out == nil {
		t.Fatal("the log has no spell cast")
	}
	return out
}

// A cast held for a Counterspell is judged again when it takes place: it fails for whatever keeps the caster
// off the square then, and a countered one stays countered.
func TestMistyStepHeldForACounterspell(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		answer  func(*playv1.AnswerReactionRequest)
		failed  bool
		whyRead string
	}{
		{"passed", passAnswer, true, "Havia uma parede no espaço escolhido."},
		{"countered", useAnswer(3), false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newMistyCave(t)
			e := c.mageAtTheCave(t)
			res, err := c.misty(t, c.ana, at(8, 7))
			if err != nil || res.GetCast() != nil {
				t.Fatalf("CastSpell(Misty Step) = %v, %v, want a held cast", res.GetCast(), err)
			}
			c.terrain.addWalls(grid.Square{Col: 8, Row: 7})
			w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
			c.mustAnswer(t, c.master, e, w.GetId(), tc.answer)
			c.wantCasterSpent(t, [2]int32{12, 7})
			line := c.spellLineOf(t, c.master, e)
			if line.GetFailed() != tc.failed || line.GetFailedWhyPt() != tc.whyRead {
				t.Errorf("the master reads failed %v and why %q, want %v and %q", line.GetFailed(), line.GetFailedWhyPt(), tc.failed, tc.whyRead)
			}
		})
	}
}

// mageAtTheCave is the area fight with a Mage, which has Counterspell, next to the caster.
func (c *cave) mageAtTheCave(t *testing.T) *playv1.Encounter {
	t.Helper()
	e := c.areaFight(t)
	c.h.roller.queue(1)
	c.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) { r.CreatureKey, r.Count = mageKey, 1 })
	id := c.id(t, "Mago")
	c.mustMove(t, c.master, "Mago", 13, 7)
	if _, err := c.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), CombatantId: id, IdempotencyKey: newKey(), Hidden: false,
	})); err != nil {
		t.Fatalf("SetCombatantHidden(Mago) error = %v", err)
	}
	return c.get(t, c.master)
}

// TestRN10_FogMistyStepNeedsASquareTheCasterSees: on a map with the fog, a square the
// player does not see is refused like any other unavailable one.
func TestRN10_FogMistyStepNeedsASquareTheCasterSees(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, newMistyCave(t))
	f.fightInSeparateTurns(t)
	f.passTo(t, f.get(t, f.master), "Pensantus")
	seen, unseen := f.seenAndUnseenNear(t, f.squareOf(t, f.master, "Pensantus"))
	if seen == nil || unseen == nil {
		t.Fatalf("the fixture has no seen (%v) and unseen (%v) floor square near Pensantus", seen, unseen)
	}
	_, err := f.misty(t, f.ana, unseen)
	wantBlockedBy(t, "an unseen square", err, blockedUnavailable)
	if _, err := f.misty(t, f.ana, seen); err != nil {
		t.Fatalf("CastSpell(Misty Step) to a seen square error = %v", err)
	}
	if got := f.squareOf(t, f.master, "Pensantus"); got != [2]int32{seen.GetCol(), seen.GetRow()} {
		t.Errorf("Pensantus is at %v, want %v", got, seen)
	}
}

// seenAndUnseenNear finds a floor square within the teleport's reach of from that Pensantus's player sees, and
// one that they do not.
func (f *fogCave) seenAndUnseenNear(t *testing.T, from [2]int32) (seen, unseen *playv1.SpellOrigin) {
	t.Helper()
	for dc := int32(-6); dc <= 6; dc++ {
		for dr := int32(-6); dr <= 6; dr++ {
			col, row := from[0]+dc, from[1]+dr
			if col < 0 || row < 0 || col >= 24 || row >= 16 || caveRows[row][col] == '#' || (dc == 0 && dr == 0) || dc*dc+dr*dr > 36 {
				continue
			}
			if f.seesSquare(t, f.ana, int(col), int(row)) {
				seen = at(col, row)
			} else {
				unseen = at(col, row)
			}
		}
	}
	return seen, unseen
}
