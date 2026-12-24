package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/command"
	"github.com/PuraFome/meuRPG/backend/internal/play/coverwire"
	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// One function for each kind of event the master's Desfazer takes back (takeBack,
// combat_undo.go). Each one puts back what its event changed, with the "before"
// the event kept. A combatant that is gone (its character was deleted meanwhile)
// is skipped: there is nothing left to put back on it.

// undoer is one takeBack at work: the combat's transaction, the combatants as they
// stood when the undo began, and the vitals of the characters it restored.
type undoer struct {
	s      *Service
	c      *combatTx
	cs     []playdb.Combatant
	vitals []*playv1.CharacterVitals
	// holds and kept are the event's: see leavesHP.
	holds map[string]hpState
	kept  bool
}

// undoDFtPerFt is the tenths of a foot in a foot, the unit a move keeps its distances in.
const undoDFtPerFt = 10

// undoers dispatches an event kind to the function that takes it back.
var undoers = map[string]func(*undoer, context.Context, actionEvent) error{
	eventAttackRolled:      (*undoer).attackRolled,
	eventDamageRolled:      (*undoer).damageRolled,
	eventDamageApplied:     (*undoer).damageApplied,
	eventDamageDiscarded:   (*undoer).damageDiscarded,
	eventHideResolved:      (*undoer).hideResolved,
	eventFeatureUsed:       (*undoer).featureUsed,
	eventCombatantMoved:    (*undoer).combatantMoved,
	eventTrapTriggered:     (*undoer).trapTriggered,
	eventActionTaken:       (*undoer).actionTaken,
	eventHitPointsAdjusted: (*undoer).hitPointsAdjusted,
	eventSpellCast:         (*undoer).spellCast,
	eventReactionUsed:      (*undoer).reactionUsed,
	eventReactionDeclined:  (*undoer).reactionDeclined,
	eventDeathSaveRolled:   (*undoer).deathSaveRolled,
	eventConditionsSet:     (*undoer).conditionsSet,
	eventWildShapeStarted:  (*undoer).wildShapeStarted,
	eventWildShapeEnded:    (*undoer).wildShapeEnded,
	eventFamiliarSight:     (*undoer).familiarSight,
	eventLegendarySpent:    (*undoer).legendaryBack,
	eventActionReadied:     (*undoer).readiedBack,
	eventReadiedFired:      (*undoer).readiedFiredBack,

	eventCombatantsAdded:       (*undoer).entryBack,
	eventInitiativeSubmitted:   (*undoer).rollBack,
	eventLegendarySaveAnswered: (*undoer).savesAnswered,

	eventCombatantMounted:    (*undoer).mountBack,
	eventCombatantDismounted: (*undoer).dismountBack,
}

// find is the combatant of that ID among the ones the undo found.
func (u *undoer) find(id string) (playdb.Combatant, bool) {
	return combatantByID(u.cs, id)
}

// keep remembers the vitals of a character the undo restored, to tell the table.
func (u *undoer) keep(v *playv1.CharacterVitals) {
	if v != nil {
		u.vitals = append(u.vitals, v)
	}
}

func (u *undoer) setStatus(ctx context.Context, id, status string) error {
	_, err := u.c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: id, Status: status})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("put back the pending damage: %w", err)
	}
	return nil
}

func (u *undoer) setEconomy(ctx context.Context, who playdb.Combatant, action, bonus, reaction, dashed bool) error {
	if err := u.c.q.SetCombatantEconomy(ctx, playdb.SetCombatantEconomyParams{ID: who.ID, ActionUsed: action, BonusActionUsed: bonus, ReactionUsed: reaction, Dashed: dashed}); err != nil {
		return fmt.Errorf("put back the economy: %w", err)
	}
	return nil
}

func (u *undoer) setRun(ctx context.Context, who playdb.Combatant, run int32) error {
	if run == 0 {
		return nil
	}
	if err := u.c.q.SetCombatantRun(ctx, playdb.SetCombatantRunParams{ID: who.ID, LastMoveDft: run}); err != nil {
		return fmt.Errorf("put back the running start: %w", err)
	}
	return nil
}

func (u *undoer) setAttacks(ctx context.Context, who playdb.Combatant, n int32) error {
	if err := u.c.q.SetCombatantAttacksMade(ctx, playdb.SetCombatantAttacksMadeParams{ID: who.ID, AttacksMade: n}); err != nil {
		return fmt.Errorf("put back the attacks: %w", err)
	}
	return nil
}

func (u *undoer) setAttackState(ctx context.Context, who playdb.Combatant, key string, flurry int32) error {
	var k *string
	if key != "" {
		k = &key
	}
	if err := u.c.q.SetCombatantAttackState(ctx, playdb.SetCombatantAttackStateParams{ID: who.ID, ActionAttackKey: k, BonusAttacksLeft: flurry}); err != nil {
		return fmt.Errorf("put back the attack of the action: %w", err)
	}
	return nil
}

func (u *undoer) setHP(ctx context.Context, who playdb.Combatant, hp hpState) error {
	if u.leavesHP(who.ID) {
		return nil
	}
	if err := u.c.q.SetCombatantHitPoints(ctx, playdb.SetCombatantHitPointsParams{ID: who.ID, HpCurrent: &hp.HP, HpTemp: &hp.Temp, Defeated: hp.Defeated}); err != nil {
		return fmt.Errorf("put back the hit points: %w", err)
	}
	return nil
}

func (u *undoer) setDeath(ctx context.Context, who playdb.Combatant, d *deathState) error {
	if d == nil {
		return nil
	}
	if err := u.s.writeDeathSaves(ctx, u.c, who, playdb.SetCombatantDeathSavesParams{DeathSuccesses: d.Successes, DeathFailures: d.Failures, DeathSaveRolled: d.Rolled, Defeated: d.Dead}); err != nil {
		return fmt.Errorf("put back the death saves: %w", err)
	}
	return nil
}

// setConditionsBack puts the conditions the combatant had back.
func (u *undoer) setConditionsBack(ctx context.Context, id string, before []string) error {
	if err := u.c.q.SetCombatantConditions(ctx, playdb.SetCombatantConditionsParams{ID: id, Conditions: nonNil(before)}); err != nil {
		return fmt.Errorf("put back the conditions: %w", err)
	}
	return nil
}

// giveExtraActionBack gives back the extra action an effect (Velocidade) lent.
func (u *undoer) giveExtraActionBack(ctx context.Context, who playdb.Combatant) error {
	if err := u.c.q.SetCombatantExtraActionUsed(ctx, playdb.SetCombatantExtraActionUsedParams{ID: who.ID, ExtraActionUsed: false}); err != nil {
		return fmt.Errorf("give the extra action back: %w", err)
	}
	return nil
}

