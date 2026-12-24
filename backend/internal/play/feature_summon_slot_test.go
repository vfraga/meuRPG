package play

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A feature's summon whose entry has slot_min_level may be paid with a spell slot once its use is gone (#874): the use
// goes first, the circle changes nothing and the slot is no spell cast. The names are invented. These tests need the
// database (MEURPG_TEST_DATABASE_URL).

// newSlotSummoners is the party of newFeatureSummoners whose guardian also has slots: class level 1, cleric 3 and
// warlock 3, so 4 slots of level 1, 2 of level 2 and 2 pact slots of level 2 (proficiency +3: two wolves).
func newSlotSummoners(t *testing.T, slotMinLevel int32, castingTime ...*rulesv1.TableSpellCastingTime) *featureSummoners {
	t.Helper()
	class := featureSummonClass(append(castingTime, nil)[0])
	class.Levels[0].Features[0].Summon.SlotMinLevel = slotMinLevel
	return newFeatureSummonersOf(t, class, func(classKey string) *charactersv1.FullSheet {
		return &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 14, Charisma: 14},
			RaceKey:    "race:human",
			Classes: []*charactersv1.ClassLevel{
				{ClassKey: classKey, Level: 1}, {ClassKey: "class:cleric", Level: 3}, {ClassKey: "class:warlock", Level: 3},
			},
			PreparedSpellKeys: []string{healingWord},
		}
	})
}

func pactSlotOfLevel(level int32) *playv1.SpellSlot {
	return &playv1.SpellSlot{Level: level, Pact: true}
}

// pools is what the guardian has spent: uses of the feature, slots of level 1 and 2 and pact slots.
type pools struct{ uses, first, second, pact int32 }

// noUse is the guardian with both uses spent and every slot free.
var noUse = pools{uses: 2}

// setPools makes the sheet's spent counts exactly p.
func (f *featureSummoners) setPools(t *testing.T, p pools) {
	t.Helper()
	f.correct(t, f.gaia, func(r *playv1.AdjustCharacterVitalsRequest) {
		r.ResourcesUsed = []*playv1.ResourceUsed{{Key: featureUses, Used: p.uses}}
		r.SpellSlotsUsed = []*playv1.SpellSlotsUsed{{Level: 1, Used: p.first}, {Level: 2, Used: p.second}}
		r.PactSlotsUsed = &p.pact
	})
}

func (f *featureSummoners) poolsNow(t *testing.T) pools {
	t.Helper()
	v := f.vitals(t, f.gaia)
	p := pools{uses: usedOf(v, featureUses), pact: v.GetPactSlots().GetUsed()}
	for _, s := range v.GetSpellSlots() {
		switch s.GetLevel() {
		case 1:
			p.first = s.GetUsed()
		case 2:
			p.second = s.GetUsed()
		}
	}
	return p
}

func (f *featureSummoners) wantPools(t *testing.T, when string, want pools) {
	t.Helper()
	if got := f.poolsNow(t); got != want {
		t.Errorf("%s: spent = %+v, want %+v", when, got, want)
	}
}

// wantSilverWolves fails unless the guardian has exactly the two wolves a use brings: 8 hit points (slot() is 0).
func (f *featureSummoners) wantSilverWolves(t *testing.T, when string) {
	t.Helper()
	list := f.mustCreatures(t, f.ana, f.gaia)
	if len(list) != 2 {
		t.Fatalf("%s: creatures = %v, want two wolves", when, creatureNames(list))
	}
	for _, c := range list {
		if c.GetHitPointsMax() != 8 || !c.GetDependsOnConcentration() || c.GetSource() != charactersv1.CreatureSource_CREATURE_SOURCE_TABLE {
			t.Errorf("%s: creature = %v, want a table wolf of 8 hit points on a concentration", when, c)
		}
	}
}

// storedByTheSummon is everything a refused summon must leave alone: what is spent, the creatures and the events.
func (f *featureSummoners) storedByTheSummon(t *testing.T) string {
	t.Helper()
	var ids []string
	for _, c := range f.mustCreatures(t, f.ana, f.gaia) {
		ids = append(ids, c.GetId())
	}
	return fmt.Sprintf("%+v creatures=%v events=%d", f.poolsNow(t), ids, f.events(t))
}

