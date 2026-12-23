package play

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The rider of a creature's attack belongs to the stat block, not to who controls the creature (SRD 5.1:
// a wolf's bite asks a Strength save against DC 11 or knocks prone). It is the same for a creature a druid
// conjures, for a druid in Wild Shape as that beast, and for a monster of the master's. The DC stays the
// master's (RN-20). These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	wolfCreature = "monster:wolf"
	banditLabel  = "Bandido"
	staffKey     = "equipment:quarterstaff"
)

// wantedRider is the offer a test expects and what applying it does.
type wantedRider struct {
	action    string
	saveDC    int32
	escapeDC  int32
	condition string
}

var (
	wolfRider = wantedRider{action: "monster:wolf#bite", saveDC: 11, condition: "condition:prone"}
	crocRider = wantedRider{action: "monster:crocodile#bite", escapeDC: 12, condition: "condition:grappled"}
)

// land has the master roll the typed damage of a hit and apply it when the roll left it waiting.
func (a *armed) land(t *testing.T, e *playv1.Encounter, pendingID string) {
	t.Helper()
	res := a.mustDamage(t, a.master, e, pendingID, typedDamage(5))
	if res.GetPendingDamage().GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		return
	}
	if _, err := a.settle(t, a.master, e, pendingID, true); err != nil {
		t.Fatalf("apply the damage: %v", err)
	}
}

// hitFor attacks as u with a d20 of 19 and gives the pending damage of the hit.
func (a *armed) hitFor(t *testing.T, u *user, e *playv1.Encounter, attacker, key, target string) *playv1.PendingDamage {
	t.Helper()
	res := a.mustAttack(t, u, e, attacker, key, target, d20(19))
	wantHit(t, key, res, hit)
	return res.GetPendingDamage()
}

// wantCreatureOffer checks the master reads exactly one creature rider, the one expected.
func (a *armed) wantCreatureOffer(t *testing.T, attacker, target string, want wantedRider) *playv1.HitRiderOffer {
	t.Helper()
	offers := ridersOfKind(a.get(t, a.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE)
	if len(offers) != 1 {
		t.Fatalf("creature offers = %v, want one (%s)", offers, want.action)
	}
	o := offers[0]
	if o.GetAttackerId() != a.id(t, attacker) || o.GetTargetId() != a.id(t, target) || o.GetActionKey() != want.action {
		t.Fatalf("offer = %v, want %s from %s on %s", o, want.action, attacker, target)
	}
	if o.GetSaveDc() != want.saveDC || o.GetEscapeDc() != want.escapeDC || o.GetConditionKey() != want.condition {
		t.Fatalf("offer = %v, want save DC %d, escape DC %d, %s", o, want.saveDC, want.escapeDC, want.condition)
	}
	return o
}

// applyOffer applies the offer with the target's save rolling a 1, and checks what the master reads.
func (a *armed) applyOffer(t *testing.T, e *playv1.Encounter, o *playv1.HitRiderOffer, target string, want wantedRider) {
	t.Helper()
	a.h.roller.queue(1)
	after, err := a.useRider(t, a.master, e, o.GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY)
	if err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
	if !hasCondition(after, t, target, want.condition) {
		t.Errorf("%s's conditions = %v, want %s", target, byLabel(t, after, target).GetConditions(), want.condition)
	}
	line := a.lastRiderLine(t)
	result := playv1.HitRiderLogResult_HIT_RIDER_LOG_RESULT_APPLIED
	if want.saveDC != 0 {
		result = playv1.HitRiderLogResult_HIT_RIDER_LOG_RESULT_FAILED
	}
	if line.GetResult() != result || line.GetDc() != want.saveDC || line.GetEscapeDc() != want.escapeDC {
		t.Errorf("the master's line = %v, want %v with DC %d and escape DC %d", line, result, want.saveDC, want.escapeDC)
	}
}

// wantNoDC checks a player's offers and log line hold no number of the stat block.
func (a *armed) wantNoDC(t *testing.T, who *user) {
	t.Helper()
	if got := ridersOfKind(a.get(t, who), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE); len(got) != 0 {
		t.Errorf("a player reads the creature offers %v, want none", got)
	}
	if line := a.lastRiderLineOf(t, who); line.GetDc() != 0 || line.GetEscapeDc() != 0 {
		t.Errorf("a player's line = %v, want no save DC and no escape DC", line)
	}
}

// toTurnOf ends turns, as the master, until the combatant may act (its turn or its group's).
func (a *armed) toTurnOf(t *testing.T, e *playv1.Encounter, label string) *playv1.Encounter {
	t.Helper()
	for range 12 {
		cur := a.get(t, a.master)
		id := a.id(t, label)
		if cur.GetCurrentCombatantId() == id || slices.Contains(cur.GetTurnGroupIds(), id) {
			return cur
		}
		a.mustEndTurn(t, a.master, e)
	}
	t.Fatalf("%s never came on turn", label)
	return nil
}

// banditFight starts a combat of the plan in SETUP, adds one bandit and begins it.
func (a *armed) banditFight(t *testing.T, p plan) *playv1.Encounter {
	t.Helper()
	p.setup = true
	p.npcs = []*playv1.Participant{{CharacterId: a.goblin.GetId()}}
	p.npcRolls = []int{2}
	p.reveal = []string{"Goblin"}
	at := p.at
	p.at = nil
	e := a.start(t, p)
	a.h.roller.queue(1)
	a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Hidden = bandit, 1, new(bool)
	})
	for label, sq := range at {
		a.put(t, label, sq[0], sq[1])
	}
	return a.begin(t, a.get(t, a.master))
}