// putVitals puts a player's character's vitals back. The maximum may have dropped
// since (a level lost), and the vitals refuse a value above it, which would leave
// this undo stuck for good, so the values are cut to the current maximums.
func (u *undoer) putVitals(ctx context.Context, who playdb.Combatant, hp hpState) (*playv1.CharacterVitals, error) {
	now, err := u.s.vitals.GetVitalsTx(ctx, u.c.tx, u.c.session.CampaignID, who.CharacterID)
	if err != nil {
		return nil, err
	}
	if u.leavesHP(who.ID) {
		return now, nil
	}
	cur, temp := min(hp.HP, now.GetHitPointsMax()), min(hp.Temp, maxTempHitPoints)
	_, after, err := u.s.vitalsOf(ctx, u.c, who.CharacterID, &playv1.AdjustCharacterVitalsRequest{HitPointsCurrent: &cur, HitPointsTemporary: &temp})
	if err != nil {
		return nil, err
	}
	if sameShape(after.GetWildShape(), hp.Shape) {
		return after, nil
	}
	return u.putShape(ctx, who, hp.Shape)
}

// sameShape says the Wild Shape form the vitals have is the one wanted (MR-037): the
// beast and its hit points, or the druid's own shape.
func sameShape(have *playv1.WildShapeState, want *shapeState) bool {
	if (have == nil) != (want == nil) {
		return false
	}
	return want == nil || (have.GetBeastKey() == want.Beast && have.GetHitPointsCurrent() == want.HP)
}

// putShape sets the form back: the beast and its hit points, or the druid's own
// shape, with the combatant's numbers.
func (u *undoer) putShape(ctx context.Context, who playdb.Combatant, want *shapeState) (*playv1.CharacterVitals, error) {
	beast, beastHP := "", int32(0)
	if want != nil {
		beast, beastHP = want.Beast, want.HP
	}
	now, err := u.s.vitals.GetVitalsTx(ctx, u.c.tx, u.c.session.CampaignID, who.CharacterID)
	if err != nil {
		return nil, err
	}
	formChanged := now.GetWildShape().GetBeastKey() != beast // only the beast's hit points put back: it stays where it is
	restored, body, err := u.s.vitals.SetWildShape(ctx, u.c.tx, u.c.session.CampaignID, who.CharacterID, beast, beastHP)
	if err != nil {
		return nil, err
	}
	// A form an undo puts back starts its clock over: what was left is not in the hit points' state.
	if err := u.s.restoreFormClock(ctx, u.c, who.CharacterID, &who, want != nil, 0, body); err != nil {
		return nil, err
	}
	u.c.told = append(u.c.told, restored)
	if err := applyBody(ctx, u.c, who, body, formChanged); err != nil {
		return nil, err
	}
	// A form that comes back is in the air or not as it was when it ended.
	if air, ok := u.c.endedAir[who.ID]; ok && want != nil && formChanged {
		if err := putAirBack(ctx, u.c, map[string]bool{who.ID: air}); err != nil {
			return nil, err
		}
	}
	return restored, u.s.relayZones(ctx, u.c, who, followResize)
}

// putCreatureOrVitals puts back the hit points of a combatant: an NPC or a creature
// holds its own, a player's character has them in the characters module, with the
// death saves.
func (u *undoer) putCreatureOrVitals(ctx context.Context, who playdb.Combatant, hp hpState, death *deathState) error {
	if holdsHP(who) {
		return u.setHP(ctx, who, hp)
	}
	v, err := u.putVitals(ctx, who, hp)
	if err != nil {
		return err
	}
	u.keep(v)
	return u.setDeath(ctx, who, death)
}

// spendSlotBack gives a character's spell slot back.
func (u *undoer) spendSlotBack(ctx context.Context, who playdb.Combatant, slot slotRef) error {
	v, err := u.s.spendSlot(ctx, u.c, who.CharacterID, slot, -1)
	if err != nil {
		return err
	}
	u.keep(v)
	return nil
}

// spendResourceBack gives back the use of a character's resource.
func (u *undoer) spendResourceBack(ctx context.Context, who playdb.Combatant, key string) error {
	return u.spendResourcesBack(ctx, who, key, 1)
}

// spendResourcesBack gives back some uses of a character's resource.
func (u *undoer) spendResourcesBack(ctx context.Context, who playdb.Combatant, key string, uses int32) error {
	v, err := u.s.spendResource(ctx, u.c, who.CharacterID, key, -uses)
	if err != nil {
		return err
	}
	u.keep(v)
	return nil
}

// attackRolled: the action (or the reaction) comes back and the damage the hit
// opened goes away. A Bardic Inspiration die the roll used is held again, and the
// turn's melee hit mark is the one before the hit. The damage figures the attacker
// had chosen come back.
func (u *undoer) attackRolled(ctx context.Context, ev actionEvent) error {
	if err := u.protectionBack(ctx, ev); err != nil {
		return err
	}
	if err := u.parryBack(ctx, ev); err != nil {
		return err
	}
	if err := u.duplicatesBack(ctx, ev.Duplicate); err != nil {
		return err
	}
	if who, ok := u.find(ev.Actor); ok {
		if err := u.attackSpentBack(ctx, who, ev); err != nil {
			return err
		}
	}
	if err := u.figureBack(ctx, ev); err != nil { // a miss and a hit alike
		return err
	}
	if ev.OfferID != "" { // an opportunity attack: its offer waits again
		if err := offerWaits(ctx, u.c, ev.OfferID); err != nil {
			return err
		}
	}
	if ev.Pending != "" {
		if err := u.ridersBack(ctx, ev.Pending); err != nil { // the offer of a hit with no damage
			return err
		}
		if err := u.c.q.DeletePendingDamage(ctx, ev.Pending); err != nil {
			return fmt.Errorf("delete the pending damage: %w", err)
		}
		return u.groupEffectsBack(ctx, ev.Pending)
	}
	return nil
}

// attackSpentBack gives the attacker back what the attack spent: its economy and die, the d20's uses and Inspiration, the
// melee hit's effects and the piece of ammunition.
func (u *undoer) attackSpentBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	for _, back := range []func(context.Context, playdb.Combatant, actionEvent) error{u.attackerBack, u.rollSpentBack, u.meleeHitBack, u.ammunitionBack} {
		if err := back(ctx, who, ev); err != nil {
			return err
		}
	}
	return nil
}

// rollSpentBack gives back what the d20 itself used: the effects' uses and the Inspiration.
func (u *undoer) rollSpentBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.rollUsesBack(ctx, who, ev); err != nil {
		return err
	}
	return u.favorBack(ctx, who, ev)
}

// dieHeldAgain gives the combatant the Bardic Inspiration die the roll used.
func (u *undoer) dieHeldAgain(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.Res == nil || ev.Res.Kind != resBardicUse {
		return nil
	}
	sides, expires := ev.Res.Sides, ev.Res.ExpiresRound
	if err := u.c.q.SetCombatantInspirationDie(ctx, playdb.SetCombatantInspirationDieParams{ID: who.ID, Sides: &sides, FromID: nilIfEmpty(ev.Res.FromID), ExpiresRound: &expires}); err != nil {
		return fmt.Errorf("hold the die again: %w", err)
	}
	return nil
}

