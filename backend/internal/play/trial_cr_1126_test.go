package play

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Cutting Words on the roll of an ally (#1126). SRD 5.1, Bard, College of Lore, Cutting Words: when a
// creature the bard can see within 60 feet makes an attack roll, an ability check or a damage roll, the
// bard can use its reaction and one use of Bardic Inspiration to subtract the die from the roll; a creature
// that cannot hear the bard is immune. The text names any creature, so an ally can be cut. The product
// decision: the table asks on an ally's roll only when the bard's play setting "também nas jogadas de
// aliados" is on (off by default), and both that switch and "Perguntar" are play settings that the owning
// player and the master change in a running combat, on a locked sheet. These tests need the database
// (MEURPG_TEST_DATABASE_URL); the calls that change a setting go through changeCuttingSettings
// (trial_cr_seam_test.go).
//
// The fixture: Toren, a level 5 fighter (+6 to hit: Strength 17 gives +3, proficiency +3; battleaxe damage
// +3), attacks Pensantus, a level 1 gnome wizard (armor class 12: 10 + Dexterity 14 = +2), next to the
// party's Lore bard Brisa (level 3, d6 die, Charisma 17: 3 uses). Toren acts first; the Goblin is the enemy.

// dominated is the condition main gives a creature under Dominate Person. It does not make the creature immune to
// Cutting Words (only deafness and immunity to charm do) and it stops no attack on a third creature.
const dominated = "condition:charmed"

// allyPlan says how Brisa asks and where she and the Goblin stand.
type allyPlan struct {
	ask    charactersv1.CuttingWordsAsk
	bard   [2]int32
	goblin [2]int32
	// pensCastsAcidArrow makes Pensantus a wizard of the 3rd level with Acid Arrow known and prepared: a spell attack cast
	// from a slot, at the same +3 to hit as at the 1st level (the proficiency bonus is +2 at both).
	pensCastsAcidArrow bool
	// setup leaves the combat in SETUP.
	setup bool
}

// newAllyPlan is the usual placing: Brisa and the Goblin next to Toren and Pensantus.
func newAllyPlan(ask charactersv1.CuttingWordsAsk) allyPlan {
	return allyPlan{ask: ask, bard: [2]int32{4, 4}, goblin: [2]int32{3, 4}}
}

// allyBard creates Brisa, a bard of the College of Lore of the 3rd level, as Bia's character.
func allyBard(t *testing.T, a *armed, ask charactersv1.CuttingWordsAsk) *charactersv1.Character {
	t.Helper()
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: abilities(10, 14, 12, 10, 16), RaceKey: "race:human", Classes: []*charactersv1.ClassLevel{classLevel("class:bard", 3, "subclass:lore")},
		WeaponKeys: []string{rapier}, CuttingWordsAsk: ask,
	}}}
	res, err := a.bia.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Brisa", Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Brisa) error = %v", err)
	}
	return res.Msg.GetCharacter()
}

// allyFight starts the combat of the fixture, on Toren's turn.
func allyFight(t *testing.T, p allyPlan) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		if p.pensCastsAcidArrow {
			a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 3, abilities(10, 14, 12, 10, 8), nil, []string{fireBolt},
				[]string{acidArrow}, []string{acidArrow})
		} else {
			a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 10, 8), nil, []string{fireBolt})
		}
		a.bri = allyBard(t, a, p.ask)
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 6},
		reveal:  []string{"Goblin"},
		at:      map[string][2]int32{"Toren": {3, 3}, "Pensantus": {4, 3}, "Brisa": p.bard, "Goblin": p.goblin},
		setup:   p.setup,
	})
	return a, e
}

