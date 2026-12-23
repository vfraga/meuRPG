package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The master's warning (#1257 and the issues that use it) in the cases around the call: the options' lists, the other
// routes, the confirmation and a held call. These tests need the database (MEURPG_TEST_DATABASE_URL).

// spellTargetOf is the target of the spell's list in the options, nil when it is not listed.
func spellTargetOf(o *playv1.GetTurnOptionsResponse, spell, targetID string) *playv1.TargetInReach {
	for _, st := range o.GetSpellTargets() {
		if st.GetSpellKey() != spell {
			continue
		}
		for _, tg := range st.GetTargets() {
			if tg.GetCombatantId() == targetID {
				return tg
			}
		}
	}
	return nil
}

func TestIssue1257_TheMastersListsKeepWhatOnlyTheActionSpentTurnsOff(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.wizardFight(t, true, nil)
	a.mustCast(t, a.master, e, npcMage, magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll)
	opts := a.mustOptions(t, a.master, e, npcMage)
	if spellTargetOf(opts, holdPerson, a.id(t, "Toren")) == nil {
		t.Errorf("the master's targets of the spells = %v, want Toren for Hold Person", opts.GetSpellTargets())
	}
	if targetOf(opts, fireBolt, "Toren") == nil {
		t.Errorf("the master's targets of the attacks = %v, want Toren for Fire Bolt", opts.GetAttackTargets())
	}
}

func TestIssue1257_APlayersListsDoNotKeepASpellTheActionSpentTurnsOff(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.passTo(t, a.castersFight(t, 1), "Brisa")
	a.h.roller.queue(20, 5)
	a.mustCast(t, a.bia, e, "Brisa", sacredFlame, nil, a.at(t, "Goblin"), noCastRoll)
	if got := spellTargetOf(a.mustOptions(t, a.bia, e, "Brisa"), cureWounds, a.id(t, "Toren")); got != nil {
		t.Errorf("the player's targets of Cure Wounds with the action spent = %v, want none", got)
	}
}

func TestIssue1259_TheMastersSpellListMarksTheTargetUntargetable(t *testing.T) {
	t.Parallel()
	a, e := wizardWall(t)
	got := spellTargetOf(a.mustOptions(t, a.master, e, npcMage), holdPerson, a.id(t, "Toren"))
	if got == nil || !got.GetUntargetable() {
		t.Errorf("the master's Toren for Hold Person = %v, want listed and untargetable", got)
	}
}

func TestIssue1260_AManeuverGrappleWithTheBonusActionSpentIsWarned(t *testing.T) {
	t.Parallel()
	m := newManeuverTable(t, "4")
	e := m.passTo(t, m.castersFight(t, 1), "Pensantus")
	m.hit(t, e)
	m.execSQL(t, `UPDATE combatants SET bonus_action_used = true WHERE id = $1`, m.id(t, "Pensantus"))
	x := &cx{armed: m.armed, e: e}
	call := func(confirmed ...playv1.MasterRule) error {
		_, err := x.startContest(t, m.master, func(r *playv1.StartContestRequest) {
			r.InitiatorId, r.TargetId, r.Purpose = m.id(t, "Pensantus"), m.id(t, "Capitão Goblin"), playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE
			r.Skill, r.ManeuverKey, r.ManeuverFace = playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, m.grip, 5
			r.Roll, r.ConfirmedRules = faces(12), confirmed
		})
		return err
	}
	x.statesContestEconomy(t, "Pensantus", ruleBonusActionUsed, call)
}

func TestIssue1260_AShieldUsedWithTheReactionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a, e := mageFight(t)
	pending := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Mago", d20(9)).GetPendingDamage().GetId()
	a.spendReaction(t, "Mago")
	a.statesEconomy(t, e, "Mago", ruleReactionUsed, func(confirmed ...playv1.MasterRule) error {
		_, err := a.master.combat.UseReaction(t.Context(), connect.NewRequest(&playv1.UseReactionRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), PendingDamageId: pending, Slot: slotOfLevel(1), IdempotencyKey: newKey(),
			ConfirmedRules: confirmed,
		}))
		return err
	})
}

// castBeingCast is the ID of the cast outside a combat whose casting time still runs.
func (a *armed) castBeingCast(t *testing.T) string {
	t.Helper()
	res := a.casts(t, a.master)
	for _, c := range slices.Concat(res.GetActive(), res.GetLog()) {
		if c.GetStatus() == playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING {
			return c.GetId()
		}
	}
	t.Fatalf("no cast is being cast: %v", res)
	return ""
}