// attackerBack gives the attacker what the roll spent: the die, the extra action,
// the action or the reaction.
func (u *undoer) attackerBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.orderBack(ctx, ev); err != nil {
		return err
	}
	if err := u.dieHeldAgain(ctx, who, ev); err != nil {
		return err
	}
	if ev.ExtraUsed {
		if err := u.giveExtraActionBack(ctx, who); err != nil {
			return err
		}
	}
	if err := u.limitBack(ctx, ev); err != nil {
		return err
	}
	if ev.SpendCost > 0 { // a legendary attack spent no action, attack or reaction of the creature's: only its cost
		return u.legendaryBack(ctx, ev)
	}
	if ev.AsReaction {
		if err := u.givenAttackBack(ctx, ev.Gave); err != nil {
			return err
		}
		return u.setEconomy(ctx, who, who.ActionUsed, who.BonusActionUsed, ev.ReactionBefore, who.Dashed)
	}
	bonus := who.BonusActionUsed
	if ev.AsBonus {
		bonus = ev.BonusBefore
	}
	if err := u.setEconomy(ctx, who, ev.ActionBefore, bonus, who.ReactionUsed, who.Dashed); err != nil {
		return err
	}
	return u.attackCounters(ctx, who, ev)
}

// givenAttackBack gives the warlock the action and the attack the familiar's attack took; a warlock who left the
// combat has nothing to get back.
func (u *undoer) givenAttackBack(ctx context.Context, g *command.Given) error {
	if g == nil {
		return nil
	}
	who, ok := u.find(g.Warlock)
	if !ok {
		return nil
	}
	if err := u.setEconomy(ctx, who, g.Action, who.BonusActionUsed, who.ReactionUsed, who.Dashed); err != nil {
		return err
	}
	if err := u.setAttacks(ctx, who, g.Attacks); err != nil {
		return err
	}
	return u.setAttackState(ctx, who, g.Key, who.BonusAttacksLeft)
}

// meleeHitBack puts back the melee hit mark the attack's hit replaced (none when the
// turn had none): only this hit's mark comes off, so an earlier hit of the same turn
// still opens the grapple maneuver. An attack written before its event kept the mark (no
// MeleeHit) leaves the mark as it is.
func (u *undoer) meleeHitBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if !ev.MeleeHit {
		return nil
	}
	if err := u.c.q.SetCombatantMeleeHitTurn(ctx, playdb.SetCombatantMeleeHitTurnParams{ID: who.ID, MeleeHitTurn: nilIfEmpty(ev.MeleeHitBefore)}); err != nil {
		return fmt.Errorf("put back the melee hit mark: %w", err)
	}
	return nil
}

// attackCounters puts back the attacks made, the attack of the action and the
// Flurry strikes left, and the running start.
func (u *undoer) attackCounters(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.setAttacks(ctx, who, ev.AttacksBefore); err != nil {
		return err
	}
	if err := u.setAttackState(ctx, who, ev.AttackKeyBefore, ev.FlurryBefore); err != nil {
		return err
	}
	return u.setRun(ctx, who, ev.RunBefore)
}

// damageRolled: the damage waits to be rolled again; an NPC that took it is as it
// was, and a character a heal reached has its hit points and death saves back. A
// spell's roll settled every pending damage of the cast.
func (u *undoer) damageRolled(ctx context.Context, ev actionEvent) error {
	if err := putBackMove(ctx, u.c, ev.Target, ev.ReturnedFrom); err != nil {
		return err
	}
	hits := ev.Settled
	if len(hits) == 0 {
		hits = []damageHit{{Pending: ev.Pending, Target: ev.Target, Applied: ev.Applied, Before: ev.Before, DeathBefore: ev.DeathBefore}}
	}
	for _, h := range hits {
		if err := u.ridersBack(ctx, h.Pending); err != nil { // the offer the landing of this damage opened
			return err
		}
		if err := u.hitRolledBack(ctx, h); err != nil {
			return err
		}
	}
	if err := u.partsOfferedBack(ctx, ev); err != nil {
		return err
	}
	if err := u.sumWaitBack(ctx, ev); err != nil {
		return err
	}
	if err := u.effectsAddedBack(ctx, ev); err != nil {
		return err
	}
	return u.partsSpentBack(ctx, ev)
}

// sumWaitBack puts the damage back to waiting for the sum of its damage type when the roll was that sum (combat_group_sum.go):
// the other damage types keep what they rolled, and the first roll's costs stay paid, so the damage is not offered again as a
// first roll (which would spend them twice).
func (u *undoer) sumWaitBack(ctx context.Context, ev actionEvent) error {
	if ev.AwaitsSum == "" || ev.Pending == "" {
		return nil
	}
	p, err := u.c.q.GetPendingDamage(ctx, playdb.GetPendingDamageParams{EncounterID: u.c.enc.ID, ID: ev.Pending})
	if err != nil {
		return fmt.Errorf("find the pending damage: %w", err)
	}
	if _, err := u.c.q.SetPendingDamageGroupSum(ctx, playdb.SetPendingDamageGroupSumParams{
		ID: p.ID, AwaitedDamageTypeKey: ev.AwaitsSum, Parts: p.Parts, PartRolls: mustJSON(keptRolls(ev.Parts, ev.AwaitsSum)),
	}); err != nil {
		return fmt.Errorf("put the wait for the sum back: %w", err)
	}
	return nil
}

// effectsAddedBack takes away the effects the roll put on its target (the conditions of a spell's failed save).
func (u *undoer) effectsAddedBack(ctx context.Context, ev actionEvent) error {
	if len(ev.EffectsAdded) == 0 {
		return nil
	}
	for _, id := range ev.EffectsAdded {
		if err := u.c.q.DeleteLastingEffect(ctx, id); err != nil {
			return fmt.Errorf("take the effects of the roll away: %w", err)
		}
	}
	return u.s.refreshCombatants(ctx, u.c, ev.Target)
}

// emptyJSONList is the value of the columns a roll leaves empty (part_rolls, steps).
var emptyJSONList = []byte("[]")

// partsOfferedBack puts back the list of parts the hit offered, which the roll rewrote with the
// choice made (Divine Smite and its slot, a maneuver): the damage that waits to be rolled again is
// offered as before. A roll that kept the list (no parts of its own) has nothing to put back.
func (u *undoer) partsOfferedBack(ctx context.Context, ev actionEvent) error {
	if len(ev.PartsBefore) == 0 || ev.Pending == "" {
		return nil
	}
	if err := u.c.q.SetPendingDamageDetail(ctx, playdb.SetPendingDamageDetailParams{ID: ev.Pending, Parts: ev.PartsBefore, PartRolls: emptyJSONList, Steps: emptyJSONList}); err != nil {
		return fmt.Errorf("put back the parts the hit offered: %w", err)
	}
	return nil
}

// hitRolledBack makes one pending damage wait for its roll again, and puts back the
// hit points it changed.
func (u *undoer) hitRolledBack(ctx context.Context, h damageHit) error {
	if _, err := u.c.q.ClearPendingDamageRoll(ctx, h.Pending); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("put back the pending damage: %w", err)
	}
	who, ok := u.find(h.Target)
	if !ok || !h.Applied || h.Before == nil {
		return nil
	}
	return u.putCreatureOrVitals(ctx, who, *h.Before, h.DeathBefore)
}