// cutWindowOfBrisa is the Cutting Words window Brisa's player reads, or nil.
func (a *armed) cutWindowOfBrisa(t *testing.T) *playv1.ReactionWindow {
	t.Helper()
	return a.windowOf(t, a.bia, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
}

// changeBrisa has u change Brisa's settings and fails the test when the change is refused.
func (a *armed) changeBrisa(t *testing.T, u *user, s cuttingSettings) {
	t.Helper()
	if err := a.tryBrisa(t, u, s); err != nil {
		t.Fatalf("changing Brisa's Cutting Words settings error = %v", err)
	}
}

// tryBrisa has u try to change Brisa's settings and returns the refusal, if any.
func (a *armed) tryBrisa(t *testing.T, u *user, s cuttingSettings) error {
	t.Helper()
	return changeCuttingSettings(t, a, u, "Brisa", s)
}

// torenHitsPensantus has Toren attack Pensantus with this d20 face (+6 to hit against armor class 12).
func (a *armed) torenHitsPensantus(t *testing.T, e *playv1.Encounter, face int32) *playv1.RollAttackResponse {
	t.Helper()
	return a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", d20(face))
}

// wantHeldForBard says an attack waits for the bard's window, and returns the window.
func (a *armed) wantHeldForBard(t *testing.T, res *playv1.RollAttackResponse) *playv1.ReactionWindow {
	t.Helper()
	if !res.GetRoll().GetHeldForReaction() || res.GetPendingDamage() != nil {
		t.Fatalf("the attack = %v, want it held for the bard", res)
	}
	w := a.cutWindowOfBrisa(t)
	if w == nil || w.GetCuttingWords().GetRollKind() != playv1.ReactionRollKind_REACTION_ROLL_KIND_ATTACK {
		t.Fatalf("the bard's window = %v, want a Cutting Words on the attack roll", w)
	}
	return w
}

// wantRolledFree says an attack was rolled at once and no window opened for the bard.
func (a *armed) wantRolledFree(t *testing.T, what string, res *playv1.RollAttackResponse) {
	t.Helper()
	if res.GetRoll().GetHeldForReaction() || res.GetRoll().GetD20() == nil {
		t.Errorf("%s: the attack = %v, want it rolled with no hold", what, res.GetRoll())
	}
	if w := a.cutWindowOfBrisa(t); w != nil {
		t.Errorf("%s: a window opened for the bard: %v", what, w)
	}
}

// wantSheetLocked says the character's sheet is locked for its player (RN-01), read by the player.
func (a *armed) wantSheetLocked(t *testing.T, c *charactersv1.Character) {
	t.Helper()
	res, err := a.bia.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: c.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	if st := res.Msg.GetCharacter().GetState(); st != charactersv1.CharacterState_CHARACTER_STATE_LOCKED {
		t.Fatalf("Brisa's state = %v, want locked: the session has started", st)
	}
}

// bardicUsed is how many uses of Bardic Inspiration Brisa has spent.
func (a *armed) bardicUsed(t *testing.T) int32 {
	t.Helper()
	used, _ := resourceUsed(a.vitals(t, a.bri), "bardic_inspiration")
	return used
}

// CONTRAST: with the switch off (its default) the window opens only on the rolls of the other side, so the
// party's fighter swinging at the party's wizard asks the bard nothing, on the attack and on the damage.
func TestCuttingWordsSwitchOffAsksNothingOnAnAlliesRoll(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	a.setConditions(t, e, "Toren", dominated) // the Check's fighter is dominated
	hit := a.torenHitsPensantus(t, e, 15)     // 15 + 6 = 21 against 12
	a.wantRolledFree(t, "the attack", hit)
	if hit.GetPendingDamage() == nil {
		t.Fatalf("the attack = %v, want a hit that waits for the damage roll", hit.GetRoll())
	}
	a.mustDamage(t, a.caio, e, hit.GetPendingDamage().GetId(), typedDamage(4))
	if w := a.cutWindowOfBrisa(t); w != nil {
		t.Errorf("a damage window opened for the bard on an ally's roll with the switch off: %v", w)
	}
}

// CONTRAST: the switch does not touch the other side: the Goblin's attack on Toren asks the bard, with the
// switch off, as it does after the fix.
func TestCuttingWordsSwitchOffStillAsksOnTheOtherSidesRoll(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
	e = a.passTo(t, e, "Goblin")
	held := a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", d20(8))
	if !held.GetRoll().GetHeldForReaction() || a.cutWindowOfBrisa(t) == nil {
		t.Errorf("the Goblin's attack = %v, want it held for the bard", held.GetRoll())
	}
}

// With the switch on, the fighter's attack on the wizard waits for the bard: "Usar" takes the die off the
// roll before its outcome (SRD, "after the roll and before its outcome"), spends one use of Bardic
// Inspiration and the reaction. On a locked sheet, in a running combat, the bard's player turns it on.
func TestCuttingWordsSwitchOnTakesTheDieOffAnAlliesAttack(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
	a.wantSheetLocked(t, a.bri) // the session is open: the player cannot edit the sheet, so the switch is no sheet field
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	a.setConditions(t, e, "Toren", dominated)
	w := a.wantHeldForBard(t, a.torenHitsPensantus(t, e, 8)) // 8 + 6 = 14 against 12: a hit before the cut
	if cw := w.GetCuttingWords(); cw.GetDieSides() != 6 || cw.GetUsesLeft() != 3 {
		t.Errorf("the window = %v, want a d6 with 3 uses", cw)
	}
	res := a.mustAnswer(t, a.bia, e, w.GetId(), typedAnswer(5)) // 14 - 5 = 9 against 12: a miss
	cw := res.GetResult().GetCuttingWords()
	if !cw.GetEffective() || cw.GetDie().GetTotal() != 5 || cw.GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_MISS {
		t.Errorf("the result = %v, want the die 5 taken off the attack and a miss", res.GetResult())
	}
	if !byLabel(t, res.GetEncounter(), "Brisa").GetReactionUsed() || a.bardicUsed(t) != 1 {
		t.Errorf("reaction used = %v, Bardic Inspiration used = %d; want the reaction spent and 1 use (of 3)",
			byLabel(t, res.GetEncounter(), "Brisa").GetReactionUsed(), a.bardicUsed(t))
	}
}

// With the switch on and "Perguntar" at "todos", the fighter's damage roll on the wizard opens the window
// too, and the die comes off the damage that lands.
func TestCuttingWordsSwitchOnTakesTheDieOffAnAlliesDamage(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	w := a.wantHeldForBard(t, a.torenHitsPensantus(t, e, 15)) // 21 against 12
	a.mustAnswer(t, a.bia, e, w.GetId(), passAnswer)
	pending := a.firstPending(t)
	a.mustDamage(t, a.caio, e, pending, typedDamage(4)) // 4 + 3 = 7
	dw := a.cutWindowOfBrisa(t)
	if dw == nil || dw.GetCuttingWords().GetRollKind() != playv1.ReactionRollKind_REACTION_ROLL_KIND_DAMAGE {
		t.Fatalf("the bard's window = %v, want a Cutting Words on the damage roll", dw)
	}
	res := a.mustAnswer(t, a.bia, e, dw.GetId(), typedAnswer(2))
	if cw := res.GetResult().GetCuttingWords(); !cw.GetEffective() || cw.GetDie().GetTotal() != 2 {
		t.Errorf("the result = %v, want the die 2 taken off the damage", res.GetResult())
	}
	if status, amount := a.pendingOf(t, pending); status != "rolled" || amount != 5 {
		t.Errorf("the pending damage = %s for %d, want rolled for 5 (7 less the die 2)", status, amount)
	}
}

// A roller that cannot hear the bard is immune (SRD): a deafened ally opens no window with the switch on.
func TestCuttingWordsSwitchOnOpensNoWindowForAnAllyThatCannotHear(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	a.setConditions(t, e, "Toren", "condition:deafened")
	a.wantRolledFree(t, "a deafened Toren", a.torenHitsPensantus(t, e, 8))
}

// The bard sees the roller within 60 feet only (SRD): Brisa 12 squares (60 ft) from Toren is asked; 13
// squares (65 ft) from him is not. Toren stands at (3,3), so she stands at (15,3) or (16,3).
func TestCuttingWordsSwitchOnKeepsTheSixtyFeet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		col  int32
		asks bool
	}{
		{"60 feet", 15, true},
		{"65 feet", 16, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS)
			p.bard = [2]int32{tc.col, 3}
			a, e := allyFight(t, p)
			a.changeBrisa(t, a.bia, alliesSwitch(true))
			res := a.torenHitsPensantus(t, e, 8)
			if tc.asks {
				a.wantHeldForBard(t, res)
				return
			}
			a.wantRolledFree(t, tc.name, res)
		})
	}
}

