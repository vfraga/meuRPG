package play

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollbonus"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The mode of the ability checks and saving throws a player rolls outside the attacks
// of a turn: the checks of an RP scene, a puzzle's hint, the search for traps (SRD 5.1,
// "Advantage and Disadvantage", Conditions). The conditions and the states live on the
// combatants, so a character in a running combat has them, and one outside a combat
// rolls a normal d20.

// skillAbilities are the abilities of the SRD's skills.
var skillAbilities = map[string]string{
	"skill:acrobatics": "dex", "skill:animal-handling": "wis", "skill:arcana": "int", "skill:athletics": "str",
	"skill:deception": "cha", "skill:history": "int", "skill:insight": "wis", "skill:intimidation": "cha",
	"skill:investigation": "int", "skill:medicine": "wis", "skill:nature": "int", "skill:perception": "wis",
	"skill:performance": "cha", "skill:persuasion": "cha", "skill:religion": "int", "skill:sleight-of-hand": "dex",
	"skill:stealth": "dex", "skill:survival": "wis",
}

// checkKey reads the key of a scene action ("skill:investigation", "ability:str",
// "save:wis") as an ability and whether it is an ability check (a save is not).
func checkKey(key string) (ability string, check bool) {
	switch {
	case strings.HasPrefix(key, "skill:"):
		return skillAbilities[key], true
	case strings.HasPrefix(key, "ability:"):
		return strings.TrimPrefix(key, "ability:"), true
	case strings.HasPrefix(key, "save:"):
		return strings.TrimPrefix(key, "save:"), false
	}
	return "", true
}

// checkMode is the mode of a check and the circumstances behind it.
type checkMode struct {
	Mode    combat.RollMode
	Sources []combat.Source
	// Dice are the dice effects add to the roll (Bênção on a saving throw), Rolled the same
	// with their faces once rolled; hide says which sources come from an effect the master hides.
	Dice, Rolled []effectDie
	// Bonuses are the fixed bonuses effects add to the check (Pass without Trace).
	Bonuses []rollbonus.Bonus
	// Helps are the Helps that gave the check advantage: each is used up by the roll
	// (SRD 5.1, "Help"), see spendCheckHelps.
	Helps []string
	hide  func(combat.Source) bool
	Fail  advantage.Failure // why the saving throw fails with no die
}

// saveFailureOf is why the character's save of a scene's or a group check's key fails with no die now. An ability or skill
// check never does, and is not worked out. waiting and id name the save (unlessWaiting).
func (s *Service) saveFailureOf(ctx context.Context, campaignID, sessionID, characterID, key string, waiting func() ([]string, error), id string) (advantage.Failure, error) {
	ability, isCheck := checkKey(key)
	if isCheck {
		return advantage.Failure{}, nil
	}
	cm, err := s.checkModeOf(ctx, nil, campaignID, sessionID, characterID, key, ability, false)
	if err != nil {
		return advantage.Failure{}, err
	}
	return unlessWaiting(cm.Fail, waiting, id)
}

// unlessWaiting is the failure with no die of the save named id, empty while a d20 of it waits (stillFails).
func unlessWaiting(fail advantage.Failure, waiting func() ([]string, error), id string) (advantage.Failure, error) {
	fails, err := stillFails(fail.Failed(), waiting, id)
	return fail.Unless(!fails), err
}

// stillFails says the save named id, which fails by itself when fails, is still to be told so: not while a d20 of it
// waits for an answer, since that d20 decides. waiting (waitingSaves) is called only for a save that fails.
func stillFails(fails bool, waiting func() ([]string, error), id string) (bool, error) {
	if !fails {
		return false, nil
	}
	ids, err := waiting()
	return !slices.ContainsFunc(ids, func(of string) bool { return strings.EqualFold(of, id) }), err
}

// waitingSaves names the character's saves of one kind whose d20 waits for an answer, read once, at the first call: the
// scene's action, the group check, the effect's window or the rider. It reads outside any change.
func (s *Service) waitingSaves(ctx context.Context, campaignID, characterID string, kind heldKind) func() ([]string, error) {
	return sync.OnceValues(func() ([]string, error) {
		var ids []string
		err := s.eachWaitingSave(ctx, gateEnv{q: s.queries}, campaignID, characterID, kind, func(id string, _ heldRoll) { ids = append(ids, id) })
		return ids, err
	})
}