// partsSpentBack gives back what the parts of the roll spent: the slot a Divine
// Smite used, a table maneuver's use and the once-per-turn marks of Sneak Attack
// and Colossus Slayer.
func (u *undoer) partsSpentBack(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if who.Kind == kindPlayer {
		if ev.Slot != nil {
			if err := u.spendSlotBack(ctx, who, *ev.Slot); err != nil {
				return err
			}
		}
		for _, key := range ev.ManeuverSpent {
			if err := u.spendResourceBack(ctx, who, key); err != nil {
				return err
			}
		}
		if err := u.damageRerollBack(ctx, who, ev); err != nil {
			return err
		}
	}
	return u.onceMarksBack(ctx, who, ev)
}

// damageRerollBack gives back the uses a damage reroll spent.
func (u *undoer) damageRerollBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.DamageReroll == nil {
		return nil
	}
	return u.spendResourcesBack(ctx, who, ev.DamageReroll.Resource, ev.DamageReroll.Cost)
}

// onceMarksBack puts the once-per-turn marks of the roll's attacker back: the entry each key the roll marked had before. An
// event written before the feature state holds them as once_before (legacyFeatureBefore).
func (u *undoer) onceMarksBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	state := readFeatureState(who.FeatureState)
	now := stateNowOf(u.c.enc)
	before := ev.FeatureBefore
	if before == nil && ev.OnceBefore != nil {
		before = legacyFeatureBefore(*ev.OnceBefore, state, now)
	}
	if len(before) == 0 {
		return nil
	}
	for key, e := range before {
		if e == nil {
			state.del(key)
			continue
		}
		state.set(key, *e)
	}
	if err := saveFeatureState(ctx, u.c, who.ID, state, now); err != nil {
		return fmt.Errorf("put back the once-per-turn marks: %w", err)
	}
	return nil
}

// legacyFeatureBefore translates the once_before of an event written before the feature state into the entries to put back
// (all of scope turn): Sneak Attack's and Colossus Slayer's, always, and the table's when the roll changed them (the whole
// table is put back: a mark of the state that is not in it goes).
func legacyFeatureBefore(old onceMarks, state featureState, now stateNow) map[string]*featureEntry {
	entry := func(mark string) *featureEntry {
		if mark == "" {
			return nil
		}
		return &featureEntry{S: scopeTurn, At: mark, N: 1}
	}
	out := map[string]*featureEntry{featureSneakAttack: entry(old.Sneak), featureColossusSlayer: entry(old.Colossus)}
	if !old.TableChanged {
		return out
	}
	for key, e := range state {
		if _, own := out[key]; !own && e.S == scopeTurn && e.live(now) {
			out[key] = nil
		}
	}
	for key, mark := range old.Table {
		if key == featureSneakAttack || key == featureColossusSlayer {
			continue
		}
		out[key] = entry(mark)
	}
	return out
}

// damageApplied: the character's vitals as they were, its death saves too, and the
// damage waits for the master again.
func (u *undoer) damageApplied(ctx context.Context, ev actionEvent) error {
	if err := u.ridersBack(ctx, ev.Pending); err != nil { // the offer this damage opened goes with it
		return err
	}
	if err := putBackMove(ctx, u.c, ev.Target, ev.ReturnedFrom); err != nil {
		return err
	}
	who, ok := u.find(ev.Target)
	if !ok || ev.Before == nil {
		return nil
	}
	after, err := u.putVitals(ctx, who, *ev.Before)
	if err != nil {
		return err
	}
	u.keep(after)
	if ev.Relentless { // the use of Relentless Endurance comes back with the hit points
		if err := u.spendResourceBack(ctx, who, damagesteps.ResRelentlessEndurance); err != nil {
			return err
		}
	}
	if err := u.hookBack(ctx, who, ev.Hook); err != nil { // the uses a drop_to_zero hook spent come back too
		return err
	}
	if err := u.setDeath(ctx, who, ev.DeathBefore); err != nil {
		return err
	}
	if _, err := u.c.q.ClearPendingDamageApplied(ctx, ev.Pending); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("put back the pending damage: %w", err)
	}
	return nil
}

// ridersBack takes back the rider offers the landing of a pending damage opened.
func (u *undoer) ridersBack(ctx context.Context, pending string) error {
	if pending == "" {
		return nil
	}
	if err := u.c.q.DeleteHitRidersOfPending(ctx, &pending); err != nil {
		return fmt.Errorf("take the rider back: %w", err)
	}
	return nil
}

// damageDiscarded: the damage is back in the status it was discarded from, and a hit
// that waited for a reaction waits for it again: the windows the discard closed are open
// as they were (ev.ClosedWindows), so that the next settleReactions does not let the hit
// go on.
func (u *undoer) damageDiscarded(ctx context.Context, ev actionEvent) error {
	prev := ev.PrevStatus
	if prev != pendingAwaitingReaction && prev != pendingAwaitingRoll && prev != pendingAwaitingGroupSum && prev != pendingRolled {
		prev = pendingRolled // never: only these can be discarded
	}
	if err := u.setStatus(ctx, ev.Pending, prev); err != nil {
		return err
	}
	return reopenWindows(ctx, u.c, ev.ClosedWindows)
}

// hideResolved: the master's reveal, the hiding comes back as it was.
func (u *undoer) hideResolved(ctx context.Context, ev actionEvent) error {
	return restoreHiding(ctx, u.c, ev.Actor, ev.HidBefore)
}

// combatantMoved: the square, the movement walked, the running start and the
// master's cover mark are as they were: a move, a jump (the movement a jump spent
// comes back) and the cover a move cleared. An event written before the tenths of
// a foot has nothing to put back.
func (u *undoer) combatantMoved(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if ev.From == nil {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO, "this move cannot be undone")
	}
	if !ok {
		return nil
	}
	if err := u.moverBack(ctx, who, ev); err != nil {
		return err
	}
	if err := u.orderBack(ctx, ev); err != nil {
		return err
	}
	if err := carryRiderBack(ctx, u.c.q, who.ID, ev.From); err != nil { // a mount's rider goes back with it
		return err
	}
	if err := u.legendaryBack(ctx, ev); err != nil {
		return err
	}
	// Standing up from Prone also took the condition off (combat_standup.go).
	if ev.CondSet {
		if err := u.setConditionsBack(ctx, who.ID, ev.CondBefore); err != nil {
			return err
		}
	}
	if err := u.draggedBack(ctx, ev); err != nil {
		return err
	}
	// The offers the move made go with it. Only the move that is the last action
	// is undone, so they are all still pending: an answer comes after it, and has
	// to be undone first (which makes the offer wait again).
	if ev.MoveID != "" {
		if err := u.c.q.DeleteOpportunityOffersOfMove(ctx, ev.MoveID); err != nil {
			return fmt.Errorf("take the opportunity offers away: %w", err)
		}
	}
	return u.featureWindowsAway(ctx, ev)
}

// featureWindowsAway takes away the FEATURE windows the move opened that nobody answered (an answer is undone first).
func (u *undoer) featureWindowsAway(ctx context.Context, ev actionEvent) error {
	for _, id := range ev.FeatureWindows {
		if _, err := u.c.q.DeleteUnansweredFeatureWindow(ctx, playdb.DeleteUnansweredFeatureWindowParams{ID: id, EncounterID: u.c.enc.ID}); err != nil {
			return fmt.Errorf("take the feature windows away: %w", err)
		}
	}
	return nil
}