// slotRoad is one road that casts the feature's summon.
type slotRoad struct {
	name string
	cast func(t *testing.T, opts *charactersv1.SummonSpellOptions, slot *playv1.SpellSlot, ritual bool) error
	// noUses is the refusal of this road when there is no use and no slot is named.
	noUses func(t *testing.T, err error)
}

// castOutFeature casts the feature's summon with CastSpellOutsideCombat.
func (f *featureSummoners) castOutFeature(t *testing.T, opts *charactersv1.SummonSpellOptions, slot *playv1.SpellSlot, edit ...func(*playv1.CastSpellOutsideCombatRequest)) (*playv1.CastSpellOutsideCombatResponse, error) {
	t.Helper()
	return f.castOut(t, f.ana, f.gaia, opts.GetSpellKey(), slot, false, nil, append([]func(*playv1.CastSpellOutsideCombatRequest){func(r *playv1.CastSpellOutsideCombatRequest) {
		r.GrantedBy = opts.GetGrantedBy()
		r.Summon = &playv1.SummonChoice{CreatureKeys: wolves(2)}
		r.Roll = nil
	}}, edit...)...)
}

// castInFight casts the feature's summon as the guardian's action.
func (f *featureSummoners) castInFight(t *testing.T, e *playv1.Encounter, opts *charactersv1.SummonSpellOptions, slot *playv1.SpellSlot) (*playv1.CastSpellResponse, error) {
	t.Helper()
	f.h.roller.queue(4, 16)
	return f.cast(t, f.ana, e, "Pensantus", opts.GetSpellKey(), slot, nil, func(r *playv1.CastSpellRequest) {
		r.GrantedBy = opts.GetGrantedBy()
		r.Roll = &playv1.CastSpellRequest_RollInApp{RollInApp: true}
		r.Summon = &playv1.SummonChoice{CreatureKeys: wolves(2)}
	})
}

func (f *featureSummoners) outsideRoads() []slotRoad {
	return []slotRoad{
		{
			name: "CastSummon",
			cast: func(t *testing.T, opts *charactersv1.SummonSpellOptions, slot *playv1.SpellSlot, ritual bool) error {
				t.Helper()
				_, err := f.castFeature(t, f.ana, opts, 2, func(r *playv1.CastSummonRequest) { r.Slot, r.Ritual = slot, ritual })
				return err
			},
			noUses: func(t *testing.T, err error) {
				t.Helper()
				wantBlockedBy(t, "CastSummon(no use, no slot)", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_USES)
			},
		},
		{
			name: "CastSpellOutsideCombat",
			cast: func(t *testing.T, opts *charactersv1.SummonSpellOptions, slot *playv1.SpellSlot, ritual bool) error {
				t.Helper()
				_, err := f.castOutFeature(t, opts, slot, func(r *playv1.CastSpellOutsideCombatRequest) { r.AsRitual = ritual })
				return err
			},
			noUses: func(t *testing.T, err error) {
				t.Helper()
				wantCastingBlocked(t, "CastSpellOutsideCombat(no use, no slot)", err, playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_NO_USES)
			},
		},
	}
}

func (f *featureSummoners) fightRoad(e *playv1.Encounter) slotRoad {
	return slotRoad{
		name: "CastSpell",
		cast: func(t *testing.T, opts *charactersv1.SummonSpellOptions, slot *playv1.SpellSlot, _ bool) error {
			t.Helper()
			_, err := f.castInFight(t, e, opts, slot)
			return err
		},
		noUses: func(t *testing.T, err error) {
			t.Helper()
			wantBlockedBy(t, "CastSpell(no use, no slot)", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_USES)
		},
	}
}

// slotRefusal is one refused payment and the answer it gets.
type slotRefusal struct {
	name   string
	pools  pools
	slot   *playv1.SpellSlot
	ritual bool // outside a combat only
	want   func(t *testing.T, road slotRoad, err error)
}

func wantSlotInvalid(t *testing.T, road slotRoad, err error) {
	t.Helper()
	wantCode(t, road.name, err, connect.CodeInvalidArgument)
}

// wantUseLeft is the refusal of a slot while a use is left: failed_precondition with no detail.
func wantUseLeft(t *testing.T, road slotRoad, err error) {
	t.Helper()
	wantCode(t, road.name, err, connect.CodeFailedPrecondition)
	var ce *connect.Error
	if errors.As(err, &ce) && len(ce.Details()) != 0 {
		t.Errorf("%s error = %v with %d details, want none", road.name, err, len(ce.Details()))
	}
}

