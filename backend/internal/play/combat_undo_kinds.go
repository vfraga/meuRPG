package play

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// One function for each kind of event the master's Desfazer takes back (takeBack,
// combat_undo.go). Each one puts back what its event changed, with the "before"
// the event kept. A combatant that is gone (its character was deleted meanwhile)
// is skipped: there is nothing left to put back on it. The larger kinds are in the
// other combat_undo_*.go files.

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
	eventConsumableUsed:    (*undoer).featureUsed, // its economy, its heal and its effect
	eventCombatantMoved:    (*undoer).combatantMoved,
	eventTrapTriggered:     (*undoer).trapTriggered,
	eventActionTaken:       (*undoer).actionTaken,
	eventHitPointsAdjusted: (*undoer).hitPointsAdjusted,
	eventSpellCast:         (*undoer).spellCast,
	eventReactionUsed:      (*undoer).reactionUsed,
	eventReactionDeclined:  (*undoer).reactionDeclined,
	eventReactionAnswered:  (*undoer).rebukeBack,
	eventDeathSaveRolled:   (*undoer).deathSaveRolled,
	eventConditionsSet:     (*undoer).conditionsSet,
	eventWildShapeStarted:  (*undoer).wildShapeStarted,
	eventWildShapeEnded:    (*undoer).wildShapeEnded,
	eventFamiliarSight:     (*undoer).familiarSight,
	eventLegendarySpent:    (*undoer).legendaryBack,
	eventActionReadied:     (*undoer).readiedBack,
	eventReadiedFired:      (*undoer).readiedFiredBack,
	eventHitRider:          (*undoer).riderAnswered,
	eventTurnEnded:         (*undoer).turnBack,
	eventCombatantRemoved:  (*undoer).turnBack,
	eventTurnPartEnded:     (*undoer).turnBack,
	eventLastingEnded:      (*undoer).turnBack,

	eventCombatantsAdded:       (*undoer).entryBack,
	eventInitiativeSubmitted:   (*undoer).rollBack,
	eventInitiativeCorrected:   (*undoer).rollBack,
	eventLegendarySaveAnswered: (*undoer).savesAnswered,
	eventZoneMoved:             (*undoer).zoneMoveBack,
	eventZoneMembersSet:        (*undoer).zoneMoveBack,
	eventLastingSaved:          (*undoer).effectSaved,

	eventCombatantMounted:    (*undoer).mountBack,
	eventCombatantDismounted: (*undoer).dismountBack,

	eventConcentrationSaveAsked:  (*undoer).concentrationAsked,
	eventConcentrationSaveRolled: (*undoer).concentrationSaved,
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
	cs, err := listCombatants(ctx, u.c)
	if err != nil {
		return err
	}
	who, ok := combatantByID(cs, id)
	if !ok {
		return nil
	}
	return writeConditions(ctx, u.c, &who, before, nil, nil)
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

// hideResolved: the master's reveal, the hiding comes back as it was.
func (u *undoer) hideResolved(ctx context.Context, ev actionEvent) error {
	return restoreHiding(ctx, u.c, ev.Actor, ev.HidBefore)
}

// trapTriggered: the trap armed again, the hit points and conditions it changed put
// back, and the pending damages it opened gone (MR-035).
func (u *undoer) trapTriggered(ctx context.Context, ev actionEvent) error {
	if ev.Trap == nil {
		return nil
	}
	return u.s.takeBackTrap(ctx, u.c, *ev.Trap, u.find)
}

// takeBackTrap puts back what a firing did, inside the undo's transaction: the
// pending damages it opened are deleted, the hit points and conditions of the
// combatants it changed are put back, and the trap is armed again. A combatant or
// a trap that is gone is skipped.
func (s *Service) takeBackTrap(ctx context.Context, c *combatTx, ev trapFireEvent, find func(string) (playdb.Combatant, bool)) error {
	// The last damage of a combatant is undone first, so the hit points go back
	// part by part to where each part found them.
	for _, cc := range slices.Backward(ev.Caught) {
		who, ok := find(cc.Target)
		if err := unspend(ctx, c, cc.EffectsSpent); err != nil {
			return err
		}
		if err := takeBackDamages(ctx, c, cc, who, ok); err != nil {
			return err
		}
		if ok && cc.CondSet {
			if err := putBackConditions(ctx, c, cc, who); err != nil {
				return err
			}
		}
	}
	if s.traps == nil || ev.ExtendsID != "" {
		return nil // an extension never changed the trap
	}
	return s.traps.RestoreTrap(ctx, c.tx, c.session.CampaignID, ev.MapID, ev.PointID, ev.PrevState, ev.PrevTriggeredAt, c.now)
}

