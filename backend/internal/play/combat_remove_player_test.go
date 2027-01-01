package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master takes a player's character out of a running fight (#1662, RN-22).

// removeAs is RemoveCombatant of the label, as u.
func (a *armed) removeAs(t *testing.T, u *user, e *playv1.Encounter, label string) (*playv1.Encounter, error) {
	t.Helper()
	res, err := u.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(),
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetEncounter(), nil
}

func (a *armed) mustRemove(t *testing.T, e *playv1.Encounter, label string) *playv1.Encounter {
	t.Helper()
	out, err := a.removeAs(t, a.master, e, label)
	if err != nil {
		t.Fatalf("RemoveCombatant(%s) error = %v", label, err)
	}
	return out
}

// leftLines are the labels of the log's lines, as u, that say somebody left.
func (a *armed) leftLines(t *testing.T, u *user, e *playv1.Encounter) []string {
	t.Helper()
	var out []string
	for _, r := range a.log(t, u, e).GetRounds() {
		for _, entry := range r.GetEntries() {
			if entry.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_COMBATANT_LEFT {
				out = append(out, entry.GetActorLabel())
			}
		}
	}
	return out
}

func TestRemovePlayerTheEffectGoesToTheCharacterOnceWithItsTime(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, "spell:bless", []string{"Pensantus"}, a.rounds(t, 10, "Toren"))
	e = a.turnOf(t, "Toren") // round 2: 9 rounds are left
	e = a.mustRemove(t, e, "Pensantus")
	if n := a.effectRows(t, a.pens.GetId(), "spell:bless"); n != 1 {
		t.Errorf("rows of the effect on the character = %d, want 1", n)
	}
	var seconds int32
	if err := a.h.pool.QueryRow(t.Context(), `SELECT seconds_left FROM character_effects WHERE character_id = $1`, a.pens.GetId()).Scan(&seconds); err != nil || seconds != 54 {
		t.Errorf("seconds left = %d (%v), want 54", seconds, err)
	}
	if slices.Contains(labels(e), "Pensantus") {
		t.Errorf("combatants = %v, want Pensantus gone", labels(e))
	}
	a.wantOnTurn(t, "the order goes on", 2, "Toren")
	a.passThrough(t, 2, "Brisa", "Goblin", "Toren")
}

