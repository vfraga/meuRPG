package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The last roads on which a held question stayed open after no answer could be given, so the turn could not end (#1587;
// RN-31, RN-35): a waiting roll is answered or ends, a window can always be answered or passed, and a question with no answer
// left ends by itself, with the Inspiration given back once.

// mustHaveEnded stops the test when the question is still open, and says which road left it so; then it checks that the
// question is listed for nobody and the Inspiration it spent is back once.
func mustHaveEnded(t *testing.T, party *favorParty, holdID, road string, spent bool) {
	t.Helper()
	if party.holdExists(t, holdID) {
		t.Fatalf("%s: the question %s is still open, and no answer to it can be given", road, holdID)
	}
	wantEndedOnce(t, party, holdID, spent)
}

// mustStillWait stops the test when a question that can still be answered is gone.
func mustStillWait(t *testing.T, party *favorParty, holdID, what string) {
	t.Helper()
	if !party.holdExists(t, holdID) {
		t.Fatalf("%s: the question %s is gone, though it can still be answered", what, holdID)
	}
}

// --- road 1: the character is marked dead from its page ---

// markedDead is the master marking the character dead on its page.
func (a *armed) markedDead(t *testing.T, c *charactersv1.Character) {
	t.Helper()
	if _, err := a.master.characters.MarkCharacterDead(t.Context(), connect.NewRequest(&charactersv1.MarkCharacterDeadRequest{
		CampaignId: a.campaignID, CharacterId: c.GetId(),
	})); err != nil {
		t.Fatalf("MarkCharacterDead(%s) error = %v", c.GetName(), err)
	}
}

// deadScene is a question of Toren's that waits: how it is answered, and how the turn goes on once it is gone.
type deadScene struct {
	name  string
	spent bool
	ask   func(t *testing.T) (a *armed, holdID string, goOn func(t *testing.T))
	face  int32 // a Lucky reroll the question takes
}

// offerQuestion is the Lucky question of Toren's opportunity attack on the Goblin that walks away on its turn.
func offerQuestion(t *testing.T) (*armed, string, func(t *testing.T)) {
	t.Helper()
	f := newHalflingFavorFight(t)
	e := f.onTurnOf(t, f.e, "Goblin")
	if _, err := f.frozenMove(t, f.master, "Goblin", 7, 3); err != nil {
		t.Fatalf("the Goblin's move: %v", err)
	}
	offers := f.get(t, f.master).GetOpportunityOffers()
	if len(offers) != 1 || offers[0].GetReactorId() != f.id(t, "Toren") {
		t.Fatalf("the offers = %v, want Toren's", offers)
	}
	f.give(t, f.toren)
	f.h.roller.queue(1, 1)
	res, err := f.strikeOffer(t, f.caio, e, "Toren", battleaxe, "Goblin", offers[0].GetId(), func(r *playv1.RollAttackRequest) {
		inAppRoll(r)
		r.SpendFavor = true
	})
	id := res.GetHeldRollOffer().GetHoldId()
	if err != nil || id == "" || f.rows(t) != 0 {
		t.Fatalf("the offer's attack = %v, %v; want the Lucky question with the Inspiration spent", res, err)
	}
	return f.armed, id, func(t *testing.T) {
		t.Helper()
		f.passOffers(t, e)
		wantMasterPassesTheTurn(t, f.armed, e)
	}
}

// passOffers has the master decline the offers that still wait.
func (f *favorFight) passOffers(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	for _, o := range f.get(t, f.master).GetOpportunityOffers() {
		if _, err := f.master.combat.DeclineOpportunity(t.Context(), connect.NewRequest(&playv1.DeclineOpportunityRequest{
			CampaignId: f.campaignID, EncounterId: e.GetId(), OpportunityOfferId: o.GetId(), IdempotencyKey: newKey(),
		})); err != nil {
			t.Errorf("the master's decline error = %v", err)
		}
	}
}

// readiedQuestion is the Lucky question of Toren's readied attack.
func readiedQuestion(t *testing.T) (*armed, string, func(t *testing.T)) {
	t.Helper()
	q := askReadied(t, readiedAxe)
	return q.armed, q.holdID, func(t *testing.T) {
		t.Helper()
		if q.readiedOpen(t, q.caster.label) {
			q.mustAnswer(t, q.master, q.e, q.windowID, passAnswer)
		}
		wantMasterPassesTheTurn(t, q.armed, q.e)
	}
}

// deathQuestion is the Lucky question of Toren's death save.
func deathQuestion(t *testing.T) (*armed, string, func(t *testing.T)) {
	t.Helper()
	a, e, id := askedDeathSave(t)
	return a, id, func(t *testing.T) {
		t.Helper()
		if byLabel(t, a.get(t, a.master), "Toren").GetDeathSaveDue() {
			t.Error("the dead Toren still owes a death save")
		}
		wantMasterPassesTheTurn(t, a, e)
	}
}

var deadScenes = []deadScene{
	{"its opportunity attack", true, offerQuestion, 2},
	{"its readied use", true, readiedQuestion, 2},
	{"its death save", false, deathQuestion, 10},
}

func TestAQuestionEndsWhenItsCharacterIsMarkedDead(t *testing.T) {
	t.Parallel()
	for _, s := range deadScenes {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			a, id, goOn := s.ask(t)
			party := favorPartyOf(t, a)
			a.markedDead(t, a.toren)
			mustHaveEnded(t, party, id, "marked dead with "+s.name+" waiting", s.spent)
			goOn(t)
			wantEndedOnce(t, party, id, s.spent)
		})
	}
}