// takeBackDamages deletes the pending damages one creature caught by the firing got, the last
// first, and puts back the hit points of the ones that landed at once.
func takeBackDamages(ctx context.Context, c *combatTx, cc trapCaughtEvent, who playdb.Combatant, ok bool) error {
	for _, d := range slices.Backward(cc.Damages) {
		if err := c.q.DeletePendingDamage(ctx, d.Pending); err != nil {
			return fmt.Errorf("take back the trap's damage: %w", err)
		}
		if ok && d.Applied && d.Before != nil {
			if err := c.q.SetCombatantHitPoints(ctx, playdb.SetCombatantHitPointsParams{ID: who.ID, HpCurrent: &d.Before.HP, HpTemp: &d.Before.Temp, Defeated: d.Before.Defeated}); err != nil {
				return fmt.Errorf("put back the hit points: %w", err)
			}
		}
	}
	return nil
}

// putBackConditions gives the combatant the conditions it had before the firing.
func putBackConditions(ctx context.Context, c *combatTx, cc trapCaughtEvent, who playdb.Combatant) error {
	before := cc.CondBefore
	if before == nil {
		before = []string{} // the column is not null; an empty list is not written in the event
	}
	return writeConditions(ctx, c, &who, before, nil, nil)
}

// hitPointsAdjusted: the master's correction of a combatant's hit points.
func (u *undoer) hitPointsAdjusted(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	switch {
	case !ok || ev.Before == nil:
		return nil
	case !holdsHP(who):
		ev.Target = ev.Actor // damageApplied's own road: a correction has no pending damage that waits again
		return u.damageApplied(ctx, ev)
	}
	return u.setHP(ctx, who, *ev.Before)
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

// deathSaveRolled: the death saves as they were, and the hit points a natural 20
// had given.
func (u *undoer) deathSaveRolled(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if err := u.saveRollBack(ctx, who, ev); err != nil {
		return err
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

// saveRollBack gives back what a saving throw's roll kept aside: the held die and the use of Indomitable.
func (u *undoer) saveRollBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if err := u.dieHeldAgain(ctx, who, ev); err != nil || ev.Indomitable == nil {
		return err
	}
	return u.spendResourceBack(ctx, who, indomitableResource)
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

// tempBack gives back the temporary hit points the ended effects of the action took off (Heroism's). One whose hit
// points the event keeps from before the turn passed has them there (catchesBack).
func (u *undoer) tempBack(ctx context.Context, ev actionEvent) error {
	if len(ev.TempCleared) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, u.c)
	if err != nil {
		return err
	}
	var before map[string]hpState
	if ev.Turn != nil && ev.ZoneMove != nil {
		before = ev.ZoneMove.HP
	}
	for _, tc := range slices.Backward(ev.TempCleared) { // the first of a combatant is what it had
		who, ok := combatantByID(cs, tc.Combatant)
		if _, there := before[tc.Combatant]; there || !ok {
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

// endedConcentrationsBack puts back the concentrations the action ended (ev.EndedConcentrations), never over
// another spell one of them concentrates on since. Nor over what a cast that started a concentration of its own put
// back (castConcentrationBack).
func (u *undoer) endedConcentrationsBack(ctx context.Context, ev actionEvent) error {
	if len(ev.EndedConcentrations) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, u.c)
	if err != nil {
		return err
	}
	for _, e := range ev.EndedConcentrations {
		who, ok := combatantByID(cs, e.Combatant)
		if !ok || who.ConcentrationSpell != nil || ev.Concentrate && e.Combatant == ev.Actor {
			continue
		}
		back := actionEvent{ConcEnded: e.Spell, Dismissed: e.Dismissed, Unseated: e.Unseated, MarksBefore: e.Marks}
		if err := u.endedConcentrationBack(ctx, who, back); err != nil {
			return err
		}
	}
	return nil
}

// endedZonesBack gives back the areas that ended, as they were: one of a concentration whose caster is gone, or
// concentrates on something else by now, stays ended.
func (u *undoer) endedZonesBack(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := u.c.q.RestoreConcentrationZones(ctx, playdb.RestoreConcentrationZonesParams{EncounterID: u.c.enc.ID, Ids: ids})
	if err != nil {
		return fmt.Errorf("give back the spell zones: %w", err)
	}
	for _, z := range zonesOfRows(spellZones(rows)) {
		u.c.zoneChanged(z)
	}
	return nil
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

// withEndedEffects keeps what the change ended in its event, so that the undo puts it back (RN-22).
func withEndedEffects(c *combatTx, payload any) any {
	ev, ok := payload.(actionEvent)
	if !ok {
		return payload
	}
	if !c.takenBack() {
		ev.Relabeled = c.relabeled // the undo of a cast reads it in the answers to its catches that have no undo of their own
	}
	fell := c.fell
	out := c.takeEnded(endedMark{}, ev)
	c.fell = fell // who fell is still told after the event is written (releasedNow)
	return out
}

// moveSince appends to to what from got after the mark, and cuts it from from.
func moveSince[S ~[]E, E any](to, from *S, mark int) {
	*to = append(*to, (*from)[mark:]...)
	*from = slices.Clip((*from)[:mark])
}

// creatureToPutBack is the creature whose square the undo of ev changes behind the mover's
// back: the target of a damage that took the mover back to where it left the reach, or the
// creature a move dragged.
func creatureToPutBack(ev actionEvent) string {
	if ev.ReturnedFrom != nil {
		return ev.Target
	}
	return ev.Dragged
}

// refuseCorrected refuses the undo when what went back (wentBack) names a character the master adjusted ("Ajustar") since. Asked
// after the put-back: the transaction then leaves nothing written.
func (u *undoRun) refuseCorrected(ctx context.Context, c *combatTx, cs []playdb.Combatant, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow) error {
	at := slices.IndexFunc(recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == last.ID })
	went, err := u.wentBack(ctx, c, recent, last)
	for _, e := range recent[:at] {
		if e.Kind == eventCharacterVitalsAdjusted && e.CharacterID != nil {
			for _, who := range slices.Concat(cs, u.back) { // a creature's character is its owner's: only who holds no hit points of its own counts
				if id := []byte(who.ID); who.CharacterID == *e.CharacterID && !holdsHP(who) && bytes.Contains(went, id) {
					return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_UNDO_TARGET_CHANGED,
						"something changed the character after the action: nothing was undone",
						func(b *playv1.EncounterBlocked) { b.CombatantIds = []string{who.ID} })
				}
			}
		}
	}
	return err
}

// wentBack is the payloads of the action and of the events that went back with it. Of a removal and a master's end, it is whose
// own state the step changed (it reads otherwise than before the undo) and, of a removal, who left. It keeps a quiet undo's lines.
func (u *undoRun) wentBack(ctx context.Context, c *combatTx, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow) ([]byte, error) {
	went := slices.Clone(last.Payload)
	for _, e := range recent {
		if !slices.Contains(u.alsoUndone, e.ID) {
			continue
		}
		went = append(went, e.Payload...)
		if line, _ := readEvent(e.Payload); u.quiet && logHandlers[e.Kind] != nil && !line.Secret && (!line.Fogged || len(line.SeenBy) > 0) {
			u.open = append(u.open, line)
		}
	}
	if last.Kind != eventCombatantRemoved && last.Kind != eventLastingEnded {
		return went, nil
	}
	went = []byte(strings.Join(idsOf(u.back), " "))
	is, err := c.q.ListOwnStates(ctx, c.enc.ID)
	for _, was := range u.own {
		if !slices.Contains(is, was) || slices.ContainsFunc(u.vitals, func(v *playv1.CharacterVitals) bool { return v.GetCharacterId() == was.CharacterID }) {
			went = append(went, was.ID...)
		}
	}
	return went, err
}

// noteSnapBack remembers where the creature the undo puts back stands, if placed: the fog follows it when it moves.
func (u *undoRun) noteSnapBack(ctx context.Context, c *combatTx, id string) error {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	if t, ok := combatantByID(cs, id); ok && placed(t) {
		sq := squareOfCombatant(t)
		u.snapBack, u.snapped = &sq, id
	}
	return nil
}

// notUndone is the list, newest first, without the events an undo took back. The undos' own events stay: each one is where a
// change ends, as any event with a key is.
func notUndone(recent []playdb.ListRecentSessionEventsRow) []playdb.ListRecentSessionEventsRow {
	undone := map[string]bool{}
	return slices.DeleteFunc(slices.Clone(recent), func(e playdb.ListRecentSessionEventsRow) bool {
		if e.Kind == eventActionUndone { // newer than all it took back
			markUndone(undone, e.Payload)
		}
		return undone[e.ID]
	})
}

// standingEvents are the session's latest events that no undo took back, newest first.
func standingEvents(ctx context.Context, q *playdb.Queries, sessionID string) ([]playdb.ListRecentSessionEventsRow, error) {
	recent, err := q.ListRecentSessionEvents(ctx, playdb.ListRecentSessionEventsParams{GameSessionID: sessionID, Limit: recentEvents})
	if err != nil {
		return nil, fmt.Errorf("read the latest events: %w", err)
	}
	return notUndone(recent), nil
}

// linesBefore are the lines the action wrote before its own event about what its undo
// puts back: the "ended" lines of the effects it ended, the "added" lines of what those
// left behind, the "revealed" lines of the creatures it revealed and the lines of the
// table states it began or ended. The undo takes them
// back with the action (UndoneAlso), so that no log keeps them and they do not stop the
// undo chain.
func (ev actionEvent) linesBefore() []string {
	lines := slices.Concat(ev.EndedLines, ev.FollowUpLines, ev.RevealLines, ev.StateLines, ev.EffectLines)
	if ev.Parried != nil {
		lines = append(lines, ev.Parried.Event) // the Parry's line goes with the attack it turned into a miss
	}
	if ev.AmmoLine != "" {
		lines = append(lines, ev.AmmoLine) // the shot's line goes with the attack that fired it
	}
	if ev.Readied != nil && ev.Readied.Line != "" {
		lines = append(lines, ev.Readied.Line) // the readied action's line goes with the action its use ran
	}
	return lines
}

// overtaken says something passed over since the step, which stays when it is taken back, undid what the step would put back: a
// turn that passed, the end of an effect, of a concentration or of a table state the step's turn start counted, or what an area did to a
// creature whose conditions the step changed. An answer to a question the step asked goes back with it, and its lines too.
func overtaken(c chainEvent, step actionEvent) bool {
	var back []string
	for _, e := range c.recent { // newest first: an answer before its lines
		if e.ID == c.row.ID {
			break
		}
		ev, err := readEvent(e.Payload)
		if err != nil || slices.Contains(back, e.ID) {
			continue
		}
		if ev.ZoneMove != nil && step.ZoneMove != nil && slices.Contains(step.ZoneMove.Windows, ev.ZoneMove.Answered) {
			back = append(back, ev.linesBefore()...)
			continue
		}
		caught := ev.ByZoneMove && step.Turn.Snaps[cmp.Or(ev.Target, ev.Actor)].Conditions != nil
		counted := e.Kind == eventStateChanged && slices.ContainsFunc(step.Turn.States, func(s actionEvent) bool { return s.Actor == ev.Actor })
		if caught || counted || slices.Contains([]string{eventTurnEnded, eventTurnPartEnded, eventLastingEnded}, e.Kind) || ev.Reaction != nil && ev.Reaction.Kind == concentrationEnd {
			return true
		}
	}
	return false
}

// lateUndoable says an addition, an initiative or a use of a consumable is one the undo can take back: the entry of a
// player's character into a running fight, a roll made in one (#1625) and a use in a running combat. Any other event of
// the kinds passes as it is. An end of turn and a master's end of an effect or an area are ones only with their mark (keepTurn), a removal
// only with its copy and its mark.
func lateUndoable(c chainEvent) bool {
	if turnEnd(c.row.Kind) || c.row.Kind == eventLastingEnded || c.row.Kind == eventCombatantRemoved {
		ev, ok := c.payload()
		return ok && ev.Turn != nil && (turnEnd(c.row.Kind) || (ev.Removed != "" || c.row.Kind == eventLastingEnded) && !overtaken(c, ev))
	}
	if c.row.Kind == eventConsumableUsed { // one in a combat in setup keeps no hit points, and closes the chain
		ev, ok := c.payload()
		return ok && ev.HPKept
	}
	if c.row.Kind != eventCombatantsAdded && c.row.Kind != eventInitiativeSubmitted {
		return true
	}
	ev, ok := c.payload()
	return ok && (ev.LateJoin != nil || ev.LateRoll != nil)
}