// conjured is a combat where Sálvia has conjured two of the beast, on the turn of the first; the answer is
// its label.
func conjured(t *testing.T, beast string) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a := newSummoners(t)
	e := a.banditFight(t, plan{players: map[string]int32{"Pensantus": 20, "Sálvia": 15, "Toren": 12}, theatre: true})
	e = a.toSalvia(t, e)
	res := a.mustCast(t, a.bia, e, "Sálvia", conjureAnimals, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: 12}
		r.Summon = &playv1.SummonChoice{Option: 1, CreatureKeys: []string{beast, beast}}
	})
	ids := res.GetSummonedCombatantIds()
	if len(ids) != 2 {
		t.Fatalf("summoned = %v, want two", ids)
	}
	label := byLabelID(t, a.get(t, a.master), ids[0])
	e = a.toTurnOf(t, e, label)
	return a, e, label
}

// A conjured creature's hit offers its attack's rider to the master once the damage lands.
func TestOwnedCreatureRider_AConjuredCreaturesHitOffersIt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		beast string
		want  wantedRider
	}{"wolf bite": {wolfCreature, wolfRider}, "crocodile bite": {"monster:crocodile", crocRider}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, beast := conjured(t, tc.beast)
			a.land(t, e, a.hitFor(t, a.master, e, beast, tc.want.action, banditLabel).GetId())
			o := a.wantCreatureOffer(t, beast, banditLabel, tc.want)
			if got := a.get(t, a.bia).GetHitRiders(); len(got) != 0 {
				t.Errorf("the druid's player reads the offers %v, want none", got)
			}
			a.applyOffer(t, e, o, banditLabel, tc.want)
			a.wantNoDC(t, a.bia)
		})
	}
}

// Guard: a monster of the master's offers its rider on a character, and no player reads a DC.
func TestOwnedCreatureRider_AMonstersHitOnACharacterStillOffersIt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		key  string
		want wantedRider
	}{
		"wolf": {wolfCreature, wolfRider},
		"crab": {"monster:giant-crab", wantedRider{action: "monster:giant-crab#claw", escapeDC: 11, condition: "condition:grappled"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, beast := creatureFight(t, true, tc.key, false)
			a.land(t, e, a.hitFor(t, a.master, e, beast, "basic:0", "Toren").GetId())
			o := a.wantCreatureOffer(t, beast, "Toren", tc.want)
			a.applyOffer(t, e, o, "Toren", tc.want)
			a.wantNoDC(t, a.caio)
		})
	}
}