// Another character's death leaves the question, and its answer is accepted.
func TestAQuestionStaysWhenAnotherCharacterIsMarkedDead(t *testing.T) {
	t.Parallel()
	for _, s := range deadScenes {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			a, id, _ := s.ask(t)
			a.markedDead(t, a.pens)
			mustStillWait(t, favorPartyOf(t, a), id, "another character marked dead")
			if _, err := a.answerHeldRoll(t, a.caio, id, luckyAnswer(s.face)); err != nil {
				t.Errorf("the answer of the question error = %v", err)
			}
		})
	}
}

func TestACharacterMarkedDeadOwesNoDeathSaveAndItsTurnEnds(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t) // Toren acts
	a.correct(t, a.toren, hpIs(0))
	a.markedDead(t, a.toren)
	if byLabel(t, a.get(t, a.master), "Toren").GetDeathSaveDue() {
		t.Error("the dead Toren owes a death save")
	}
	wantMasterPassesTheTurn(t, a, e)
}

func TestMarkingDeadWithNothingHeldWorks(t *testing.T) {
	t.Parallel()
	t.Run("no combat open", func(t *testing.T) {
		t.Parallel()
		a := newArmed(t)
		a.markedDead(t, a.toren)
	})
	t.Run("a combat with nothing held", func(t *testing.T) {
		t.Parallel()
		a := newArmed(t)
		e := a.threeAndAGoblin(t)
		a.markedDead(t, a.pens)
		wantMasterPassesTheTurn(t, a, e)
	})
}

// --- the saving throws of the dead ---

// concentrationSaveAsked is Pensantus, a halfling who concentrates on Teia, hit and asked a concentration save that shows a 1.
func concentrationSaveAsked(t *testing.T) (*armed, *playv1.Encounter, *charactersv1.Character, string) {
	t.Helper()
	a, e := concentratingHitOn(t, newCastersOf(t, 3, "race:halfling"), 6)
	w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	res, err := a.resolveConcentration(t, a.ana, e, w.GetId(), concentrationFace(1))
	id := res.GetHeldRollOffer().GetHoldId()
	if err != nil || id == "" {
		t.Fatalf("ResolveConcentrationSave() = %v, %v; want Lucky's question", res, err)
	}
	return a, e, a.pens, id
}

func wantNoSave(t *testing.T, a *armed, kind playv1.ReactionKind) {
	t.Helper()
	if w := a.windowOf(t, a.master, kind); w != nil {
		t.Fatalf("the window %v is still open", w)
	}
}

func TestTheDeadConcentratorOwesNoSaveAndItsConcentrationEnds(t *testing.T) {
	t.Parallel()
	a, e, c, id := concentrationSaveAsked(t)
	a.markedDead(t, c)
	wantNoSave(t, a, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	party := favorPartyOf(t, a)
	mustHaveEnded(t, party, id, "marked dead with a concentration save waiting", false)
	if got := byLabel(t, a.get(t, a.master), "Pensantus").GetConcentrationSpell(); got != "" {
		t.Errorf("the dead Pensantus concentrates on %q", got)
	}
	var lines int
	for _, r := range a.log(t, a.master, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_CONDITIONS_CHANGED && en.GetConcentrationEndedKey() == webSpell {
				lines++
			}
		}
	}
	if lines != 1 {
		t.Errorf("the log has %d lines of the concentration that ended, want 1", lines)
	}
	wantMasterPassesTheTurn(t, a, e)
}

