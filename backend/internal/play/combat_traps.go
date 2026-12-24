package play

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/against"
	"github.com/PuraFome/meuRPG/backend/internal/play/critrule"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/traprolls"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A trap fired in a combat (MR-035). The maps module owns
// the trap (where it is, whether it is armed, who knows it); this file is the
// combat's side of it: who the trap catches, what the dice do to each combatant
// and how the master takes it back.
//
// How a trap fires in a combat:
//
//   - A player's character or a creature of one ends its move on a square of the
//     area, or the straight move runs into the area and stops on its first square
//     (Terrain.MoveUntil with the area as stopAt), or a jump lands in it. An NPC
//     never fires a trap by walking. The master's move of a player's character or
//     creature counts as a landing. MoveCombatant calls the hook (trapHook) at
//     three points and does nothing else here.
//   - The master fires any trap by hand (PlayService.FireTrap) and picks who is
//     caught.
//   - The effect is rolled by the server (play/traprolls). Damage to an NPC or a
//     creature lands at once, conditions go on the combatants, and damage to a
//     player's character is a pending damage that waits for the master (RN-02).
//   - The firing is one event, `trap_triggered`, with everything an undo needs: the
//     master's "Desfazer" puts the trap, the hit points, the conditions and the
//     pending damages back. A move that fired a trap writes two events (the move,
//     then the firing), so the master takes the firing back first.

// trapFireEvent is the payload of `trap_triggered` (IDs and numbers only, no name:
// docs/privacy.md), and what a combat's undo and log read back.
type trapFireEvent struct {
	PointID string `json:"point_id"`
	MapID   string `json:"map_id"`
	// PrevState and PrevTriggeredAt are the trap's state before the firing: the
	// undo puts them back.
	PrevState       string     `json:"prev_state"`
	PrevTriggeredAt *time.Time `json:"prev_triggered_at,omitempty"`
	// Manual says the master fired it. ExtendsID is the firing this one adds creatures
	// to (the master picks who is caught, D5): the trap is not triggered again, and an
	// undo takes back only the creatures it added.
	Manual    bool   `json:"manual,omitempty"`
	ExtendsID string `json:"extends_id,omitempty"`
	// Part says this event holds the creatures that did not fit the firing's own
	// event (the payload is capped): it extends the firing, and an undo takes it
	// back together with the events of the same firing.
	Part bool `json:"part,omitempty"`
	// Held says the fall damage waited for a Feather Fall: the firing cannot be
	// undone any more once the damage lands.
	Held bool `json:"held,omitempty"`
	// Caught is what happened to each creature the trap caught, in order. In a
	// combat the target is a combatant; outside one, a character.
	Caught []trapCaughtEvent `json:"caught,omitempty"`
}

// trapCaughtEvent is what a trap did to one creature.
type trapCaughtEvent struct {
	Target    string `json:"target_id"`
	Character string `json:"character_id,omitempty"`
	// Player says the target is a player's character: its damage waits for the
	// master.
	Player bool `json:"player,omitempty"`
	// Hidden says the master had hidden the target when the trap fired: its line is
	// never the players', even after the master reveals it (RN-10).
	Hidden  bool              `json:"hidden,omitempty"`
	Attacks []trapAttackEvent `json:"attacks,omitempty"`
	Saves   []saveRoll        `json:"saves,omitempty"` // one, or one for each hit of a trap that asks it of the creatures it hit
	// SaveSources are the circumstances of the creature's saving throws (the same for each of them).
	SaveSources []sourceRec       `json:"save_sources,omitempty"`
	Damages     []trapDamageEvent `json:"damages,omitempty"`
	// Conditions are the keys the trap gave; in a combat CondBefore are the
	// combatant's conditions before, which the undo puts back (CondSet).
	Conditions []string `json:"conditions,omitempty"`
	// On a map with the fog of war, Fogged says an NPC was caught and SeenBy lists the
	// players (user IDs) who saw it then: the firing is public, the NPC's part of its
	// line is theirs alone (combat_fog.go).
	Fogged       bool     `json:"fogged,omitempty"`
	SeenBy       []string `json:"seen_by,omitempty"`
	CondSet      bool     `json:"cond_set,omitempty"`
	CondBefore   []string `json:"cond_before,omitempty"`
	EffectsSpent []string `json:"effects_spent,omitempty"`
}

// trapAttackEvent is one attack of the trap at a creature.
type trapAttackEvent struct {
	D20      int32  `json:"d20"`
	Modifier int32  `json:"modifier"`
	Total    int32  `json:"total"`
	Outcome  string `json:"outcome"`
	TargetAC int32  `json:"target_ac,omitempty"` // the master's alone
	// The attack rolled with advantage or disadvantage: the other d20, which of the two
	// came first (D20 is the die that counts) and the circumstances.
	D20B    int32       `json:"d20_b,omitempty"`
	Counted int32       `json:"counted,omitempty"`
	Mode    string      `json:"mode,omitempty"`
	Sources []sourceRec `json:"sources,omitempty"`
}

// sourceRec is a circumstance of a roll as an event keeps it: the kind, the side
// it favors and the condition it comes from.
type sourceRec struct {
	Kind      string `json:"k"`
	Effect    int    `json:"e"`
	Condition string `json:"c,omitempty"`
	Hidden    bool   `json:"h,omitempty"` // a player reads "Outra fonte": the master hides the effect (RN-10)
	Shown     bool   `json:"s,omitempty"` // an effect's own advantage or disadvantage the player may read; with neither flag it reads as hidden
}

