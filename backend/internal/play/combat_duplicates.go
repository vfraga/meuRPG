package play

import (
	"context"
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/sight"
)

// Mirror Image (SRD 5.1): the duplicates' d20 comes before the attack's, and an attack sent to one never reaches the bearer.

// duplicatesRow is the effect that gives a combatant duplicates, and how many it has left; 0 when it has none.
func duplicatesRow(states []playdb.CombatantState) (playdb.CombatantState, int) {
	for _, st := range states {
		if n := mirror.Count(effectModifiers(st)); isEffect(st) && n > 0 {
			return st, n
		}
	}
	return playdb.CombatantState{}, 0
}

// sparedDuplicates says the duplicates do nothing against the attacker: it cannot see, or does not rely on sight.
func sparedDuplicates(attacker playdb.Combatant, pair sight.Pair) bool {
	return pair.AttackerNeedsNoSight || slices.Contains(attacker.Conditions, condBlinded)
}

// duplicatesMet is what an attack of attacker on target would meet, before any die: nil when it meets none. It settles who
// reads the roll (mirror.Roll.Readers), and reads says whether v does.
func (s *Service) duplicatesMet(ctx context.Context, c *combatTx, v combatViewer, attacker, target playdb.Combatant, senses link.Senses) (met *mirror.Roll, reads bool, err error) {
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return nil, false, fmt.Errorf("list the effects: %w", err)
	}
	row, left := duplicatesRow(effectsOn(statesOf(rows), target.ID))
	if left == 0 {
		return nil, false, nil
	}
	facts, err := s.perceiving(ctx, c, modeFacts{}, attacker, target, senses)
	if err != nil || sparedDuplicates(attacker, facts.seen) {
		return nil, false, err
	}
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, target)
	if err != nil {
		return nil, false, err
	}
	met = &mirror.Roll{Needed: mirror.Needed(left), Left: left, ArmorClass: mirror.ArmorClass(sheet.DexMod), Effect: row.ID, Before: row.Modifiers}
	if err := s.settleReaders(ctx, c, met, row, target); err != nil {
		return nil, false, err
	}
	return met, v.readsDuplicates(met), nil
}

// settleReaders writes on the roll who may read the effect now: everybody when a viewer with no account would (a public
// effect), else the players of the combatants, of the living party and of the fog map's sight, each judged with their own viewer.
func (s *Service) settleReaders(ctx context.Context, c *combatTx, met *mirror.Roll, row playdb.CombatantState, target playdb.Combatant) error {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	reads := func(user string) bool {
		return c.viewer(authz.Membership{CampaignID: c.session.CampaignID, UserID: user}, cs).readsEffect(row, target)
	}
	if met.Everyone = reads(""); met.Everyone {
		return nil
	}
	party, err := s.roster.CombatParty(ctx, c.tx, c.session.CampaignID)
	if err != nil {
		return fmt.Errorf("list the party: %w", err)
	}
	var users []string
	for _, x := range cs {
		users = append(users, conv.OrZero(x.UserID))
	}
	for _, x := range party {
		users = append(users, x.PlayerUserID)
	}
	if c.sight != nil {
		users = append(users, c.sight.sight.Users()...)
	}
	met.Readers = mirror.Readers(reads, users)
	return nil
}

// needDuplicatesFace refuses a typed attack roll that would meet duplicates the caller reads and brings no d20 for them,
// before anything is spent. A caller who may not read them is asked nothing: the app rolls that d20.
func (s *Service) needDuplicatesFace(ctx context.Context, c *combatTx, v combatViewer, attacker, target playdb.Combatant, senses link.Senses, in rollInput) error {
	if in.inApp || in.dup != 0 || in.dupPin != 0 {
		return nil
	}
	met, reads, err := s.duplicatesMet(ctx, c, v, attacker, target, senses)
	if err != nil || met == nil || !reads {
		return err
	}
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DUPLICATE_ROLL_NEEDED, "roll the d20 of the duplicates and send duplicate_d20_face")
}

// rollDuplicates is duplicatesMet with its d20: the face the server kept with a held roll, with the readers it was rolled
// for, else the one typed by a caller who reads the effect, else one the app rolls.
func (s *Service) rollDuplicates(ctx context.Context, c *combatTx, v combatViewer, attacker, target playdb.Combatant, senses link.Senses, in rollInput) (*mirror.Roll, bool, error) {
	met, reads, err := s.duplicatesMet(ctx, c, v, attacker, target, senses)
	switch {
	case err != nil || met == nil:
		return nil, false, err
	case in.dupPin != 0:
		met.Face, met.Physical = in.dupPin, !in.inApp && in.dupPin == in.dup
		met.Readers, met.Everyone = in.dupPinReaders.GetUserIds(), in.dupPinReaders.GetEveryone()
		reads = v.readsDuplicates(met)
	case in.dup != 0 && !in.inApp && reads:
		met.Face, met.Physical = in.dup, true
	default:
		met.Face, _, err = s.d20(rollInput{inApp: true}, 0)
	}
	return met, reads, err
}

// keepDuplicates writes what the attack did to the duplicates: one fewer on the row, or the spell over with the last one.
func (s *Service) keepDuplicates(ctx context.Context, c *combatTx, r *mirror.Roll) error {
	if !r.Destroyed {
		return nil
	}
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	rows = slices.DeleteFunc(rows, func(st playdb.CombatantState) bool { return st.ID != r.Effect })
	if len(rows) == 0 {
		return nil
	}
	if r.Left > 0 {
		if err := c.q.SetLastingEffectModifiers(ctx, playdb.SetLastingEffectModifiersParams{ID: r.Effect, Modifiers: mirror.Modifiers(effectModifiers(rows[0]), r.Left)}); err != nil {
			return fmt.Errorf("take a duplicate away: %w", err)
		}
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	return s.endEffectRows(ctx, c, cs, rows, endUsed)
}

// duplicatesACRead says Stroke of Luck is asked against the duplicate's armor class: what the attacker's player reads of the
// roll, also when the master rolls for them; for an attacker with no player, what the caller reads (reads).
func duplicatesACRead(d *mirror.Roll, attacker playdb.Combatant, reads bool) bool {
	if u := conv.OrZero(attacker.UserID); u != "" {
		reads = d.Reads(false, u)
	}
	return reads && d.Face >= d.Needed
}

// duplicatesBack puts back the duplicates an attack destroyed.
func (u *undoer) duplicatesBack(ctx context.Context, r *mirror.Roll) error {
	if !r.Restores() {
		return nil
	}
	if err := u.c.q.SetLastingEffectModifiers(ctx, playdb.SetLastingEffectModifiersParams{ID: r.Effect, Modifiers: r.Before}); err != nil {
		return fmt.Errorf("put the duplicate back: %w", err)
	}
	return nil
}