// The window is for the bard's allies: the bard's own roll opens none, with the switch on. Brisa attacks the
// Goblin on her turn.
func TestCuttingWordsSwitchOnNeverAsksTheBardAboutItsOwnRoll(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	e = a.passTo(t, e, "Brisa")
	res := a.mustAttack(t, a.bia, e, "Brisa", rapier, "Goblin", d20(8))
	a.wantRolledFree(t, "the bard's own attack", res)
}

// An NPC the master put on the players' side is an ally too: its attack on Toren waits for the bard with the
// switch on (the Goblin: +4 to hit, so 10 + 4 = 14 against Toren's armor class of 12; the die 5 leaves 9).
func TestCuttingWordsSwitchOnAsksOnTheRollOfAnNPCOfThePlayersSide(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
	if _, err := a.master.combat.SetCombatantSide(t.Context(), connect.NewRequest(&playv1.SetCombatantSideRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(), Side: playv1.CombatantSide_COMBATANT_SIDE_PARTY,
	})); err != nil {
		t.Fatalf("SetCombatantSide() error = %v", err)
	}
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	e = a.passTo(t, e, "Goblin")
	w := a.wantHeldForBard(t, a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", d20(10)))
	res := a.mustAnswer(t, a.bia, e, w.GetId(), typedAnswer(5))
	if cw := res.GetResult().GetCuttingWords(); !cw.GetEffective() || cw.GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_MISS {
		t.Errorf("the result = %v, want the die 5 to make the ally's attack a miss", res.GetResult())
	}
}