// draggedBack puts the creature the mover dragged along back where it stood (combat_drag.go).
func (u *undoer) draggedBack(ctx context.Context, ev actionEvent) error {
	if ev.Dragged == "" || ev.DraggedFrom == nil || !ev.DraggedFrom.Placed {
		return nil
	}
	if err := u.c.q.SetCombatantPlace(ctx, playdb.SetCombatantPlaceParams{
		ID: ev.Dragged, GridCol: &ev.DraggedFrom.Col, GridRow: &ev.DraggedFrom.Row, CoverMark: coverwire.OrNone(ev.DraggedFrom.Cover),
	}); err != nil {
		return fmt.Errorf("put back the dragged creature: %w", err)
	}
	return carryRiderBack(ctx, u.c.q, ev.Dragged, ev.DraggedFrom)
}

// moverBack puts the mover where it stood, with what it had walked and its cover mark.
func (u *undoer) moverBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	var col, row *int32
	if ev.From.Placed {
		col, row = &ev.From.Col, &ev.From.Row
	}
	cover := ev.From.Cover
	if cover == "" {
		cover = "none"
	}
	if err := u.c.q.SetCombatantMove(ctx, playdb.SetCombatantMoveParams{
		ID: who.ID, GridCol: col, GridRow: row, MovementUsedFt: ev.From.UsedDFt / undoDFtPerFt, MovementUsedDft: ev.From.UsedDFt, LastMoveDft: ev.From.LastDFt, CoverMark: cover,
	}); err != nil {
		return fmt.Errorf("put back the move: %w", err)
	}
	if ev.From.Airborne == nil {
		return nil
	}
	return putAirBack(ctx, u.c, map[string]bool{who.ID: *ev.From.Airborne})
}

// trapTriggered: the trap armed again, the hit points and conditions it changed put
// back, and the pending damages it opened gone (MR-035).
func (u *undoer) trapTriggered(ctx context.Context, ev actionEvent) error {
	if ev.Trap == nil {
		return nil
	}
	return u.s.takeBackTrap(ctx, u.c, *ev.Trap, u.find)
}

// actionTaken: the economy and every state the action began come back, then what
// the resource it used spent, the hit points of a heal and the concentration a rage ended.
func (u *undoer) actionTaken(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if err := u.actionStatesBack(ctx, who, ev); err != nil {
		return err
	}
	if err := u.attackCounters(ctx, who, ev); err != nil {
		return err
	}
	if ev.Res != nil {
		if err := u.takeBackResource(ctx, ev, who); err != nil {
			return err
		}
	}
	if err := u.actionSpentBack(ctx, who, ev); err != nil {
		return err
	}
	return u.endedConcentrationBack(ctx, who, ev) // a rage ends the concentration it begins on
}

// actionStatesBack gives back the economy of the action, and the states and flags it
// set: the extra action, the rage or dodge it began, the Disengage, Step of the
// Wind's doubled jump and Action Surge.
func (u *undoer) actionStatesBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.setEconomy(ctx, who, ev.ActionBefore, ev.BonusBefore, ev.ReactionBefore, ev.DashedBefore); err != nil {
		return err
	}
	if ev.ExtraUsed {
		if err := u.giveExtraActionBack(ctx, who); err != nil {
			return err
		}
	}
	if ev.StateID != "" { // the state the action began: a rage, a dodge, a reckless attack
		if err := u.c.q.DeleteCombatantState(ctx, ev.StateID); err != nil {
			return fmt.Errorf("take the state off: %w", err)
		}
	}
	if err := u.statesBack(ctx, who, ev); err != nil { // a table's state the action began or ended
		return err
	}
	if err := u.c.q.SetCombatantDisengaged(ctx, playdb.SetCombatantDisengagedParams{ID: who.ID, Disengaged: ev.DisengagedBefore}); err != nil {
		return fmt.Errorf("put back the disengage: %w", err)
	}
	if ev.JumpDoubled {
		if err := u.c.q.SetCombatantJumpDoubled(ctx, playdb.SetCombatantJumpDoubledParams{ID: who.ID, JumpDoubled: ev.JumpDoubledBefore}); err != nil {
			return fmt.Errorf("put back the jump distance: %w", err)
		}
	}
	if err := u.c.q.SetCombatantActionSurged(ctx, playdb.SetCombatantActionSurgedParams{ID: who.ID, ActionSurged: ev.SurgedBefore}); err != nil {
		return fmt.Errorf("put back the action surge: %w", err)
	}
	return nil
}

// actionSpentBack gives back what the action spent: the points Slow Fall took off a
// fall, the use of a class resource, and the hit points a heal gave.
func (u *undoer) actionSpentBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.fallCutsBack(ctx, ev); err != nil {
		return err
	}
	if len(ev.FallCuts) > 0 { // the monk's question about the fall the button closed
		if err := reopenWindows(ctx, u.c, ev.ClosedWindows); err != nil {
			return err
		}
	}
	if ev.Resource != "" && who.Kind == kindPlayer {
		if err := u.spendResourcesBack(ctx, who, ev.Resource, max(ev.PointsSpent, 1)); err != nil {
			return err
		}
	}
	if (ev.Heal || ev.TempTried) && ev.Before != nil {
		target := who
		if t, ok := u.find(ev.Target); ok && ev.Target != "" {
			target = t // a healing action that went to an ally
		}
		return u.putCreatureOrVitals(ctx, target, *ev.Before, ev.DeathBefore)
	}
	return u.channelBack(ctx, ev.Channel)
}

// channelBack takes back what a Channel Divinity action did: the hit points Preserve Life gave and the effect
// Turn Undead put on the undead.
func (u *undoer) channelBack(ctx context.Context, ch *channelEvent) error {
	if ch == nil {
		return nil
	}
	for _, h := range ch.Heals {
		target, ok := u.find(h.Target)
		if !ok || h.Before == nil {
			continue
		}
		if err := u.putCreatureOrVitals(ctx, target, *h.Before, h.DeathBefore); err != nil {
			return err
		}
	}
	for _, id := range ch.Effects {
		if err := u.c.q.DeleteLastingEffect(ctx, id); err != nil {
			return fmt.Errorf("take the turned effect away: %w", err)
		}
	}
	return u.s.refreshCombatants(ctx, u.c, ch.Targets...)
}

// hitPointsAdjusted: the master's correction of a combatant's hit points.
func (u *undoer) hitPointsAdjusted(ctx context.Context, ev actionEvent) error {
	if who, ok := u.find(ev.Actor); ok && ev.Before != nil {
		return u.setHP(ctx, who, *ev.Before)
	}
	return nil
}

// spellCast: the slot and the economy come back, the concentration is as it was,
// and the pending damages the cast opened go away.
func (u *undoer) spellCast(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	steps := []func(context.Context, playdb.Combatant, actionEvent) error{
		u.castCounters, u.castOrderBack, u.castDieBack, u.strokeBack, u.d20RerollBack, u.favorBack, u.castEffectsBack, u.castTeleportBack, u.castSpentBack, u.castConcentrationBack, u.castCreaturesBack, u.castRevealBack, u.castHitsBack, u.resistedBack, u.castQuietBack, u.castLimitBack,
	}
	for _, step := range steps {
		if err := step(ctx, who, ev); err != nil {
			return err
		}
	}
	return nil
}