func TestRemovePlayerOnTurnPassesItAndEverybodyReadsTheLine(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.closeFight(t)
	if _, err := a.adjustHP(t, e, "Goblin", damageHP(1)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	for who, u := range map[string]*user{"its player": a.caio, "another player": a.ana} {
		if _, err := a.removeAs(t, u, e, "Toren"); connect.CodeOf(err) != connect.CodePermissionDenied {
			t.Errorf("RemoveCombatant by %s = %v, want permission_denied", who, err)
		}
	}
	e = a.mustRemove(t, e, "Toren")
	a.wantOnTurn(t, "the turn passed", 1, "Pensantus")
	for who, u := range map[string]*user{"the master": a.master, "its player": a.caio, "another player": a.ana} {
		if got := a.leftLines(t, u, e); !slices.Equal(got, []string{"Toren"}) {
			t.Errorf("%s reads %v, want one line of Toren", who, got)
		}
	}
	var removal string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT id FROM session_events WHERE encounter_id = $1 AND kind = 'combatant_removed'`, e.GetId()).Scan(&removal); err != nil {
		t.Fatalf("read the removal's event: %v", err)
	}
	if id := a.log(t, a.master, e).GetUndoableEventId(); id != removal {
		t.Errorf("undoable after the removal = %q, want the removal %q", id, removal)
	}
	// It comes back by the late entry.
	e = a.mustJoinLate(t, e, a.toren)
	if !slices.Contains(labels(e), "Toren") {
		t.Errorf("combatants = %v, want Toren back", labels(e))
	}
}

func TestRemovePlayerInASharedTurnEndsOnlyItsPart(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{1},
		players:  map[string]int32{"Toren": 14, "Pensantus": 14, "Brisa": 2},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {10, 3}, "Brisa": {8, 8}},
	})
	if got := group(e); got != "Toren,Pensantus" && got != "Pensantus,Toren" {
		t.Fatalf("group = %q, want Toren and Pensantus together", got)
	}
	a.mustRemove(t, e, "Toren")
	a.wantOnTurn(t, "only its part ended", 1, "Pensantus")
}

func TestRemovePlayerRefusesWhileADamageNamesIt(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.closeFight(t)
	a.h.roller.queue(15)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", inAppRoll)
	_, err := a.removeAs(t, a.master, e, "Toren")
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_PENDING_DAMAGE)
}

func TestRemovePlayerAtZeroHitPointsMayLeave(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.closeFight(t)
	a.correct(t, a.pens, hpIs(0))
	if e = a.mustRemove(t, e, "Pensantus"); slices.Contains(labels(e), "Pensantus") {
		t.Errorf("combatants = %v, want Pensantus gone", labels(e))
	}
}

func TestRemovePlayerItsCreaturesLeaveAndItsRiderStands(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	e := a.familiarFight(t, map[string]int32{"Toren": 18, "Pensantus": 10, "Sálvia": 1, "Nanquim": 2})
	// Pensantus rides its own owl, and the Goblin rides Pensantus.
	a.execSQL(t, `UPDATE combatants SET mount_kind = 'independent', mounted_on_id = $1 WHERE id = $2`, a.id(t, "Nanquim"), a.id(t, "Pensantus"))
	a.execSQL(t, `UPDATE combatants SET mount_kind = 'independent', mounted_on_id = $1 WHERE id = $2`, a.id(t, "Pensantus"), a.id(t, "Goblin"))
	e = a.mustRemove(t, e, "Pensantus")
	if got := labels(e); slices.Contains(got, "Pensantus") || slices.Contains(got, "Nanquim") {
		t.Errorf("combatants = %v, want Pensantus and its owl gone", got)
	}
	if on := a.mountedOn(t, "Goblin"); on != nil {
		t.Errorf("the Goblin still rides %v, want it on the ground", *on)
	}
	if n := len(a.mustCreatures(t, a.ana, a.pens)); n != 1 {
		t.Errorf("creatures of the character = %d, want the owl kept", n)
	}
}

func TestRemovePlayerTheMastersMountStaysAndGetsItsPlace(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.ridden(t)
	e := c.mustRemove(t, c.get(t, c.master), "Toren")
	if got := labels(e); slices.Contains(got, "Toren") || !slices.Contains(got, "Ogro") {
		t.Errorf("combatants = %v, want the Ogro alone to stay", got)
	}
	if prior := c.joinRowOf(t, "Ogro").Prior; prior != "" {
		t.Errorf("the Ogro still keeps the initiative it had (%s), want its own again", prior)
	}
}

func TestRemovePlayerClosesItsQuestionAndGivesTheInspirationBack(t *testing.T) {
	t.Parallel()
	f := newFavorFight(t)
	id := f.askedSave(t, true)
	f.mustRemove(t, f.e, "Toren")
	if f.holdExists(t, id) || !f.favorHolds(t) {
		t.Errorf("after the removal: hold %v, Inspiration %v; want no hold and the Inspiration back", f.holdExists(t, id), f.favorHolds(t))
	}
	if n := f.countOf(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`); n != 0 {
		t.Errorf("open windows = %d, want none", n)
	}
}

// familiarFight starts a fight of the summoners (the familiar cast before) with the d20 of each player and creature.
func (a *armed) familiarFight(t *testing.T, d20s map[string]int32) *playv1.Encounter {
	t.Helper()
	return a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1}, players: d20s, reveal: []string{"Goblin"},
		at: map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {10, 3}, "Sálvia": {6, 6}, "Nanquim": {5, 3}},
	})
}

func TestRemovePlayerWhatItPutOnOthersStaysWithItsTime(t *testing.T) {
	t.Parallel()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.catalogEffect(t, e, "spell:longstrider", "Toren", "Pensantus")
	e = a.mustRemove(t, e, "Pensantus")
	if cardOf(t, byLabel(t, e, "Toren"), "spell:longstrider") == nil {
		t.Fatal("Toren lost what Pensantus put on him")
	}
	a.endCombat(t, e)
	var seconds int32
	if err := a.h.pool.QueryRow(t.Context(), `SELECT seconds_left FROM character_effects WHERE character_id = $1 AND source_key = 'spell:longstrider'`,
		a.toren.GetId()).Scan(&seconds); err != nil || seconds != 3600 {
		t.Errorf("seconds left = %d (%v), want the hour", seconds, err)
	}
}

