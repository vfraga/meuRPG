package leaktest

import (
	"slices"
	"strconv"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A reaction's line follows the log's rule for a hidden combatant whichever side of it is hidden: a Counterspell against a
// caster the master hid is a line of the reactor's own player and of the master, then and after the caster is shown again. With
// the caster shown, Ana reads the line and is told the log changed, which is the control.
func TestRN10_AReactionLineFollowsTheRuleForAHiddenOtherSide(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		t.Run("caster hidden "+strconv.FormatBool(hidden), func(t *testing.T) { counterspellLineOf(t, hidden) })
	}
}

func counterspellLineOf(t *testing.T, hidden bool) {
	t.Helper()
	w := newWorld(t)
	ctx := t.Context()
	m := w.master
	w.withoutFog()
	mage := w.reactionFight()
	sheet := w.fullSheet("class:wizard", "race:human", 5)
	sheet.GetFull().PreparedSpellKeys = []string{"spell:counterspell"}
	now := must(m.characters.GetCharacter(ctx, rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId()}))).GetCharacter()
	must(m.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: now.GetId(), Revision: now.GetRevision(), Name: now.GetName(), Sheet: sheet,
	})))
	w.passTurnsTo(mage.GetId())
	must(m.combat.CastSpell(ctx, rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CasterId: mage.GetId(), SpellKey: "spell:magic-missile", Slot: &playv1.SpellSlot{Level: 1},
		IdempotencyKey: newKey(), Targets: []*playv1.SpellTarget{{CombatantId: w.combatant(w.toren).GetId(), Darts: 3}},
	})))
	win := windowOfKind(w.caio, w, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	if win == nil {
		t.Fatal("Caio has no Counterspell window")
	}
	w.checkReactionLine(t, mage, hidden, "Contramágica", func() {
		must(m.combat.AnswerReaction(ctx, rq(&playv1.AnswerReactionRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), WindowId: win.GetId(), Answer: playv1.ReactionChoice_REACTION_CHOICE_USE,
			Slot: &playv1.SpellSlot{Level: 3}, IdempotencyKey: newKey(),
		})))
	})
}

// A concentration save follows the same rule: what dealt the damage is the other side of its line.
func TestRN10_AConcentrationSavesLineFollowsTheRuleForAHiddenDamager(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		t.Run("damager hidden "+strconv.FormatBool(hidden), func(t *testing.T) { concentrationLineOf(t, hidden) })
	}
}

func concentrationLineOf(t *testing.T, hidden bool) {
	t.Helper()
	w := newWorld(t)
	w.withoutFog()
	toren, bandit := w.banditsTurn()
	w.hurtToren(toren, bandit)
	win := windowOfKind(w.caio, w, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	if win == nil {
		t.Fatal("Caio has no concentration save to roll")
	}
	w.checkReactionLine(t, bandit, hidden, "manteve a concentração em", func() {
		must(w.caio.combat.ResolveConcentrationSave(t.Context(), rq(&playv1.ResolveConcentrationSaveRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), WindowId: win.GetId(), IdempotencyKey: newKey(), Roll: &playv1.ResolveConcentrationSaveRequest_D20Face{D20Face: 20},
		})))
	})
}

// withoutFog takes the fog off the map of the combat, so that Ana sees the fight.
func (w *world) withoutFog() {
	fog := false
	must(w.master.maps.SetMapFog(w.t.Context(), rq(&mapsv1.SetMapFogRequest{CampaignId: w.campaign, MapId: w.fogMap, FogEnabled: &fog})))
}

// checkReactionLine hides the other side when asked, answers Toren's reaction and checks who hears of its line and who reads it:
// the master and Caio always, Ana only when the other side was shown. The table screen shows no line of a reaction.
func (w *world) checkReactionLine(t *testing.T, other *playv1.Combatant, hidden bool, line string, answer func()) {
	t.Helper()
	w.checkReactionLineOf(t, other, hidden, !hidden, line, answer)
}

// checkReactionLineOf is checkReactionLine with what Ana reads and is told said apart.
func (w *world) checkReactionLineOf(t *testing.T, other *playv1.Combatant, hidden, anaReads bool, line string, answer func()) {
	t.Helper()
	setHidden := func(h bool) {
		must(w.master.combat.SetCombatantHidden(t.Context(), rq(&playv1.SetCombatantHiddenRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: other.GetId(), IdempotencyKey: newKey(), Hidden: h})))
	}
	check := func(when string) {
		t.Helper()
		for p, want := range map[*person]bool{w.master: true, w.caio: true, w.ana: anaReads} {
			if got := contains(w.reads(p)[1].body, line); got != want {
				t.Errorf("%s: %s reads the line = %v, want %v", when, p.name, got, want)
			}
		}
	}
	setHidden(hidden)
	ana := w.watchStream(w.ana)
	w.settle(ana)
	n := ana.count()
	answer()
	w.settle(ana)
	if told := slices.ContainsFunc(ana.since(n), func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetCombatLogChanged() != nil }); told != anaReads {
		t.Errorf("Ana is told the log changed = %v", told)
	}
	check("at the answer")
	setHidden(false)
	check("after the other side is shown")
}

// Cutting Words is the exception: its line names the bard alone, so the others read it, and are told of it, whatever the master
// hides of the roller.
func TestRN10_ACuttingWordsLineAndHintReachEveryoneWhateverTheRollerHides(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		t.Run("roller hidden "+strconv.FormatBool(hidden), func(t *testing.T) { cuttingWordsLineOf(t, hidden) })
	}
}

func cuttingWordsLineOf(t *testing.T, hidden bool) {
	t.Helper()
	w := newWorld(t)
	ctx := t.Context()
	w.withoutFog()
	toren, bandit := w.banditsTurn()
	sheet := w.fullSheet("class:bard", "race:human", 3)
	sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:lore"}
	now := must(w.master.characters.GetCharacter(ctx, rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId()}))).GetCharacter()
	must(w.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: now.GetId(), Revision: now.GetRevision(), Name: now.GetName(), Sheet: sheet,
	})))
	ask := charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL
	must(w.master.characters.SetCuttingWords(ctx, rq(&charactersv1.SetCuttingWordsRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId(), Ask: &ask})))
	must(w.master.combat.RollAttack(ctx, rq(&playv1.RollAttackRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), AttackerId: bandit.GetId(), AttackKey: w.firstAttack(bandit), TargetId: toren.GetId(), IdempotencyKey: newKey(),
		Roll: &playv1.RollAttackRequest_D20Face{D20Face: 15},
	})))
	win := windowOfKind(w.caio, w, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
	if win == nil {
		t.Fatal("Caio has no Cutting Words window")
	}
	w.checkReactionLineOf(t, bandit, hidden, true, "Palavras de Interrupção", func() {
		must(w.caio.combat.AnswerReaction(ctx, rq(&playv1.AnswerReactionRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), WindowId: win.GetId(), Answer: playv1.ReactionChoice_REACTION_CHOICE_USE,
			Roll: &playv1.AnswerReactionRequest_RollInApp{RollInApp: true}, IdempotencyKey: newKey(),
		})))
	})
}
