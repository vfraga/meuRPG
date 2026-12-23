package play

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A creature hit by Chill Touch regains no hit points until the start of the caster's next turn (#967). The caster
// here is an NPC, first in the order, so every healer acts before its next turn. These tests need the database.

const (
	chillTouch    = "spell:chill-touch"
	flatHealSpell = "spell:heal"
	noHealTag     = "Não recupera PV até o início do próximo turno de quem conjurou"
	necromante    = "Necromante"
)

// chillParty is Toren (fighter 5), Pensantus (wizard 5, Vampiric Touch) and Brisa (Life cleric 11).
func chillParty(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil,
			[]string{fireBolt}, []string{vampiricTouch}, []string{vampiricTouch})
		sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, RaceKey: "race:human",
			Classes:    []*charactersv1.ClassLevel{classLevel("class:cleric", 11, "subclass:life")},
			WeaponKeys: []string{maceKey}, CantripKeys: []string{sacredFlame}, PreparedSpellKeys: []string{cureWounds, aidSpell, flatHealSpell},
		}}}
		res, err := a.bia.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
			CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Brisa", Sheet: sheet,
		}))
		if err != nil {
			t.Fatalf("CreateCharacter(Brisa) error = %v", err)
		}
		a.bri = res.Msg.GetCharacter()
	})
}

// chillFight starts a theatre fight of the fixture's three heroes against a goblin and an NPC wizard who knows
// Chill Touch and plays first. The characters named in out leave it before it begins.
func (a *armed) chillFight(t *testing.T, out ...string) *playv1.Encounter {
	t.Helper()
	return a.chillFightAt(t, 20, nil, out...)
}

// chillFightAt is chillFight with the NPC wizard's d20 for initiative and the d20 of the creatures that join the
// characters.
func (a *armed) chillFightAt(t *testing.T, casterFace int, creatures map[string]int32, out ...string) *playv1.Encounter {
	t.Helper()
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 10}, RaceKey: "race:human",
		Classes: []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 5}}, CantripKeys: []string{chillTouch},
	}}}
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_BOSS, Name: necromante, Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(%s) error = %v", necromante, err)
	}
	players := map[string]int32{a.toren.GetName(): 15, a.pens.GetName(): 12, a.bri.GetName(): 10}
	maps.Copy(players, creatures)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: res.Msg.GetCharacter().GetId()}, {CharacterId: a.goblin.GetId()}},
		npcRolls: []int{casterFace, 1},
		players:  players,
		reveal:   []string{necromante, "Goblin"},
		theatre:  true,
		setup:    true,
	})
	for _, label := range out {
		if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(),
		})); err != nil {
			t.Fatalf("RemoveCombatant(%s) error = %v", label, err)
		}
	}
	return a.begin(t, e)
}

// chill hits the target with Chill Touch on the NPC's turn, drops the damage and wants the effect on the target.
func (a *armed) chill(t *testing.T, e *playv1.Encounter, target string) {
	t.Helper()
	res := a.mustAttack(t, a.master, e, necromante, chillTouch, target, d20(19))
	if id := res.GetPendingDamage().GetId(); id != "" {
		if _, err := a.settle(t, a.master, e, id, false); err != nil {
			t.Fatalf("DiscardPendingDamage() error = %v", err)
		}
	}
	a.wantEffects(t, e, "after Chill Touch", target, chillTouch, 1)
	for _, ef := range a.effectsOf(t, e, target, chillTouch) {
		if !slices.Contains(ef.GetTagsPt(), noHealTag) {
			t.Errorf("the effect's tags = %v, want %q", ef.GetTagsPt(), noHealTag)
		}
	}
}

func (a *armed) heroNamed(t *testing.T, name string) *charactersv1.Character {
	t.Helper()
	for _, c := range []*charactersv1.Character{a.toren, a.pens, a.bri} {
		if c.GetName() == name {
			return c
		}
	}
	t.Fatalf("no hero named %s", name)
	return nil
}

// castAndLand casts and rolls in the app whatever damage or heal the cast leaves to roll. It returns the answers the
// caster read.
func (a *armed) castAndLand(t *testing.T, u *user, e *playv1.Encounter, caster, spell string, slot int32, target string, roll func(*playv1.CastSpellRequest), faces ...int) []proto.Message {
	t.Helper()
	res := a.mustCast(t, u, e, caster, spell, slotOfLevel(slot), a.at(t, target), roll)
	answers := []proto.Message{res}
	for _, p := range res.GetCast().GetPendingDamages() {
		if p.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
			a.h.roller.queue(faces...)
			answers = append(answers, a.mustDamage(t, u, e, p.GetId(), inAppDamage))
		}
	}
	return answers
}

