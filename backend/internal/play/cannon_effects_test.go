package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What starts, ends or counts on a turn of the creature does so with its owner's turn (#874), and it has no reaction.

const (
	effectUntilStart = "spell:bless"
	effectUntilEnd   = "spell:bane"
	effectTwoRounds  = "spell:shield-of-faith"
)

// giveCannonEffects puts on the cannon one effect that ends at the start of its turn, one that ends at the end, and one of
// two rounds.
func (f *cannoneers) giveCannonEffects(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	anchored := func(kind playv1.EffectDurationKind) func(*playv1.AddLastingEffectRequest) {
		return func(r *playv1.AddLastingEffectRequest) {
			r.Duration = &playv1.EffectDurationChoice{Kind: kind, AnchorCombatantId: f.id(t, "Canhão")}
		}
	}
	f.mustAddEffect(t, e, effectUntilStart, []string{"Canhão"}, anchored(playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_START_OF_TURN_OF))
	f.mustAddEffect(t, e, effectUntilEnd, []string{"Canhão"}, anchored(playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_END_OF_TURN_OF))
	f.mustAddEffect(t, e, effectTwoRounds, []string{"Canhão"}, f.rounds(t, 2, "Canhão"))
}

// wantEffects fails unless the cannon has exactly the effects of want, keyed to the rounds left (-1: any).
func (f *cannoneers) wantEffects(t *testing.T, when string, want map[string]int32) {
	t.Helper()
	got := map[string]int32{}
	for _, ef := range f.cannonOf(t, f.master).GetEffects() {
		got[ef.GetSourceKey()] = -1
		if want[ef.GetSourceKey()] >= 0 {
			got[ef.GetSourceKey()] = ef.GetRoundsLeft()
		}
	}
	for k, n := range want {
		if v, ok := got[k]; !ok || v != n {
			t.Errorf("%s: effects = %v, want %v", when, got, want)
			return
		}
	}
	if len(got) != len(want) {
		t.Errorf("%s: effects = %v, want %v", when, got, want)
	}
}

func TestCannonEffectsStartEndAndCountWithItsOwnersTurn(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	f.turnOf(t, "Toren")
	f.giveCannonEffects(t, f.get(t, f.master))
	all := map[string]int32{effectUntilStart: -1, effectUntilEnd: -1, effectTwoRounds: 2}
	f.turnOf(t, "Goblin")
	f.wantEffects(t, "on the goblin's turn", all)
	f.turnOf(t, cannonOwner)
	f.wantEffects(t, "at the start of the owner's turn", map[string]int32{effectUntilEnd: -1, effectTwoRounds: 1})
	f.turnOf(t, "Sálvia")
	f.wantEffects(t, "after the owner's turn", map[string]int32{effectTwoRounds: 1})
	f.turnOf(t, cannonOwner)
	f.wantEffects(t, "a round later", map[string]int32{})
}

// The areas: Grease (at the end of the turn) and Moonbeam (at its start) catch the cannon with its owner's turn, once a round.
func TestCannonInAnAreaIsCaughtWithItsOwnersTurn(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	f.turnOf(t, "Sálvia")
	f.putCannon(t, 15, 8)
	c := &cave{armed: f.armed}
	c.mustCastArea(t, f.bia, "Sálvia", greaseKey, slotOfLevel(1), at(15, 8), nil)
	f.turnOf(t, "Toren")
	c.mustCastArea(t, f.caio, "Toren", moonbeamKey, slotOfLevel(2), at(15, 8), nil)
	starts := func() int { return c.areaLines(t, "Canhão", moonbeamKey, "zone_start") }
	ends := func() int { return c.areaLines(t, "Canhão", greaseKey, "zone_end") }
	baseStart, baseEnd := starts(), ends()

	f.turnOf(t, "Goblin")
	if starts() != baseStart || ends() != baseEnd {
		t.Errorf("on others' turns: %d starts, %d ends; want %d, %d", starts(), ends(), baseStart, baseEnd)
	}
	f.turnOf(t, cannonOwner)
	if starts() != baseStart+1 || ends() != baseEnd {
		t.Errorf("at the owner's start: %d starts, %d ends; want %d, %d", starts(), ends(), baseStart+1, baseEnd)
	}
	f.turnOf(t, "Sálvia")
	if starts() != baseStart+1 || ends() != baseEnd+1 {
		t.Errorf("at the owner's end: %d starts, %d ends; want %d, %d", starts(), ends(), baseStart+1, baseEnd+1)
	}
}

// areaLines counts the master's lines of a spell's area with the reason, that name the target.
func (c *cave) areaLines(t *testing.T, target, spell, reason string) int {
	t.Helper()
	n := 0
	for _, en := range c.zoneLines(t, c.master, spell) {
		if en.GetEffect().GetReason() == reason && slices.Contains(en.GetEffect().GetTargetLabels(), target) {
			n++
		}
	}
	return n
}

