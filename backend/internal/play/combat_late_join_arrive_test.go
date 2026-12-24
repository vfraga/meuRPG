package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What a character that comes into a running fight brings, what may be done to it before it rolls, and who is
// refused (#1625, C12 to C14, C16, C18, C19).

// moveAs moves a combatant as u.
func (a *armed) moveAs(t *testing.T, u *user, label string, col, row int32) {
	t.Helper()
	if _, err := u.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: a.get(t, a.master).GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(), Col: col, Row: row,
	})); err != nil {
		t.Fatalf("MoveCombatant(%s to %d,%d) error = %v", label, col, row, err)
	}
}

// C12: before it rolls it is attacked, healed, moved by the master, may react and is not surprised.
func TestLateJoinBeforeItRollsItIsInTheFight(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18, "Pensantus": 3},
		reveal:  []string{"Goblin"},
		at:      map[string][2]int32{"Toren": {11, 3}, "Goblin": {4, 3}, "Pensantus": {10, 3}}, // the way west is free
	})
	a.mustJoinLate(t, e, a.bri)
	a.moveAs(t, a.master, "Brisa", 5, 3) // next to the goblin
	a.pass(t)
	a.pass(t)
	a.wantOnTurn(t, "the goblin's turn", 1, "Goblin")
	full := byLabel(t, a.get(t, a.master), "Brisa").GetHitPointsCurrent()
	hit := a.mustAttack(t, a.master, e, "Goblin", sword, "Brisa", d20(18))
	a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(3))
	if _, err := a.settle(t, a.master, e, hit.GetPendingDamage().GetId(), true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	hurt := byLabel(t, a.get(t, a.master), "Brisa").GetHitPointsCurrent()
	if hurt >= full {
		t.Errorf("Brisa's hit points after the hit = %d of %d", hurt, full)
	}
	a.hurt(t, a.bri, full)
	if got := byLabel(t, a.get(t, a.master), "Brisa").GetHitPointsCurrent(); got != full {
		t.Errorf("Brisa healed to %d, want %d", got, full)
	}
	a.moveAs(t, a.master, "Goblin", 2, 3) // out of her reach
	offers := a.get(t, a.master).GetOpportunityOffers()
	if !slices.ContainsFunc(offers, func(o *playv1.OpportunityOffer) bool { return o.GetReactorId() == a.id(t, "Brisa") }) {
		t.Errorf("offers = %v, want one for Brisa: she may react", offers)
	}
	var surprised int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM combat_surprised WHERE combatant_id = $1`, a.id(t, "Brisa")).Scan(&surprised); err != nil || surprised != 0 {
		t.Errorf("surprised rows = %d (%v), want none", surprised, err)
	}
}

// endsRound is the round in which the effect of the key on the label ends.
func (a *armed) endsRound(t *testing.T, label, key string) int32 {
	t.Helper()
	var round int32
	if err := a.h.pool.QueryRow(t.Context(), `SELECT ends_round FROM combatant_states WHERE kind = 'effect' AND combatant_id = $1 AND source_key = $2`,
		a.id(t, label), key).Scan(&round); err != nil {
		t.Fatalf("read the effect %s on %s: %v", key, label, err)
	}
	return round
}

// C14 and the effects: hit points, effects and concentration come along once, an effect counted in rounds counts from
// the current round, and they go back once when the fight ends.
func TestLateJoinHitPointsEffectsAndConcentrationComeAlongAndGoBack(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	a.mustCastOut(t, a.bia, a.bri, blessKey, slotOfLevel(1), false, []*charactersv1.Character{a.toren})
	a.rpcGive(t, longstriderKey, a.bri, rpcSeconds(18)) // three rounds
	a.hurt(t, a.bri, 9)
	e := a.lateParty(t)
	for range 6 {
		a.pass(t)
	}
	a.mustJoinLate(t, e, a.bri)
	brisa := byLabel(t, a.get(t, a.master), "Brisa")
	if brisa.GetHitPointsCurrent() != 9 || brisa.GetConcentrationSpell() != blessKey {
		t.Errorf("Brisa = %d hit points, concentrating on %q; want 9 and %s", brisa.GetHitPointsCurrent(), brisa.GetConcentrationSpell(), blessKey)
	}
	if got, want := a.endsRound(t, "Brisa", longstriderKey), a.get(t, a.master).GetRound()+3; got != want {
		t.Errorf("the effect ends in round %d, want %d: three rounds from the current one", got, want)
	}
	if n := a.effectRows(t, a.bri.GetId(), longstriderKey); n != 0 {
		t.Errorf("the effect is still on the character too: %d rows", n)
	}
	a.endEncounter(t, a.get(t, a.master))
	if n := a.effectRows(t, a.bri.GetId(), longstriderKey); n != 1 {
		t.Errorf("rows of the effect after the fight = %d, want 1", n)
	}
	if got := a.vitals(t, a.bri).GetHitPointsCurrent(); got != 9 {
		t.Errorf("Brisa's hit points after the fight = %d, want 9", got)
	}
}

func TestLateJoinTheFormAndACreatureComeAlong(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustAssume(t, a.bia, a.bri, "monster:wolf")
	a.give(t, a.bri, "monster:wolf", "Presa")
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	got := a.get(t, a.master)
	if form := byLabel(t, got, "Sálvia").GetWildShapeBeastKey(); form != "monster:wolf" {
		t.Errorf("Sálvia's form = %q, want the wolf", form)
	}
	presa := byLabel(t, got, "Presa")
	if presa.GetKind() != playv1.CombatantKind_COMBATANT_KIND_CREATURE || presa.Initiative != nil {
		t.Errorf("Presa = %v, want a creature with no initiative", presa)
	}
	a.passThrough(t, 1, "Pensantus", "Goblin", "Toren")
	if _, err := a.submitFor(t, a.bia, got, "Presa", 10); err != nil {
		t.Fatalf("SubmitInitiative(Presa) by its player error = %v", err)
	}
	a.endEncounter(t, a.get(t, a.master))
	if n := len(a.mustCreatures(t, a.bia, a.bri)); n != 1 {
		t.Errorf("Sálvia's creatures after the fight = %d, want 1", n)
	}
}

// wantScreenWaiting: the table screen says of these, and of nobody else, that they have no initiative yet.
func (a *armed) wantScreenWaiting(t *testing.T, when string, want ...string) {
	t.Helper()
	var got []string
	for _, c := range a.mustGetScreen(t).GetStage().GetCombat().GetOrder() {
		if c.GetAwaitsInitiative() {
			got = append(got, c.GetName())
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s the table screen waits for %v, want %v", when, got, want)
	}
}

// C14: the creatures come unrolled and their player rolls by group.
func TestLateJoinTheCreaturesComeUnrolledAndRollByGroup(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	a.mustCastSummon(t, a.ana, a.pens, animateDead, slotOfLevel(4), 0, []string{"monster:skeleton", "monster:skeleton", "monster:zombie"})
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18},
	})
	a.mustJoinLate(t, e, a.pens)
	got := a.get(t, a.master)
	for _, label := range []string{"Pensantus", "Nanquim", "Esqueleto 1", "Esqueleto 2", "Zumbi"} {
		if c := byLabel(t, got, label); c.Initiative != nil {
			t.Errorf("%s came with an initiative: %v", label, c)
		}
	}
	a.wantScreenWaiting(t, "before any roll", "Pensantus", "Nanquim", "Esqueleto 1", "Esqueleto 2", "Zumbi")
	a.pass(t)
	a.pass(t)
	a.wantOnTurn(t, "nobody unrolled gets a turn", 2, "Toren")
	if _, err := a.submitFor(t, a.ana, got, "Zumbi", 8); err != nil {
		t.Fatalf("SubmitInitiative(Zumbi) by its player error = %v", err)
	}
	a.wantScreenWaiting(t, "after the group's roll", "Pensantus", "Nanquim")
	got = a.get(t, a.master)
	for _, label := range []string{"Esqueleto 1", "Esqueleto 2"} {
		if byLabel(t, got, label).GetInitiative() != byLabel(t, got, "Zumbi").GetInitiative() {
			t.Errorf("%s did not take the group's roll", label)
		}
	}
	if byLabel(t, got, "Nanquim").Initiative != nil || byLabel(t, got, "Pensantus").Initiative != nil {
		t.Error("the familiar or the owner took the group's roll")
	}
	if len(got.GetCombatants()) != 7 {
		t.Errorf("combatants = %v, want each creature once", labels(got))
	}
}

// C13: a character at 0 hit points comes in; its death save is due on its first turn.
func TestLateJoinACharacterAt0HitPointsOwesItsSaveOnItsFirstTurn(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.hurt(t, a.bri, 0)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	if got := byLabel(t, a.get(t, a.master), "Brisa"); got.GetHitPointsCurrent() != 0 || got.GetDeathSaveDue() {
		t.Errorf("Brisa on arrival = %v, want 0 hit points and no save due yet", got)
	}
	a.lateRoll(t, a.bia, "Brisa", 10) // 13, after Toren
	a.pass(t)
	a.wantOnTurn(t, "her first turn", 1, "Brisa")
	if !byLabel(t, a.get(t, a.bia), "Brisa").GetDeathSaveDue() {
		t.Error("no death save due on her first turn")
	}
	_, err := a.endTurnRaw(t, a.bia, e, false)
	wantBlockedBy(t, "EndTurn with the save due", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DEATH_SAVE_DUE)
}

// C18, C19: who cannot come in, with the setup's reasons. These refusals hold before the fix too.
func TestLateJoinRefusals(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	other := a.h.newCampaign(a.master, "Outra mesa", a.bia)
	stranger := a.bia.createCharacter(t, other, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Estranha")
	e := a.lateParty(t)
	want := len(e.GetCombatants())
	for name, tc := range map[string]struct {
		set    string
		who    *charactersv1.Character
		code   connect.Code
		reason playv1.EncounterBlockedReason
	}{
		"already in the fight": {"", a.toren, connect.CodeFailedPrecondition, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CHARACTER_ALREADY_IN_FIGHT},
		"another campaign":     {"", stranger, connect.CodeNotFound, 0},
		"dead":                 {"status = 'dead', died_at = now()", a.bri, connect.CodeNotFound, 0},
		"waiting for approval": {"status = 'pending'", a.bri, connect.CodeNotFound, 0},
		"reserved":             {"reserved = true, player_user_id = NULL", a.bri, connect.CodeFailedPrecondition, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CHARACTER_RESERVED},
	} {
		// One after the other: they share the character.
		if tc.set != "" {
			a.execSQL(t, `UPDATE characters SET `+tc.set+` WHERE id = $1`, tc.who.GetId())
		}
		_, err := a.joinLate(t, e, tc.who)
		wantCode(t, "AddCombatants, "+name, err, tc.code)
		if tc.reason != 0 {
			wantEncounterBlocked(t, err, tc.reason)
		}
		if tc.set != "" {
			a.execSQL(t, `UPDATE characters SET status = 'active', died_at = NULL, reserved = false, player_user_id = $2 WHERE id = $1`, tc.who.GetId(), a.bia.id)
		}
	}
	if got := a.get(t, a.master).GetCombatants(); len(got) != want {
		t.Errorf("combatants = %d after the refusals, want %d", len(got), want)
	}
}

// C16: a damage that waits stays as it was and is still rolled.
func TestLateJoinAWaitingDamageStaysAndIsRolled(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	hit := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(18))
	a.mustJoinLate(t, e, a.bri)
	a.wantOnTurn(t, "after the join", 1, "Toren")
	a.mustDamage(t, a.caio, e, hit.GetPendingDamage().GetId(), typedDamage(5))
}

// C16: an opportunity offer stays as it was and is still answered.
func TestLateJoinAnOfferStaysAndIsAnswered(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.moveAs(t, a.caio, "Toren", 1, 3)
	before := a.get(t, a.master).GetOpportunityOffers()
	if len(before) != 1 {
		t.Fatalf("offers = %v, want the goblin's", before)
	}
	a.mustJoinLate(t, e, a.bri)
	after := a.get(t, a.master).GetOpportunityOffers()
	if len(after) != 1 || after[0].GetId() != before[0].GetId() || after[0].GetReactorId() != before[0].GetReactorId() {
		t.Fatalf("offers after the join = %v, want %v", after, before)
	}
	a.skipOffers(t)
}

// A rider that comes in gives its controlled mount its initiative when it rolls, and the two take one turn.
func TestLateJoinARiderThatComesInGivesItsMountItsRoll(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.give(t, a.bri, "monster:warhorse", "Trovão")
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	if _, err := a.master.combat.SetCombatantMount(t.Context(), connect.NewRequest(&playv1.SetCombatantMountRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Trovão"), IdempotencyKey: newKey(), Kind: "controlled",
	})); err != nil {
		t.Fatalf("SetCombatantMount() error = %v", err)
	}
	a.execSQL(t, `UPDATE combatants SET mounted_on_id = $1 WHERE id = $2`, a.id(t, "Trovão"), a.id(t, "Brisa"))
	a.passThrough(t, 1, "Pensantus", "Goblin", "Toren")
	got := a.lateRoll(t, a.bia, "Brisa", 10)
	if byLabel(t, got, "Trovão").GetInitiative() != byLabel(t, got, "Brisa").GetInitiative() {
		t.Errorf("the mount's initiative = %d, want the rider's %d", byLabel(t, got, "Trovão").GetInitiative(), byLabel(t, got, "Brisa").GetInitiative())
	}
	a.pass(t)
	a.wantOnTurn(t, "the pair's turn", 2, "Brisa,Trovão")
}