// healRoad is one way of getting hit points back: who is hit and hurt, who plays the healing, the healing itself and
// what shows that the use, slot or potion was spent.
type healRoad struct {
	a             *armed
	target, actor string
	heal          func(t *testing.T, e *playv1.Encounter)
	spent         func(t *testing.T, e *playv1.Encounter) bool
}

func (a *armed) slotSpent(c *charactersv1.Character, level int32) func(*testing.T, *playv1.Encounter) bool {
	return func(t *testing.T, _ *playv1.Encounter) bool {
		t.Helper()
		return usedSlots(a.vitals(t, c), level) == 1
	}
}

func (a *armed) resourceSpent(name, key string) func(*testing.T, *playv1.Encounter) bool {
	return func(t *testing.T, _ *playv1.Encounter) bool {
		t.Helper()
		used, _ := resourceUsed(a.vitals(t, a.heroNamed(t, name)), key)
		return used == 1
	}
}

func cureWoundsRoad(t *testing.T) healRoad {
	t.Helper()
	a := chillParty(t)
	return healRoad{a: a, target: "Toren", actor: "Brisa", spent: a.slotSpent(a.bri, 1), heal: func(t *testing.T, e *playv1.Encounter) {
		t.Helper()
		a.castAndLand(t, a.bia, e, "Brisa", cureWounds, 1, "Toren", noCastRoll, 4)
	}}
}

func fixedHealRoad(t *testing.T) healRoad {
	t.Helper()
	a := chillParty(t)
	return healRoad{a: a, target: "Toren", actor: "Brisa", spent: a.slotSpent(a.bri, 6), heal: func(t *testing.T, e *playv1.Encounter) {
		t.Helper()
		a.castAndLand(t, a.bia, e, "Brisa", flatHealSpell, 6, "Toren", noCastRoll)
	}}
}

func vampiricTouchRoad(t *testing.T) healRoad {
	t.Helper()
	a := chillParty(t)
	return healRoad{a: a, target: "Pensantus", actor: "Pensantus", spent: a.slotSpent(a.pens, 3), heal: func(t *testing.T, e *playv1.Encounter) {
		t.Helper()
		a.castAndLand(t, a.ana, e, "Pensantus", vampiricTouch, 3, "Goblin", spellAttackHits, 3, 3, 3)
	}}
}

func preserveLifeRoad(t *testing.T) healRoad {
	t.Helper()
	a := chillParty(t)
	return healRoad{a: a, target: "Toren", actor: "Brisa", spent: a.resourceSpent("Brisa", "channel_divinity"), heal: func(t *testing.T, e *playv1.Encounter) {
		t.Helper()
		if _, err := a.takeActionRaw(t, a.bia, e, "Brisa", preserveLife, preserve(t, a, map[string]int32{"Toren": 10})); err != nil {
			t.Fatalf("TakeAction(Preserve Life) error = %v", err)
		}
	}}
}

func secondWindRoad(t *testing.T) healRoad {
	t.Helper()
	a := chillParty(t)
	return healRoad{a: a, target: "Toren", actor: "Toren", spent: a.resourceSpent("Toren", "second_wind"), heal: func(t *testing.T, e *playv1.Encounter) {
		t.Helper()
		a.h.roller.queue(6)
		if _, err := a.feature(t, a.caio, e, "Toren", secondWindKey, takeInApp); err != nil {
			t.Fatalf("TakeAction(Second Wind) error = %v", err)
		}
	}}
}

func potionRoad(t *testing.T) healRoad {
	t.Helper()
	a := chillParty(t)
	a.toren = a.withItems(t, a.toren, potionCommon)
	s := &stocked{a}
	return healRoad{
		a: a, target: "Toren", actor: "Toren",
		heal: func(t *testing.T, _ *playv1.Encounter) {
			t.Helper()
			a.h.roller.queue(3, 4)
			s.mustUse(t, a.caio, a.toren, potionCommon)
		},
		spent: func(t *testing.T, _ *playv1.Encounter) bool {
			t.Helper()
			return !s.holds(t, a.toren, potionCommon)
		},
	}
}