func TestALivingCharacterKeepsItsConcentrationSaveWhenAnotherIsMarkedDead(t *testing.T) {
	t.Parallel()
	a, _, _, id := concentrationSaveAsked(t)
	a.markedDead(t, a.toren)
	mustStillWait(t, favorPartyOf(t, a), id, "another character marked dead")
	if a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE) == nil {
		t.Error("the living Pensantus's concentration save closed")
	}
}

// The master asked this save (he rolled it for Toren), so only the death ends it; another's death does not.
func TestTheDeadOweNoEffectSaveAndTheTurnEnds(t *testing.T) {
	t.Parallel()
	a, id := mastersEffectSave(t)
	party := favorPartyOf(t, a)
	a.markedDead(t, a.pens)
	mustStillWait(t, party, id, "another character marked dead")
	if a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE) == nil {
		t.Fatal("the living Toren's effect save closed")
	}
	a.markedDead(t, a.toren)
	wantNoSave(t, a, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	mustHaveEnded(t, party, id, "marked dead with an effect save waiting", false)
	wantMasterPassesTheTurn(t, a, a.get(t, a.master))
}

func TestWhatTheDeadConcentratedOnEndsForOthers(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, webSpell, []string{"Goblin"}, func(r *playv1.AddLastingEffectRequest) {
		a.rounds(t, 10, "Pensantus")(r)
		r.CasterId, r.Concentration = a.id(t, "Pensantus"), new(true)
	})
	const held = `SELECT count(*) FROM combatant_states WHERE source_key = $1`
	if n := a.count(t, held, webSpell); n != 1 {
		t.Fatalf("Teia's effects = %d, want 1", n)
	}
	a.markedDead(t, a.pens)
	if n := a.count(t, held, webSpell); n != 0 {
		t.Errorf("Teia's effects = %d after its caster was marked dead, want none", n)
	}
}

// --- road 2: a free reaction attack whose roller plays next ---

// freeReaction is Toren's reaction attack on the Goblin, with no offer and no window, waiting for Lucky's question on the
// turn of who.
func freeReaction(t *testing.T, who string) (*favorFight, *playv1.Encounter, string) {
	t.Helper()
	f := newHalflingFavorFight(t)
	e := f.onTurnOf(t, f.e, who)
	f.give(t, f.toren)
	f.h.roller.queue(1, 1)
	res, err := f.attackAs(t, f.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) {
		inAppRoll(r)
		r.SpendFavor = true
	}, true)
	id := res.GetHeldRollOffer().GetHoldId()
	if err != nil || id == "" || f.rows(t) != 0 {
		t.Fatalf("the reaction attack = %v, %v; want the Lucky question with the Inspiration spent", res, err)
	}
	return f, e, id
}

func TestTheQuestionOfAFreeReactionEndsWhenItsRollerIsOnTurn(t *testing.T) {
	t.Parallel()
	f, e, id := freeReaction(t, "Goblin") // Toren plays after it
	f.mustEndTurn(t, f.master, e)
	f.wantTurnOf(t, "Toren")
	mustHaveEnded(t, f.favorParty, id, "a free reaction whose roller is on turn", true)
	if err := f.endTurnOfToren(t, f.caio, newKey()); err != nil {
		t.Errorf("Toren's EndTurn() error = %v", err)
	}
	f.wantTurnOf(t, "Pensantus")
	wantEndedOnce(t, f.favorParty, id, true)
}

func TestTheQuestionOfAFreeReactionStaysWhileItsRollerIsOffTurn(t *testing.T) {
	t.Parallel()
	f, e, id := freeReaction(t, "Pensantus") // Brisa plays after him
	f.mustEndTurn(t, f.master, e)
	mustStillWait(t, f.favorParty, id, "a turn passed to another combatant")
	if _, err := f.answerHeldRoll(t, f.caio, id, luckyAnswer(2)); err != nil {
		t.Errorf("the answer of the reaction attack error = %v", err)
	}
}