func wantNoSlotOf(level int32) func(t *testing.T, road slotRoad, err error) {
	return func(t *testing.T, road slotRoad, err error) {
		t.Helper()
		b := wantBlockedBy(t, road.name, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_SLOT)
		if b.GetMinLevel() != level {
			t.Errorf("%s: NO_SLOT min_level = %d, want %d", road.name, b.GetMinLevel(), level)
		}
	}
}

// slotRefusals are the refused payments, by the entry's slot_min_level.
func slotRefusals() map[int32][]slotRefusal {
	noUses := func(t *testing.T, road slotRoad, err error) { t.Helper(); road.noUses(t, err) }
	return map[int32][]slotRefusal{
		0: {
			{name: "an entry no slot pays", pools: noUse, slot: slotOfLevel(1), want: wantSlotInvalid},
			{name: "an entry no slot pays, with a use left", slot: slotOfLevel(1), want: wantSlotInvalid},
		},
		2: {
			{name: "a use left", slot: slotOfLevel(2), want: wantUseLeft},
			{name: "a use left and a pact slot", pools: pools{uses: 1}, slot: pactSlotOfLevel(2), want: wantUseLeft},
			{name: "a slot below the lowest circle", pools: noUse, slot: slotOfLevel(1), want: wantSlotInvalid},
			{name: "no free slot of the circle", pools: pools{uses: 2, second: 2}, slot: slotOfLevel(2), want: wantNoSlotOf(2)},
			{name: "no free pact slot", pools: pools{uses: 2, pact: 2}, slot: pactSlotOfLevel(2), want: wantNoSlotOf(2)},
			{name: "no use and no slot named", pools: noUse, want: noUses},
			{name: "a ritual", pools: noUse, ritual: true, want: wantSlotInvalid},
		},
		3: {
			{name: "a pact slot below the lowest circle", pools: noUse, slot: pactSlotOfLevel(2), want: wantSlotInvalid},
		},
	}
}

// checkRefusal sets the sheet, makes the refused call and checks nothing stored changed.
func (f *featureSummoners) checkRefusal(t *testing.T, road slotRoad, opts *charactersv1.SummonSpellOptions, c slotRefusal) {
	t.Helper()
	f.setPools(t, c.pools)
	before := f.storedByTheSummon(t)
	c.want(t, road, road.cast(t, opts, c.slot, c.ritual))
	if after := f.storedByTheSummon(t); after != before {
		t.Errorf("%s (%s) changed what is stored:\nbefore %s\nafter  %s", road.name, c.name, before, after)
	}
}

func TestMR874_ARefusedSlotSummonOutsideACombatChangesNothing(t *testing.T) {
	t.Parallel()
	for minLevel, cases := range slotRefusals() {
		t.Run(fmt.Sprintf("slot_min_level %d", minLevel), func(t *testing.T) {
			t.Parallel()
			f := newSlotSummoners(t, minLevel)
			opts := f.featureOptions(t)
			for _, road := range f.outsideRoads() {
				for _, c := range cases {
					t.Run(road.name+" "+c.name, func(t *testing.T) { f.checkRefusal(t, road, opts, c) })
				}
			}
		})
	}
}

func TestMR874_ARefusedSlotSummonInACombatChangesNothing(t *testing.T) {
	t.Parallel()
	for minLevel, cases := range slotRefusals() {
		t.Run(fmt.Sprintf("slot_min_level %d", minLevel), func(t *testing.T) {
			t.Parallel()
			f := newSlotSummoners(t, minLevel)
			opts := f.featureOptions(t)
			road := f.fightRoad(f.featureFight(t))
			for _, c := range cases {
				if c.ritual {
					continue // CastSpell has no ritual
				}
				t.Run(c.name, func(t *testing.T) { f.checkRefusal(t, road, opts, c) })
			}
		})
	}
}

