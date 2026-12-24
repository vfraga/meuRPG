package play

import (
	"context"
	"fmt"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/play/vitalsdiff"

	"github.com/jackc/pgx/v5"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/heldmsg"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollbonus"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollnote"
	"github.com/PuraFome/meuRPG/backend/internal/play/shaping"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The effects on a character count in every roll it makes (RN-22), in a combat and out of it:
// the checks of an RP scene, a puzzle's hint, the search for traps, the saving throws a scene
// asks. Out of a combat the character's record is a row of character_effects.

// outsideModeOf works out the mode, the dice and the hidden origins of a roll of a character
// that is not a combatant of a running combat.
func (s *Service) outsideModeOf(ctx context.Context, tx pgx.Tx, campaignID, characterID, skillKey, ability string, check bool) (checkMode, error) {
	rows, err := s.queriesIn(tx).ListCharacterEffects(ctx, []string{characterID})
	if err != nil {
		return checkMode{}, fmt.Errorf("list the character's effects: %w", err)
	}
	level, down, err := s.outsideVitals(ctx, tx, campaignID, characterID)
	if err != nil {
		return checkMode{}, err
	}
	untrained := s.wearsUntrainedArmor(ctx, tx, campaignID, characterID)
	down = down && !check
	if len(rows) == 0 && level == 0 && !untrained && !down {
		return checkMode{}, nil
	}
	of := outsideEffectsOf(rows, skillKey, check)
	of.creature.Exhaustion, of.creature.ArmorUntrained = level, untrained
	of.creature = advantage.Down(of.creature, down)
	sources := combat.SaveMode(combat.SaveScene{Creature: of.creature, Ability: ability, Check: check, EffectVisible: true})
	hide := advantage.HideFor(of.hiddenConds, of.hiddenAny)
	fail := advantage.AutoFail(of.creature, ability, check, down, s.conditionNames, hide)
	return checkMode{Mode: combat.Resolve(sources), Sources: sources, Dice: of.dice, Bonuses: of.bonuses, hide: hide, Fail: fail}, nil
}

// outsideVitals are a character's exhaustion level and whether it is at 0 hit points; no vitals, neither.
func (s *Service) outsideVitals(ctx context.Context, tx pgx.Tx, campaignID, characterID string) (int, bool, error) {
	v, err := s.vitalsRead(ctx, tx, campaignID, characterID)
	if connect.CodeOf(err) == connect.CodeNotFound {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return int(v.GetExhaustionLevel()), vitalsdiff.IsDown(v), nil
}

// outsideTrapCreature is what a trap reads about a character out of a combat: its effects' conditions
// and the down fact, with the sources of a hidden effect (never the unconscious of 0 hit points).
func (s *Service) outsideTrapCreature(ctx context.Context, tx pgx.Tx, campaignID, characterID string) (combat.Creature, func(combat.Source) bool, error) {
	rows, err := s.queriesIn(tx).ListCharacterEffects(ctx, []string{characterID})
	if err != nil {
		return combat.Creature{}, nil, fmt.Errorf("list the character's effects: %w", err)
	}
	_, down, err := s.outsideVitals(ctx, tx, campaignID, characterID)
	if err != nil {
		return combat.Creature{}, nil, err
	}
	of := outsideEffectsOf(rows, "", false)
	of.hiddenConds = slices.DeleteFunc(of.hiddenConds, func(k string) bool { return down && k == unconscious })
	return advantage.Down(of.creature, down), advantage.HideFor(of.hiddenConds, of.hiddenAny), nil
}

// wearsUntrainedArmor says the character wears armor or a shield it is not proficient with, which
// counts in its rolls out of a combat as in one. A sheet that cannot be read adds no circumstance.
func (s *Service) wearsUntrainedArmor(ctx context.Context, tx pgx.Tx, campaignID, characterID string) bool {
	sheet, err := s.roster.CombatSheet(ctx, tx, campaignID, characterID)
	return err == nil && sheet.Traits.ArmorUntrained
}

// outsideEffects is what the effects on a character out of a combat give to a roll.
type outsideEffects struct {
	creature    combat.Creature
	hiddenConds []string
	hiddenAny   bool
	dice        []effectDie
	bonuses     []rollbonus.Bonus
}

// outsideEffectsOf reads the effects on a character out of a combat for a check or a saving throw.
func outsideEffectsOf(rows []playdb.CharacterEffect, skillKey string, check bool) outsideEffects {
	var of outsideEffects
	applies := rules.RollAppliesSave
	if check {
		applies = rules.RollAppliesCheck
	}
	var shown []string // conditions a visible effect gives
	for _, r := range rows {
		mods := modifiersOf(r.Modifiers)
		ability, _ := shaping.CheckKey(skillKey)
		n := combat.RollBonus(mods, applies, ability)
		if check {
			n += combat.CheckBonus(mods, skillKey)
		}
		if n != 0 {
			of.bonuses = append(of.bonuses, rollbonus.Bonus{Key: r.SourceKey, Value: n, Hidden: !r.PlayerVisible, OwnerOnly: r.Audience == audienceOwner})
		}
		of.creature.Conditions = append(of.creature.Conditions, r.ConditionKeys...)
		combat.AddAbilityEffects(&of.creature, mods)
		for _, d := range combat.EffectDice(r.SourceKey, mods, applies) {
			of.dice = append(of.dice, effectDie{Key: d.Source, Faces: d.Faces, Sign: d.Sign, Hidden: !r.PlayerVisible, Once: d.Once, EffectID: r.ID, CharacterID: r.CharacterID})
		}
		if !r.PlayerVisible {
			of.hiddenAny = true
			of.hiddenConds = append(of.hiddenConds, r.ConditionKeys...)
		} else {
			shown = append(shown, r.ConditionKeys...)
		}
	}
	of.hiddenConds = onlyHidden(of.hiddenConds, shown)
	return of
}

// modifiersOf reads the modifiers of an effect's record.
func modifiersOf(body []byte) []rules.EffectModifier {
	st := playdb.CombatantState{Modifiers: body}
	return effectModifiers(st)
}

// withEffectDice rolls the dice the effects add to the roll (the app rolls them) and returns the
// bonus with them: Bênção's d4 on a saving throw. The dice and where they came from are kept for
// the sources of the roll. The run that answers a held roll takes, for each die, the face kept with the question.
func (s *Service) withEffectDice(ctx context.Context, in rollInput, typed []int32, cm *checkMode, bonus int) (int, error) {
	for _, b := range cm.Bonuses {
		bonus += b.Value
	}
	if len(cm.Dice) == 0 {
		return bonus, nil
	}
	if a, answering := heldReplyOf(ctx); answering {
		cm.Dice, typed, in.inApp = heldmsg.Counted(cm.Dice, keptDie, a.dice, typed, in.inApp)
	}
	rolled, delta, err := s.rollEffectDice(in, cm.Dice, typed)
	if err != nil {
		return bonus, err
	}
	cm.Rolled = rolled
	for _, d := range rolled {
		cm.kept = append(cm.kept, keptDie(d))
	}
	return bonus + delta, nil
}

// keptDie is what a held roll keeps of a die an effect added.
func keptDie(d effectDie) heldmsg.KeptDie {
	return heldmsg.KeptDie{
		EffectID: d.EffectID, CharacterID: d.CharacterID, ManeuverResource: d.ManeuverResource,
		Key: d.Key, Faces: d.Faces, Sign: d.Sign, Face: clamp32(d.Face, 0, 100),
	}
}

// shownCheck writes the sources of a check or a saving throw: the mode's, and each die an
// effect added ("Bênção +1d4: 3"). What an effect the master hides gives reads "Outra fonte" to a
// player; the master, who may answer a player's held roll, reads everything.
func (cm checkMode) shownCheck(names func(string) string, master bool) []*playv1.AdvantageSource {
	hide := cm.hide
	if master {
		hide = nil
	}
	out := append(advantage.ShownSourcesHiding(cm.Sources, names, hide), rollbonus.Sources(cm.Bonuses, names, master, true)...)
	return append(out, effectDieSources(cm.Rolled, names, master)...)
}

// effectNotes are what the effects added to a check, as the notes a roll keeps: each flat bonus and each die with its effect's
// name, hidden from the player when the master hides the effect.
func (cm checkMode) effectNotes(names func(string) string) []rollnote.Note {
	var out []rollnote.Note
	for _, b := range cm.Bonuses {
		out = append(out, rollnote.Bonus(names(b.Key), b.Value, b.Hidden))
	}
	for _, d := range cm.Rolled {
		out = append(out, rollnote.Note{Kind: rollnote.EffectBonus, Label: names(d.Key), Die: rollnote.DieText(d.Sign, d.Faces, d.Face)}.Judged(d.Hidden))
	}
	return out
}

// effectDieSources writes the dice an effect added to a roll as sources ("Bênção +1d4: 3"). What an
// effect the master hides gives reads "Outra fonte" to a player; the master reads the name.
func effectDieSources(dd []effectDie, names func(string) string, master bool) []*playv1.AdvantageSource {
	var out []*playv1.AdvantageSource
	for _, d := range dd {
		name := names(d.Key)
		if d.Hidden && !master {
			name = "Outra fonte"
		}
		out = append(out, &playv1.AdvantageSource{
			Kind: playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_EFFECT_DIE, TextPt: name + " " + rollnote.DieText(d.Sign, d.Faces, d.Face),
		})
	}
	return out
}

// outsideSaveDice are the dice the effects on a character out of a combat add to its saving
// throws (Bênção, Perdição), for a trap that fires on it.
func (s *Service) outsideSaveDice(ctx context.Context, tx pgx.Tx, characterID string) ([]effectDie, error) {
	rows, err := s.queriesIn(tx).ListCharacterEffects(ctx, []string{characterID})
	if err != nil {
		return nil, fmt.Errorf("list the character's effects: %w", err)
	}
	var out []effectDie
	for _, r := range rows {
		for _, d := range combat.EffectDice(r.SourceKey, modifiersOf(r.Modifiers), rules.RollAppliesSave) {
			out = append(out, effectDie{Key: d.Source, Faces: d.Faces, Sign: d.Sign, Hidden: !r.PlayerVisible, Once: d.Once, EffectID: r.ID, CharacterID: r.CharacterID})
		}
	}
	return out, nil
}

// outsideSaveBonus is the flat bonus the effects on a character out of a combat add to its saving
// throws (a table spell's roll_bonus), for a trap that fires on it.
func (s *Service) outsideSaveBonus(ctx context.Context, tx pgx.Tx, characterID, ability string) (int, error) {
	rows, err := s.queriesIn(tx).ListCharacterEffects(ctx, []string{characterID})
	if err != nil {
		return 0, fmt.Errorf("list the character's effects: %w", err)
	}
	n := 0
	for _, r := range rows {
		n += combat.RollBonus(modifiersOf(r.Modifiers), rules.RollAppliesSave, ability)
	}
	return n, nil
}