// eachWaitingSave gives each of those saves to found, with the roll held for it, read through env: inside a change,
// combatGate(c), so the read is the transaction's.
func (s *Service) eachWaitingSave(ctx context.Context, env gateEnv, campaignID, characterID string, kind heldKind, found func(id string, h heldRoll)) error {
	roller := heldRoller{CampaignID: campaignID, CharacterID: characterID}
	st, err := s.rollerStateOf(ctx, env, roller)
	if err != nil {
		return err
	}
	open, err := newHeldStores(env.q).openOf(ctx, roller.in(st))
	if err != nil {
		return err
	}
	for _, h := range open {
		if h.Kind != kind || h.stale(st) {
			continue
		}
		id, err := s.heldSaveOf(ctx, h)
		if err != nil {
			return err
		}
		found(id, h)
	}
	return nil
}

// heldSaveOf is what the request of a held save rolls, as waitingSaves names it.
func (s *Service) heldSaveOf(ctx context.Context, h heldRoll) (string, error) {
	var err error
	switch h.Kind {
	case heldSceneCheck:
		var req playv1.RollSceneCheckRequest
		err = proto.Unmarshal(h.Request, &req)
		return req.GetActionId(), err
	case heldEffectSave:
		var req playv1.RollEffectSaveRequest
		err = proto.Unmarshal(h.Request, &req)
		return req.GetWindowId(), err
	case heldMountSave:
		var req playv1.RollMountSaveRequest
		err = proto.Unmarshal(h.Request, &req)
		return req.GetRiderId(), err
	}
	req, err := s.heldGroupRequest(ctx, h)
	if err != nil {
		return "", err
	}
	err = proto.Unmarshal(h.Request, req)
	return req.GetGroupCheckId(), err
}

// checkModeOf works out the mode of a check or a saving throw of a player's character.
// The character's combatant is read in the session's running combat, if there is one.
func (s *Service) checkModeOf(ctx context.Context, tx pgx.Tx, campaignID, sessionID, characterID, skillKey string, ability string, check bool) (checkMode, error) {
	cm, err := s.baseCheckModeOf(ctx, tx, campaignID, sessionID, characterID, skillKey, ability, check)
	if err != nil || !check || skillKey != skillStealth {
		return cm, err
	}
	// Armor that gives disadvantage on Dexterity (Stealth) counts in every Stealth check,
	// in a combat or out of it (SRD 5.1, "Armor"). A combat read it already.
	if slices.ContainsFunc(cm.Sources, func(src combat.Source) bool { return src.Kind == combat.SourceStealthArmor }) {
		return cm, nil
	}
	sheet, err := s.roster.CombatSheet(ctx, tx, campaignID, characterID)
	if err != nil || !sheet.Traits.StealthDisadvantage {
		return cm, nil //nolint:nilerr // a sheet that cannot be read adds no circumstance
	}
	cm.Sources = append(slices.Clone(cm.Sources), combat.Source{Kind: combat.SourceStealthArmor, Effect: combat.ModeDisadvantage})
	cm.Mode = combat.Resolve(cm.Sources)
	return cm, nil
}

// baseCheckModeOf is checkModeOf without the Stealth armor of a character out of a combat.
func (s *Service) baseCheckModeOf(ctx context.Context, tx pgx.Tx, campaignID, sessionID, characterID, skillKey string, ability string, check bool) (checkMode, error) {
	q := s.queriesIn(tx)
	enc, cs, who, inCombat, err := s.checkCombatant(ctx, q, sessionID, characterID)
	if err != nil {
		return checkMode{}, err
	}
	if !inCombat {
		return s.outsideModeOf(ctx, tx, campaignID, characterID, skillKey, ability, check)
	}
	states, err := s.readStatesAt(ctx, tx, enc.ID, nil)
	if err != nil {
		return checkMode{}, err
	}
	sheet, err := s.roster.CombatSheet(ctx, tx, campaignID, characterID)
	if err != nil {
		return checkMode{}, err
	}
	creature, down, err := s.saveCreature(ctx, tx, campaignID, who, s.sunOnce(ctx, q, enc), states, sheet.Traits)
	if err != nil {
		return checkMode{}, err
	}
	sources := combat.SaveMode(combat.SaveScene{
		Creature: creature, Ability: ability, Check: check, EffectVisible: true,
		StealthArmor: skillKey == skillStealth && sheet.Traits.StealthDisadvantage, Perception: skillKey == skillPercept,
	})
	// A Help with this check gives advantage on it, whatever rolls it (SRD 5.1, "Help").
	var helpIDs []string
	if check {
		helps, err := s.liveHelps(ctx, q, enc, cs)
		if err != nil {
			return checkMode{}, err
		}
		sources, helpIDs = withCheckHelps(sources, helps, who, skillKey)
	}
	applies := rules.RollAppliesSave
	if check {
		applies = rules.RollAppliesCheck
	}
	diceOf := effectDiceFor(states, who.ID, applies)
	for i := range diceOf {
		diceOf[i].CharacterID = characterID
	}
	hide := hiddenToRoller(states, who)
	return checkMode{
		Mode: combat.Resolve(sources), Sources: sources, Dice: diceOf, Bonuses: checkBonusesOf(states, who.ID, skillKey, check), Helps: helpIDs,
		hide: hide, Fail: advantage.AutoFail(creature, ability, check, down, s.conditionNames, hide),
	}, nil
}