// Outside a combat a use goes first; with none left the slot pays, a normal one of any circle or a pact one, and the
// circle changes nothing. Each case has its own table, where the wolves of the use are there when the slot pays.
func TestMR874_ASlotPaysAFeatureSummonOnceTheUsesAreGone(t *testing.T) {
	t.Parallel()
	for i, road := range []string{"CastSummon", "CastSpellOutsideCombat"} { // the order of outsideRoads
		for _, c := range []struct {
			name string
			slot *playv1.SpellSlot
			want pools
		}{
			{"a slot of level 1", slotOfLevel(1), pools{uses: 2, first: 1}},
			{"a slot of level 2", slotOfLevel(2), pools{uses: 2, second: 1}},
			{"a pact slot", pactSlotOfLevel(2), pools{uses: 2, pact: 1}},
		} {
			t.Run(road+" with "+c.name, func(t *testing.T) {
				t.Parallel()
				f := newSlotSummoners(t, 1)
				opts := f.featureOptions(t)
				if _, err := f.castFeature(t, f.ana, opts, 2); err != nil {
					t.Fatalf("CastSummon(with a use) error = %v", err)
				}
				f.wantPools(t, "a cast with a use", pools{uses: 1})

				f.setPools(t, noUse)
				if err := f.outsideRoads()[i].cast(t, opts, c.slot, false); err != nil {
					t.Fatalf("%s(%s) error = %v", road, c.name, err)
				}
				f.wantPools(t, c.name, c.want)
				f.wantSilverWolves(t, c.name)
			})
		}
	}
}

// A higher circle allows no more creatures than a use does.
func TestMR874_AHigherCircleBringsNoMoreCreatures(t *testing.T) {
	t.Parallel()
	f := newSlotSummoners(t, 1)
	opts := f.featureOptions(t)
	f.setPools(t, noUse)
	_, err := f.castFeature(t, f.ana, opts, 3, func(r *playv1.CastSummonRequest) { r.Slot = slotOfLevel(2) })
	wantBlockedBy(t, "CastSummon(three wolves with a slot of level 2)", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_SUMMON_CHOICE_INVALID)
	f.wantPools(t, "the refused choice", noUse)
}

// A casting of a minute takes the slot where it takes the use, at its start, and the finish spends nothing more.
func TestMR874_ASlotPaidSummonOfAMinuteIsFinishedWithTheChoice(t *testing.T) {
	t.Parallel()
	f := newSlotSummoners(t, 1, &rulesv1.TableSpellCastingTime{Unit: rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_MINUTE, Amount: 1})
	opts := f.featureOptions(t)
	f.setPools(t, noUse)
	started, err := f.castOutFeature(t, opts, pactSlotOfLevel(2), func(r *playv1.CastSpellOutsideCombatRequest) { r.Summon = nil })
	if err != nil {
		t.Fatalf("CastSpellOutsideCombat(a minute, a slot) error = %v", err)
	}
	cast := started.GetCast()
	if cast.GetStatus() != playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING || cast.GetSlotLevel() != 2 {
		t.Fatalf("the start = %v, want a casting with a slot of level 2", cast)
	}
	f.wantPools(t, "the start", pools{uses: 2, pact: 1})

	done, err := f.finish(t, f.master, cast.GetId(), func(r *playv1.ConfirmCastTimePassedRequest) {
		r.Summon = &playv1.SummonChoice{CreatureKeys: wolves(2)}
	})
	if err != nil {
		t.Fatalf("ConfirmCastTimePassed() error = %v", err)
	}
	if len(done.GetCreatureIds()) != 2 {
		t.Errorf("the finish = %v, want two wolves", done)
	}
	f.wantPools(t, "the finish", pools{uses: 2, pact: 1})
	f.wantSilverWolves(t, "the finish")
}

// In a combat the creatures join at once, as when a use pays: in the order with their own roll, on the guardian's
// concentration and played by her player.
func TestMR874_ASlotPaysAFeatureSummonInACombat(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		slot *playv1.SpellSlot
		want pools
	}{
		{"a slot", slotOfLevel(2), pools{uses: 2, second: 1}},
		{"a pact slot", pactSlotOfLevel(2), pools{uses: 2, pact: 1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newSlotSummoners(t, 1)
			opts := f.featureOptions(t)
			f.setPools(t, noUse)
			e := f.featureFight(t)
			res, err := f.castInFight(t, e, opts, c.slot)
			if err != nil {
				t.Fatalf("CastSpell(%s) error = %v", c.name, err)
			}
			if len(res.GetSummonedCombatantIds()) != 2 {
				t.Fatalf("CastSpell(%s) = %v, want two combatants", c.name, res)
			}
			f.wantPools(t, c.name, c.want)
			f.wantSilverWolves(t, c.name)
			f.wantLoggedSlot(t, e, opts.GetSpellKey(), c.slot) // the log names the slot paid as it does a spell's
			e = f.get(t, f.ana)
			w := byLabel(t, e, "Lobo de Prata 1")
			if w.GetInitiative() != 6 || w.GetHitPointsMax() != 8 || !w.GetControlledByMe() || w.GetOwnerCharacterId() != f.gaia.GetId() {
				t.Errorf("wolf = %v, want initiative 6, 8 hit points, played by the guardian's player", w)
			}
			if got := byLabel(t, e, "Pensantus").GetConcentrationSpell(); got != opts.GetSpellKey() {
				t.Errorf("the guardian concentrates on %q, want the feature's summon", got)
			}
		})
	}
}