// A window already open keeps the settings it opened with: Brisa turns the switch off while the attack
// waits for her, and her answer still cuts (the die 5 takes 21 to 16, still a hit).
func TestCuttingWordsAnOpenWindowKeepsTheSettingsItOpenedWith(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	w := a.wantHeldForBard(t, a.torenHitsPensantus(t, e, 15)) // 21 against 12
	a.changeBrisa(t, a.bia, alliesSwitch(false))
	res := a.mustAnswer(t, a.bia, e, w.GetId(), typedAnswer(5))
	if cw := res.GetResult().GetCuttingWords(); !cw.GetEffective() || cw.GetDie().GetTotal() != 5 || cw.GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_HIT {
		t.Errorf("the result = %v, want the die 5 taken off the held attack (21 - 5 = 16, a hit)", res.GetResult())
	}
}

// The change to "off" applies to the next roll, where Brisa can still react (her reaction and uses are whole):
// the switch goes on and off, and Toren's attack on the wizard asks her nothing.
func TestCuttingWordsTurningTheSwitchOffStopsTheAsking(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	a.changeBrisa(t, a.bia, alliesSwitch(false))
	a.wantRolledFree(t, "after the switch went off", a.torenHitsPensantus(t, e, 8))
}

// "For the same kinds of roll": with the switch on, an ally's roll asks only for the kinds "Perguntar" picks.
// Under "só em ataques" the attack asks and the damage roll does not; under "nunca" the attack does not ask.
func TestCuttingWordsSwitchOnAsksOnlyTheKindsPerguntarPicks(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		ask        charactersv1.CuttingWordsAsk
		asksAttack bool
	}{
		{"só em ataques", charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS, true},
		{"nunca", charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_NEVER, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := allyFight(t, newAllyPlan(tc.ask))
			a.changeBrisa(t, a.bia, alliesSwitch(true))
			hit := a.torenHitsPensantus(t, e, 15) // 21 against 12
			if !tc.asksAttack {
				a.wantRolledFree(t, "an attack under nunca", hit)
				return
			}
			w := a.wantHeldForBard(t, hit)
			a.mustAnswer(t, a.bia, e, w.GetId(), passAnswer)
			a.mustDamage(t, a.caio, e, a.firstPending(t), typedDamage(4))
			if dw := a.cutWindowOfBrisa(t); dw != nil {
				t.Errorf("a damage window opened under só em ataques: %v", dw)
			}
		})
	}
}

// "A creature the bard can see": a blinded Brisa is not asked about the ally's attack.
func TestCuttingWordsSwitchOnOpensNoWindowForABardThatCannotSee(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	a.setConditions(t, e, "Brisa", "condition:blinded")
	a.wantRolledFree(t, "a blinded bard", a.torenHitsPensantus(t, e, 8))
}