// Guard: a hit on a creature of the attacker's own side asks nothing.
func TestOwnedCreatureRider_NoneOnItsOwnSide(t *testing.T) {
	t.Parallel()
	t.Run("a conjured wolf bites Toren", func(t *testing.T) {
		t.Parallel()
		a, e, wolf := conjured(t, wolfCreature)
		a.land(t, e, a.hitFor(t, a.master, e, wolf, wolfRider.action, "Toren").GetId())
		a.wantNoCreatureOffer(t)
	})
	t.Run("a monster wolf bites the Goblin", func(t *testing.T) {
		t.Parallel()
		a, e, wolf := creatureFight(t, true, wolfCreature, false)
		a.land(t, e, a.hitFor(t, a.master, e, wolf, "basic:0", "Goblin").GetId())
		a.wantNoCreatureOffer(t)
	})
}

func (a *armed) wantNoCreatureOffer(t *testing.T) {
	t.Helper()
	if got := ridersOfKind(a.get(t, a.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE); len(got) != 0 {
		t.Errorf("creature offers = %v, want none", got)
	}
}

// druidParty is a party whose Sálvia is a druid of the level, with a quarterstaff.
func druidParty(t *testing.T, level int32) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt})
		a.bri = a.bia.caster(t, a.campaignID, "Sálvia", "class:druid", "race:half-elf", level,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{staffKey}, nil, nil,
			[]string{conjureAnimals})
	})
}

// shapedFight is a fight against a bandit, Sálvia first, already in the beast's form ("" for her own).
func shapedFight(t *testing.T, level int32, beast string, theatre bool, at map[string][2]int32) (*armed, *playv1.Encounter) {
	t.Helper()
	a := druidParty(t, level)
	if beast != "" {
		a.mustAssume(t, a.bia, a.druid(), beast)
	}
	e := a.banditFight(t, plan{players: map[string]int32{"Sálvia": 20, "Toren": 10, "Pensantus": 5}, theatre: theatre, at: at})
	return a, e
}

// druid is Sálvia in the parties of these tests.
func (a *armed) druid() *charactersv1.Character { return a.bri }

// The druid's Wild Shape bite offers the wolf's rider, and leaving the form, before or after the damage
// lands, does not take away what the hit already did.
func TestOwnedCreatureRider_AWildShapeHitOffersIt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ leaveBeforeDamage, leaveAfterOffer bool }{
		"stays a wolf":                     {},
		"leaves while the offer waits":     {leaveAfterOffer: true},
		"leaves before the damage landing": {leaveBeforeDamage: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := shapedFight(t, 5, wolfCreature, true, nil)
			pd := a.hitFor(t, a.bia, e, "Sálvia", wolfRider.action, banditLabel)
			if tc.leaveBeforeDamage {
				a.mustLeave(t, a.bia, a.druid())
			}
			a.land(t, e, pd.GetId())
			o := a.wantCreatureOffer(t, "Sálvia", banditLabel, wolfRider)
			if tc.leaveAfterOffer {
				a.mustLeave(t, a.bia, a.druid())
			}
			a.applyOffer(t, e, o, banditLabel, wolfRider)
		})
	}
}

// Guard: in her own shape a weapon hit has no creature rider.
func TestOwnedCreatureRider_NoneInHerOwnShape(t *testing.T) {
	t.Parallel()
	a, e := shapedFight(t, 5, "", true, nil)
	a.land(t, e, a.hitFor(t, a.bia, e, "Sálvia", staffKey, banditLabel).GetId())
	a.wantNoCreatureOffer(t)
}