// The slot is no spell cast: the bonus action spell limit neither stops the summon nor counts it.
func TestMR874_ASlotPaidSummonIsOutsideTheBonusActionSpellLimit(t *testing.T) {
	t.Parallel()
	party := func(t *testing.T) (*featureSummoners, *charactersv1.SummonSpellOptions, *playv1.Encounter) {
		t.Helper()
		f := newSlotSummoners(t, 1)
		opts := f.featureOptions(t)
		f.setPools(t, noUse)
		e := f.featureFight(t)
		return f, opts, e
	}
	healSelf := func(t *testing.T, f *featureSummoners, e *playv1.Encounter) {
		t.Helper()
		if _, err := f.cast(t, f.ana, e, "Pensantus", healingWord, slotOfLevel(1), f.at(t, "Pensantus"), noCastRoll); err != nil {
			t.Fatalf("CastSpell(Healing Word) error = %v", err)
		}
	}
	summon := func(t *testing.T, f *featureSummoners, e *playv1.Encounter, opts *charactersv1.SummonSpellOptions) {
		t.Helper()
		if _, err := f.castInFight(t, e, opts, slotOfLevel(2)); err != nil {
			t.Fatalf("CastSpell(the summon with a slot) error = %v", err)
		}
	}
	t.Run("after a bonus action spell", func(t *testing.T) {
		t.Parallel()
		f, opts, e := party(t)
		healSelf(t, f, e)
		summon(t, f, e, opts)
		f.wantPools(t, "both", pools{uses: 2, first: 1, second: 1})
	})
	t.Run("before a bonus action spell", func(t *testing.T) {
		t.Parallel()
		f, opts, e := party(t)
		summon(t, f, e, opts)
		healSelf(t, f, e)
		f.wantPools(t, "both", pools{uses: 2, first: 1, second: 1})
	})
}

func TestMR874_ASlotPaidSummonOpensNoCounterspellWindow(t *testing.T) {
	t.Parallel()
	f := newSlotSummoners(t, 1)
	opts := f.featureOptions(t)
	f.setPools(t, noUse)
	e := f.mageFight(t)

	res, err := f.castInFight(t, e, opts, slotOfLevel(2))
	if err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	if len(res.GetSummonedCombatantIds()) != 2 {
		t.Fatalf("CastSpell() = %v, want the wolves at once", res)
	}
	f.wantPools(t, "the cast", pools{uses: 2, second: 1})
	if w := f.windowOf(t, f.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL); w != nil {
		t.Errorf("the master has a Counterspell window %v for a feature's summon", w)
	}
}

// The master's Desfazer gives the slot back to its own pool, leaves the uses as they were and takes the creatures
// away: the picture of the combat and the stored rows is the one from before the cast.
func TestMR874_TheUndoGivesTheSlotBackToItsOwnPool(t *testing.T) {
	t.Parallel()
	f := newSlotSummoners(t, 1)
	opts := f.featureOptions(t)
	f.setPools(t, noUse)
	e := f.featureFight(t)
	w := newUndoWatch(t, f.armed)

	for _, c := range []struct {
		name string
		slot *playv1.SpellSlot
	}{{"a slot", slotOfLevel(2)}, {"a pact slot", pactSlotOfLevel(2)}} {
		w.run(t, "a summon paid with "+c.name, nil, func() {
			if _, err := f.castInFight(t, e, opts, c.slot); err != nil {
				t.Fatalf("CastSpell(%s) error = %v", c.name, err)
			}
		})
		f.wantPools(t, "after the undo of "+c.name, noUse)
		if got := f.mustCreatures(t, f.ana, f.gaia); len(got) != 0 || len(creatureCombatants(f.get(t, f.ana))) != 0 {
			t.Errorf("after the undo of %s: creatures %v, want none", c.name, creatureNames(got))
		}
	}
}

