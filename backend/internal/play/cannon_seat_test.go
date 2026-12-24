package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The seat of a creature that acts with its owner's bonus action: it has no number of its own and sits right after its owner.

// TestCannonSummonedBeforeTheFightIsNeverAskedForANumber is the commonest road of an evening: the creature was made
// before the fight and comes in with its owner at the start.
func TestCannonSummonedBeforeTheFightIsNeverAskedForANumber(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	p := f.cannonPlan(false)
	p.setup, p.players = true, map[string]int32{cannonOwner: 20, "Sálvia": 15}
	e := f.start(t, p)

	cannon := f.cannonOf(t, f.master)
	wantNoNumber(t, cannon)
	f.wantMissingInitiative(t, e, "Toren")
	for who, u := range map[string]*user{"master": f.master, "owner": f.ana} {
		_, err := u.combat.SubmitInitiative(t.Context(), connect.NewRequest(&playv1.SubmitInitiativeRequest{
			CampaignId: f.campaignID, EncounterId: e.GetId(), CombatantId: cannon.GetId(), IdempotencyKey: newKey(),
			Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: 10},
		}))
		wantCode(t, "SubmitInitiative on the cannon by the "+who, err, connect.CodeInvalidArgument)
	}
	wantNoNumber(t, f.cannonOf(t, f.master))

	f.submitFaceKeepingTheD20(t, e, "Toren", 12)
	f.wantSeats(t, "before the combat begins", cannonOwner, "Canhão", "Sálvia", "Toren", "Goblin")
	f.wantSeatedOnOwner(t)
	begun := f.begin(t, e)
	if current(begun) != cannonOwner || group(begun) != cannonOwner {
		t.Errorf("the combat began with current %q, group %q; want %s alone", current(begun), group(begun), cannonOwner)
	}
	if got := f.turnStateOf(t, cannon.GetId()); got != turnCommanded {
		t.Errorf("the cannon's turn state on its owner's first turn = %q, want %q", got, turnCommanded)
	}
}

// wantMissingInitiative fails unless BeginCombat is refused naming exactly the labels given.
func (a *armed) wantMissingInitiative(t *testing.T, e *playv1.Encounter, names ...string) {
	t.Helper()
	_, err := a.master.combat.BeginCombat(t.Context(), connect.NewRequest(&playv1.BeginCombatRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()}))
	blocked := wantBlockedBy(t, "BeginCombat", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_INITIATIVE_MISSING)
	var want []string
	for _, n := range names {
		want = append(want, a.id(t, n))
	}
	if !slices.Equal(blocked.GetCombatantIds(), want) {
		t.Errorf("missing initiative = %v, want %v (%v)", blocked.GetCombatantIds(), want, names)
	}
}

func TestCannonMadeInItsOwnersTurnActsAtOnce(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	e := f.start(t, f.cannonPlan(false))
	f.summonInFight(t, e)

	cannon := f.cannonOf(t, f.master)
	f.wantSeats(t, "after the summon", cannonOwner, "Canhão", "Sálvia", "Toren", "Goblin")
	f.wantSeatedOnOwner(t)
	if got := f.turnStateOf(t, cannon.GetId()); got != turnCommanded {
		t.Errorf("turn state = %q, want %q: it acts on the turn it is made", got, turnCommanded)
	}
	now := f.get(t, f.master)
	if current(now) != cannonOwner || group(now) != cannonOwner {
		t.Errorf("after the summon: current %q, group %q; want %s alone", current(now), group(now), cannonOwner)
	}
}

// A new roll of the owner's initiative and a tie the master orders move the creature with its owner.
func TestCannonMovesWithItsOwnersSeat(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	p := f.cannonPlan(false)
	p.setup = true
	e := f.start(t, p)
	f.wantSeats(t, "the first roll", cannonOwner, "Canhão", "Sálvia", "Toren", "Goblin")

	f.submitFaceKeepingTheD20(t, e, cannonOwner, 3) // 5: after Toren (14), before the goblin (2)
	f.wantSeats(t, "a new roll of the owner", "Sálvia", "Toren", cannonOwner, "Canhão", "Goblin")
	f.wantSeatedOnOwner(t)
}