// An offer's question that the player's answer cannot use now (total cover) stays, and the master may still answer it.
func TestAnOfferQuestionStaysWhenCoverRefusesThePlayersAnswer(t *testing.T) {
	t.Parallel()
	a, id, _ := offerQuestion(t)
	e := a.get(t, a.master)
	if _, err := a.master.combat.SetCombatantCover(t.Context(), connect.NewRequest(&playv1.SetCombatantCoverRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(),
		Cover: playv1.CoverDegree_COVER_DEGREE_TOTAL,
	})); err != nil {
		t.Fatalf("SetCombatantCover(Goblin) error = %v", err)
	}
	if _, err := a.answerHeldRoll(t, a.caio, id, luckyAnswer(2)); err == nil {
		t.Fatal("the player's answer was accepted behind total cover")
	}
	mustStillWait(t, favorPartyOf(t, a), id, "a player's answer refused for total cover")
	a.h.afterThePlayersChance()
	if _, err := a.answerHeldRoll(t, a.master, id, luckyAnswer(2)); err != nil {
		t.Errorf("the master's answer error = %v", err)
	}
}

// --- road 3: a character at 0 hit points comes up while its death save waits ---

// savingAtZero has Toren, a halfling at 0 hit points, roll a 1 on his death save: the Lucky question waits. Brisa holds a
// potion and stands next to him.
func savingAtZero(t *testing.T, a *armed, players map[string]int32) (*playv1.Encounter, string) {
	t.Helper()
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3},
		players: players,
		reveal:  []string{"Goblin"},
		at:      map[string][2]int32{"Toren": {3, 3}, "Brisa": {3, 4}, "Goblin": {4, 3}, "Pensantus": {10, 3}},
	})
	a.correct(t, a.toren, hpIs(0))
	e = a.mustEndTurn(t, a.master, e)
	res, err := a.deathSave(t, a.caio, e, "Toren", deathFace(1))
	id := res.GetHeldRollOffer().GetHoldId()
	if err != nil || id == "" {
		t.Fatalf("RollDeathSave() = %v, %v; want Lucky's question", res, err)
	}
	return e, id
}

// afterBrisa puts Toren alone on the turn after Brisa's.
var afterBrisa = map[string]int32{"Brisa": 18, "Toren": 10, "Pensantus": 5}

// saveTorenSheet saves Toren's sheet changed by edit, as the master.
func (a *armed) saveTorenSheet(t *testing.T, name string, edit func(*charactersv1.FullSheet)) {
	t.Helper()
	a.saveSheet(t, a.caio, a.toren, name, edit)
}

// saveSheet saves a player's sheet changed by edit, as the master.
func (a *armed) saveSheet(t *testing.T, owner *user, c *charactersv1.Character, name string, edit func(*charactersv1.FullSheet)) {
	t.Helper()
	cur := owner.character(t, c)
	sheet := cur.GetSheet()
	edit(sheet.GetFull())
	if _, err := a.master.characters.UpdateCharacter(t.Context(), connect.NewRequest(&charactersv1.UpdateCharacterRequest{
		CampaignId: a.campaignID, CharacterId: c.GetId(), Revision: cur.GetRevision(), Name: name, Sheet: sheet,
	})); err != nil {
		t.Fatalf("UpdateCharacter(%s) error = %v", name, err)
	}
}

// cameUp checks Toren is above 0, his question ended and he may attack.
func cameUp(t *testing.T, a *armed, e *playv1.Encounter, id, road string) {
	t.Helper()
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got == 0 {
		t.Fatalf("%s: Toren is still at 0 hit points", road)
	}
	mustHaveEnded(t, favorPartyOf(t, a), id, road, false)
	if _, err := a.attack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(2)); err != nil {
		t.Errorf("%s: Toren's attack error = %v, want it accepted", road, err)
	}
}

// wantParts has each player end their part of the turn that runs.
func wantParts(t *testing.T, a *armed, e *playv1.Encounter, parts map[string]*user) {
	t.Helper()
	for label, u := range parts {
		if _, err := a.endPart(t, u, e, label); err != nil {
			t.Errorf("EndTurn(%s's part) error = %v", label, err)
		}
	}
}

// jointSave is savingAtZero with Toren and Brisa in one joint turn, Brisa with a healing potion.
func jointSave(t *testing.T) (*stocked, *playv1.Encounter, string) {
	t.Helper()
	a := newCastersOf(t, 3, "race:halfling")
	a.bri = a.withItems(t, a.bri, potionCommon)
	// The faces give both 18.
	e, id := savingAtZero(t, a, map[string]int32{"Pensantus": 20, "Toren": 16, "Brisa": 14})
	if got := group(a.get(t, a.master)); got != "Brisa,Toren" && got != "Toren,Brisa" {
		t.Fatalf("the turn's group = %q, want Toren and Brisa together", got)
	}
	return &stocked{a}, e, id
}