// Prayer of Healing takes ten minutes and up to six creatures.
func TestIssue1222_ALongCastIsAskedAtTheStartAndNotWhenItsTimePasses(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	targets := []*charactersv1.Character{a.toren, a.pens, a.bri}
	for _, name := range []string{"Guarda do Portão", "Guarda da Torre", "Guarda do Fosso", "Guarda da Ponte"} {
		targets = append(targets, a.castCharEnemy(t, name))
	}
	a.statesWarning(t, warned{
		call: func(confirmed ...playv1.MasterRule) error {
			_, err := a.castOut(t, a.master, a.bri, prayerKey, slotOfLevel(2), false, targets,
				func(r *playv1.CastSpellOutsideCombatRequest) { r.ConfirmedRules = confirmed })
			return err
		},
		breaks: []*playv1.MasterRuleBreak{overCount(6)}, kept: a.masterCasts(),
	})
	if _, err := a.finish(t, a.master, a.castBeingCast(t)); err != nil {
		t.Fatalf("ConfirmCastTimePassed() error = %v", err)
	}
	wantKept(t, "the master", a.outsideRules(t, a.master), ruleTargetCount)
}

func TestIssue1257_AnUnknownRuleCoversNothing(t *testing.T) {
	t.Parallel()
	a, w := shotCall(t, func(_ *armed, o *flatMap) { o.wall(shotWall) })
	a.wantRefusedUnwritten(t, w, playv1.MasterRule(99))
}

// The cover appears while the cast waits for the Counterspell: the cast goes with no question, and its line keeps the
// rule.
func TestIssue1257_ARuleBrokenWhileACallIsHeldIsKeptWithNoQuestion(t *testing.T) {
	t.Parallel()
	a, e := counterFight(t)
	if err := a.listedCall(t, e, npcMage, magicMissileSpell, 1, []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll)(); err != nil {
		t.Fatalf("the cast error = %v", err)
	}
	w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	if w == nil {
		t.Fatal("the cast opened no Counterspell window")
	}
	(&cave{armed: a}).mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_TOTAL)
	a.mustAnswer(t, a.ana, e, w.GetId(), passAnswer)
	wantKept(t, "the master", a.loggedRules(t, a.master, e), ruleTotalCover)
}

// sheetNPCTurn is an NPC made with a character's sheet, on turn against the heroes without a map.
func sheetNPCTurn(t *testing.T, class *charactersv1.ClassLevel, scores *rulesv1.AbilityScores, weapons, choices []string) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: scores, RaceKey: "race:human", Classes: []*charactersv1.ClassLevel{class},
		WeaponKeys: weapons, FeatureChoiceKeys: styleOf(class.GetClassKey(), class.GetLevel(), choices),
	}}}
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_BOSS, Name: "Espadachim", Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Espadachim) error = %v", err)
	}
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: res.Msg.GetCharacter().GetId()}}, npcRolls: []int{20}, reveal: []string{"Espadachim"},
		players: map[string]int32{"Toren": 10, "Pensantus": 5, "Brisa": 1}, theatre: true,
	})
	return a, e
}

func TestIssue1260_AnNPCWithASheetMakesATwoWeaponAttackWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := sheetNPCTurn(t, classLevel("class:fighter", 1, ""), abilities(16, 13, 14, 10, 8), []string{shortsword, dagger},
		[]string{"feature:fighter-fighting-style-defense"})
	a.mustAttack(t, a.master, e, "Espadachim", shortsword, "Toren", d20(1))
	p := wantHit(t, "off hand", a.mustAttack(t, a.master, e, "Espadachim", dagger, "Toren", d20(19)), hit)
	if p.GetBonus() != 0 {
		t.Errorf("off hand damage bonus = %d, want none (no ability modifier)", p.GetBonus())
	}
}

func TestIssue1260_AnNPCWithASheetMakesAMartialArtsStrikeWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := sheetNPCTurn(t, classLevel("class:monk", 3, ""), abilities(10, 16, 14, 14, 8), nil, nil)
	a.mustAttack(t, a.master, e, "Espadachim", unarmed, "Toren", d20(1))
	p := wantHit(t, "Martial Arts", a.mustAttack(t, a.master, e, "Espadachim", unarmed, "Toren", d20(19)), hit)
	if p.GetDiceSides() != 4 || p.GetBonus() != 3 {
		t.Errorf("Martial Arts strike damage = d%d%+d, want d4+3 (the modifier stays)", p.GetDiceSides(), p.GetBonus())
	}
}