// sourceRecs are the circumstances of a roll as its event keeps them, the ones hide says marked (RN-10).
func sourceRecs(sources []combat.Source, hide func(combat.Source) bool) []sourceRec {
	var out []sourceRec
	for _, s := range sources {
		hidden := hide != nil && hide(s)
		out = append(out, sourceRec{Kind: s.Kind, Effect: int(s.Effect), Condition: s.Condition, Hidden: hidden, Shown: !hidden && advantage.FromEffect(s)})
	}
	return out
}

// shownRecs writes the circumstances for the viewer who may read them.
func shownRecs(recs []sourceRec, names func(string) string, master bool) []*playv1.AdvantageSource {
	var sources []combat.Source
	hidden := map[combat.Source]bool{}
	for _, r := range recs {
		src := combat.Source{Kind: r.Kind, Effect: combat.RollMode(r.Effect), Condition: r.Condition}
		sources, hidden[src] = append(sources, src), r.Hidden || !r.Shown && advantage.FromEffect(src)
	}
	hide := func(src combat.Source) bool { return !master && (hidden[src] || advantage.HidesFromPlayers(src)) }
	return advantage.ShownSourcesHiding(sources, names, hide)
}

// trapDamageEvent is one damage part rolled for a creature: the roll, and what it
// did (damageHit: where it waits, what landed at once, what an undo puts back).
type trapDamageEvent struct {
	damageHit
	Type      string  `json:"damage_type"`
	DiceCount int32   `json:"dice_count,omitempty"`
	DiceSides int32   `json:"dice_sides,omitempty"`
	Bonus     int32   `json:"bonus,omitempty"`
	Faces     []int32 `json:"faces,omitempty"`
	RollTotal int32   `json:"roll_total"`
	Critical  bool    `json:"critical,omitempty"`
	// CriticalMax is what the table's critical rule added without rolling (already
	// in RollTotal); MaxRule says the table's rule was "máximo mais uma rolagem".
	CriticalMax int32 `json:"critical_max,omitempty"`
	MaxRule     bool  `json:"critical_max_rule,omitempty"`
}

// trapD20 and trapDice are the server's rolls for a trap: always in the app (the
// trap is the master's; the table's own dice are for the players' rolls, RN-18).
func (s *Service) trapD20() (int, error) {
	face, _, err := s.d20(rollInput{inApp: true}, 0)
	return face, err
}

func (s *Service) trapDice(e dice.Expr) (dice.Result, error) {
	res, err := dice.Roll(s.roller, e)
	if err != nil {
		return dice.Result{}, fmt.Errorf("roll the trap's damage: %w", err)
	}
	return res, nil
}