// An ally immune to being charmed is immune to Cutting Words (SRD): an animated armor (immune to charmed) on the
// players' side attacks Toren with the switch on, and nothing waits for the bard.
func TestCuttingWordsSwitchOnOpensNoWindowForAnAllyImmuneToCharm(t *testing.T) {
	t.Parallel()
	p := newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS)
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 10, 8), nil, []string{fireBolt})
		a.bri = allyBard(t, a, p.ask)
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 6},
		reveal:  []string{"Goblin"}, setup: true,
		at: map[string][2]int32{"Toren": {3, 3}, "Pensantus": {4, 3}, "Brisa": p.bard, "Goblin": {9, 9}},
	})
	a.h.roller.queue(8)
	a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = "monster:animated-armor", 1, "Armadura", proto.Bool(false)
	})
	e = a.get(t, a.master)
	if _, err := a.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Armadura"), IdempotencyKey: newKey(), Col: 3, Row: 2,
	})); err != nil {
		t.Fatalf("MoveCombatant(Armadura) error = %v", err)
	}
	if _, err := a.master.combat.SetCombatantSide(t.Context(), connect.NewRequest(&playv1.SetCombatantSideRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Armadura"), IdempotencyKey: newKey(), Side: playv1.CombatantSide_COMBATANT_SIDE_PARTY,
	})); err != nil {
		t.Fatalf("SetCombatantSide() error = %v", err)
	}
	e = a.begin(t, e)
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	e = a.passTo(t, e, "Armadura")
	a.wantRolledFree(t, "the animated armor", a.mustAttack(t, a.master, e, "Armadura", sword, "Toren", d20(10)))
}

// "Perguntar" is a play setting too: the bard's player changes it in the running combat, on the locked
// sheet, and it applies to the next roll: after the change to "todos" the Goblin's damage on Toren opens
// the window, which the default "só em ataques" never does.
func TestCuttingWordsTheAskSettingChangesInARunningCombat(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		who  func(a *armed) *user
	}{
		{"the owning player", func(a *armed) *user { return a.bia }},
		{"the master", func(a *armed) *user { return a.master }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
			a.changeBrisa(t, tc.who(a), askSetting(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
			e = a.passTo(t, e, "Goblin")
			a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", d20(19)) // 23 against Toren's armor class
			a.mustAnswer(t, a.bia, e, a.cutWindowOfBrisa(t).GetId(), passAnswer)
			a.mustDamage(t, a.master, e, a.firstPending(t), typedDamage(4))
			dw := a.cutWindowOfBrisa(t)
			if dw == nil || dw.GetCuttingWords().GetRollKind() != playv1.ReactionRollKind_REACTION_ROLL_KIND_DAMAGE {
				t.Errorf("the bard's window = %v, want a Cutting Words on the damage roll after the change to \"todos\"", dw)
			}
		})
	}
}

// A window already open keeps the "Perguntar" it opened with: the Goblin's attack waits for Brisa, her player
// changes "Perguntar" to "nunca" meanwhile, and her answer still cuts (the die 5 takes 8 + 4 = 12 to 7, a miss
// against Toren's armor class of 12).
func TestCuttingWordsAnOpenWindowKeepsThePerguntarItOpenedWith(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
	e = a.passTo(t, e, "Goblin")
	held := a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", d20(8))
	w := a.cutWindowOfBrisa(t)
	if !held.GetRoll().GetHeldForReaction() || w == nil {
		t.Fatalf("the Goblin's attack = %v, window = %v; want it held for the bard", held.GetRoll(), w)
	}
	a.changeBrisa(t, a.bia, askSetting(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_NEVER))
	res := a.mustAnswer(t, a.bia, e, w.GetId(), typedAnswer(5))
	if cw := res.GetResult().GetCuttingWords(); !cw.GetEffective() || cw.GetDie().GetTotal() != 5 || cw.GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_MISS {
		t.Errorf("the result = %v, want the die 5 taken off the held attack: a miss", res.GetResult())
	}
}