func TestCannonTiesNobodyAndFollowsTheOrderedTie(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		order []string
		want  []string
	}{
		"the owner first": {[]string{cannonOwner, "Toren"}, []string{cannonOwner, "Canhão", "Toren", "Sálvia", "Goblin"}},
		"the owner last":  {[]string{"Toren", cannonOwner}, []string{"Toren", cannonOwner, "Canhão", "Sálvia", "Goblin"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newCannoneers(t)
			f.summonBefore(t)
			p := f.cannonPlan(false)
			p.setup, p.players = true, map[string]int32{cannonOwner: 15, "Toren": 15, "Sálvia": 10}
			e := f.start(t, p)
			for label, tied := range map[string]bool{cannonOwner: true, "Toren": true, "Canhão": false, "Sálvia": false} {
				if got := byLabel(t, f.get(t, f.master), label).GetTieUnresolved(); got != tied {
					t.Errorf("%s: tie_unresolved = %v, want %v", label, got, tied)
				}
			}
			f.orderTie(t, e, tc.order...)
			f.wantSeats(t, name, tc.want...)
			f.wantSeatedOnOwner(t)
		})
	}
}

// orderTie has the master order the tied combatants named.
func (a *armed) orderTie(t *testing.T, e *playv1.Encounter, names ...string) {
	t.Helper()
	var ids []string
	for _, n := range names {
		ids = append(ids, a.id(t, n))
	}
	if _, err := a.master.combat.SetInitiativeOrder(t.Context(), connect.NewRequest(&playv1.SetInitiativeOrderRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), CombatantIds: ids,
	})); err != nil {
		t.Fatalf("SetInitiativeOrder(%v) error = %v", names, err)
	}
}

// Two creatures of one owner sit after it, in the order they joined.
func TestTwoCannonsSitAfterTheirOwnerInTheOrderTheyJoined(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	first, second := f.summonBefore(t), f.summonBefore(t)
	f.start(t, f.cannonPlan(false))

	e := f.get(t, f.master)
	var seats []string
	names := map[string]string{first: "cannon 1", second: "cannon 2"}
	for _, c := range e.GetCombatants() {
		if n, ok := names[c.GetCreatureId()]; ok {
			seats = append(seats, n)
			wantNoNumber(t, c)
			if got := f.turnStateOf(t, c.GetId()); got != turnCommanded {
				t.Errorf("%s: turn state = %q, want %q", n, got, turnCommanded)
			}
			continue
		}
		seats = append(seats, c.GetLabel())
	}
	if want := []string{cannonOwner, "cannon 1", "cannon 2", "Sálvia", "Toren", "Goblin"}; !slices.Equal(seats, want) {
		t.Errorf("order = %v, want %v", seats, want)
	}
	if current(e) != cannonOwner || group(e) != cannonOwner {
		t.Errorf("current %q, group %q; want %s alone", current(e), group(e), cannonOwner)
	}
}

// The owner rides a controlled mount: owner, creature, mount.
func TestCannonSitsBetweenItsOwnerAndItsControlledMount(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	p := f.cannonPlan(false)
	p.setup = true
	e := f.start(t, p)
	f.h.roller.queue(3)
	f.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = "monster:warhorse", 1, "Cavalo", new(false)
	})
	f.begin(t, e)
	c := &cave{armed: f.armed}
	c.mustMark(t, "Cavalo", "controlled")
	c.side(t, "Cavalo", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.mustMove(t, f.master, "Cavalo", 11, 3)
	c.mustMount(t, f.ana, cannonOwner, "Cavalo")

	f.wantSeats(t, "mounted", cannonOwner, "Canhão", "Cavalo", "Sálvia", "Toren", "Goblin")
	f.wantSeatedOnOwner(t)
	now := f.get(t, f.master)
	if got := group(now); got != cannonOwner+",Cavalo" {
		t.Errorf("group on turn = %q, want %s,Cavalo: the cannon is not a member", got, cannonOwner)
	}
}