func TestADeathSaveQuestionEndsWhenACompanionsPotionBringsTheCharacterUp(t *testing.T) {
	t.Parallel()
	s, e, id := jointSave(t)
	s.mustUse(t, s.bia, s.bri, potionCommon, giveTo(s.toren))
	cameUp(t, s.armed, e, id, "a companion's potion")
	wantParts(t, s.armed, e, map[string]*user{"Toren": s.caio, "Brisa": s.bia})
	wantEndedOnce(t, favorPartyOf(t, s.armed), id, false)
}

func TestADeathSaveQuestionStaysWhenTheCompanionDrinksThePotion(t *testing.T) {
	t.Parallel()
	s, _, id := jointSave(t)
	s.mustUse(t, s.bia, s.bri, potionCommon)
	mustStillWait(t, favorPartyOf(t, s.armed), id, "a companion's own potion")
	if _, err := s.answerHeldRoll(t, s.caio, id, luckyAnswer(10)); err != nil {
		t.Errorf("the answer of the death save error = %v", err)
	}
}

func TestADeathSaveQuestionEndsWhenASheetEditRaisesTheMaximum(t *testing.T) {
	t.Parallel()
	a := newCastersOf(t, 3, "race:halfling")
	e, id := savingAtZero(t, a, afterBrisa)
	a.saveTorenSheet(t, "Toren", func(s *charactersv1.FullSheet) { s.BaseScores.Constitution += 2 })
	cameUp(t, a, e, id, "a sheet edit that raises the maximum")
	wantParts(t, a, e, map[string]*user{"Toren": a.caio})
	wantEndedOnce(t, favorPartyOf(t, a), id, false)
}

func TestADeathSaveQuestionStaysWhenASheetEditKeepsTheMaximum(t *testing.T) {
	t.Parallel()
	a := newCastersOf(t, 3, "race:halfling")
	_, id := savingAtZero(t, a, afterBrisa)
	a.saveTorenSheet(t, "Toren Pé Leve", func(*charactersv1.FullSheet) {})
	mustStillWait(t, favorPartyOf(t, a), id, "a sheet edit of the name")
	if _, err := a.answerHeldRoll(t, a.caio, id, luckyAnswer(10)); err != nil {
		t.Errorf("the answer of the death save error = %v", err)
	}
}

func TestADeathSaveQuestionEndsWhenALevelUpBringsTheCharacterUp(t *testing.T) {
	t.Parallel()
	a := newCastersOf(t, 3, "race:halfling")
	// Level 1 with the XP of level 2, so that there is a level to take.
	a.saveTorenSheet(t, "Toren", func(s *charactersv1.FullSheet) {
		s.Classes = []*charactersv1.ClassLevel{classLevel("class:fighter", 1, "")}
		s.FeatureChoiceKeys = styleOf("class:fighter", 1, nil)
		s.ExperiencePoints = 300
		s.BaseScores = &rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}
	})
	e, id := savingAtZero(t, a, afterBrisa)
	torenLevels(t, a)
	cameUp(t, a, e, id, "a level-up")
	wantParts(t, a, e, map[string]*user{"Toren": a.caio})
	wantEndedOnce(t, favorPartyOf(t, a), id, false)
}

// A pick that raises Constitution raises the maximum, so the character comes up and owes no death save. The open choice is a
// half-elf's: the stored sheet is made one, with its abilities still to pick, after the halfling's question is asked.
func TestADeathSaveQuestionEndsWhenACompletedChoiceRaisesTheMaximum(t *testing.T) {
	t.Parallel()
	a := newCastersOf(t, 3, "race:halfling")
	e, id := savingAtZero(t, a, afterBrisa)
	a.execSQL(t, `UPDATE characters SET sheet = jsonb_set(jsonb_set(sheet #- '{full,subrace_key}', '{full,race_key}', '"race:half-elf"'),
		'{full,base_scores,constitution}', '13') WHERE id = $1`, a.toren.GetId())
	if _, err := a.caio.characters.CompleteCharacterChoices(t.Context(), connect.NewRequest(&charactersv1.CompleteCharacterChoicesRequest{
		CampaignId: a.campaignID, CharacterId: a.toren.GetId(), ExpectedRevision: a.caio.character(t, a.toren).GetRevision(),
		Picks: []*charactersv1.ChoicePick{{ChoiceKey: rules.AbilityChoiceKey("race:half-elf"), OptionKeys: []string{"ability:con", "ability:dex"}}},
	})); err != nil {
		t.Fatalf("CompleteCharacterChoices() error = %v", err)
	}
	cameUp(t, a, e, id, "a completed choice that raises the maximum")
	wantParts(t, a, e, map[string]*user{"Toren": a.caio})
	wantEndedOnce(t, favorPartyOf(t, a), id, false)
}

