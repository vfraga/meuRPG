package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Misty Step from a mount (SRD 5.1): the rider teleports and leaves the mount
// behind, unmounted. It costs no movement and neither needs nor uses the turn's
// mount or dismount. These tests need the database (MEURPG_TEST_DATABASE_URL).

// mountedMisty is Pensantus on the Ogro on (12,7), his turn.
func mountedMisty(t *testing.T) *cave {
	t.Helper()
	c := newCaveWith(t, 5, []string{mistyStep})
	e := c.fight(t)
	c.mustMark(t, "Ogro", "controlled")
	c.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.mustMove(t, c.master, "Ogro", 12, 7)
	c.passTo(t, e, "Pensantus")
	c.sitOn(t, "Pensantus", "Ogro")
	return c
}

// wantLeftTheMount checks that rider stands alone on dest and the mount stayed.
func wantLeftTheMount(t *testing.T, c *cave, rider string, dest, mount [2]int32) {
	t.Helper()
	got, steed := c.rideRowOf(t, rider), c.rideRowOf(t, "Ogro")
	if got.Col != dest[0] || got.Row != dest[1] || got.MountedOn != "" {
		t.Errorf("%s = %+v, want on %v and unmounted", rider, got, dest)
	}
	if steed.Col != mount[0] || steed.Row != mount[1] {
		t.Errorf("the mount is on (%d,%d), want %v", steed.Col, steed.Row, mount)
	}
}

// Red: accepted, nothing spent, a DISMOUNTED line, and one undo puts it all back.
func TestMistyStepFromAMountLeavesTheMountBehind(t *testing.T) {
	t.Parallel()
	c := mountedMisty(t)
	before := c.rideRowOf(t, "Pensantus")
	if _, err := c.misty(t, c.ana, at(7, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) from a mount error = %v", err)
	}
	wantLeftTheMount(t, c, "Pensantus", [2]int32{7, 7}, [2]int32{12, 7})
	if got := c.rideRowOf(t, "Pensantus"); got.UsedDft != before.UsedDft || got.MoveUsed {
		t.Errorf("Pensantus = %+v, want no movement spent and the mount move free", got)
	}
	for _, u := range []*user{c.master, c.ana} {
		lines := c.linesOfKind(t, u, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED)
		if len(lines) != 1 || lines[0].GetActorLabel() != "Pensantus" || lines[0].GetTargetLabel() != "Ogro" {
			t.Errorf("the dismounted lines = %v, want one: Pensantus from the Ogro", lines)
		}
	}
	c.undoLast(t)
	got := c.rideRowOf(t, "Pensantus")
	if got.Col != 12 || got.Row != 7 || got.MountedOn != c.id(t, "Ogro") {
		t.Errorf("after one undo Pensantus = %+v, want on the Ogro on (12,7)", got)
	}
	if lines := c.linesOfKind(t, c.master, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED); len(lines) != 0 {
		t.Errorf("the undone dismount is still a line: %v", lines)
	}
	if c.who(t, c.master, "Pensantus").GetBonusActionUsed() {
		t.Error("the undo left the bonus action spent")
	}
}

// Red: the mount's own square is taken: a player is told it is unavailable, the
// master that it is occupied.
func TestMistyStepOntoTheMountsOwnSquareIsRefused(t *testing.T) {
	t.Parallel()
	c := mountedMisty(t)
	_, err := c.misty(t, c.ana, at(12, 7))
	wantBlockedBy(t, "a player on the mount's square", err, blockedUnavailable)
	_, err = c.misty(t, c.master, at(12, 7))
	wantBlockedBy(t, "the master on the mount's square", err, blockedOccupied)
}

// The square of a mount the player does not see, picked by its own rider, is a taken one: the cast fails, is spent and moves nobody.
func TestMistyStepOntoAHiddenMountsOwnSquareFails(t *testing.T) {
	t.Parallel()
	c := mountedMisty(t)
	c.hide(t, "Ogro")
	res, err := c.misty(t, c.ana, at(12, 7))
	if err != nil {
		t.Fatalf("CastSpell(Misty Step) error = %v", err)
	}
	wantFailedCast(t, "the answer", res.GetCast().GetFailed(), res.GetCast().GetFailedWhyPt(), "")
	c.wantCasterSpent(t, [2]int32{12, 7})
	if got := c.rideRowOf(t, "Pensantus"); got.MountedOn != c.id(t, "Ogro") {
		t.Errorf("Pensantus = %+v, want still on the Ogro", got)
	}
	e := c.get(t, c.master)
	for who, u := range map[string]*user{"the caster's player": c.ana, "another player": c.caio} {
		line := c.spellLineOf(t, u, e)
		wantFailedCast(t, who, line.GetFailed(), line.GetFailedWhyPt(), "")
	}
	line := c.spellLineOf(t, c.master, e)
	wantFailedCast(t, "the master", line.GetFailed(), line.GetFailedWhyPt(), "Havia uma criatura no espaço escolhido.")
}