// castCounters puts back the economy, the running start and the kinds of spell cast.
func (u *undoer) castCounters(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.setEconomy(ctx, who, ev.ActionBefore, ev.BonusBefore, ev.ReactionBefore, ev.DashedBefore); err != nil {
		return err
	}
	if err := u.setRun(ctx, who, ev.RunBefore); err != nil {
		return err
	}
	if ev.CreatureAct != nil { // a step of a Multiattack marked the action
		if err := u.setAttackState(ctx, who, ev.AttackKeyBefore, ev.FlurryBefore); err != nil {
			return err
		}
	}
	if err := u.c.q.SetCombatantSpellsCast(ctx, playdb.SetCombatantSpellsCastParams{ID: who.ID, SpellCast: ev.SpellCastBefore, BonusSpellCast: ev.BonusSpellBefore}); err != nil {
		return fmt.Errorf("put back the spells cast: %w", err)
	}
	return nil
}

// castOrderBack is orderBack as a step of the undo of a cast.
func (u *undoer) castOrderBack(ctx context.Context, _ playdb.Combatant, ev actionEvent) error {
	return u.orderBack(ctx, ev)
}

// castDieBack holds again the Bardic Inspiration die the spell attack used.
func (u *undoer) castDieBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.Die == nil || ev.Die.Kind != resBardicUse {
		return nil
	}
	sides, expires := ev.Die.Sides, ev.Die.ExpiresRound
	var from *string
	if ev.Die.FromID != "" {
		from = &ev.Die.FromID
	}
	if err := u.c.q.SetCombatantInspirationDie(ctx, playdb.SetCombatantInspirationDieParams{ID: who.ID, Sides: &sides, FromID: from, ExpiresRound: &expires}); err != nil {
		return fmt.Errorf("hold the die again: %w", err)
	}
	return nil
}

// castEffectsBack takes away the effects the cast put on its targets and the mark of
// Hunter's Mark, and puts back the marks the cast took off.
func (u *undoer) castEffectsBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.CastID != "" { // the area the cast kept on the map, and what the answers to it put on the players' characters
		if err := u.castZonesBack(ctx, ev.CastID); err != nil {
			return err
		}
	}
	if err := u.lastingBack(ctx, ev); err != nil {
		return err
	}
	if ev.Key == huntersMark { // the mark the cast put on its target
		if err := u.s.clearHuntersMark(ctx, u.c, who, nil); err != nil {
			return err
		}
	}
	return u.marksBack(ctx, ev.MarksBefore)
}

// lastingBack takes away the effects the cast put on its targets.
func (u *undoer) lastingBack(ctx context.Context, ev actionEvent) error {
	if ev.Lasting == nil {
		return nil
	}
	for _, id := range ev.Lasting.Effects {
		if err := u.c.q.DeleteLastingEffect(ctx, id); err != nil {
			return fmt.Errorf("take the effects of the cast away: %w", err)
		}
	}
	return u.s.refreshCombatants(ctx, u.c, ev.Lasting.Targets...)
}

// castZonesBack takes the zones of a cast away, with the questions they had open and the effects their answers added.
func (u *undoer) castZonesBack(ctx context.Context, castID string) error {
	u.c.zonesMoved = true // the zone may be a cloud: the fog looks again
	if err := u.s.closeCastZoneWindows(ctx, u.c, castID); err != nil {
		return err
	}
	if err := u.c.q.DeleteSpellZonesOfCast(ctx, playdb.DeleteSpellZonesOfCastParams{EncounterID: u.c.enc.ID, CastID: castID}); err != nil {
		return fmt.Errorf("take the spell zone of the cast away: %w", err)
	}
	return u.groupEffectsBack(ctx, castID)
}

// groupEffectsBack takes away the effects of a group: a cast's, which a player's answer to a zone of the cast added, or
// a hit's, by its pending damage.
func (u *undoer) groupEffectsBack(ctx context.Context, group string) error {
	rows, err := u.c.q.ListLastingEffects(ctx, u.c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	var who []string
	for _, st := range rows {
		if conv.OrZero(st.GroupID) != group {
			continue
		}
		if err := u.pooledBack(ctx, rows, st); err != nil {
			return err
		}
		if err := u.c.q.DeleteLastingEffect(ctx, st.ID); err != nil {
			return fmt.Errorf("take the effects of the group away: %w", err)
		}
		who = append(who, st.CombatantID)
	}
	return u.s.refreshCombatants(ctx, u.c, who...)
}

// pooledBack takes off the temporary hit points the row of a group taken away put there, unless a row of another
// group claims the pool.
func (u *undoer) pooledBack(ctx context.Context, rows []playdb.CombatantState, st playdb.CombatantState) error {
	claim := combat.TempHPClaim(effectModifiers(st))
	who, ok := u.find(st.CombatantID)
	if claim == 0 || !ok || slices.ContainsFunc(rows, func(o playdb.CombatantState) bool {
		return o.CombatantID == st.CombatantID && conv.OrZero(o.GroupID) != conv.OrZero(st.GroupID) && combat.TempHPClaim(effectModifiers(o)) > 0
	}) {
		return nil
	}
	return u.s.clearTempHP(ctx, u.c, who, claim)
}

// marksBack puts back, with their IDs and rounds, the Hunter's Marks a cast took off: the
// caster's mark that a new Hunter's Mark moved to another target, or that a new
// concentration ended. It runs after the cast's own mark is off, which takes every mark of
// the caster away. A mark whose target or caster left the combat stays off. A cast written
// before its event kept the marks has none, and the first target stays unmarked.
func (u *undoer) marksBack(ctx context.Context, marks []markState) error {
	for _, mk := range marks {
		if _, ok := u.find(mk.Target); !ok {
			continue
		}
		if _, ok := u.find(mk.Source); !ok {
			continue
		}
		if err := u.c.q.RestoreHuntersMark(ctx, playdb.RestoreHuntersMarkParams{
			ID: mk.ID, EncounterID: u.c.enc.ID, CombatantID: mk.Target, SourceID: &mk.Source, StartedRound: mk.Round, CreatedAt: mk.CreatedAt,
		}); err != nil {
			return fmt.Errorf("put the Hunter's Mark back: %w", err)
		}
	}
	return nil
}

// castSpentBack gives back what a cast spent: the sorcery points, the uses of the table's options and the slot or use of a granted spell (a player's through its vitals, an NPC's on its combatant).
func (u *undoer) castSpentBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.tableUsesBack(ctx, who, ev); err != nil {
		return err
	}
	if ev.Res != nil && ev.Res.Kind == resMetamagic && who.Kind == kindPlayer {
		v, err := u.s.spendResource(ctx, u.c, who.CharacterID, rules.SorceryPointsKey, -ev.Res.Spent)
		if err != nil {
			return err
		}
		u.keep(v)
	}
	if ev.GrantUse != "" {
		if who.Kind == kindPlayer {
			if err := u.spendResourcesBack(ctx, who, ev.GrantUse, max(ev.GrantCost, 1)); err != nil {
				return err
			}
		} else if err := u.s.bumpUsed(ctx, u.c, who, usedResource+ev.GrantUse, -max(ev.GrantCost, 1)); err != nil { // an NPC's use is counted on the combatant
			return err
		}
	}
	return u.castSlotBack(ctx, who, ev)
}