// A form's attack with two kinds of damage rolls both (SRD 5.1, the giant toad's bite: 1d10+2 piercing
// and 1d10 poison).
func TestOwnedCreatureRider_AWildShapeAttackHasEveryDamagePart(t *testing.T) {
	t.Parallel()
	a, e := shapedFight(t, 8, "monster:giant-toad", true, nil)
	pd := a.hitFor(t, a.bia, e, "Sálvia", "monster:giant-toad#bite", banditLabel)
	var types []string
	for _, p := range pd.GetParts() {
		types = append(types, p.GetDamageTypeKey())
	}
	slices.Sort(types)
	if want := []string{"damage-type:piercing", "damage-type:poison"}; !slices.Equal(types, want) {
		t.Fatalf("part types = %v, want %v", types, want)
	}
}

// The extra damage a creature's rider opens is the creature's: its player rolls it like the rest of its damage, and reads
// no DC with it (RN-20).
func TestOwnedCreatureRider_TheOwnerRollsTheDamageItOpens(t *testing.T) {
	t.Parallel()
	a, e, snake := conjured(t, "monster:giant-poisonous-snake")
	bite := a.hitFor(t, a.bia, e, snake, "monster:giant-poisonous-snake#bite", banditLabel).GetId()
	if a.mustDamage(t, a.bia, e, bite, typedDamage(2)).GetPendingDamage().GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		if _, err := a.settle(t, a.master, e, bite, true); err != nil {
			t.Fatalf("apply the bite: %v", err)
		}
	}
	o := a.wantCreatureOffer(t, snake, banditLabel, wantedRider{action: "monster:giant-poisonous-snake#bite", saveDC: 11})
	a.h.roller.queue(1) // the bandit fails
	if _, err := a.useRider(t, a.master, e, o.GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
	a.wantNoDC(t, a.bia)
	opened := a.mustOptions(t, a.bia, a.get(t, a.bia), snake).GetPendingDamages()
	if len(opened) != 1 || opened[0].GetDamageTypeKey() != "damage-type:poison" || opened[0].GetHalf() {
		t.Fatalf("the damage the owner reads = %v, want the whole poison", opened)
	}
	a.mustDamage(t, a.bia, e, opened[0].GetId(), typedDamage(5))
}

// The extra damage a form's rider opens is still the druid's to roll after it leaves the form, under the action's
// Portuguese name: her own options no longer hold the snake's attack.
func TestOwnedCreatureRider_TheDruidOutOfTheFormReadsTheActionsName(t *testing.T) {
	t.Parallel()
	const bite = "monster:poisonous-snake#bite"
	a, e := shapedFight(t, 5, "monster:poisonous-snake", true, nil)
	pd := a.hitFor(t, a.bia, e, "Sálvia", bite, banditLabel).GetId() // the bite's 1 has no die to type
	res := a.mustDamage(t, a.master, e, pd, inAppDamage)
	if res.GetPendingDamage().GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		if _, err := a.settle(t, a.master, e, pd, true); err != nil {
			t.Fatalf("apply the bite: %v", err)
		}
	}
	o := a.wantCreatureOffer(t, "Sálvia", banditLabel, wantedRider{action: bite, saveDC: 10})
	a.h.roller.queue(1) // the bandit fails
	if _, err := a.useRider(t, a.master, e, o.GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
	a.mustLeave(t, a.bia, a.druid())
	opened := a.mustOptions(t, a.bia, a.get(t, a.bia), "Sálvia").GetPendingDamages()
	if len(opened) != 1 || opened[0].GetAttackKey() != bite || opened[0].GetActionNamePt() != "Mordida" {
		t.Fatalf("the damage the druid reads = %v, want the bite's poison, named", opened)
	}
	a.mustDamage(t, a.bia, e, opened[0].GetId(), typedDamage(5))
}