// Red: a rider that mounted this turn still casts.
func TestMistyStepAfterTheTurnsMountIsStillCast(t *testing.T) {
	t.Parallel()
	c := newCaveWith(t, 5, []string{mistyStep})
	e := c.fight(t)
	c.mustMark(t, "Ogro", "controlled")
	c.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.mustMove(t, c.master, "Pensantus", 12, 7)
	c.mustMove(t, c.master, "Ogro", 13, 7)
	c.passTo(t, e, "Pensantus")
	c.mustMount(t, c.ana, "Pensantus", "Ogro")
	if !c.rideRowOf(t, "Pensantus").MoveUsed {
		t.Fatal("premise: the mount used the turn's move")
	}
	if _, err := c.misty(t, c.ana, at(8, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) after mounting error = %v", err)
	}
	wantLeftTheMount(t, c, "Pensantus", [2]int32{8, 7}, [2]int32{13, 7})
}

// Control: a cast with no square (the master's) leaves the rider mounted.
func TestMistyStepWithNoSquareLeavesTheRiderMounted(t *testing.T) {
	t.Parallel()
	c := mountedMisty(t)
	if _, err := c.misty(t, c.master, nil); err != nil {
		t.Fatalf("CastSpell(Misty Step) with no square error = %v", err)
	}
	if got := c.rideRowOf(t, "Pensantus"); got.MountedOn != c.id(t, "Ogro") || got.Col != 12 {
		t.Errorf("Pensantus = %+v, want still on the Ogro on (12,7)", got)
	}
}

// The rider of a mount the master hid lands as the rider of any mount does, and the dismount is the master's to read.
func TestMistyStepOfAPlayersRiderOfAHiddenMountLands(t *testing.T) {
	t.Parallel()
	c := mountedMisty(t)
	c.hide(t, "Ogro")
	res, err := c.misty(t, c.ana, at(7, 7))
	if err != nil || res.GetCast().GetFailed() {
		t.Fatalf("CastSpell(Misty Step) = %v, %v; want a cast that lands", res.GetCast(), err)
	}
	wantLeftTheMount(t, c, "Pensantus", [2]int32{7, 7}, [2]int32{12, 7})
	for u, want := range map[*user]int{c.master: 1, c.ana: 0} {
		if lines := c.linesOfKind(t, u, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED); len(lines) != want {
			t.Errorf("the dismounted lines = %v, want %d", lines, want)
		}
	}
	c.undoLast(t)
	if got := c.rideRowOf(t, "Pensantus"); got.Col != 12 || got.Row != 7 || got.MountedOn != c.id(t, "Ogro") {
		t.Errorf("after one undo Pensantus = %+v, want on the Ogro on (12,7)", got)
	}
}

// The dismount from a hidden mount stays the master's line after the mount is shown.
func TestMistyStepFromAHiddenMountKeepsTheDismountTheMasters(t *testing.T) {
	t.Parallel()
	c := mountedMisty(t)
	c.hide(t, "Ogro")
	if _, err := c.misty(t, c.ana, at(7, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) error = %v", err)
	}
	e := c.get(t, c.master)
	if _, err := c.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), CombatantId: c.id(t, "Ogro"), IdempotencyKey: newKey(), Hidden: false,
	})); err != nil {
		t.Fatalf("SetCombatantHidden() error = %v", err)
	}
	for u, want := range map[*user]int{c.master: 1, c.ana: 0, c.caio: 0} {
		if lines := c.linesOfKind(t, u, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED); len(lines) != want {
			t.Errorf("the dismounted lines = %v, want %d", lines, want)
		}
	}
}

// mistyWizard is a wizard NPC that knows and prepared Misty Step.
func (u *user) mistyWizard(t *testing.T, campaignID, name string) *charactersv1.Character {
	t.Helper()
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: abilities(10, 14, 12, 12, 10), RaceKey: "race:human", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 5}},
		KnownSpellKeys: []string{mistyStep}, PreparedSpellKeys: []string{mistyStep},
	}}}
	res, err := u.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_BOSS, Name: name, Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(%s) error = %v", name, err)
	}
	return res.Msg.GetCharacter()
}

// mountedNPC is the NPC wizard "Mago", first to act, on the Ogro on (12,8).
func mountedNPC(t *testing.T) *cave {
	t.Helper()
	c := newCaveWith(t, 3, []string{burningHands})
	mage := c.master.mistyWizard(t, c.campaignID, "Mago")
	c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: mage.GetId()}, {CharacterId: c.ogre.GetId()}},
		npcRolls: []int{20, 2},
		players:  map[string]int32{"Toren": 1, "Pensantus": 1, "Brisa": 1},
		reveal:   []string{"Mago", "Ogro"},
		at:       map[string][2]int32{"Mago": {11, 7}, "Ogro": {12, 7}, "Toren": {3, 7}, "Brisa": {3, 8}, "Pensantus": {4, 7}},
	})
	c.mustMark(t, "Ogro", "controlled")
	c.sitOn(t, "Mago", "Ogro")
	return c
}