// castSlotBack gives back the slot a cast spent, a player's through its vitals, an NPC's on its combatant.
func (u *undoer) castSlotBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.Slot == nil || ev.Readied.released() { // the slot of a readied spell's release was spent at Ready: its undo keeps it spent
		return nil
	}
	if who.Kind == kindPlayer {
		return u.spendSlotBack(ctx, who, *ev.Slot)
	}
	if !ev.SlotCounted { // an NPC's cast that did not count its slot has none to give back
		return nil
	}
	return u.s.giveBackNPCSlot(ctx, u.c, who, *ev.Slot)
}

// castConcentrationBack puts back the spell the caster concentrated on before.
func (u *undoer) castConcentrationBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if !ev.Concentrate {
		return nil
	}
	var before *string
	if ev.ConcBefore != "" {
		before = &ev.ConcBefore
	}
	if err := u.c.q.SetCombatantConcentration(ctx, playdb.SetCombatantConcentrationParams{ID: who.ID, ConcentrationSpell: before}); err != nil {
		return fmt.Errorf("put back the concentration: %w", err)
	}
	return nil
}

// castCreaturesBack: the creatures the cast made go away, and the ones it dismissed
// (the old concentration's) are back with their group's initiative (MR-037).
func (u *undoer) castCreaturesBack(ctx context.Context, _ playdb.Combatant, ev actionEvent) error {
	if len(ev.Created) > 0 {
		if err := u.s.removeCreatureCombatants(ctx, u.c, ev.Created); err != nil {
			return err
		}
	}
	if len(ev.Dismissed) > 0 {
		return u.s.rejoinCreatures(ctx, u.c, ev.Dismissed, ev.Unseated)
	}
	return nil
}

// castRevealBack: the question the cast left the master goes away, and the creatures
// it revealed are hidden again: the spell never happened (their line is the players'
// no more while they are hidden).
func (u *undoer) castRevealBack(ctx context.Context, _ playdb.Combatant, ev actionEvent) error {
	if ev.PendingReveal != "" {
		if err := u.c.q.DeleteHiddenReveal(ctx, ev.PendingReveal); err != nil {
			return fmt.Errorf("drop the hidden reveal: %w", err)
		}
	}
	for _, id := range ev.revealedIDs() {
		if target, ok := u.find(id); ok {
			if err := u.c.q.SetCombatantHidden(ctx, playdb.SetCombatantHiddenParams{ID: target.ID, Hidden: true}); err != nil {
				return fmt.Errorf("hide the combatant again: %w", err)
			}
		}
	}
	return nil
}

// castHitsBack deletes the pending damages the cast opened and puts back what a
// spell that read hit points changed at once.
func (u *undoer) castHitsBack(ctx context.Context, _ playdb.Combatant, ev actionEvent) error {
	for _, h := range slices.Backward(ev.Hits) { // the rays took duplicates one by one
		if err := u.duplicatesBack(ctx, h.Duplicate); err != nil {
			return err
		}
	}
	for _, h := range ev.Hits {
		if err := putPushedBack(ctx, u.c, h.Pushed); err != nil {
			return err
		}
		if err := u.deleteHitPendings(ctx, h); err != nil {
			return err
		}
		if err := u.castHitTargetBack(ctx, h); err != nil {
			return err
		}
	}
	return nil
}

// castHitTargetBack puts back what the cast changed in the target at once: a spell that read hit points
// changed its hit points, death saves and conditions; a creature's action gave it a condition.
func (u *undoer) castHitTargetBack(ctx context.Context, h castHit) error {
	target, ok := u.find(h.Target)
	switch {
	case ok && (h.Fx != "" || h.Restore != nil): // an effect's temporary hit points leave no Fx
		return u.castTargetBack(ctx, target, h)
	case ok && h.CondSet:
		return u.setConditionsBack(ctx, target.ID, h.CondBefore)
	}
	return nil
}

// deleteHitPendings deletes the pending damages the cast opened for a target.
func (u *undoer) deleteHitPendings(ctx context.Context, h castHit) error {
	for _, id := range append([]string{h.Pending}, h.More...) {
		if id == "" {
			continue
		}
		if err := u.c.q.DeletePendingDamage(ctx, id); err != nil {
			return fmt.Errorf("delete the pending damage: %w", err)
		}
		if err := u.groupEffectsBack(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// castTargetBack puts back a target's hit points, maximum, death saves and conditions.
func (u *undoer) castTargetBack(ctx context.Context, target playdb.Combatant, h castHit) error {
	if h.BonusBefore != nil && !holdsHP(target) { // Ajuda's bonus, before the hit points the bonus bounds
		if _, _, err := u.s.vitals.SetHitPointsMaxBonus(ctx, u.c.tx, u.c.session.CampaignID, target.CharacterID, *h.BonusBefore); err != nil {
			return err
		}
	}
	if h.Restore != nil {
		if err := u.putHitPoints(ctx, target, *h.Restore); err != nil {
			return err
		}
	}
	if err := u.claimsBack(ctx, h.Claims); err != nil {
		return err
	}
	if h.MaxBefore != nil && holdsHP(target) { // after the hit points, which are the lower ones
		if err := u.c.q.SetCombatantHitPointsMax(ctx, playdb.SetCombatantHitPointsMaxParams{ID: target.ID, HpMax: h.MaxBefore, HpMaxBonus: conv.OrZero(h.BonusBefore)}); err != nil {
			return fmt.Errorf("put back the maximum hit points: %w", err)
		}
	}
	if err := u.setDeath(ctx, target, h.DeathBefore); err != nil {
		return err
	}
	if h.CondSet {
		return u.setConditionsBack(ctx, target.ID, h.CondBefore)
	}
	return nil
}

// claimsBack puts back the temp_hp claims a cast took over from the older effects.
func (u *undoer) claimsBack(ctx context.Context, claims []claimBack) error {
	for _, cl := range claims {
		if err := u.c.q.SetLastingEffectModifiers(ctx, playdb.SetLastingEffectModifiersParams{ID: cl.ID, Modifiers: cl.Mods}); err != nil {
			return fmt.Errorf("put back the claim of an effect: %w", err)
		}
	}
	return nil
}

// putHitPoints puts the hit points of a combatant back: its own, or its character's.
func (u *undoer) putHitPoints(ctx context.Context, who playdb.Combatant, hp hpState) error {
	if holdsHP(who) {
		return u.setHP(ctx, who, hp)
	}
	after, err := u.putVitals(ctx, who, hp)
	if err != nil {
		return err
	}
	u.keep(after)
	return nil
}

// reactionUsed: the slot, the reaction and the armor class bonus come back, and the
// hit waits for the reaction again.
func (u *undoer) reactionUsed(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if err := u.reactionSpentBack(ctx, who, ev); err != nil {
		return err
	}
	if err := u.fallCutsBack(ctx, ev); err != nil {
		return err
	}
	if err := u.setEconomy(ctx, who, who.ActionUsed, who.BonusActionUsed, ev.ReactionBefore, who.Dashed); err != nil {
		return err
	}
	if err := u.s.reopenWindowOf(ctx, u.c, ev); err != nil {
		return err
	}
	if err := u.c.q.SetCombatantAcBonus(ctx, playdb.SetCombatantAcBonusParams{ID: who.ID, AcBonus: ev.ACBonusBefore}); err != nil {
		return fmt.Errorf("put back the armor class bonus: %w", err)
	}
	return u.hitsWaitAgain(ctx, ev)
}

// fallCutsBack puts back the points Slow Fall took off a fall, and the status the damage had (a fall that
// waited for a window waits for it again).
func (u *undoer) fallCutsBack(ctx context.Context, ev actionEvent) error {
	for _, cut := range ev.FallCuts {
		if err := u.c.q.SetPendingDamageLanding(ctx, playdb.SetPendingDamageLandingParams{ID: cut.Pending, Amount: &cut.Before}); err != nil {
			return fmt.Errorf("put back the fall damage: %w", err)
		}
		if cut.Prev == "" {
			continue
		}
		if err := u.setStatus(ctx, cut.Pending, cut.Prev); err != nil {
			return err
		}
	}
	return nil
}

// reactionSpentBack gives back the slot and the maneuver uses the reaction spent.
func (u *undoer) reactionSpentBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.Slot != nil {
		if who.Kind == kindPlayer {
			if err := u.spendSlotBack(ctx, who, *ev.Slot); err != nil {
				return err
			}
		} else if err := u.s.giveBackNPCSlot(ctx, u.c, who, *ev.Slot); err != nil { // an NPC's slot is counted on the combatant
			return err
		}
	}
	if who.Kind != kindPlayer {
		return nil
	}
	if ev.Reaction != nil && ev.Reaction.Stroke != nil { // the use of Stroke of Luck on a Counterspell check
		if err := u.spendResourceBack(ctx, who, strokeResource); err != nil {
			return err
		}
	}
	for _, key := range ev.ManeuverSpent { // a table maneuver's use
		if err := u.spendResourceBack(ctx, who, key); err != nil {
			return err
		}
	}
	return nil
}

// hitsWaitAgain makes the hit the reaction answered, and the others it stopped, wait
// for the reaction again.
func (u *undoer) hitsWaitAgain(ctx context.Context, ev actionEvent) error {
	if err := u.emptyHitBack(ctx, ev.Pending); err != nil {
		return err
	}
	if ev.Pending != "" { // a reaction to a fall holds no hit
		if _, err := u.c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: ev.Pending, Status: pendingAwaitingReaction}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("put back the pending damage: %w", err)
		}
		if err := u.groupEffectsBack(ctx, ev.Pending); err != nil { // it waits again: its effect has not landed
			return err
		}
	}
	for _, h := range ev.AlsoStopped {
		if _, err := u.c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: h.Pending, Status: h.PrevStatus}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("put back the other hit: %w", err)
		}
	}
	return nil
}

