package play

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// What the combat reads of a stat block's actions beyond the sheet (rules.ActionPlan): the actions that
// ask a saving throw or roll nothing (UseCreatureAction), the riders of an attack and the damage parts an
// attack has after its first. The plan of a stat block comes from the content; a combatant is tied to
// its stat block by its monster key.

// monsterKeyOf is the stat block key of an NPC or a creature ("monster:ghoul"), "" when the combatant has
// none (a player's character, an NPC made by hand).
func (s *Service) monsterKeyOf(ctx context.Context, c *combatTx, who playdb.Combatant) (string, error) {
	return s.monsterKeyIn(ctx, c.tx, c.session.CampaignID, who)
}

// naturalReachFt is the reach of who's grapple, shove and hold (reach.NaturalFor): the one road both the refusal and the
// hold's end (beyondReachFt) and the listed targets take.
func (s *Service) naturalReachFt(ctx context.Context, tx pgx.Tx, campaignID string, who playdb.Combatant, sheet link.Sheet) (int, error) {
	key, err := s.monsterKeyIn(ctx, tx, campaignID, who)
	if err != nil || key == "" {
		return reach.Natural(sheet), err
	}
	content, err := s.roster.RulesContent(ctx, tx, campaignID)
	if err != nil {
		return 0, err
	}
	return reach.NaturalFor(content, key, sheet), nil
}

// monsterKeyIn is monsterKeyOf outside a write: tx is the open transaction, or nil for a read.
func (s *Service) monsterKeyIn(ctx context.Context, tx pgx.Tx, campaignID string, who playdb.Combatant) (string, error) {
	if key := conv.OrZero(who.MonsterKey); key != "" {
		return key, nil
	}
	if who.Kind != kindNPC {
		return "", nil
	}
	chars, err := s.roster.CombatCharacters(ctx, tx, campaignID, []string{who.CharacterID})
	if err != nil || len(chars) == 0 {
		return "", err
	}
	return chars[0].MonsterKey, nil
}

// planByKey finds the action a key written by the server names, whatever the combatant is now: a druid who
// left the form keeps what the beast's hit did.
func (s *Service) planByKey(ctx context.Context, c *combatTx, actionKey string) (rules.ActionPlan, bool, error) {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return rules.ActionPlan{}, false, err
	}
	plan, ok := content.MonsterActionPlan(actionKey)
	return plan, ok, nil
}

// planOfAction finds the action of the combatant's stat block that has the key.
func (s *Service) planOfAction(ctx context.Context, c *combatTx, who playdb.Combatant, actionKey string) (rules.ActionPlan, bool, error) {
	monster, err := s.monsterKeyOf(ctx, c, who)
	if err != nil || monster == "" || !strings.HasPrefix(actionKey, monster+"#") {
		return rules.ActionPlan{}, false, err
	}
	return s.planByKey(ctx, c, actionKey)
}

// planOfAttack finds the action of the attacker's stat block that an attack of its sheet is: a creature's
// attack and a beast form's have the action's key, which is enough to find it; an NPC made from a stat block
// has a basic sheet whose attack is named like the action (cut to the sheet's length).
// Two actions whose names are equal up to the cut are told apart by the numbers of the sheet's attack (attack
// bonus, damage, range). When the numbers do not tell them apart either, and one of them is limited, the attack
// is refused when refuse is set (the making of the attack): the limit cannot be enforced on the right action.
// What follows the attack (its damage, its rider) never refuses.
func (s *Service) planOfAttack(ctx context.Context, c *combatTx, attacker playdb.Combatant, attackKey string, refuse bool) (rules.ActionPlan, bool, error) {
	if strings.Contains(attackKey, "#") {
		plan, ok, err := s.planByKey(ctx, c, attackKey)
		return plan, ok && plan.Attack != nil, err
	}
	if attacker.Kind != kindNPC && attacker.Kind != kindCreature {
		return rules.ActionPlan{}, false, nil
	}
	monster, err := s.monsterKeyOf(ctx, c, attacker)
	if err != nil || monster == "" {
		return rules.ActionPlan{}, false, err
	}
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return rules.ActionPlan{}, false, err
	}
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, attacker)
	if err != nil {
		return rules.ActionPlan{}, false, err
	}
	i := slices.IndexFunc(sheet.Attacks, func(a link.Attack) bool { return a.Key == attackKey })
	monsterPlan, ok := content.MonsterPlan(monster)
	if i < 0 || !ok {
		return rules.ActionPlan{}, false, nil
	}
	plan, ok, err := planOfSheetAttack(monsterPlan, sheet.Attacks[i])
	if err != nil && !refuse {
		return rules.ActionPlan{}, false, nil
	}
	return plan, ok, err
}

// planOfSheetAttack is planOfAttack for an attack of a basic sheet: the refusal of an attack that cannot be told
// from another action that has a limit.
func planOfSheetAttack(p *rules.MonsterPlan, at link.Attack) (rules.ActionPlan, bool, error) {
	plan, ambiguous, ok := statblock.ByCutName(p, at)
	if ambiguous {
		return rules.ActionPlan{}, false, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CREATURE_ACTION_UNAVAILABLE,
			"the attack cannot be told from another action of the stat block that has a limit")
	}
	return plan, ok, nil
}

// plannedParts are the damage parts of an attack after the first, as parts of the one pending damage:
// each rolls with its own dice, doubles on a critical hit and takes the resistance of its own type. The
// sheet keeps the first part only (an NPC's basic sheet, Derived.Attacks), so the others come from the
// plan. An attack with a single part has none.
func plannedParts(plan rules.ActionPlan) []partRecord {
	if len(plan.Damage) <= 1 {
		return nil
	}
	out := make([]partRecord, 0, len(plan.Damage)-1)
	for i, d := range plan.Damage[1:] {
		out = append(out, partRecord{
			Key: planPartKey(i + 1), Label: d.TypeNamePT, Kind: partAuto, Count: clamp32(d.Dice.Count, 0, 100), Sides: clamp32(d.Dice.Sides, 0, 100),
			Flat: clamp32(d.Dice.Bonus, -1000, 1000), DamageType: d.TypeKey, Selected: true, Available: true,
		})
	}
	return out
}

// planPartKey is the key of the part of an action's damage at the index.
func planPartKey(i int) string { return "plan-damage-" + strconv.Itoa(i) }

// shownKey is a key as the viewer may read it: the key of a stat block action ("monster:ghoul#claws")
// names the creature's type, which a player must not learn from an NPC's line (RN-20). A player reads the
// action's name instead; the master, and the key of a creature that belongs to a character, are whole.
func shownKey(v combatViewer, actor playdb.Combatant, key string) string {
	if !v.master && !v.wholeKeys && actor.Kind == kindNPC && strings.Contains(key, "#") {
		return ""
	}
	return key
}