// --- road 4: a readied use refused for another reason than a fallen target ---

// refusedUse makes the readied use impossible while its question waits.
type refusedUse struct {
	name   string
	caster readiedCaster
	refuse func(t *testing.T, q *readiedAsk)
}

var refusedUses = []refusedUse{
	{"the target moved out of reach", readiedAxe, func(t *testing.T, q *readiedAsk) {
		t.Helper()
		q.execSQL(t, `UPDATE combatants SET grid_col = 12, grid_row = 8 WHERE label = 'Goblin'`)
	}},
	{"the weapon left the sheet", readiedAxe, func(t *testing.T, q *readiedAsk) {
		t.Helper()
		q.saveTorenSheet(t, "Toren", func(s *charactersv1.FullSheet) { s.WeaponKeys = nil })
	}},
	{"the readied cantrip left the sheet", readiedCantrip, func(t *testing.T, q *readiedAsk) {
		t.Helper()
		q.saveSheet(t, q.ana, q.pens, "Pensantus", func(s *charactersv1.FullSheet) { s.CantripKeys = nil })
	}},
	{"the target of the readied spell is behind total cover", readiedBolt, func(t *testing.T, q *readiedAsk) {
		t.Helper()
		if _, err := q.master.combat.SetCombatantCover(t.Context(), connect.NewRequest(&playv1.SetCombatantCoverRequest{
			CampaignId: q.campaignID, EncounterId: q.e.GetId(), CombatantId: q.id(t, "Goblin"), IdempotencyKey: newKey(),
			Cover: playv1.CoverDegree_COVER_DEGREE_TOTAL,
		})); err != nil {
			t.Fatalf("SetCombatantCover(Goblin) error = %v", err)
		}
	}},
}

func TestARefusedReadiedUseEndsItsQuestionAndTheWindowCanBePassed(t *testing.T) {
	t.Parallel()
	for _, r := range refusedUses {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			q := askReadied(t, r.caster)
			r.refuse(t, q)
			mustStillWait(t, q.party, q.holdID, "before the answer")
			if _, err := q.answerHeldRoll(t, r.caster.player(q.armed), q.holdID, luckyAnswer(2)); err == nil {
				t.Fatal("the answer was accepted, want the use refused")
			}
			mustHaveEnded(t, q.party, q.holdID, "a refused use: "+r.name, true)
			if !q.readiedOpen(t, r.caster.label) {
				t.Fatal("the READIED window closed with the question")
			}
			windowWays[0].do(t, q) // "Deixar passar"
			wantEndedOnce(t, q.party, q.holdID, true)
			wantMasterPassesTheTurn(t, q.armed, q.e)
		})
	}
}

// A die typed wrong is refused and another try can fix it: the question and the window stay.
func TestAReadiedQuestionStaysAfterAWrongTypedDie(t *testing.T) {
	t.Parallel()
	q := askReadied(t, readiedAxe)
	_, err := q.answerHeldRoll(t, q.caio, q.holdID, luckyAnswer(25))
	wantCode(t, "a typed face of 25", err, connect.CodeInvalidArgument)
	mustStillWait(t, q.party, q.holdID, "a wrong typed die")
	if !q.readiedOpen(t, q.caster.label) {
		t.Fatal("the READIED window closed on a wrong typed die")
	}
	if _, err := q.answerHeldRoll(t, q.caio, q.holdID, luckyAnswer(2)); err != nil {
		t.Fatalf("the second answer error = %v", err)
	}
	if got := q.readiedStatus(t, q.caster.label); got != readiedFired {
		t.Errorf("rows after the answer = %q, want fired", got)
	}
}