// checkCombatant finds the character's player combatant in the session's latest
// combat. inCombat is false when there is none to read: no combat, a combat that
// ended or a character that is not in it.
func (s *Service) checkCombatant(ctx context.Context, q *playdb.Queries, sessionID, characterID string) (enc playdb.Encounter, cs []playdb.Combatant, who playdb.Combatant, inCombat bool, err error) {
	enc, err = q.GetLatestEncounter(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && enc.Status == statusEnded) {
		return enc, nil, who, false, nil
	}
	if err != nil {
		return enc, nil, who, false, err
	}
	if cs, err = q.ListCombatants(ctx, enc.ID); err != nil {
		return enc, nil, who, false, err
	}
	for _, c := range cs {
		if c.CharacterID == characterID && c.Kind == kindPlayer {
			who, inCombat = c, true
		}
	}
	return enc, cs, who, inCombat, nil
}

// withCheckHelps adds, to the sources of a check, the advantage of each Help for its
// task that the combatant may use, and lists those Helps.
func withCheckHelps(sources []combat.Source, helps []playdb.CombatHelp, who playdb.Combatant, skillKey string) ([]combat.Source, []string) {
	var ids []string
	for _, h := range helps {
		if h.Kind == helpCheck && helpsAlly(h, who) && conv.OrZero(h.Task) == skillKey {
			sources = append(sources, combat.Source{Kind: combat.SourceHelp, Effect: combat.ModeAdvantage})
			ids = append(ids, h.ID)
		}
	}
	return sources, ids
}

// checkBonusesOf are the fixed bonuses the combatant's effects add to a check or a saving throw:
// the skill's, and the flat bonus of the roll's kind.
func checkBonusesOf(states map[string][]playdb.CombatantState, combatantID, skillKey string, check bool) []rollbonus.Bonus {
	applies := rules.RollAppliesSave
	if check {
		applies = rules.RollAppliesCheck
	}
	var bonuses []rollbonus.Bonus
	for _, st := range effectsOn(states, combatantID) {
		mods := effectModifiers(st)
		ability, _ := checkKey(skillKey)
		n := combat.RollBonus(mods, applies, ability)
		if check {
			n += combat.CheckBonus(mods, skillKey)
		}
		if n != 0 {
			bonuses = append(bonuses, rollbonus.Bonus{Key: conv.OrZero(st.SourceKey), Value: n, Hidden: !st.PlayerVisible, OwnerOnly: st.Audience == audienceOwner})
		}
	}
	return bonuses
}

// spendCheckHelps uses up the Helps that gave a check advantage: the ally's next check for
// the task is the one the Help covers, whichever path rolls it (SRD 5.1, "Help").
func (s *Service) spendCheckHelps(ctx context.Context, c *combatTx, ids []string) error {
	for _, id := range ids {
		if err := c.q.SetHelpConsumed(ctx, playdb.SetHelpConsumedParams{ID: id, ConsumedAt: &c.now}); err != nil {
			return fmt.Errorf("use the help: %w", err)
		}
	}
	return nil
}

// notesOfSources writes the circumstances behind a check's mode as the notes a roll keeps: each with its source and whether the
// roller may read it (hide: an effect the master hides, or the sun), so that the reader decides what it says (rollNote.proto).
func notesOfSources(sources []combat.Source, hide func(combat.Source) bool) []rollNote {
	var out []rollNote
	for _, src := range sources {
		label := advantage.TextContext{Self: true, Names: func(k string) string { return k }}.Sentence(src)
		out = append(out, rollNote{Kind: src.Kind, Label: label, Adv: src.Effect == combat.ModeAdvantage}.judged(hide != nil && hide(src)))
	}
	return out
}