func layOnHandsRoad(t *testing.T) healRoad {
	t.Helper()
	a := newResourceTable(t)
	return healRoad{
		a: a, target: "Nael", actor: "Tavo",
		heal: func(t *testing.T, e *playv1.Encounter) {
			t.Helper()
			if _, err := a.layOnHands(t, a.caio, e, "Tavo", "Nael", healAmount(6)); err != nil {
				t.Fatalf("UseLayOnHands() error = %v", err)
			}
		},
		spent: func(t *testing.T, _ *playv1.Encounter) bool {
			t.Helper()
			left, _ := poolOf(a.vitalsOfCharacter(t, a.toren), "lay_on_hands")
			return left == 19
		},
	}
}

func wholenessRoad(t *testing.T) healRoad {
	t.Helper()
	a := wholenessParty(t, openHand(6))
	return healRoad{a: a, target: "Toren", actor: "Toren", spent: a.resourceSpent("Toren", "wholeness_of_body"), heal: func(t *testing.T, e *playv1.Encounter) {
		t.Helper()
		if _, err := a.feature(t, a.caio, e, "Toren", wholenessKey, noTakeRoll); err != nil {
			t.Fatalf("TakeAction(wholeness of body) error = %v", err)
		}
	}}
}

// featureHealRoad also gives temporary hit points, which are not healing and pass.
func featureHealRoad(t *testing.T) healRoad {
	t.Helper()
	m := newFeatureTable(t)
	return healRoad{
		a: m.armed, target: "Toren", actor: "Pensantus",
		heal: func(t *testing.T, e *playv1.Encounter) {
			t.Helper()
			m.h.roller.queue(4)
			if _, err := m.use(t, m.ana, e, "Pensantus", "Brado", m.aim(t, "Toren")); err != nil {
				t.Fatalf("UseFeature() error = %v", err)
			}
			if got := m.vitals(t, m.toren).GetHitPointsTemporary(); got != 2 {
				t.Errorf("Toren has %d temporary hit points, want 2: they are not healing", got)
			}
		},
		spent: func(t *testing.T, e *playv1.Encounter) bool {
			t.Helper()
			return m.row(t, m.ana, e, "Pensantus", "Brado").GetUseLeft() == 1
		},
	}
}

func tableActionRoad(t *testing.T) healRoad {
	t.Helper()
	const name = "Fôlego da Mesa"
	a := fxTable(t, fxTrait(name, fxPool(poolKey, "4", "long_rest"),
		&rulesv1.TableEffect{Type: "grant_action", Economy: "action", Resource: poolKey, Cost: "1", Heal: "1d6", TextPt: "Cura de teste."}))
	return healRoad{a: a, target: "Ragna", actor: "Ragna", spent: a.resourceSpent("Ragna", poolKey), heal: func(t *testing.T, e *playv1.Encounter) {
		t.Helper()
		a.h.roller.queue(4)
		if _, err := fxUse(t, a, e, fxActionKey(t, a, e, name), takeInApp); err != nil {
			t.Fatalf("TakeAction(%s) error = %v", name, err)
		}
	}}
}

func TestAChilledCreatureRegainsNoHitPointsByAnyRoad(t *testing.T) {
	t.Parallel()
	for name, road := range map[string]func(*testing.T) healRoad{
		"Cure Wounds' roll": cureWoundsRoad, "a fixed heal": fixedHealRoad, "Vampiric Touch's drain": vampiricTouchRoad,
		"Preserve Life": preserveLifeRoad, "Lay on Hands": layOnHandsRoad, "a feature's heal": featureHealRoad,
		"Second Wind": secondWindRoad, "Wholeness of Body": wholenessRoad, "a potion in a fight": potionRoad, "a table action's heal": tableActionRoad,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			playHealRoad(t, road(t))
		})
	}
}

func playHealRoad(t *testing.T, r healRoad) {
	t.Helper()
	a := r.a
	e := a.chillFight(t)
	a.chill(t, e, r.target)
	c := a.heroNamed(t, r.target)
	a.hurt(t, c, 5) // the master's correction, after the hit
	a.passTo(t, e, r.actor)
	r.heal(t, e)
	if got := a.vitals(t, c).GetHitPointsCurrent(); got != 5 {
		t.Errorf("%s has %d hit points, want 5: no hit point regained", r.target, got)
	}
	if !r.spent(t, e) {
		t.Error("the use, slot or potion was not spent")
	}
}