// reactionDeclined: the offer or the window waits for its answer again.
func (u *undoer) reactionDeclined(ctx context.Context, ev actionEvent) error {
	if ev.OfferID != "" { // an opportunity offer turned down or skipped: it waits again
		return offerWaits(ctx, u.c, ev.OfferID)
	}
	if err := u.s.reopenWindowOf(ctx, u.c, ev); err != nil {
		return err
	}
	if ev.Pending == "" { // a window that holds no damage (a FEATURE window passed): nothing waits for a reaction
		return nil
	}
	if err := u.emptyHitBack(ctx, ev.Pending); err != nil {
		return err
	}
	if err := u.setStatus(ctx, ev.Pending, pendingAwaitingReaction); err != nil {
		return err
	}
	return u.groupEffectsBack(ctx, ev.Pending)
}

// deathSaveRolled: the death saves as they were, and the hit points a natural 20
// had given.
func (u *undoer) deathSaveRolled(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if err := u.dieHeldAgain(ctx, who, ev); err != nil {
		return err
	}
	if ev.Indomitable != nil { // the use of Indomitable the new roll spent
		if err := u.spendResourceBack(ctx, who, indomitableResource); err != nil {
			return err
		}
	}
	if ev.Before != nil { // a natural 20 brought it back with 1 hit point, or a hook gave hit points
		after, err := u.putVitals(ctx, who, *ev.Before)
		if err != nil {
			return err
		}
		u.keep(after)
	}
	if err := u.hookBack(ctx, who, ev.Hook); err != nil {
		return err
	}
	return u.setDeath(ctx, who, ev.DeathBefore)
}

// conditionsSet: the master's conditions, the concentration it ended and the
// creatures that went with it.
func (u *undoer) conditionsSet(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if ev.CondSet {
		if err := u.setConditionsBack(ctx, who.ID, ev.CondBefore); err != nil {
			return err
		}
	}
	return u.endedConcentrationBack(ctx, who, ev)
}

// tempBack gives back the temporary hit points the ended effects of the action took off (Heroism's).
func (u *undoer) tempBack(ctx context.Context, ev actionEvent) error {
	if len(ev.TempCleared) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, u.c)
	if err != nil {
		return err
	}
	for _, tc := range ev.TempCleared {
		who, ok := combatantByID(cs, tc.Combatant)
		if !ok {
			continue
		}
		temp := min(tc.Temp, maxTempHitPoints)
		if holdsHP(who) {
			hp := hpOf(who)
			hp.Temp = temp
			if err := u.setHP(ctx, who, hp); err != nil {
				return err
			}
			continue
		}
		_, after, err := u.s.vitalsOf(ctx, u.c, who.CharacterID, &playv1.AdjustCharacterVitalsRequest{HitPointsTemporary: &temp})
		if err != nil {
			return err
		}
		u.keep(after)
	}
	return nil
}

// endedConcentrationBack puts back the concentration an action ended (stopConcentrating), the
// creatures that went with it and the Hunter's Mark it took off.
func (u *undoer) endedConcentrationBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.ConcEnded != "" {
		if err := u.c.q.SetCombatantConcentration(ctx, playdb.SetCombatantConcentrationParams{ID: who.ID, ConcentrationSpell: &ev.ConcEnded}); err != nil {
			return fmt.Errorf("put back the concentration: %w", err)
		}
	}
	if len(ev.Dismissed) > 0 {
		if err := u.s.rejoinCreatures(ctx, u.c, ev.Dismissed, ev.Unseated); err != nil {
			return err
		}
	}
	return u.marksBack(ctx, ev.MarksBefore)
}

func (u *undoer) wildShapeStarted(ctx context.Context, ev actionEvent) error {
	return u.s.shapeUndo(ctx, u.c, eventWildShapeStarted, ev, u.find, u.keep)
}

func (u *undoer) wildShapeEnded(ctx context.Context, ev actionEvent) error {
	return u.s.shapeUndo(ctx, u.c, eventWildShapeEnded, ev, u.find, u.keep)
}

func (u *undoer) familiarSight(ctx context.Context, ev actionEvent) error {
	return u.s.sightUndo(ctx, u.c, ev, u.find, u.keep)
}