func mageSteps(t *testing.T, c *cave, col, row int32) {
	t.Helper()
	c.mustCastArea(t, c.master, "Mago", mistyStep, slotOfLevel(2), nil, nil, func(r *playv1.CastSpellRequest) { r.Destination = at(col, row) })
}

// Red: the master casts for a mounted NPC the same way.
func TestMistyStepOfAMountedNPCLeavesTheMountBehind(t *testing.T) {
	t.Parallel()
	c := mountedNPC(t)
	mageSteps(t, c, 7, 8)
	wantLeftTheMount(t, c, "Mago", [2]int32{7, 8}, [2]int32{12, 7})
}

// Red: when the mount is hidden, no player reads the dismount nor the mount's
// name; the master does.
func TestMistyStepFromAHiddenMountTellsThePlayersNothingOfIt(t *testing.T) {
	t.Parallel()
	c := mountedNPC(t)
	c.hide(t, "Ogro")
	names := func(u *user) int { return strings.Count(asJSONAny(t, c.log(t, u, c.get(t, u))), "Ogro") }
	players := []*user{c.caio, c.ana, c.bia}
	before := make([]int, len(players))
	for i, u := range players {
		before[i] = names(u)
	}
	mageSteps(t, c, 7, 8)
	wantLeftTheMount(t, c, "Mago", [2]int32{7, 8}, [2]int32{12, 7})
	for i, u := range players {
		if lines := c.linesOfKind(t, u, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED); len(lines) != 0 {
			t.Errorf("a player reads the dismounted lines %v, want none", lines)
		}
		if got := names(u); got != before[i] {
			t.Errorf("a player's log names the mount %d times, was %d", got, before[i])
		}
	}
	if lines := c.linesOfKind(t, c.master, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED); len(lines) != 1 {
		t.Errorf("the master reads the dismounted lines %v, want one", lines)
	}
}

// Control: a hidden rider's dismount is not told to the players either.
func TestMistyStepOfAHiddenRiderTellsThePlayersNothingOfIt(t *testing.T) {
	t.Parallel()
	c := mountedNPC(t)
	c.hide(t, "Mago")
	mageSteps(t, c, 7, 8)
	wantLeftTheMount(t, c, "Mago", [2]int32{7, 8}, [2]int32{12, 7})
	for _, u := range []*user{c.caio, c.ana, c.bia} {
		if lines := c.linesOfKind(t, u, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED); len(lines) != 0 {
			t.Errorf("a player reads the dismounted lines %v, want none", lines)
		}
	}
	if lines := c.linesOfKind(t, c.master, playv1.CombatLogKind_COMBAT_LOG_KIND_DISMOUNTED); len(lines) != 1 {
		t.Errorf("the master reads the dismounted lines %v, want one", lines)
	}
}

// Control: the mount takes the place in the turn that it takes after a plain
// dismount.
func TestMistyStepLeavesTheTurnOrderAsADismountDoes(t *testing.T) {
	t.Parallel()
	order := func(leave func(c *cave)) []string {
		c := newCaveWith(t, 5, []string{mistyStep})
		e := c.fight(t)
		c.mustMark(t, "Ogro", "controlled")
		c.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
		c.mustMove(t, c.master, "Pensantus", 12, 7)
		c.mustMove(t, c.master, "Ogro", 13, 7)
		c.passTo(t, e, "Pensantus")
		c.mustMount(t, c.ana, "Pensantus", "Ogro")
		// The mount of an earlier turn, so that this turn's dismount is free.
		c.execSQL(t, `UPDATE combatants SET mount_move_used = false`)
		leave(c)
		return labels(c.get(t, c.master))
	}
	dismounted := order(func(c *cave) {
		if _, err := c.dismountAs(t, c.ana, "Pensantus", 12, 7); err != nil {
			t.Fatalf("DismountCombatant() error = %v", err)
		}
	})
	stepped := order(func(c *cave) {
		if _, err := c.misty(t, c.ana, at(8, 7)); err != nil {
			t.Fatalf("CastSpell(Misty Step) error = %v", err)
		}
	})
	if !slices.Equal(stepped, dismounted) {
		t.Errorf("order after the teleport = %v, after a dismount %v", stepped, dismounted)
	}
}

// The teleport puts a rider that flies on the ground, and the undo gives back its own airborne.
func TestMistyStepPutsAFlyingRiderOnTheGround(t *testing.T) {
	t.Parallel()
	c := mountedMisty(t)
	c.givenSpeeds(t, "Pensantus", 30, 60)
	if _, err := c.misty(t, c.ana, at(7, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) from a mount error = %v", err)
	}
	if c.airOf(t, "Pensantus") {
		t.Error("Pensantus teleported into the air")
	}
	c.undoLast(t)
	if !c.riderRow(t, "Pensantus") { // read from the row: on the mount again, it reads as the mount
		t.Error("the undo did not give back Pensantus's own airborne")
	}
}