func TestAChilledCreatureHealsAgainWhenTheCastersNextTurnStarts(t *testing.T) {
	t.Parallel()
	a := chillParty(t)
	e := a.chillFight(t)
	a.chill(t, e, "Toren")
	a.hurt(t, a.toren, 5)
	cure := func() int32 {
		a.passTo(t, e, "Brisa")
		a.castAndLand(t, a.bia, e, "Brisa", cureWounds, 1, "Toren", noCastRoll, 4)
		return a.vitals(t, a.toren).GetHitPointsCurrent()
	}
	if got := cure(); got != 5 {
		t.Errorf("before the caster's next turn Toren has %d hit points, want 5", got)
	}
	a.passTo(t, e, necromante)
	a.wantEffects(t, e, "at the start of the caster's next turn", "Toren", chillTouch, 0)
	a.hurt(t, a.toren, 5)
	if got := cure(); got <= 5 {
		t.Errorf("after the caster's next turn started Toren has %d hit points, want more than 5", got)
	}
}

func TestAnAidRaisesTheHitPointsOfAChilledCreature(t *testing.T) {
	t.Parallel()
	a := chillParty(t)
	e := a.chillFight(t)
	a.chill(t, e, "Toren")
	a.hurt(t, a.toren, 5)
	a.passTo(t, e, "Brisa")
	most := a.vitals(t, a.toren).GetHitPointsMax()
	a.castAndLand(t, a.bia, e, "Brisa", aidSpell, 2, "Toren", noCastRoll)
	if v := a.vitals(t, a.toren); v.GetHitPointsCurrent() != 10 || v.GetHitPointsMax() != most+5 {
		t.Errorf("after Aid Toren has %d of %d, want 10 of %d: Aid raises, it does not heal", v.GetHitPointsCurrent(), v.GetHitPointsMax(), most+5)
	}
}

func TestTheMastersCorrectionAndUndoGiveAChilledCreatureItsHitPoints(t *testing.T) {
	t.Parallel()
	a := chillParty(t)
	e := a.chillFight(t)
	a.chill(t, e, "Goblin")
	change := func(what string, edit func(*playv1.AdjustCombatantHitPointsRequest), want int32) {
		t.Helper()
		if _, err := a.adjustHP(t, e, "Goblin", edit); err != nil {
			t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
		}
		if got, _, _ := a.hp(t, "Goblin"); got != want {
			t.Errorf("after %s the goblin has %d hit points, want %d", what, got, want)
		}
	}
	full, _, _ := a.hp(t, "Goblin")
	change("a damage", damageHP(4), full-4)
	change("the master's heal", healHP(3), full-1)
	change("a second damage", damageHP(3), full-4)
	a.undoLast(t, e)
	if got, _, _ := a.hp(t, "Goblin"); got != full-1 {
		t.Errorf("after the undo of the damage the goblin has %d hit points, want %d", got, full-1)
	}
}

// The table's own hook heals by the sheet, not by healCombatant: under the chill the use is spent, nothing is regained
// and the failure counts.
func TestATableHookHealsAChilledCreatureNothing(t *testing.T) {
	t.Parallel()
	a := fxTable(t, fxTrait(lastGaspPt, fxPool("folego_final", "1", "long_rest"),
		&rulesv1.TableEffect{Type: "on_event", Event: "death_save_failed", Resource: "folego_final", HealPercentMax: 50, TextPt: "Último fôlego de teste."}))
	e := a.chillFight(t)
	a.chill(t, e, "Ragna")
	a.correct(t, a.toren, hpIs(0))
	a.passTo(t, e, "Ragna")
	if _, err := a.deathSave(t, a.caio, e, "Ragna", deathFace(5)); err != nil {
		t.Fatalf("RollDeathSave() error = %v", err)
	}
	v := a.vitals(t, a.toren)
	if v.GetHitPointsCurrent() != 0 || usedOf(v, "folego_final") != 1 {
		t.Errorf("Ragna has %d hit points and %d uses spent, want 0 and 1", v.GetHitPointsCurrent(), usedOf(v, "folego_final"))
	}
	if _, f := ragnaCounts(t, a); f != 1 {
		t.Errorf("failures = %d, want 1: the hook did not stand her up", f)
	}
}

// A cast from outside the combat view reaches a combatant through its character: Brisa is out of the fight.
func TestACastFromOutsideTheCombatHealsAChilledCreatureNothing(t *testing.T) {
	t.Parallel()
	a := chillParty(t)
	e := a.chillFight(t, "Brisa")
	a.chill(t, e, "Toren")
	a.hurt(t, a.toren, 5)
	a.h.roller.queue(4)
	a.mustCastOut(t, a.bia, a.bri, cureWounds, slotOfLevel(1), false, []*charactersv1.Character{a.toren})
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got != 5 {
		t.Errorf("Toren has %d hit points, want 5: no hit point regained", got)
	}
}