// With the switch on, an ally's spell attack cast from a slot goes through the same rule as a weapon attack (SRD: any
// attack roll). It is the CastSpell path; an attack cantrip is rolled with RollAttack, the weapon attack's path.
// Pensantus, a wizard of the 3rd level, casts Acid Arrow at the Goblin (a ranged spell attack, d20 11, Intelligence 12
// and proficiency: +3, a 14 against armor class 12); the cast waits for the bard, and the die 6 makes it an 8, a miss.
func TestCuttingWordsSwitchOnTakesTheDieOffAnAlliesSpellAttack(t *testing.T) {
	t.Parallel()
	p := newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS)
	p.goblin = [2]int32{9, 3} // 25 ft from Pensantus: no hostile within 5 ft to give the ranged attack disadvantage
	p.pensCastsAcidArrow = true
	a, e := allyFight(t, p)
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	e = a.passTo(t, e, "Pensantus")
	held, err := a.cast(t, a.ana, e, "Pensantus", acidArrow, slotOfLevel(2), a.at(t, "Goblin"), d20Face(11))
	if err != nil {
		t.Fatalf("CastSpell(acid arrow) error = %v", err)
	}
	w := a.cutWindowOfBrisa(t)
	if held.GetCast() != nil || w == nil || w.GetCuttingWords().GetRollKind() != playv1.ReactionRollKind_REACTION_ROLL_KIND_ATTACK {
		t.Fatalf("the cast = %v, window = %v; want the cast held for a Cutting Words on the attack roll", held.GetCast(), w)
	}
	res := a.mustAnswer(t, a.bia, e, w.GetId(), typedAnswer(6))
	if cw := res.GetResult().GetCuttingWords(); !cw.GetEffective() || cw.GetDie().GetTotal() != 6 || cw.GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_MISS {
		t.Errorf("the result = %v, want the die 6 taken off the spell attack and a miss", res.GetResult())
	}
}

// Who may change the settings: the owning player and the master; another player is refused and the
// settings stay as they were (Toren's attack on the wizard still opens nothing).
func TestCuttingWordsOnlyTheOwnerAndTheMasterChangeTheSettings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		who     func(a *armed) *user
		allowed bool
	}{
		{"the owning player", func(a *armed) *user { return a.bia }, true},
		{"the master", func(a *armed) *user { return a.master }, true},
		{"another player", func(a *armed) *user { return a.caio }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
			err := a.tryBrisa(t, tc.who(a), alliesSwitch(true))
			if (err == nil) != tc.allowed {
				t.Fatalf("changing Brisa's settings as %s: error = %v, want allowed = %v", tc.name, err, tc.allowed)
			}
			res := a.torenHitsPensantus(t, e, 8)
			if tc.allowed {
				a.wantHeldForBard(t, res)
				return
			}
			a.wantRolledFree(t, tc.name, res)
		})
	}
}

// The same on an ability check: with the switch on, Toren's grapple (an Athletics contest of the party's fighter
// against the Hobgoblin) waits for the bard, and the die she rolls comes off his total. The arena is the
// contest arena of combat_cutting_checks_test.go, with "Perguntar" at "todos" (a check asks only there).
func TestCuttingWordsSwitchOnTakesTheDieOffAnAlliesCheck(t *testing.T) {
	t.Parallel()
	c := cuttingArena(t, charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL)
	c.changeBrisa(t, c.bia, alliesSwitch(true))
	held, err := c.grapple(t, c.caio, "Toren", c.hob, 10)
	if err != nil {
		t.Fatalf("StartContest(Toren) error = %v", err)
	}
	w := c.cutWindow(t)
	if held.GetContest() != nil || w == nil || w.GetCuttingWords().GetRollKind() != playv1.ReactionRollKind_REACTION_ROLL_KIND_TEST {
		t.Fatalf("the contest = %v, window = %v; want the roll held for a Cutting Words on the check", held.GetContest(), w)
	}
	c.mustAnswer(t, c.bia, c.e, w.GetId(), typedAnswer(4))
	cs := c.contestsOf(t)
	if len(cs) != 1 {
		t.Fatalf("contests after the answer = %d, want 1", len(cs))
	}
	roll := cs[0].GetInitiatorRoll()
	if want := roll.GetFaces()[0] + roll.GetModifier() - 4; roll.GetFaces()[0] != 10 || roll.GetTotal() != want {
		t.Errorf("Toren's roll = %v, want the d20 10 and a total 4 lower than the sum", roll)
	}
}