// economyOf is what the master reads of the cannon's economy.
func (f *cannoneers) economyOf(t *testing.T) [4]bool {
	t.Helper()
	c := f.cannonOf(t, f.master)
	return [4]bool{c.GetActionUsed(), c.GetBonusActionUsed(), c.GetReactionUsed(), c.GetMovementUsedDft() != 0}
}

func TestCannonEconomyIsResetOnceWithItsOwnersTurn(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	id := f.cannonOf(t, f.master).GetId()
	spend := func() {
		f.execSQL(t, `UPDATE combatants SET action_used = true, bonus_action_used = true, reaction_used = true, movement_used_dft = 50 WHERE id = $1`, id)
	}
	used, fresh := [4]bool{true, true, true, true}, [4]bool{}
	spend()
	for _, who := range []string{"Sálvia", "Toren", "Goblin"} {
		f.turnOf(t, who)
		if got := f.economyOf(t); got != used {
			t.Errorf("on %s's turn: economy used = %v, want %v", who, got, used)
		}
	}
	f.turnOf(t, cannonOwner)
	if got := f.economyOf(t); got != fresh {
		t.Errorf("at the owner's turn: economy used = %v, want %v", got, fresh)
	}
	spend()
	f.turnOf(t, "Sálvia")
	if got := f.economyOf(t); got != used {
		t.Errorf("after the owner's turn ended: economy used = %v, want %v", got, used)
	}
}

// killOwner takes the owner to 0 with three failures and has the master confirm the death.
func (f *cannoneers) killOwner(t *testing.T) {
	t.Helper()
	f.correct(t, f.gaia, hpIs(0))
	f.execSQL(t, `UPDATE combatants SET death_failures = 3 WHERE id = $1`, f.id(t, cannonOwner))
	if _, err := f.master.combat.ConfirmDeath(t.Context(), connect.NewRequest(&playv1.ConfirmDeathRequest{
		CampaignId: f.campaignID, EncounterId: f.get(t, f.master).GetId(), CombatantId: f.id(t, cannonOwner), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ConfirmDeath(owner) error = %v", err)
	}
}

// A dead owner: the creature keeps its place, the turn never stops there, and its start and end effects still run once a
// round when the order passes. A player's combatant cannot be removed from a running combat, so death is the only way out.
func TestCannonOfADeadOwnerKeepsItsPlaceAndItsClocks(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	f.turnOf(t, "Toren")
	f.giveCannonEffects(t, f.get(t, f.master))
	f.killOwner(t)
	f.wantSeats(t, "with the owner dead", cannonOwner, "Canhão", "Sálvia", "Toren", "Goblin")
	cannon := f.cannonOf(t, f.master).GetId()

	seen := make([]string, 0, 3)
	for range 3 {
		e := f.mustEndTurn(t, f.master, f.get(t, f.master))
		seen = append(seen, current(e))
	}
	if want := []string{"Goblin", "Sálvia", "Toren"}; !slices.Equal(seen, want) {
		t.Errorf("turns = %v, want %v", seen, want)
	}
	f.wantEffects(t, "after the order passed the owner's place once", map[string]int32{effectTwoRounds: 1})
	if got := f.turnStateOf(t, cannon); got != turnIdle {
		t.Errorf("the cannon's turn state = %q, want %q: the turn never stops there", got, turnIdle)
	}
	f.turnOf(t, "Sálvia")
	f.wantEffects(t, "after the order passed it twice", map[string]int32{})
}

// A creature of a player who cannot react: no offer to it, with and without a map.
func TestCannonIsOfferedNoReaction(t *testing.T) {
	t.Parallel()
	for name, theatre := range map[string]bool{"on a map": false, "without a map": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newCannoneers(t)
			f.summonBefore(t)
			e := f.start(t, f.cannonPlan(theatre))
			if !theatre {
				f.putCannon(t, 4, 4)
			}
			_, err := f.offer(t, f.master, e, "Goblin", "Canhão")
			wantCode(t, "OfferOpportunity to the cannon", err, connect.CodeFailedPrecondition)
			if got := f.get(t, f.master).GetOpportunityOffers(); len(got) != 0 {
				t.Errorf("offers = %v, want none", got)
			}
		})
	}
}

// The goblin walks out of the reach of the cannon and of Toren: only Toren is offered.
func TestCannonIsNotOfferedAnAttackByAWalk(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	f.putCannon(t, 4, 4)
	f.turnOf(t, "Goblin")
	c := &cave{armed: f.armed}
	c.moveOffering(t, "Goblin", 4, 1)
	var reactors []string
	for _, o := range f.get(t, f.master).GetOpportunityOffers() {
		reactors = append(reactors, o.GetReactorLabel())
	}
	if !slices.Equal(reactors, []string{"Toren"}) {
		t.Errorf("offered reactors = %v, want Toren alone", reactors)
	}
}