func TestTheUndoOfAHealThatGaveAChilledCreatureNothing(t *testing.T) {
	t.Parallel()
	r := secondWindRoad(t)
	a := r.a
	e := a.chillFight(t)
	a.chill(t, e, "Toren")
	a.hurt(t, a.toren, 5)
	a.passTo(t, e, "Toren")
	newUndoWatch(t, a).run(t, "Second Wind under Chill Touch", nil, func() { r.heal(t, e) })
}

// dyingUnderChill is Toren at 0 hit points on his turn, hit by Chill Touch just before if chilled.
func dyingUnderChill(t *testing.T, chilled bool) (*armed, *playv1.Encounter) {
	t.Helper()
	a := chillParty(t)
	e := a.chillFight(t)
	if chilled {
		a.chill(t, e, "Toren")
	}
	a.correct(t, a.toren, hpIs(0))
	a.passTo(t, e, "Toren")
	return a, e
}

// wantOneSuccess wants a death save that counted one success and left Toren at 0 hit points, not stable.
func (a *armed) wantOneSuccess(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	res, err := a.deathSave(t, a.caio, e, "Toren", deathFace(20))
	if err != nil {
		t.Fatalf("RollDeathSave() error = %v", err)
	}
	ds := res.GetDeathSave()
	if ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_SUCCESS || ds.GetSuccesses() != 1 || ds.GetFailures() != 0 || ds.GetStable() {
		t.Errorf("the death save = %v, want one success and not stable", ds)
	}
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got != 0 {
		t.Errorf("Toren has %d hit points, want 0: no revival", got)
	}
}

func TestANaturalTwentyOnADeathSaveUnderTheChillIsOneSuccess(t *testing.T) {
	t.Parallel()
	a, e := dyingUnderChill(t, true)
	newUndoWatch(t, a).run(t, "a natural 20 under Chill Touch", nil, func() {
		a.wantOneSuccess(t, e)
		if raw, err := protojson.Marshal(a.log(t, a.caio, e)); err != nil || !strings.Contains(string(raw), "DEATH_SAVE_OUTCOME_SUCCESS") {
			t.Errorf("the log = %s, %v; want the save as a success", raw, err)
		}
	})
}

// Guard: without the effect a natural 20 still revives with 1 hit point.
func TestGuardANaturalTwentyWithoutTheChillRevives(t *testing.T) {
	t.Parallel()
	a, e := dyingUnderChill(t, false)
	res, err := a.deathSave(t, a.caio, e, "Toren", deathFace(20))
	if err != nil {
		t.Fatalf("RollDeathSave() error = %v", err)
	}
	if got := res.GetDeathSave().GetOutcome(); got != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_REVIVED || a.vitals(t, a.toren).GetHitPointsCurrent() != 1 {
		t.Errorf("outcome = %v with %d hit points, want revived with 1", got, a.vitals(t, a.toren).GetHitPointsCurrent())
	}
}

// wantNoReason wants the healer's player to read nothing of why the heal gave nothing.
func wantNoReason(t *testing.T, what string, m proto.Message) {
	t.Helper()
	raw, err := protojson.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal(%s) error = %v", what, err)
	}
	if strings.Contains(string(raw), "Não recupera") {
		t.Errorf("the healer's player reads the reason in %s: %s", what, raw)
	}
}

func TestTheHealersPlayerReadsNoReasonOfAHiddenChill(t *testing.T) {
	t.Parallel()
	a := chillParty(t)
	e := a.chillFight(t)
	a.chill(t, e, "Toren")
	for _, ef := range a.effectsOf(t, e, "Toren", chillTouch) {
		if _, err := a.rpcVisibility(t, a.master, e, ef.GetId(), func(r *playv1.SetLastingEffectVisibilityRequest) { r.PlayerVisible = false }); err != nil {
			t.Fatalf("SetLastingEffectVisibility() error = %v", err)
		}
	}
	a.wantEffects(t, e, "for the master, hidden", "Toren", chillTouch, 1)
	a.hurt(t, a.toren, 5)
	a.passTo(t, e, "Brisa")
	for _, answer := range a.castAndLand(t, a.bia, e, "Brisa", cureWounds, 1, "Toren", noCastRoll, 4) {
		wantNoReason(t, "the healer's own cast", answer)
	}
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got != 5 {
		t.Errorf("Toren has %d hit points, want 5: no hit point regained", got)
	}
	wantNoReason(t, "the combat", a.get(t, a.bia))
	wantNoReason(t, "the log", a.log(t, a.bia, e))
}