// trapTargetsOf works out what the arithmetic needs of each combatant caught: its
// armor class when the trap attacks, and its saving throw bonus when it asks one.
func (s *Service) trapTargetsOf(ctx context.Context, tx pgx.Tx, campaignID string, trap maplink.Trap, effect *rulesv1.TrapEffect, caught []playdb.Combatant, sun sunReading, states map[string][]playdb.CombatantState) ([]trapTarget, error) {
	ability := traprolls.SaveAbility(effect)
	out := make([]trapTarget, len(caught))
	for i, c := range caught {
		if err := s.trapTargetOf(ctx, tx, campaignID, trap, effect, c, sun, states, ability, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// trapTargetOf is what the trap's roll needs of one caught combatant: its modes, its armor class and its save.
func (s *Service) trapTargetOf(ctx context.Context, tx pgx.Tx, campaignID string, trap maplink.Trap, effect *rulesv1.TrapEffect, c playdb.Combatant, sun sunReading, states map[string][]playdb.CombatantState, ability string, out *trapTarget) error {
	out.ID = c.ID
	if err := s.trapModesOf(ctx, tx, campaignID, trap, c, sun, states, ability, against.TrapSave(effect), out); err != nil {
		return err
	}
	if traprolls.NeedsAC(effect) {
		sheet, err := s.sheetOf(ctx, tx, campaignID, c)
		if err != nil {
			return err
		}
		out.ArmorClass = combat.FinalArmorClass(int(c.EffectAcMin), sheet.ArmorClass, int(c.AcBonus), int(c.EffectAcBonus))
	}
	if ability != "" {
		save, err := s.saveOf(ctx, tx, campaignID, c, ability)
		if err != nil {
			return err
		}
		save = withRollBonus(save, states, c.ID, ability)
		out.Save, out.SaveKnown = save.Bonus, save.Known
	}
	return nil
}

// fireInCombat fires the trap on the combatants it caught, inside the change's
// transaction, and returns the event: the trap is marked triggered (public from
// now on), the effect is rolled, and each result lands where it belongs. The
// caller writes the event and touches the combat. maplink.ErrTrapNotArmed comes
// back as it is.
func (s *Service) fireInCombat(ctx context.Context, c *combatTx, trap maplink.Trap, caught []playdb.Combatant, manual bool, extends string) (*trapFireEvent, error) {
	ev := &trapFireEvent{PointID: trap.PointID, MapID: trap.MapID, Manual: manual, ExtendsID: extends}
	prev, err := s.triggerInCombat(ctx, c, trap, ev)
	if err != nil {
		return nil, err
	}
	outcomes, err := s.rollTrapInCombat(ctx, c, trap, prev.Spec.GetEffect(), caught)
	if err != nil {
		return nil, err
	}
	fallWins, err := s.trapFallWindows(ctx, c, prev, caught, outcomes, ev.PointID)
	if err != nil {
		return nil, err
	}
	holdFall := len(fallWins) > 0
	for i, o := range outcomes {
		cc, err := s.caughtInCombat(ctx, c, ev.PointID, caught[i], o, holdFall)
		if err != nil {
			return nil, err
		}
		ev.Caught = append(ev.Caught, cc)
	}
	if holdFall {
		ev.Held = true
		if _, err := s.openWindows(ctx, c, newGroup(), nil, fallWins); err != nil {
			return nil, err
		}
	}
	return ev, nil
}

// triggerFiredTrap marks the trap triggered, unless the firing extends another (which already
// did), and writes into the event the state the undo puts back. It returns the trap as it was
// before.
func (s *Service) triggerFiredTrap(ctx context.Context, c *combatTx, trap maplink.Trap, ev *trapFireEvent) (maplink.Trap, error) {
	if ev.ExtendsID != "" {
		return trap, nil
	}
	prev, err := s.traps.TriggerTrap(ctx, c.tx, c.session.CampaignID, trap.MapID, trap.PointID, c.now)
	if err != nil {
		return trap, err
	}
	ev.PrevState, ev.PrevTriggeredAt = prev.State, prev.TriggeredAt
	return prev, nil
}

// triggerInCombat is triggerFiredTrap for a firing in a combat: a trap deleted meanwhile is simply
// not armed. maplink.ErrTrapNotArmed is the caller's to turn into an answer.
func (s *Service) triggerInCombat(ctx context.Context, c *combatTx, trap maplink.Trap, ev *trapFireEvent) (maplink.Trap, error) {
	prev, err := s.triggerFiredTrap(ctx, c, trap, ev)
	if connect.CodeOf(err) == connect.CodeNotFound {
		err = maplink.ErrTrapNotArmed // deleted meanwhile: it is simply not there
	}
	return prev, err
}

// rollTrapInCombat rolls the effect against the combatants caught, and ends the effects whose
// die a saving throw used.
func (s *Service) rollTrapInCombat(ctx context.Context, c *combatTx, trap maplink.Trap, effect *rulesv1.TrapEffect, caught []playdb.Combatant) ([]trapOutcome, error) {
	states, err := s.readStatesAt(ctx, c.tx, c.enc.ID, nil)
	if err != nil {
		return nil, err
	}
	targets, err := s.trapTargetsOf(ctx, c.tx, c.session.CampaignID, trap, effect, caught, s.sunOnce(ctx, c.q, c.enc, caught...), states)
	if err != nil {
		return nil, err
	}
	for i, who := range caught {
		unseen, err := c.unseenByRider(ctx, who)
		if err != nil {
			return nil, err
		}
		targets[i].Hide = hiddenToRoller(states, who, unseen)
	}
	outcomes, err := traprolls.Resolve(effect, targets, critrule.RuleOf(c.rules), s.trapD20, s.trapDice, s.trapExtraDice)
	if err != nil {
		return nil, err
	}
	if err := s.spendTrapDice(ctx, c, outcomes); err != nil {
		return nil, err
	}
	return outcomes, nil
}

// trapFallWindows are the windows a pit's fall can be slowed in by a Feather Fall or a monk's Slow Fall
// (PM-04): its damage waits for them when somebody can answer. outcomes are the rolls of the caught,
// in the same order.
func (s *Service) trapFallWindows(ctx context.Context, c *combatTx, prev maplink.Trap, caught []playdb.Combatant, outcomes []trapOutcome, pointID string) ([]windowSpec, error) {
	fall := s.fallDepth(prev)
	if fall <= 0 || len(caught) == 0 {
		return nil, nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	return s.fallWindows(ctx, c, cs, caught, fallDamagesOf(caught, outcomes), pointID, fall)
}

// caughtInCombat is what the trap did to one combatant: its attacks and saves as the event keeps
// them, the conditions it gave, and each damage part where it lands. who is a copy that follows
// the combatant's hit points and conditions from one part to the next.
func (s *Service) caughtInCombat(ctx context.Context, c *combatTx, pointID string, who playdb.Combatant, o trapOutcome, hold bool) (trapCaughtEvent, error) {
	cc := trapCaughtEvent{Target: who.ID, Character: who.CharacterID, Player: who.Kind == kindPlayer, Hidden: who.Hidden}
	for _, a := range o.Attacks {
		cc.Attacks = append(cc.Attacks, trapAttackEventOf(a, o.Target))
	}
	if len(o.Attacks) > 0 {
		var err error
		if cc.EffectsSpent, err = s.spendAttackEffects(ctx, c, "", who.ID); err != nil {
			return trapCaughtEvent{}, err
		}
	}
	cc.Saves = savesEventOf(o.Saves)
	cc.SaveSources = sourceRecs(o.Target.SaveSources, o.Target.Hide)
	if err := giveTrapConditions(ctx, c, &cc, &who, o.Conditions); err != nil {
		return trapCaughtEvent{}, err
	}
	for _, d := range o.Damages {
		if d.Amount <= 0 && !d.Half {
			continue // a roll of 0 has nothing to apply
		}
		de, err := s.trapDamageInCombat(ctx, c, pointID, &who, d, hold)
		if err != nil {
			return trapCaughtEvent{}, err
		}
		cc.Damages = append(cc.Damages, de)
	}
	return cc, nil
}

// giveTrapConditions puts the conditions the trap gives on the combatant, and keeps in the event
// the ones it had before, which the undo puts back. Conditions it has already change nothing.
func giveTrapConditions(ctx context.Context, c *combatTx, cc *trapCaughtEvent, who *playdb.Combatant, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	merged := slices.Clone(who.Conditions)
	for _, k := range keys {
		if immune, err := c.immuneToCondition(ctx, *who, k); err != nil {
			return err
		} else if immune {
			continue
		}
		merged = traprolls.AppendOnce(merged, k)
	}
	cc.Conditions = keys
	if slices.Equal(merged, who.Conditions) {
		return nil
	}
	if err := c.q.SetCombatantConditions(ctx, playdb.SetCombatantConditionsParams{ID: who.ID, Conditions: merged}); err != nil {
		return fmt.Errorf("give the trap's conditions: %w", err)
	}
	cc.CondSet, cc.CondBefore = true, who.Conditions
	wasProne := slices.Contains(who.Conditions, condProne)
	who.Conditions = merged
	if !wasProne && slices.Contains(merged, condProne) { // a rider knocked prone owes a save (combat_mount_save.go)
		return c.svc.riderProne(ctx, c, who.ID)
	}
	return nil
}

// attackOutcome is how an event words the result of an attack roll.
func attackOutcome(a traprolls.AttackRoll) string {
	switch {
	case a.Hit && a.Critical:
		return outcomeCrit
	case a.Hit:
		return outcomeHit
	}
	return outcomeMiss
}

// trapAttackEventOf is an attack roll at the target as the event keeps it.
func trapAttackEventOf(a traprolls.AttackRoll, t trapTarget) trapAttackEvent {
	sources := t.AttackSources
	if a.Later {
		sources = t.Later.Sources
	}
	return trapAttackEvent{
		D20: conv.Int32(a.D20), Modifier: conv.Int32(a.Bonus), Total: conv.Int32(a.Total), Outcome: attackOutcome(a), TargetAC: conv.Int32(a.ArmorClass),
		D20B: conv.Int32(a.Other), Counted: conv.Int32(a.Counted), Mode: advantage.ModeKey(a.Mode), Sources: sourceRecs(sources, t.Hide),
	}
}

// fallDepth is the depth in feet of the pit a trap is, 0 for any other trap.
func (s *Service) fallDepth(t maplink.Trap) int32 {
	if s.traps == nil || t.Spec.GetPresetKey() == "" {
		return 0
	}
	return clamp32(s.traps.FallFt(t.Spec.GetPresetKey()), 0, 200)
}

// savesEventOf are the rolled saving throws as the event keeps them.
func savesEventOf(rs []trapSaveRoll) []saveRoll {
	var out []saveRoll
	for _, r := range rs {
		out = append(out, saveRoll{
			D20: conv.Int32(r.D20), Bonus: conv.Int32(r.Bonus), Total: conv.Int32(r.Total), DC: conv.Int32(r.Dc), Saved: r.Saved, Unknown: !r.Known, Extra: r.Extra,
			D20B: conv.Int32(r.Other), Counted: conv.Int32(r.Counted), RollMode: advantage.ModeKey(r.Mode), Auto: r.Auto, Lucky: r.Lucky, countedRoll: r.Roll,
		})
	}
	return out
}

// trapDamageInCombat records one damage part for a combatant: a player's
// character's waits for the master as a ROLLED pending damage; an NPC's or a
// creature's is APPLIED at once (who is updated with its new hit points, so the next
// part lands on them).
func (s *Service) trapDamageInCombat(ctx context.Context, c *combatTx, pointID string, who *playdb.Combatant, d traprolls.DamageRoll, hold bool) (trapDamageEvent, error) {
	status := pendingRolled
	var resolved *time.Time
	if hold { // a Feather Fall may take it away
		status = pendingAwaitingReaction
	} else if holdsHP(*who) {
		status, resolved = pendingApplied, &c.now
	}
	amount, err := s.afterResistance(ctx, c, *who, d.DamageType, conv.Int32(d.Amount))
	if err != nil {
		return trapDamageEvent{}, err
	}
	p, err := c.q.InsertTrapPendingDamage(ctx, playdb.InsertTrapPendingDamageParams{
		EncounterID: c.enc.ID, TargetID: who.ID, Status: status, Critical: d.Critical,
		DiceCount: clamp32(d.Count, 0, 100), DiceSides: clamp32(d.Sides, 0, 100), DiceBonus: clamp32(d.Bonus, -1000, 1000),
		DamageType: d.DamageType, Faces: faces32(d.Faces), Amount: &amount, RollTotal: new(conv.Int32(d.RollTotal)), Half: d.Half,
		CreatedAt: c.now, ResolvedAt: resolved, TrapPointID: &pointID, CriticalMax: clamp32(d.CriticalMax, 0, 10000), CriticalMaxRule: d.MaxRule,
	})
	if err != nil {
		return trapDamageEvent{}, fmt.Errorf("open the trap's damage: %w", err)
	}
	var hit damageHit
	if hold {
		hit = damageHit{Pending: p.ID, Target: who.ID, Amount: amount, Half: p.Half}
	} else if hit, _, err = s.landDamage(ctx, c, p, who, amount); err != nil { // only an NPC or a creature takes it now
		return trapDamageEvent{}, err
	}
	if hit.Applied && hit.After != nil {
		who.HpCurrent, who.HpTemp, who.Defeated = &hit.After.HP, &hit.After.Temp, hit.After.Defeated
	}
	de := trapDamageEventOf(d)
	de.damageHit = hit
	return de, nil
}

// trapDamageEventOf is a damage roll as the event keeps it: the dice and what they rolled, not
// where the damage went.
func trapDamageEventOf(d traprolls.DamageRoll) trapDamageEvent {
	return trapDamageEvent{
		Type: d.DamageType, DiceCount: clamp32(d.Count, 0, 100), DiceSides: clamp32(d.Sides, 0, 100), Bonus: clamp32(d.Bonus, -1000, 1000),
		Faces: faces32(d.Faces), RollTotal: conv.Int32(d.RollTotal), Critical: d.Critical, CriticalMax: clamp32(d.CriticalMax, 0, 10000), MaxRule: d.MaxRule,
	}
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
	if err := c.q.SetCombatantConditions(ctx, playdb.SetCombatantConditionsParams{ID: who.ID, Conditions: before}); err != nil {
		return fmt.Errorf("put back the conditions: %w", err)
	}
	return nil
}

// ---- who a trap catches ----

// inArea lists the combatants with a square of their space in the area: placed, not defeated.
func inArea(cs []playdb.Combatant, area maplink.Trap) []playdb.Combatant {
	var out []playdb.Combatant
	for _, c := range cs {
		if placed(c) && !c.Defeated && !c.Dismissed && spaceOf(cs, c).Any(area.Covers) {
			out = append(out, c)
		}
	}
	return out
}

// ---- the hook MoveCombatant calls ----

// trapHook is a move's side of the traps: it makes the move stop at the area of an
// armed "Ao entrar na área" trap, and, once the move is made, fires what it
// entered. MoveCombatant creates one with newTrapHook, passes stops() to
// Terrain.MoveUntil, tells it where the mover landed and calls finish where it used
// to return the move's event. A hook with no traps does nothing.
type trapHook struct {
	s      *Service
	mapID  string
	mover  playdb.Combatant
	origin grid.Square
	// space is what the mover takes where it comes down (landed).
	space grid.Space
	// traps are the armed "Ao entrar na área" traps the mover is not standing in.
	traps []maplink.Trap
	// ground is what the squares held at each step are read from (grid.Terrain.Held); zero for one square.
	ground grid.Terrain
	// entered are the traps the move entered, at the first step that entered one (moving.TrapsEntered).
	entered []maplink.Trap
	// fired is what the move fired; set by fireAll, read after the commit.
	fired []*trapFireEvent
}

// newTrapHook reads the armed traps of the combat's map that this mover may fire:
// a player's character or a creature of one, in a combat that is running. An NPC,
// a combat that has not begun and a map with no traps give a hook that does
// nothing. A failure to read them is the move's failure: the read runs in the
// move's transaction, where a failed statement aborts it, so swallowing the error
// would turn a retryable conflict (40001) into a 25P02.
func (s *Service) newTrapHook(ctx context.Context, tx pgx.Tx, campaignID string, enc playdb.Encounter, cs []playdb.Combatant, mover playdb.Combatant) (*trapHook, error) {
	th := &trapHook{s: s, mover: mover}
	if s.traps == nil || enc.MapID == nil || enc.Status != statusActive || mover.Kind == kindNPC || !placed(mover) {
		return th, nil
	}
	th.mapID, th.origin = *enc.MapID, squareOfCombatant(mover)
	th.space = grid.SpaceOf(th.origin, sizeToGrid[sizeKey(mover.Size)])
	traps, err := s.traps.Traps(ctx, tx, campaignID, th.mapID) // inside the move's transaction: a trap disarmed or deleted meanwhile makes it retry, and is simply not there
	if err != nil {
		return nil, fmt.Errorf("read the map's traps: %w", err)
	}
	for _, t := range traps {
		if t.Armed() && t.OnEnter && len(t.Squares) > 0 && !spaceOf(cs, mover).Any(t.Covers) { // a rider getting off stood in its mount's
			th.traps = append(th.traps, t)
		}
	}
	if len(th.traps) > 0 && th.space.Side > 1 { // a squeezed step enters only the squares it holds
		if th.ground, err = s.terrainOf(ctx, tx, campaignID, enc); err != nil {
			return nil, err
		}
	}
	return th, nil
}

// stops is the set of squares the move must stop at: the areas of the armed traps.
// nil when there are none (MoveUntil then ignores it).
func (th *trapHook) stops() grid.Set {
	if th == nil || len(th.traps) == 0 {
		return nil
	}
	var all grid.Squares
	for _, t := range th.traps {
		all = append(all, t.Squares...)
	}
	return all
}

// marked records that the walk to to entered a stop square (Stopped.Marked): the step that did takes the whole space.
func (th *trapHook) marked(st grid.Stopped, to grid.Square) {
	if th != nil && st.Marked {
		th.enter(moving.StepSpace(th.ground, th.space.MoveTo(th.origin), to, st.MarkedAt))
	}
}

// landed records where the mover ended (a jump, the master's move), with its whole space.
func (th *trapHook) landed(at grid.Square) {
	if th != nil {
		th.enter(th.ground.Held(th.space.MoveTo(at)))
	}
}

// enter keeps the traps on s, where the mover came; an earlier entry stays.
func (th *trapHook) enter(s grid.Space) {
	if len(th.entered) == 0 {
		th.entered = moving.TrapsEntered(th.traps, s)
	}
}

// finish is fireAll over the move's event: cs are the combatants before the move, moved the mover after it.
func (th *trapHook) finish(ctx context.Context, c *combatTx, made actionEvent, cs []playdb.Combatant, moved playdb.Combatant) (any, error) {
	return th.fireAll(ctx, c, eventCombatantMoved, made, cs, moved)
}

// fireAll fires the traps entered, one by one, and returns the change's own event: made when none fired, else the last
// firing, and then made is written now, as kind, so that the firing comes after it in the history (and a retry finds it
// under the idempotency key). An earlier firing is written as an event of its own.
func (th *trapHook) fireAll(ctx context.Context, c *combatTx, kind string, made actionEvent, cs []playdb.Combatant, moved playdb.Combatant) (actionEvent, error) {
	own := made
	if th == nil {
		return own, nil
	}
	for _, trap := range th.entered {
		ev, err := th.fire(ctx, c, trap, cs, moved)
		if err != nil {
			return own, err
		}
		if ev == nil {
			continue
		}
		if err := insertEvent(ctx, c, kind, &c.actorUserID, nil, own); err != nil {
			return own, err
		}
		th.fired = append(th.fired, ev)
		kind, c.kind = eventTrapTriggered, eventTrapTriggered
		own = actionEvent{Round: c.enc.Round, Actor: moved.ID, Trap: ev, StoppedEarly: made.StoppedEarly, OnTurn: made.OnTurn, MoveID: made.MoveID}
	}
	return own, nil
}

// fire fires a trap on everyone it catches; nil when it was fired or disarmed meanwhile (the mover's change stands).
func (th *trapHook) fire(ctx context.Context, c *combatTx, trap maplink.Trap, cs []playdb.Combatant, moved playdb.Combatant) (*trapFireEvent, error) {
	if len(th.fired) > 0 { // the firing before may have hurt the mover
		var err error
		if cs, err = listCombatants(ctx, c); err != nil {
			return nil, err
		}
		if now, ok := combatantByID(cs, moved.ID); ok {
			moved = now
		}
	}
	// Who is caught: the mover, and, when the trap hits the area, everyone in it.
	after := slices.Clone(cs)
	if i := slices.IndexFunc(after, func(o playdb.Combatant) bool { return o.ID == moved.ID }); i >= 0 {
		after[i] = moved
	}
	if rider := riderOf(after, moved.ID); rider != nil { // the rider went along on the mount's square
		rider.GridCol, rider.GridRow = moved.GridCol, moved.GridRow
	}
	after, err := th.s.standingNow(ctx, c, after)
	if err != nil {
		return nil, err
	}
	if now, ok := combatantByID(after, moved.ID); ok { // the mover may squeeze where it landed
		moved = now
	}
	caught := []playdb.Combatant{moved}
	if trap.Spec.GetEffect().GetTargets() != rulesv1.TrapTargets_TRAP_TARGETS_MANUAL {
		caught = inArea(after, trap)
		if !slices.ContainsFunc(caught, func(o playdb.Combatant) bool { return o.ID == moved.ID }) {
			caught = append([]playdb.Combatant{moved}, caught...)
		}
	}
	ev, err := th.s.fireInCombat(ctx, c, trap, caught, false, "")
	if errors.Is(err, maplink.ErrTrapNotArmed) {
		return nil, nil
	}
	return ev, err
}

// after tells the streams about the traps the move changed, after the commit: the
// trap is public now, and the combat, its log and the pending damages changed.
func (th *trapHook) after(ctx context.Context, campaignID string, enc playdb.Encounter) {
	if th == nil || len(th.fired) == 0 {
		return
	}
	for _, ev := range th.fired {
		th.s.traps.TrapChanged(ctx, campaignID, ev.MapID, ev.PointID)
	}
	th.s.publishEncounterChanged(ctx, campaignID, enc)
	th.s.publishLogChanged(ctx, campaignID, enc.ID, true)
}

// noticeAfterMove is the passive notice of a player's character or its creature
// that ended a move on a map with traps (MR-035): after the commit, so the maps
// module sees the square the mover stands on now. A failure is logged and never
// fails the move.
func (s *Service) noticeAfterMove(ctx context.Context, campaignID string, enc playdb.Encounter, cs []playdb.Combatant, moved playdb.Combatant) {
	if s.traps == nil || enc.MapID == nil || enc.Status != statusActive || moved.Kind == kindNPC || !placed(moved) {
		return
	}
	looking, err := s.lookingFrom(ctx, nil, campaignID, enc, cs, moved)
	if err != nil {
		s.logger.ErrorContext(ctx, "play: cannot read the walls around a creature", "error", err)
	}
	ob := maplink.Observer{CharacterID: moved.CharacterID, At: squareOfCombatant(moved), Squares: looking}
	if isCreature(moved) {
		eyes, ok, err := s.roster.CreatureEyes(ctx, nil, campaignID, conv.OrZero(moved.MonsterKey))
		if err != nil {
			s.logger.ErrorContext(ctx, "play: cannot read a creature's senses after a move", "error", err)
			return
		}
		if !ok {
			return
		}
		ob.Creature = &eyes
	}
	if err := s.traps.Notice(context.WithoutCancel(ctx), campaignID, *enc.MapID, []maplink.Observer{ob}); err != nil {
		s.logger.ErrorContext(ctx, "play: cannot notice a trap after a move", "error", err)
	}
}

// lookingFrom are the squares a big creature looks from; nil for one square.
func (s *Service) lookingFrom(ctx context.Context, tx pgx.Tx, campaignID string, enc playdb.Encounter, cs []playdb.Combatant, who playdb.Combatant) ([]grid.Square, error) {
	space := spreadOf(cs, who, false)
	if space.Side <= 1 {
		return nil, nil
	}
	terrain, err := s.terrainOf(ctx, tx, campaignID, enc)
	if err != nil {
		return nil, err
	}
	return terrain.SeeingSquares(space), nil
}

// ---- the warning before stepping into a trap ----

// markKnownTraps marks, on the squares a player's character can reach, the ones a
// move to would run into an armed trap the character knows: the app asks "Isso entra
// no Fosso escondido. Mover assim mesmo?" first. The master is not warned, and a
// trap the character does not know is never marked (RN-10). For a long jump only the
// landing square counts: the jumper clears the squares in between.
func (s *Service) markKnownTraps(ctx context.Context, campaignID string, enc playdb.Encounter, who playdb.Combatant, ground grid.Terrain, from grid.Space, out *playv1.GetMoveOptionsResponse, jump bool) {
	if s.traps == nil || enc.MapID == nil || who.Kind == kindNPC || len(out.GetReachable()) == 0 {
		return
	}
	known, err := s.traps.KnownTraps(ctx, campaignID, *enc.MapID, who.CharacterID)
	if err != nil {
		s.logger.ErrorContext(ctx, "play: cannot read the traps the character knows", "error", err)
		return
	}
	ahead := moving.TrapsAhead(known, from)
	if len(ahead) == 0 {
		return
	}
	for _, r := range out.Reachable {
		moving.MarkTrapOnRoute(r, ahead, ground, from, jump)
	}
}

// hiddenFrom says the players' line of the firing leaves the creature out for the viewer, as the event kept it: the master
// had hidden it when the trap fired, or, on a fog map, the viewer was not among the ones who saw it then. (The log also leaves
// out a creature the master has hidden since: that one is read from the combatant, not from the event.)
func (cc trapCaughtEvent) hiddenFrom(v combatViewer) bool {
	return cc.Hidden || (cc.Fogged && !slices.Contains(cc.SeenBy, v.userID))
}

// addsNothingFor says the firing only adds creatures to an earlier firing (ExtendsID), and none of them is one the viewer is
// given: the event changes nothing the viewer reads, so it must not move any number or hint of theirs. A viewer with no id (the
// hint to the players as a whole) is given a creature only when no one is kept from it.
func (t *trapFireEvent) addsNothingFor(v combatViewer) bool {
	if t == nil || t.ExtendsID == "" || len(t.Caught) == 0 {
		return false
	}
	return !slices.ContainsFunc(t.Caught, func(cc trapCaughtEvent) bool { return !cc.hiddenFrom(v) })
}

// addsNothingForAnyPlayer is addsNothingFor for the players as a whole: no creature the firing adds is given to any of them.
func (t *trapFireEvent) addsNothingForAnyPlayer() bool {
	if t == nil || t.ExtendsID == "" || len(t.Caught) == 0 {
		return false
	}
	return !slices.ContainsFunc(t.Caught, func(cc trapCaughtEvent) bool { return !cc.Hidden && (!cc.Fogged || len(cc.SeenBy) > 0) })
}

// ---- what a trap's firing says, for the master and for the log ----

// trapView says what a viewer of a firing gets (RN-10, RN-20): the master all of
// it; a player the outcome words, their own character's (and creatures') dice, and
// nothing of a hidden combatant.
type trapView struct {
	master bool
	// owns says the viewer plays the target; hidden says a player does not get it.
	owns, hidden func(targetID string) bool
	// showDC says the viewer reads the DC of the save of a target they play: the table's rule
	// "os jogadores veem a CD dos testes de resistência".
	showDC bool
	label  func(targetID string) string
	// names writes a content key in Portuguese, for the sentences of the sources.
	names func(key string) string
	// status says where a damage is now (a master's apply moves it on); the
	// fallback is what the event knew.
	status func(pendingID string) (playv1.PendingDamageStatus, bool)
	// amount says what the master applied when it is not the rolled amount.
	amount func(pendingID string) (int32, bool)
}

// firingProto is the trap's firing as the viewer gets it, built from its event.
func firingProto(ev *trapFireEvent, id, name string, v trapView) *playv1.TrapFiring {
	out := &playv1.TrapFiring{PointId: ev.PointID, Name: name, Id: id}
	for _, cc := range ev.Caught {
		if !v.master && v.hidden != nil && v.hidden(cc.Target) {
			continue // a combatant the players do not see stays out of their line
		}
		out.Caught = append(out.Caught, v.caughtProto(cc))
	}
	return out
}

// caughtProto is what the trap did to one creature, as the viewer reads it: the dice of the
// target's own player and the master's, the words of the outcome for everyone else.
func (v trapView) caughtProto(cc trapCaughtEvent) *playv1.TrapCaught {
	mine := v.master || (v.owns != nil && v.owns(cc.Target))
	t := &playv1.TrapCaught{TargetId: cc.Target, ConditionKeys: cc.Conditions}
	if mine || cc.Player { // an NPC's character is the master's secret
		t.CharacterId = cc.Character
	}
	if v.label != nil {
		t.TargetLabel = v.label(cc.Target)
	}
	for _, a := range cc.Attacks {
		t.Attacks = append(t.Attacks, v.attackProto(a, mine))
	}
	for _, sv := range cc.Saves {
		r := v.saveProto(sv, cc.SaveSources, mine)
		if t.Save == nil {
			t.Save = r
		}
		t.Saves = append(t.Saves, r)
	}
	for _, d := range cc.Damages {
		t.Damages = append(t.Damages, v.damageProto(d, mine))
	}
	return t
}

// trapD20Roll is the d20 of a roll as the API says it: one die, or the pair of a roll with
// advantage or disadvantage in the order they were rolled, and which of them counts.
func trapD20Roll(d20, other, counted, modifier, total int32) *playv1.DiceRoll {
	if other == 0 {
		return diceRoll(1, 20, []int32{d20}, modifier, total, false)
	}
	r := diceRoll(2, 20, pairOf(d20, other, counted), modifier, total, false)
	r.CountedIndex = counted
	return r
}

// attackProto is one attack of the trap: the outcome for everyone, the dice and the circumstances
// for the target's player and the master, the armor class for the master alone.
func (v trapView) attackProto(a trapAttackEvent, mine bool) *playv1.TrapAttackRoll {
	r := &playv1.TrapAttackRoll{Outcome: outcomeToProto[a.Outcome]}
	if mine {
		r.Roll = trapD20Roll(a.D20, a.D20B, a.Counted, a.Modifier, a.Total)
		r.Mode, r.Sources = advantage.ModeToProto[advantage.ModeOfKey(a.Mode)], shownRecs(a.Sources, v.names, v.master)
	}
	if v.master {
		r.TargetArmorClass = a.TargetAC
	}
	return r
}

// saveProto is one saving throw against the trap: the outcome for everyone, the dice and the
// circumstances for the target's player and the master, the DC for the master alone.
func (v trapView) saveProto(sv saveRoll, sources []sourceRec, mine bool) *playv1.TrapSaveRoll {
	r := &playv1.TrapSaveRoll{Outcome: playv1.SaveOutcome_SAVE_OUTCOME_FAILED}
	if sv.Saved {
		r.Outcome = playv1.SaveOutcome_SAVE_OUTCOME_SAVED
	}
	if mine {
		if !sv.Auto {
			r.Roll = trapD20Roll(sv.D20, sv.D20B, sv.Counted, sv.Bonus, sv.Total)
			r.Roll.Rerolled = sv.Lucky.Proto() // "Sortudo: 1 → 14": the d20 the app rolled again, with the dice
			sv.Mark(r.Roll)
		}
		r.Mode, r.AutoFailed, r.Sources = advantage.ModeToProto[advantage.ModeOfKey(sv.RollMode)], sv.Auto, shownRecs(sources, v.names, v.master)
		r.Sources = append(r.Sources, effectDieSources(sv.Extra, v.names, v.master)...)
	}
	if v.master {
		r.Dc, r.BonusKnown = sv.DC, !sv.Unknown
	} else if mine && v.showDC {
		r.Dc = sv.DC
	}
	return r
}

// damageProto is one damage part done to the creature: where it is now, what the master applied
// when it is not the rolled amount, and the dice for the target's own player and the master;
// everyone else gets what the creature lost.
func (v trapView) damageProto(d trapDamageEvent, mine bool) *playv1.TrapDamageDone {
	status := playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED
	if d.Applied {
		status = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED
	}
	if now, ok := v.statusOf(d.Pending); ok {
		status = now
	}
	if v.amount != nil {
		if a, ok := v.amount(d.Pending); ok {
			d.Amount = a // the master changed it before applying
		}
	}
	row := &playv1.TrapDamageDone{
		DamageId: d.Pending, Status: status, Amount: d.Amount, DamageTypeKey: d.Type, DamageTypePt: damageTypePT[d.Type], Half: d.Half, Critical: d.Critical,
		TargetDefeated: d.Applied && d.After != nil && d.After.Defeated,
	}
	if mine {
		row.Roll = diceRoll(d.DiceCount, d.DiceSides, d.Faces, d.Bonus+d.CriticalMax, d.RollTotal, false)
	}
	return row
}

func (v trapView) statusOf(pendingID string) (playv1.PendingDamageStatus, bool) {
	if v.status == nil {
		return 0, false
	}
	return v.status(pendingID)
}

// trapModesOf works out the modes of a trap's attack at a combatant and of its saving
// throw (SRD 5.1): the combatant's conditions and states count, and so does Danger
// Sense, but only against a trap the character knew before it fired: a hidden trap
// is no effect it sees, and the source is not even named (RN-10).
func (s *Service) trapModesOf(ctx context.Context, tx pgx.Tx, campaignID string, trap maplink.Trap, c playdb.Combatant, sun sunReading, states map[string][]playdb.CombatantState, ability string, against []string, out *trapTarget) error {
	sheet, err := s.sheetOf(ctx, tx, campaignID, c)
	if err != nil {
		return err
	}
	creature, _, err := s.saveCreature(ctx, tx, campaignID, c, sun, states, sheet.Traits)
	if err != nil {
		return err
	}
	out.Facts, out.Hide = creature, hiddenToRoller(states, c, nil)
	attack := combat.AttackMode(combat.AttackScene{Target: creature, Ranged: true, AttackerNeedsNoSight: true}) // a trap relies on no sight
	out.AttackSources = attack.Sources
	out.AttackMode = combat.Resolve(attack.Sources)
	out.Later = traprolls.AfterFirst(creature)
	if ability != "" {
		sources := combat.SaveMode(combat.SaveScene{Creature: creature, Ability: ability, EffectVisible: trap.Knows(c.CharacterID), Against: against})
		out.SaveSources, out.SaveMode = sources, combat.Resolve(sources)
		out.SaveAuto = combat.AutoFailsSave(creature, ability)
		out.Lucky = luckySaver(c, sheet.Traits) // a halfling player's 1 is rolled again by the app (combat_lucky.go)
		out.SaveFloor = floors.For(sheet.Traits, rules.RollAppliesSave, false)
		out.SaveDice = effectDiceFor(states, c.ID, rules.RollAppliesSave)
		for i := range out.SaveDice {
			out.SaveDice[i].CharacterID = c.CharacterID
		}
	}
	return nil
}