func TestRemovePlayerAnEndCountedOnItsTurnIsCountedOnTheAffected(t *testing.T) {
	t.Parallel()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, "spell:longstrider", []string{"Toren"}, a.rounds(t, 2, "Pensantus"))
	a.mustRemove(t, e, "Pensantus")
	e = a.turnOf(t, "Toren")
	if e.GetRound() != 2 || cardOf(t, byLabel(t, e, "Toren"), "spell:longstrider") == nil {
		t.Fatalf("round %d, Toren's effects %v; want the effect in round 2", e.GetRound(), byLabel(t, e, "Toren").GetEffects())
	}
	e = a.turnOf(t, "Toren")
	if e.GetRound() != 3 || cardOf(t, byLabel(t, e, "Toren"), "spell:longstrider") != nil {
		t.Errorf("round %d, Toren's effects %v; want the effect ended in round 3", e.GetRound(), byLabel(t, e, "Toren").GetEffects())
	}
}

func TestRemovePlayerAMonstersPoisonThatLastsGoesWithIt(t *testing.T) {
	t.Parallel()
	a, e := stingToren(t)
	a.mustRemove(t, e, "Toren")
	a.keptEffect(t, poisonedKey, "Envenenado")
}

func TestRemovePlayerAMonstersConcentrationEndsOnIt(t *testing.T) {
	t.Parallel()
	a := newBlessParty(t)
	e := a.goblinFight(t)
	a.heldByHand(t, e, "spell:hold-person", "Toren", "Duende")
	a.mustRemove(t, e, "Toren")
	a.wantRowsHeld(t, "as it leaves", a.toren.GetId(), "spell:hold-person", 0)
}

func TestRemovePlayerRefusesWhileADamageNamesItsCreature(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	e := a.familiarFight(t, map[string]int32{"Toren": 18, "Pensantus": 10, "Sálvia": 5, "Nanquim": 2})
	e = a.passTo(t, e, "Goblin")
	a.mustAttack(t, a.master, e, "Goblin", sword, "Nanquim", d20(19))
	_, err := a.removeAs(t, a.master, e, "Pensantus")
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_PENDING_DAMAGE)
}

func TestRemovePlayerWithItsCreatureOnTurnTellsTheTurnChanged(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	e := a.familiarFight(t, map[string]int32{"Toren": 20, "Nanquim": 15, "Pensantus": 13, "Sálvia": 8})
	e = a.passTo(t, e, "Nanquim")
	a.mustAddEffect(t, e, "spell:longstrider", []string{"Toren"}, a.rounds(t, 1, "Pensantus"))
	a.execSQL(t, `UPDATE combatant_states SET ends_round = 1 WHERE ends_combatant_id = $1`, a.id(t, "Pensantus")) // the start of its turn would end it
	stream := a.master.watch(t, a.campaignID)
	stream.ready(t)
	a.mustRemove(t, e, "Pensantus")
	a.wantOnTurn(t, "the creature left with its owner", 1, "Sálvia")
	if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), "spell:longstrider") == nil {
		t.Error("the leaver started a turn it does not have")
	}
	for ev := stream.nextChange(t); ev.GetTurnChanged() == nil; {
		ev = stream.nextChange(t) // the combat's and the log's hints come too
	}
}

func TestRemovePlayerItsEarlierLinesKeepItsName(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.closeFight(t)
	a.h.roller.queue(1) // a natural 1 misses: no damage is left open
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", inAppRoll)
	e = a.mustRemove(t, e, "Toren")
	for who, u := range map[string]*user{"the master": a.master, "its player": a.caio, "another player": a.ana} {
		var lines []*playv1.CombatLogEntry
		for _, r := range a.log(t, u, e).GetRounds() {
			lines = append(lines, r.GetEntries()...)
		}
		i := slices.IndexFunc(lines, func(l *playv1.CombatLogEntry) bool { return l.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK })
		if i < 0 || lines[i].GetActorLabel() != "Toren" || lines[i].GetKeyNamePt() == "" || lines[i].GetHidden() {
			t.Errorf("%s reads the attack line %v of %v, want it with Toren and the weapon", who, i, lines)
		}
	}
}