// putEffect has the master put the effect of the key on the target, as cast by caster.
func (a *armed) putEffect(t *testing.T, e *playv1.Encounter, key, target, caster string) {
	t.Helper()
	seen := true
	if _, err := a.master.lasting.AddLastingEffect(t.Context(), connect.NewRequest(&playv1.AddLastingEffectRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), CatalogKey: key,
		TargetIds: []string{a.id(t, target)}, CasterId: a.id(t, caster), PlayerVisible: &seen,
	})); err != nil {
		t.Fatalf("AddLastingEffect(%s on %s) error = %v", key, target, err)
	}
}

// A creature's combatant carries its owner's character: Chill Touch on the familiar leaves the owner's heals alone, the
// one in the fight (Cure Wounds) and the one that reaches the character (a potion).
func TestAChilledFamiliarDoesNotStopItsOwnersHeals(t *testing.T) {
	t.Parallel()
	const familiar = "Nanquim"
	a := chillParty(t)
	a.pens = a.withItems(t, a.pens, potionCommon)
	a.give(t, a.pens, "monster:owl", familiar)
	e := a.chillFightAt(t, 20, map[string]int32{familiar: 2})
	a.chill(t, e, familiar)
	a.hurt(t, a.pens, 5)
	a.passTo(t, e, "Pensantus")
	a.h.roller.queue(3, 4)
	(&stocked{a}).mustUse(t, a.ana, a.pens, potionCommon)
	drunk := a.vitals(t, a.pens).GetHitPointsCurrent()
	if drunk <= 5 {
		t.Errorf("after the potion Pensantus has %d hit points, want more than 5: the chill is the familiar's", drunk)
	}
	a.hurt(t, a.pens, 5)
	a.passTo(t, e, "Brisa")
	a.castAndLand(t, a.bia, e, "Brisa", cureWounds, 1, "Pensantus", noCastRoll, 4)
	if got := a.vitals(t, a.pens).GetHitPointsCurrent(); got <= 5 {
		t.Errorf("after Cure Wounds Pensantus has %d hit points, want more than 5: the chill is the familiar's", got)
	}
}

// Chill Touch readied and released before the caster's turn of a later round ends when that turn starts.
func TestAReadiedChillTouchEndsAtTheStartOfTheCastersNextTurn(t *testing.T) {
	t.Parallel()
	a := chillParty(t)
	e := a.chillFightAt(t, 9, nil) // Toren, Pensantus and Brisa act before the wizard
	e = a.passTo(t, e, necromante)
	a.mustReady(t, a.master, a.readySpell(t, e, necromante, chillTouch, 0, "Toren"))
	a.passTo(t, e, "Toren")
	w := a.mustFire(t, e, necromante)
	a.h.roller.queue(19, 4)
	a.mustAnswer(t, a.master, e, w.GetId(), useSpellAnswer)
	a.wantEffects(t, e, "after the release", "Toren", chillTouch, 1)
	a.passTo(t, e, necromante)
	a.wantEffects(t, e, "at the start of the caster's next turn", "Toren", chillTouch, 0)
}

// The hook on dropping to 0 hit points heals by the sheet: under the chill it regains nothing, so it keeps nobody up and
// spends nothing.
func TestADropToZeroHookKeepsNobodyUpUnderTheChill(t *testing.T) {
	t.Parallel()
	a := stubbornTable(t)
	e := fxFight(t, a)
	a.putEffect(t, e, chillTouch, "Ragna", "Pensantus")
	a.hurt(t, a.toren, 5)
	a.passTo(t, e, "Goblin")
	id := goblinHitsRagna(t, a, e, 3) // 3 + 2 = 5: exactly to 0
	if _, err := a.settle(t, a.master, e, id, true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	v := a.vitals(t, a.toren)
	if v.GetHitPointsCurrent() != 0 || usedOf(v, "teimosia") != 0 {
		t.Errorf("Ragna has %d hit points and %d uses spent, want 0 and 0", v.GetHitPointsCurrent(), usedOf(v, "teimosia"))
	}
}