// wantLoggedSlot fails unless the guardian's player reads that slot on the log entry of the cast of the spell.
func (f *featureSummoners) wantLoggedSlot(t *testing.T, e *playv1.Encounter, spellKey string, want *playv1.SpellSlot) {
	t.Helper()
	var got *playv1.SpellSlot
	for _, r := range f.log(t, f.ana, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKey() == spellKey && en.GetSpell() != nil {
				got = en.GetSpell().GetSlot()
			}
		}
	}
	if got.GetLevel() != want.GetLevel() || got.GetPact() != want.GetPact() {
		t.Errorf("the log's slot = %v, want %v", got, want)
	}
}

// lastPayload is the newest stored event of the kind.
func (f *featureSummoners) lastPayload(t *testing.T, kind string) actionEvent {
	t.Helper()
	var raw []byte
	if err := f.h.pool.QueryRow(t.Context(), `SELECT payload::TEXT FROM session_events WHERE kind = $1 ORDER BY seq DESC LIMIT 1`, kind).Scan(&raw); err != nil {
		t.Fatalf("read the %s event: %v", kind, err)
	}
	var ev actionEvent
	if err := json.Unmarshal(raw, &ev); err != nil {
		t.Fatalf("decode the %s event: %v", kind, err)
	}
	return ev
}

// The stored event keeps the slot paid and no use of the grant, outside a fight and in one.
func TestMR874_TheEventKeepsTheSlotPaid(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, kind string
		want       slotRef
		cast       func(t *testing.T, f *featureSummoners, opts *charactersv1.SummonSpellOptions) error
	}{
		{"outside a fight", eventCreatureSummoned, slotRef{Level: 2, Pact: true}, func(t *testing.T, f *featureSummoners, opts *charactersv1.SummonSpellOptions) error {
			t.Helper()
			_, err := f.castFeature(t, f.ana, opts, 2, func(r *playv1.CastSummonRequest) { r.Slot = pactSlotOfLevel(2) })
			return err
		}},
		{"in a fight", eventSpellCast, slotRef{Level: 2}, func(t *testing.T, f *featureSummoners, opts *charactersv1.SummonSpellOptions) error {
			t.Helper()
			_, err := f.castInFight(t, f.featureFight(t), opts, slotOfLevel(2))
			return err
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newSlotSummoners(t, 1)
			opts := f.featureOptions(t)
			f.setPools(t, noUse)
			if err := tt.cast(t, f, opts); err != nil {
				t.Fatalf("the cast: %v", err)
			}
			ev := f.lastPayload(t, tt.kind)
			if ev.Slot == nil || *ev.Slot != tt.want || ev.GrantUse != "" || ev.GrantCost != 0 {
				t.Errorf("%s event: slot %v, grant_use %q, grant_cost %d; want slot %+v and no use", tt.kind, ev.Slot, ev.GrantUse, ev.GrantCost, tt.want)
			}
		})
	}
}

// The options of "Conjurar" say the summon can be cast while a slot may pay it, so its row is on.
func TestMR874_TheCastingOptionsSayASlotMayPay(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		minimum int32
		spent   pools
		ready   bool
	}{
		{"a slot may pay", 1, noUse, true},
		{"every slot that may pay is spent", 2, pools{uses: 2, second: 2, pact: 2}, false},
		{"no slot pays this summon", 0, noUse, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newSlotSummoners(t, c.minimum)
			key := f.featureOptions(t).GetSpellKey()
			f.setPools(t, c.spent)
			res, err := f.ana.casting.GetCastOptions(t.Context(), connect.NewRequest(&playv1.GetCastOptionsRequest{CampaignId: f.campaignID, CharacterId: f.gaia.GetId()}))
			if err != nil {
				t.Fatalf("GetCastOptions() error = %v", err)
			}
			spells := res.Msg.GetSpells()
			i := slices.IndexFunc(spells, func(s *playv1.CastingSpell) bool { return s.GetSpell().GetKey() == key })
			if i < 0 || len(spells[i].GetGrants()) != 1 {
				t.Fatalf("GetCastOptions() = %v, want the feature's summon with its grant", spells)
			}
			g := spells[i].GetGrants()[0]
			if g.GetReady() != c.ready || g.GetUsesLeft() != 0 || (spells[i].GetReason() == nil) != c.ready {
				t.Errorf("grant ready = %v, uses left %d, reason %v; want ready %v with no use", g.GetReady(), g.GetUsesLeft(), spells[i].GetReason(), c.ready)
			}
		})
	}
}
