package play

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/against"
	"github.com/PuraFome/meuRPG/backend/internal/play/coverwire"
	"github.com/PuraFome/meuRPG/backend/internal/play/featurepay"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollbonus"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Casting a spell (MR-014, RN-02, RN-18, RN-22). The cast
// spends the slot and the economy at once; what it does to the targets depends
// on the spell: a spell attack compares a d20 with the armor class, a saving
// throw spell has the server roll each target's save, Magic Missile's darts
// never miss, a healing spell opens a heal, and the rest only spends and logs.
// The damage and the heals wait as pending damages for RollDamage
// (combat_damage.go), which is also where an area spell's one damage roll
// settles all its targets.

// Magic Missile is the one spell whose darts the caster shares out: three, and
// one more for each slot level above the 1st; each dart is its own damage
// divided by the number of darts at the spell's level (1d4 + 1).
const magicMissile = link.MagicMissile

// scorchingRay makes three rays at the 2nd level and one more for each level
// above. The caster shares them out as they like, all at one creature if they
// want: a target's darts field is how many rays it gets (none counts as one),
// and each ray is its own spell attack with its own damage.
const scorchingRay = link.ScorchingRay

// sharesAt is how many darts or rays a slot level gives the caster to share out among the targets: 0 for a
// spell that shares none.
func sharesAt(sp link.Spell, slotLevel int) int {
	if sp.Key == scorchingRay {
		return sp.ScorchingRays(slotLevel)
	}
	return sp.DartsAt(slotLevel)
}

// raysAt lists the target (an index of targets) each attack of a cast is made at, in the order the targets
// were given and the rays of each target together: one attack for a target, but for Scorching Ray as many as
// rays the target is given.
func raysAt(sp link.Spell, targets []castAim) []int {
	var out []int
	for i, t := range targets {
		n := 1
		if sp.Key == scorchingRay {
			n = max(t.darts, 1)
		}
		for range n {
			out = append(out, i)
		}
	}
	return out
}

// rayCombatants lists the combatant each attack of a cast is made at, once for every ray.
func rayCombatants(sp link.Spell, targets []castAim, targs []playdb.Combatant) []playdb.Combatant {
	var out []playdb.Combatant
	for _, i := range raysAt(sp, targets) {
		out = append(out, targs[i])
	}
	return out
}

// shownDarts is the darts a target of the request shows in the cast's event: a ray of Scorching Ray is an
// entry of its own and shows none.
func shownDarts(sp link.Spell, t castAim) int32 {
	if sp.Key == scorchingRay {
		return 0
	}
	return clamp32(t.darts, 0, maxShownDarts)
}

// maxSpellTargets is the most targets one cast takes, the master's too: the
// cast's event and the damage roll that settles it hold what each target did,
// and a session event's payload is at most 4 KiB (migration 00024).
const maxSpellTargets = 10

// castable is a spell the caster may cast, as its turn options list it: a
// prepared spell of options.spells, or a cantrip of options.attacks that asks
// for a saving throw.
type castable struct {
	level   int32
	economy rulesv1.ActionEconomy
	slots   []*rulesv1.SlotChoice
	enabled bool
	reason  *rulesv1.DisabledReason
	// grant is set for a spell cast through a granted_spell effect: no slot, a use of the
	// grant's resource instead (unless it is at will).
	grant *rulesv1.SpellGrantOption
	// paid is the slot that pays a feature's summon in place of a use (featureSlot), else nil.
	paid *slotRef
}

// levelWith is the level the spell is cast at: the slot's, else the cast level of its grant, else its own.
func (c castable) levelWith(slot *slotRef) int {
	if c.paid != nil { // a slot that pays a feature's summon changes no circle
		slot = nil
	}
	return cmp.Or(int(castSlotLevel(slot)), int(c.grant.GetCastLevel()), int(c.level))
}

// featureSlot marks a feature's summon that a slot is named to pay (#874), or refuses the slot.
func (s *Service) featureSlot(ctx context.Context, tx pgx.Tx, campaignID, characterID, spellKey, grantedBy string, cast *castable, in *playv1.SpellSlot) error {
	if cast.grant == nil || in == nil {
		return nil
	}
	sp, err := s.roster.GrantedCombatSpell(ctx, tx, campaignID, characterID, spellKey, grantedBy, int(cast.level), "")
	if err != nil || !sp.FeatureSummon {
		return err
	}
	cast.paid = &slotRef{Level: in.GetLevel(), Pact: in.GetPact()}
	cast.enabled = cast.enabled || cast.reason.GetCode() == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NO_USES
	return slotPays(sp.SlotMinLevel, in, int(cast.grant.GetUsesLeft()), int(cast.grant.GetUsesCost()))
}

// slotPays is featurepay.Check with the code each refusal is told with.
func slotPays(minLevel int, in *playv1.SpellSlot, usesLeft, cost int) error {
	useLeft, err := featurepay.Check(minLevel, in, usesLeft, cost)
	if useLeft {
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	_, err = invalidArgument(useLeft, err)
	return err
}

// castableOf finds the spell among the options. invalid_argument when the
// caster does not have it, or it is a cantrip with an attack roll.
func castableOf(opts *rulesv1.TurnOptions, key, grantedBy string) (castable, error) {
	for _, sp := range opts.GetSpells() {
		if sp.GetSpell().GetKey() == key && sp.GetGrant().GetSourceKey() == grantedBy {
			return castable{level: sp.GetSpell().GetLevel(), economy: sp.GetEconomy(), slots: sp.GetSlots(), enabled: sp.GetEnabled(), reason: sp.GetReason(), grant: sp.GetGrant()}, nil
		}
	}
	if grantedBy != "" && !link.MadeWithWeapon(opts, key) {
		return castable{}, connect.NewError(connect.CodeInvalidArgument, errors.New("granted_by is not a grant of this spell"))
	}
	for _, a := range opts.GetAttacks() {
		if cmp.Or(a.GetAttack().GetCastSpellKey(), a.GetAttack().GetKey()) != key || !link.CantripLine(a.GetAttack()) {
			continue
		}
		if a.GetAttack().GetSaveDc() == 0 {
			return castable{}, connect.NewError(connect.CodeInvalidArgument, errors.New("this cantrip is an attack roll: use RollAttack"))
		}
		return castable{economy: rulesv1.ActionEconomy_ACTION_ECONOMY_ACTION, enabled: a.GetEnabled(), reason: a.GetReason()}, nil
	}
	return castable{}, connect.NewError(connect.CodeInvalidArgument, errors.New("spell_key is not one of the caster's spells"))
}

// castError is the failed_precondition (or invalid_argument) for a reason a
// spell option is disabled with. Outside a combat the economy does not count
// (ignoreEconomy); inside one, combatTx.takeEconomy asks it of who casts.
func castError(r *rulesv1.DisabledReason, ignoreEconomy bool) error {
	switch r.GetCode() {
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ACTION_USED:
		if ignoreEconomy {
			return nil
		}
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ACTION_USED, "the action of this turn is used")
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED:
		if ignoreEconomy {
			return nil
		}
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_BONUS_ACTION_USED, "the bonus action of this turn is used")
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_SPELL_LIMIT:
		if ignoreEconomy {
			return nil
		}
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_BONUS_ACTION_SPELL_LIMIT,
			"a spell cast with a bonus action leaves no other spell this turn but a cantrip of 1 action")
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NO_USES:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_USES, "no uses left",
			func(b *playv1.EncounterBlocked) { b.Recharge = r.GetRecharge() })
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NO_SLOT:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_SLOT, "there is no free spell slot for this spell",
			func(b *playv1.EncounterBlocked) { b.MinLevel = r.GetMinLevel() })
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_ONLY_WHEN_HIT, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_ONLY:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("a reaction spell is cast when its trigger happens (UseReaction, for Escudo)"))
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_CASTING_TIME_TOO_LONG:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("this spell takes too long to cast in a fight"))
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ARMOR_NOT_PROFICIENT:
		return errArmorNotProficient()
	}
	return connect.NewError(connect.CodeInvalidArgument, errors.New("this spell cannot be cast now"))
}

// slotOf checks the slot the caster chose against the free ones the options
// list; nil for a cantrip. invalid_argument for a slot that does not fit.
func slotOf(in *playv1.SpellSlot, c castable) (*slotRef, error) {
	if c.paid != nil {
		return c.paid, nil
	}
	if c.level == 0 {
		if in != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("a cantrip is cast with no slot"))
		}
		return nil, nil
	}
	if c.grant != nil {
		// A granted spell is cast with no slot, at its grant's cast level; a slot only if the grant allows it.
		if in == nil {
			return nil, nil
		}
		if !c.grant.GetAlsoWithSlot() {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("this grant does not cast the spell with a slot"))
		}
	}
	if in == nil || in.GetLevel() < c.level || in.GetLevel() > 9 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("slot must be a spell slot of at least the spell's level"))
	}
	if !slices.ContainsFunc(c.slots, func(s *rulesv1.SlotChoice) bool {
		return s.GetLevel() == in.GetLevel() && s.GetPact() == in.GetPact() && s.GetResource() == in.GetResource()
	}) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("slot is not one the caster has free"))
	}
	return &slotRef{Level: in.GetLevel(), Pact: in.GetPact(), Resource: in.GetResource()}, nil
}

// reachOf is how far a player's spell reaches from the caster in feet, and
// whether it has a limit at all: Self (that is not an area that comes out of
// the caster) reaches the caster alone, or ReachFt when the spell picks a creature, Touch 5 ft, a ranged spell its range
// (link.Spell.RangeFt, already multiplied for a spell attack when the caster's
// table feat has a ranged_attack that says so); sight, unlimited and special
// ranges leave it to the table.
func reachOf(sp link.Spell) (ft int32, limited bool) {
	return reach.Of(sp.RangeKind, sp.RangeFt, sp.ReachFt, sp.Area)
}

// CastSpell implements playv1connect.CombatServiceHandler.
func (s *Service) CastSpell(
	ctx context.Context,
	req *connect.Request[playv1.CastSpellRequest],
) (*connect.Response[playv1.CastSpellResponse], error) {
	req.Msg.DuplicatePin = nil // only the server pins the duplicates' d20 (a held roll's rerun), never the caller
	if err := refuseConfirmed(ctx, req.Msg); err != nil {
		return nil, err
	}
	return s.castSpellAgain(ctx, req)
}

// castSpellAgain is CastSpell for a request the server keeps: a held roll's answer reruns it with its pinned d20.
func (s *Service) castSpellAgain(ctx context.Context, req *connect.Request[playv1.CastSpellRequest]) (*connect.Response[playv1.CastSpellResponse], error) {
	m, err := heldMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	// Whether a spell reveals the hidden creatures it hits is the master's to say.
	// A player who sends the choice is refused first, whatever else is wrong with the
	// request: another order would tell them what the rest of it holds (RN-10).
	if req.Msg.RevealHidden != nil && m.Role != authz.RoleMaster {
		return nil, errOnlyMasterReveals()
	}
	return s.castSpell(ctx, m, req, false)
}

// checkTargets checks who a spell may touch.
// A player is held to the number of targets, the master's past it is noted in warn (TARGET_COUNT, #1222), and Magic Missile's darts
// must add up for everyone.
// Each target must be on the map and in range (link.Spell.HoldsToRange), and as close as the spell says (checkTargetsClose).
// The master's target beyond the range is noted in warn instead (#1258), one with no square is the master's to judge, and nobody is held to the range without a grid (RN-25).
// The closeness is not asked of the master.
// A spell attack may take its caster as a target (SRD 5.1, Targeting Yourself), and no target of a single-target spell may have total
// cover (D4): a player is refused, the master's is noted in warn (TOTAL_COVER, #1259). The master's viewer comes with the real terrain and every creature, a player's with what they know.
// It does not read the database.
func (s *Service) checkTargets(warn *rulewarn.Collector, v combatViewer, terrain grid.Terrain, cs []playdb.Combatant, sp link.Spell, caster playdb.Combatant, targs []playdb.Combatant, darts []int, dartsTotal, slotLevel int, theatre bool) error {
	if err := checkTargetCount(warn, v, sp, caster, targs, darts, dartsTotal, slotLevel); err != nil {
		return err
	}
	if !v.mayGoPast() {
		if err := checkTargetsClose(coverPool(cs, v), sp, targs, theatre); err != nil {
			return err
		}
	}
	limit, limited := reachOf(sp)
	for i, t := range targs {
		if err := checkTargetCover(warn, v, terrain, cs, sp, caster, t); err != nil {
			return err
		}
		if t.ID == caster.ID || !limited || theatre || !sp.HoldsToRange(i) { // without a grid the master judges the range (RN-25)
			continue
		}
		if err := checkTargetRange(warn, v, coverPool(cs, v), caster, t, limit, clamp32(sp.RangeExtraFt, 0, math.MaxInt32)); err != nil {
			return err
		}
	}
	return nil
}

// checkTargetCover checks that a target is not behind total cover (a wall on the line, or the master's mark), where it
// cannot be targeted directly; an area spell may still include it, as its own walls decide.
func checkTargetCover(warn *rulewarn.Collector, v combatViewer, terrain grid.Terrain, cs []playdb.Combatant, sp link.Spell, caster, t playdb.Combatant) error {
	if t.ID == caster.ID || sp.Area || !coverAgainst(terrain, caster, t, coverPool(cs, v)).total() {
		return nil
	}
	return warn.Take(v.mayGoPast(), rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_TOTAL_COVER, Breaker: caster.ID, Target: t.ID}, errCoverTotal())
}

// checkTargetRange is checkTargetReach for a listed target: the master's one beyond the range is noted in warn, and one with no
// square is the master's to judge.
func checkTargetRange(warn *rulewarn.Collector, v combatViewer, cs []playdb.Combatant, caster, t playdb.Combatant, limit, slack int32) error {
	if v.mayGoPast() && (!placed(caster) || !placed(t)) {
		return nil
	}
	dist, _ := distanceFt(cs, caster, t)
	over := rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_SPELL_RANGE, Breaker: caster.ID, Target: t.ID, MissingFt: dist - limit - slack}
	return warn.Take(v.mayGoPast(), over, checkTargetReach(cs, caster, t, limit, slack))
}

// checkTargetsClose checks, on a map, how close the targets are (link.Spell.ClosePairs).
func checkTargetsClose(cs []playdb.Combatant, sp link.Spell, targs []playdb.Combatant, theatre bool) error {
	if theatre {
		return nil
	}
	within := clamp32(sp.WithinFt, 0, math.MaxInt32)
	for _, pair := range sp.ClosePairs(len(targs)) {
		a, b := targs[pair[0]], targs[pair[1]]
		if !placed(a) || !placed(b) {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "the targets must be on the map")
		}
		if dist, _ := distanceFt(cs, a, b); dist > within {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH, "the targets are too far from each other", func(blocked *playv1.EncounterBlocked) { blocked.MissingFt = dist - within })
		}
	}
	return nil
}

// badTargets is the refusal of a request whose targets a spell does not take.
func badTargets(msg string) error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New(msg))
}

// checkTargetCount checks how many targets a spell takes and how the darts of Magic Missile are shared.
func checkTargetCount(warn *rulewarn.Collector, v combatViewer, sp link.Spell, caster playdb.Combatant, targs []playdb.Combatant, darts []int, dartsTotal, slotLevel int) error {
	switch {
	case sp.SelfOnly():
		return checkSelfOnly(sp, caster, targs)
	case sp.Key == scorchingRay:
		return checkRays(warn, v, sp, caster, targs, darts, slotLevel)
	case dartsTotal > 0:
		return checkDarts(targs, darts, dartsTotal)
	default:
		if slices.ContainsFunc(darts, func(d int) bool { return d != 0 }) {
			return badTargets("darts are only for Magic Missile")
		}
		if !sp.Area && len(targs) == 0 {
			return badTargets("this spell needs a target")
		}
		limit := sp.MaxTargetsAt(slotLevel)
		return checkCount(warn, v, caster.ID, len(targs), limit, badTargets(fmt.Sprintf("this spell takes at most %d targets with this slot", limit)))
	}
}

// checkSelfOnly checks the targets of a spell that reaches the caster alone: no other creature, and an attack spell names its
// caster (the cast does not aim it by itself: aimAtCaster).
func checkSelfOnly(sp link.Spell, caster playdb.Combatant, targs []playdb.Combatant) error {
	if slices.ContainsFunc(targs, func(t playdb.Combatant) bool { return t.ID != caster.ID }) {
		return badTargets("this spell reaches the caster alone: leave the targets out")
	}
	if sp.AttackType != "" && len(targs) == 0 {
		return badTargets("this spell needs a target")
	}
	return nil
}

// checkCount measures the targets, or rays, of a cast against what the slot takes (no limit when 0): a player gets refusal,
// the master's cast is noted in warn (TARGET_COUNT).
func checkCount(warn *rulewarn.Collector, v combatViewer, casterID string, n, limit int, refusal error) error {
	if limit <= 0 || n <= limit {
		return nil
	}
	over := rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_TARGET_COUNT, Breaker: casterID, Limit: clamp32(limit, 0, math.MaxInt32)}
	return warn.Take(v.mayGoPast(), over, refusal)
}

// checkRays checks the rays of Scorching Ray: a target to aim at, and the rays the slot makes (checkCount). The most
// targets a cast takes bounds everyone, which keeps the cast's event small.
func checkRays(warn *rulewarn.Collector, v combatViewer, sp link.Spell, caster playdb.Combatant, targs []playdb.Combatant, rays []int, slotLevel int) error {
	if len(targs) == 0 {
		return badTargets("this spell needs a target")
	}
	total := 0
	for _, n := range rays {
		total += max(n, 1)
	}
	tooMany := func(limit int) error {
		return badTargets(fmt.Sprintf("this spell takes at most %d rays with this slot", limit))
	}
	if v.mayGoPast() && total > maxSpellTargets {
		return tooMany(maxSpellTargets)
	}
	limit := sp.ScorchingRays(slotLevel)
	return checkCount(warn, v, caster.ID, total, limit, tooMany(limit))
}

// checkDarts checks that every target of Magic Missile gets a dart and that the darts add up.
func checkDarts(targs []playdb.Combatant, darts []int, dartsTotal int) error {
	sum := 0
	for _, d := range darts {
		if d < 1 {
			return badTargets("every target of Magic Missile needs at least one dart")
		}
		sum += d
	}
	if len(targs) == 0 || sum != dartsTotal {
		return badTargets(fmt.Sprintf("the darts of the targets must add up to %d", dartsTotal))
	}
	return nil
}

// checkTargetReach checks that the caster and the target are on the map and that the target is in reach.
func checkTargetReach(cs []playdb.Combatant, caster, t playdb.Combatant, limit, slack int32) error {
	if !placed(caster) || !placed(t) {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "the caster and the target must be on the map")
	}
	if dist, _ := distanceFt(cs, caster, t); reach.Beyond(dist, limit, slack) {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH, "the target is beyond the spell's range",
			func(b *playv1.EncounterBlocked) { b.MissingFt = dist - limit - slack })
	}
	return nil
}

// resolveOnTarget does what the spell does to one target and fills the hit: a
// spell attack's roll, a saving throw's roll, and the pending damage or heal
// the cast opens. Anything else leaves the hit empty. made is the cast's event: a spell attack
// keeps in it what the roll used up, for the cast's undo.
func (s *Service) resolveOnTarget(ctx context.Context, c *combatTx, m authz.Membership, sp link.Spell, caster, target playdb.Combatant, slotLevel int, in rollInput, cp coverPair, hit *castHit, modes *spellModes, made *actionEvent) error {
	// A table feat's ranged_attack effect: the caster's ranged spell attack gets past
	// half and three-quarters cover (total cover was refused before).
	cp = cp.ignoring(modes != nil && coverwire.SpellIgnores(modes.traits, sp))
	cover := cp.real
	// The cover counts for a spell attack and a Dexterity save (D4).
	if sp.AttackType != "" || (sp.SaveAbility == "dex" && !cover.total() && !sp.IgnoresCover) {
		hit.Cover, hit.CoverSource, hit.CoverBonus = cover.key(), cover.sourceKey(), clamp32(cover.bonus(), 0, 5)
		hit.CoverRestricted, hit.CoverSeenBy = cp.restricted, cp.seenBy
	}
	switch {
	case sp.AttackType != "":
		return s.spellAttack(ctx, c, m, sp, caster, target, in, cover, hit, modes, made)
	case sp.SaveAbility != "":
		return s.spellSave(ctx, c, m, sp, caster, target, cover, hit, modes)
	case sp.DartsAt(slotLevel) > 0:
		return s.openDarts(ctx, c, modes.in.cs, sp, caster, target, hit)
	case sp.Heal != nil:
		if why, err := s.noLifeMagic(ctx, c, sp.Key, target); err != nil || why != "" { // no effect on undead or constructs (SRD 5.1)
			hit.Lasting, hit.NoEffectWhy = lastingNoEffect, why
			return err
		}
		return s.openSpellPending(ctx, c, sp, *sp.Heal, caster, target, true, false, hit)
	}
	return nil
}

// d20 rolls the d20 of a roll in the app, or checks the face typed from a
// physical die; the face and the roll's total (the modifier added).
func (s *Service) d20(in rollInput, modifier int) (face int, roll dice.Result, err error) {
	expr := dice.Expr{Count: 1, Sides: 20, Modifier: modifier}
	if in.inApp {
		if roll, err = dice.Roll(s.roller, expr); err != nil {
			return 0, dice.Result{}, fmt.Errorf("roll the d20: %w", err)
		}
		return roll.Faces[0], roll, nil
	}
	if roll, err = dice.Physical(expr, in.typed); err != nil {
		return 0, dice.Result{}, connect.NewError(connect.CodeInvalidArgument, errors.New("d20_face must be 1 to 20"))
	}
	return in.typed, roll, nil
}

// spellAttackRolled is the d20 of a spell attack: the mode as it was worked out, the choice made on it
// and the gate that rolled the die.
type spellAttackRolled struct {
	truth  modeResult
	choice modeChoice
	step   gateResult
	// toHit is the bonus the d20 counts with.
	toHit int
}

// spellAttackD20 settles the mode of a spell attack's roll, as RollAttack does, and rolls its d20. The
// answer to a Bardic Inspiration question brings the mode and the d20 it was held with.
func (s *Service) spellAttackD20(ctx context.Context, c *combatTx, sp link.Spell, caster, target playdb.Combatant, in rollInput, modes *spellModes) (spellAttackRolled, error) {
	if pre := modes.pre; pre != nil && pre.target == target.ID {
		return spellAttackRolled{truth: pre.truth, choice: pre.choice, step: pre.step, toHit: pre.toHit}, nil
	}
	r := spellAttackRolled{toHit: sp.ToHit}
	var err error
	if r.truth, err = s.spellAttackTruth(ctx, c, modes, sp, caster, target, false); err != nil {
		return r, err
	}
	if r.choice, err = s.chooseMode(ctx, c, modes.v, caster, target, sp.Key, r.truth.Mode, modes.ask); err != nil {
		return r, err
	}
	// This roll waits for nobody (MayAsk is false): the gate rolls the d20 and settles it.
	r.step, err = s.heldGate(ctx, combatGate(c), rollSpec{
		Kind: heldSpellAttack, In: in, Modifier: sp.ToHit, Mode: r.choice.Mode, Floor: floors.For(modes.traits, rules.RollAppliesAttack, false),
	})
	return r, err
}

// spellAttackTruth is the mode of a spell attack as the combat makes it, with the Inspiration counted (favor_spend.go): the one place
// that works it out for the two that need it, the cast that holds its d20 for a question and the one that rolls it. check only
// validates the spend, for a cast a reaction window holds.
func (s *Service) spellAttackTruth(ctx context.Context, c *combatTx, modes *spellModes, sp link.Spell, caster, target playdb.Combatant, check bool) (modeResult, error) {
	facts, err := s.perceiving(ctx, c, modes.in.facts(c.enc, c.sight), caster, target, modes.senses)
	if err != nil {
		return modeResult{}, err
	}
	truth := facts.attackMode(caster, target, modes.traits, shapeOfSpellAt(sp, modes.aims[target.ID]), actsNow(c.enc, caster), modes.reader, modes.names)
	fv, err := s.useFavor(ctx, s.inspirationGate(c), favorAsk{
		Want: modes.spend, CampaignID: c.session.CampaignID, CharacterID: caster.CharacterID, Own: ownsCharacter(modes.v, caster),
		Key: modes.key, Kind: heldSpellAttack, Sources: truth.Sources, Hide: truth.Hide, Rolls: true, Check: check,
		Asked: modes.ask.want, AskedRequest: modes.ask.requestID,
	})
	if err != nil {
		return truth, err
	}
	if err := favorAgainst(fv, modes.ask.want, modes.ask.requestID); err != nil {
		return truth, err
	}
	modes.favor = fv
	return truth.withFavor(fv, modes.names), nil
}

// spendSpellAttackRoll uses up what the roll used: the Help aimed at the target and the effects the roll
// spends (spendAttackEffects), which a second attack of the cast reads spent. made keeps both, for the cast's undo.
func (s *Service) spendSpellAttackRoll(ctx context.Context, c *combatTx, caster, target playdb.Combatant, modes *spellModes, made *actionEvent) error {
	used, err := s.consumeHelps(ctx, c, caster, target, modes.in.cs) // the Help aimed at the target is used (SRD 5.1, "Help")
	if err != nil {
		return err
	}
	made.HelpUsed = append(made.HelpUsed, used...)
	spent, err := s.spendAttackEffects(ctx, c, caster.ID, target.ID)
	if err != nil {
		return err
	}
	made.EffectsSpent = append(made.EffectsSpent, spent...)
	markSpent(modes.in.states, caster.ID, spent, c.now)
	markSpent(modes.in.states, target.ID, spent, c.now)
	return nil
}

// spellAttack rolls a spell attack against a target, as RollAttack does, and
// opens its pending damage on a hit. Like an attack (afterAttack), the roll uses the
// Help aimed at the target and spends the effect that gave the caster's next attack
// roll disadvantage; made keeps both, for the cast's undo.
func (s *Service) spellAttack(ctx context.Context, c *combatTx, m authz.Membership, sp link.Spell, caster, target playdb.Combatant, in rollInput, cover coverView, hit *castHit, modes *spellModes, made *actionEvent) error {
	met, err := s.spellDuplicates(ctx, c, caster, target, in, modes) // their d20 comes before the attack's
	if err != nil {
		return err
	}
	rolled, err := s.spellAttackD20(ctx, c, sp, caster, target, in, modes)
	if err != nil {
		return err
	}
	step := rolled.step
	hit.Lucky = step.Lucky // the d20 Lucky rolled again: the cast's line says "Sortudo: 1 → 14"
	hit.Stroke = step.Stroke
	bonusFace := 0
	if bonus := step.Bonus; bonus != nil {
		bonusFace = int(bonus.Face) // the die the player added after rolling
		hit.BonusSides, hit.BonusFace = bonus.Sides, bonus.Face
	}
	d20 := step.Roll
	modes.attack[target.ID] = append(modes.attack[target.ID], rolled.truth.Shown)
	made.Favor, made.FavorPrompt, made.FavorLost = modes.favor.Used, modes.favor.Prompt, modes.favor.Lost
	if err := s.spendSpellAttackRoll(ctx, c, caster, target, modes, made); err != nil {
		return err
	}
	choice := rolled.choice
	hit.D20B, hit.Counted, hit.RollMode, hit.SuggestedMode, hit.ReasonID = clamp32(d20.otherFace(), 0, 20), clamp32(d20.Index, 0, 1), advantage.ModeKey(choice.Mode), advantage.ModeKey(choice.Suggested), choice.ReasonID
	result, acSum, err := s.resolveSpellAttack(ctx, c, m, sp, caster, target, cover, hit, modes, rolled, bonusFace)
	if err != nil {
		return err
	}
	if met != nil {
		met.Settle(rolled.step.Roll.Value(), result.Total, rolled.step.Stroke != nil)
		hit.Duplicate = met
		if err := s.keepDuplicates(ctx, c, met); err != nil {
			return err
		}
		if met.Struck { // no damage, and no half of it: the attack was not on the target
			hit.Outcome = outcomeMiss
			return nil
		}
	}
	return s.openSpellAttackHit(ctx, c, modes, sp, caster, target, hit, result, acSum)
}

// spellDuplicates is what a spell attack meets of the target's Mirror Image: what the held d20 was rolled with, else rolled now.
func (s *Service) spellDuplicates(ctx context.Context, c *combatTx, caster, target playdb.Combatant, in rollInput, modes *spellModes) (*mirror.Roll, error) {
	if pre := modes.pre; pre != nil && pre.target == target.ID {
		return pre.duplicates, nil
	}
	met, _, err := s.rollDuplicates(ctx, c, modes.v, caster, target, modes.senses, in)
	return met, err
}

// resolveSpellAttack works the armor class of the target out, rolls the dice that add to the attack and
// settles the hit; hit keeps the roll as the cast shows it.
func (s *Service) resolveSpellAttack(ctx context.Context, c *combatTx, m authz.Membership, sp link.Spell, caster, target playdb.Combatant, cover coverView, hit *castHit, modes *spellModes, rolled spellAttackRolled, bonusFace int) (combat.AttackResult, int, error) {
	d20 := rolled.step.Roll
	face := d20.Value()
	sheet, err := s.sheetOf(ctx, c.tx, m.CampaignID, target)
	if err != nil {
		return combat.AttackResult{}, 0, err
	}
	acSum := sheet.ArmorClass + int(target.AcBonus) + int(target.EffectAcBonus) + cover.bonus()
	targetAC := combat.FinalArmorClass(int(target.EffectAcMin), acSum)
	// Bênção and Perdição (SRD 5.1): the d4 the app rolls for the caster's spell attack.
	extra, extraTotal, err := s.rollEffectDice(rollInput{inApp: true}, effectDiceFor(modes.in.states, caster.ID, rules.RollAppliesAttack), nil)
	if err != nil {
		return combat.AttackResult{}, 0, err
	}
	hit.Extra = extra
	result := combat.ResolveAttackFrom(rolled.toHit+bonusFace+extraTotal, targetAC, face, modes.traits.SpellCriticalRange)
	if rolled.step.Stroke != nil && !result.Hit { // Stroke of Luck: the miss the caster turned into a hit
		result.Hit, result.Fumble = true, false
	}
	if result.Hit && rolled.truth.CriticalOnHit { // a paralyzed or unconscious target within 5 ft (SRD 5.1)
		result.Critical = true
	}
	hit.TargetAC, hit.CoverBonus = clamp32(targetAC, 0, math.MaxInt32), clamp32(combat.ShownCover(acSum, targetAC, int(hit.CoverBonus)), 0, 5)
	hit.D20, hit.Modifier, hit.Total, hit.Physical = clamp32(d20.Face(), 1, 20), conv.Int32(rolled.toHit+bonusFace), conv.Int32(result.Total), d20.Physical
	hit.countedRoll = countedOf(d20)
	return result, acSum, nil
}

// openSpellAttackHit says the outcome of a spell attack and opens its pending damage on a hit.
func (s *Service) openSpellAttackHit(ctx context.Context, c *combatTx, modes *spellModes, sp link.Spell, caster, target playdb.Combatant, hit *castHit, result combat.AttackResult, acSum int) error {
	hit.Outcome = outcomeMiss
	if !result.Hit {
		return s.openSplash(ctx, c, sp, caster, target, hit)
	}
	hit.Outcome = outcomeHit
	if result.Critical {
		hit.Outcome = outcomeCrit
	}
	// With no damage of its own, only what the caster's spells add to the hit of the attack opens a damage.
	dmg, parts, err := s.spellAttackParts(ctx, c, sp, caster, target, modes)
	if err != nil || len(sp.Damages) == 0 && !slices.ContainsFunc(parts, addsDamage) {
		return err
	}
	p, err := s.openHit(ctx, c, modes.in.cs, caster, target, sp.Key, dmg, result.Critical, 0, 0, result.Total, acSum)
	if err != nil {
		return err
	}
	hit.Pending = p.ID
	if err := addCastDies(ctx, c, p.ID, sp.Name, dmg, sp.Dies, parts...); err != nil {
		return err
	}
	// A part the caster's table options added (another damage type) is its own damage, apart from the hit.
	for _, part := range sp.Damages[min(1, len(sp.Damages)):] {
		if err := s.openSpellPending(ctx, c, sp, part, caster, target, false, false, hit); err != nil {
			return err
		}
	}
	return nil
}

// openSplash opens the half damage a spell attack that misses still deals (Acid Arrow), nothing
// for any other spell.
func (s *Service) openSplash(ctx context.Context, c *combatTx, sp link.Spell, caster, target playdb.Combatant, hit *castHit) error {
	if !sp.HalfOnMiss || len(sp.Damages) == 0 {
		return nil
	}
	return s.openSpellPending(ctx, c, sp, sp.Damages[0], caster, target, false, true, hit)
}

// spellSave has the server roll a target's saving throw against the spell and
// opens the damage the save leaves: all of it for a target that failed, half
// (rounded down) for one that saved when the spell halves, none when it avoids.
// The d20 is always rolled by the app (RN-18 is for the table's own dice).
func (s *Service) spellSave(ctx context.Context, c *combatTx, m authz.Membership, sp link.Spell, caster, target playdb.Combatant, cover coverView, hit *castHit, modes *spellModes) error {
	if c.sculpted[target.ID] {
		return s.sculptedSave(ctx, c, sp, caster, target, hit)
	}
	save, err := s.saveOf(ctx, c.tx, m.CampaignID, target, sp.SaveAbility)
	if err != nil {
		return err
	}
	targetSheet, creature, against, err := s.spellSaveScene(ctx, c, m.CampaignID, sp, target, modes)
	if err != nil {
		return err
	}
	rule, err := s.spellTypeRule(ctx, c, sp, target, targetSheet, hit)
	if err != nil || rule.NoEffect { // no save and no damage: the master reads why (SRD 5.1)
		return err
	}
	fighting, err := s.fightingCaster(ctx, c, sp, caster, target)
	if err != nil {
		return err
	}
	sources := combat.SaveMode(combat.SaveScene{
		Creature: creature, Ability: sp.SaveAbility, EffectVisible: true, Against: against, TypeMode: rule.Mode, CreatureType: rule.CreatureType,
		FightingCaster: fighting,
	})
	bonuses := rollBonusesOf(modes.in.states, target.ID, rules.RollAppliesSave, sp.SaveAbility)
	save.Bonus += rollbonus.Total(bonuses)
	modes.save[target.ID] = append(advantage.ShownSourcesHiding(sources, modes.names, modes.v.hidesSource(modes.in.states, target)), rollbonus.Sources(bonuses, modes.names, modes.v.master, modes.v.owns(target))...)
	// Cover adds to a Dexterity save (SRD): half +2, three-quarters +5. The bonus
	// the save shows already has it.
	if sp.SaveAbility == "dex" && !cover.total() && !sp.IgnoresCover { // Chama Sagrada: no benefit from cover (SRD)
		save.Bonus += cover.bonus()
	}
	saved, err := s.settleSpellSave(ctx, c, sp, target, save, creature, targetSheet, sources, hit, modes)
	if err != nil {
		return err
	}
	if hit.waits && !saved {
		return nil // the master decides first (combat_quiet_save.go)
	}
	return s.spellSaveDamage(ctx, c, sp, caster, target, creature, saved, hit)
}

// spellSaveDamage opens the damage a target's save leaves of the spell.
func (s *Service) spellSaveDamage(ctx context.Context, c *combatTx, sp link.Spell, caster, target playdb.Combatant, creature combat.Creature, saved bool, hit *castHit) error {
	if !spellSaveHurts(sp, saved) {
		return nil
	}
	share := combat.ShareFull
	if sp.SaveOnSuccess == "half" {
		// Evasion: a Dexterity save that passes takes none, one that fails takes half.
		share = combat.HalfSaveShare(creature, sp.SaveAbility, saved)
	}
	if share == combat.ShareNone {
		return nil
	}
	// One pending damage for each damage type, all of the cast: each is its own
	// roll, and the resistance of the target is read for its type when it lands.
	return s.openSavePendings(ctx, c, sp.Damages, sp, caster, target, share == combat.ShareHalf, hit)
}

// spellSaveHurts says the save leaves damage to open: the spell has some and the target failed, or it deals part on a pass.
func spellSaveHurts(sp link.Spell, saved bool) bool {
	return len(sp.Damages) > 0 && (!saved || sp.SaveOnSuccess == "half" || sp.SaveOnSuccess == "other")
}

// settleSpellSave is the outcome of the target's save against the spell, written into the hit: the roll (or
// the automatic failure of a creature that cannot make the save), then the master's Legendary Resistance in
// the replay of a held cast.
func (s *Service) settleSpellSave(ctx context.Context, c *combatTx, sp link.Spell, target playdb.Combatant, save link.Save, creature combat.Creature, targetSheet link.Sheet, sources []combat.Source, hit *castHit, modes *spellModes) (bool, error) {
	var saved bool
	if c.replay.failsWithNoDie(target.ID, creature, sp.SaveAbility) {
		// Stunned, paralyzed, unconscious and petrified creatures fail Strength and
		// Dexterity saves without rolling (SRD 5.1, Conditions).
		hit.Save = &saveRoll{DC: clamp32(sp.SaveDC, 0, math.MaxInt32), Auto: true, Unknown: !save.Known}
	} else {
		var err error
		if saved, err = s.rollSpellSave(ctx, c, sp, target, save, creature, targetSheet, sources, hit, modes); err != nil {
			return false, err
		}
	}
	return s.resistSpellSave(ctx, c, target, hit, saved)
}

// sculptedSave is the save of a creature Sculpt Spells (SRD 5.1) spares: it succeeds on its own, with no
// roll, and takes no damage when the spell would deal half on a success.
func (s *Service) sculptedSave(ctx context.Context, c *combatTx, sp link.Spell, caster, target playdb.Combatant, hit *castHit) error {
	hit.Save = &saveRoll{DC: clamp32(sp.SaveDC, 0, math.MaxInt32), Saved: true, Sculpted: true}
	if len(sp.Damages) == 0 || sp.SaveOnSuccess != "other" {
		return nil
	}
	return s.openSavePendings(ctx, c, sp.Damages, sp, caster, target, false, hit)
}

// openSavePendings opens a pending damage for each damage type of the spell.
func (s *Service) openSavePendings(ctx context.Context, c *combatTx, parts []link.Dice, sp link.Spell, caster, target playdb.Combatant, half bool, hit *castHit) error {
	for _, part := range parts {
		if err := s.openSpellPending(ctx, c, sp, part, caster, target, false, half, hit); err != nil {
			return err
		}
	}
	return nil
}

// rollSpellSave rolls a target's saving throw against the spell and fills the hit with it; it says whether
// the target saved.
func (s *Service) rollSpellSave(ctx context.Context, c *combatTx, sp link.Spell, target playdb.Combatant, save link.Save, creature combat.Creature, targetSheet link.Sheet, sources []combat.Source, hit *castHit, modes *spellModes) (bool, error) {
	saveMode := combat.Resolve(sources)
	if c.meta.disadvantaged(target.ID) { // Heightened Spell: disadvantage on its first save, which an advantage cancels
		saveMode = combat.Resolve(append(slices.Clone(sources), combat.Source{Kind: "heightened-spell", Effect: combat.ModeDisadvantage}))
	}
	saveMode, effects := c.replay.asDrawn(target.ID, creature, sp.SaveAbility, saveMode, effectDiceFor(modes.in.states, target.ID, rules.RollAppliesSave))
	dice, err := s.saveDice(c, target, save, saveMode, targetSheet, effects)
	if err != nil {
		return false, err
	}
	d20, lucky, extra, extraTotal := dice.d20, dice.lucky, dice.extra, dice.extraTotal
	if err := s.spendOnceEffects(ctx, c, extra); err != nil {
		return false, err
	}
	saved := combat.SaveSucceeded(d20.Total+extraTotal, sp.SaveDC) || c.meta.passes(target.ID) // Careful Spell: it passes on its own
	hit.Save = &saveRoll{
		Extra: extra,
		D20:   clamp32(d20.Face(), 1, 20), Bonus: conv.Int32(save.Bonus), Total: conv.Int32(d20.Total + extraTotal),
		DC: clamp32(sp.SaveDC, 0, math.MaxInt32), Saved: saved, Unknown: !save.Known,
		D20B: clamp32(d20.otherFace(), 0, 20), Counted: clamp32(d20.Index, 0, 1), RollMode: advantage.ModeKey(saveMode), Lucky: lucky,
		countedRoll: countedOf(d20),
	}
	return saved, nil
}

// openDarts opens Magic Missile's damage for a target: its darts, each one
// 1d4 + 1 (the spell's damage at its own level divided by its three darts).
func (s *Service) openDarts(ctx context.Context, c *combatTx, cs []playdb.Combatant, sp link.Spell, caster, target playdb.Combatant, hit *castHit) error {
	if len(sp.Damages) == 0 {
		return nil
	}
	volley := sp.Damages[0]
	// The damage at the cast's slot level is the whole volley (3d4 + 3 at the 1st
	// level, 6d4 + 6 at the 4th): one dart is always 1d4 + 1, whatever the level.
	darts := max(volley.Count, 1)
	perDart := link.Dice{Count: 1, Sides: volley.Sides, Bonus: volley.Bonus / darts, DamageType: volley.DamageType}
	n := int(hit.Darts)
	// A dart is its own roll: n darts are n dice and n times the bonus. The cast
	// has no cast id for them: each target's damage is its own roll.
	dmg := link.Dice{Count: perDart.Count * n, Sides: perDart.Sides, Bonus: perDart.Bonus * n, DamageType: perDart.DamageType}
	// The darts hit by themselves: a target that can cast Escudo may stop all of them
	// (SRD, Shield), and the master's check of "Sempre" waits for each target too.
	specs, err := s.hitWindows(ctx, c, cs, caster, target, sp.Key, false, true, 0, 0)
	if err != nil {
		return err
	}
	status := pendingAwaitingRoll
	if len(specs) > 0 {
		status = pendingAwaitingReaction
	}
	p, err := c.q.InsertPendingDamage(ctx, playdb.InsertPendingDamageParams{
		EncounterID: c.enc.ID, AttackerID: &caster.ID, TargetID: target.ID, AttackKey: sp.Key, Status: status,
		DiceCount: clamp32(dmg.Count, 0, 100), DiceSides: clamp32(dmg.Sides, 0, 100), DiceBonus: clamp32(dmg.Bonus, -1000, 1000), DamageType: dmg.DamageType,
		CreatedAt: c.now,
	})
	if err != nil {
		return fmt.Errorf("open the pending damage: %w", err)
	}
	if err := s.openPendingWindows(ctx, c, p, specs); err != nil {
		return err
	}
	hit.Pending = p.ID
	return nil
}

// openSpellPending opens a damage or a heal of a spell for a target, in the
// cast's group (the pending damages of one cast share an id: an area spell's
// damage is one roll for each damage type). The first one a target gets is the
// hit's Pending, the others go to its More.
func (s *Service) openSpellPending(ctx context.Context, c *combatTx, sp link.Spell, dmg link.Dice, caster, target playdb.Combatant, healing, half bool, hit *castHit) error {
	castID := c.castID
	p, err := c.q.InsertPendingDamage(ctx, playdb.InsertPendingDamageParams{
		EncounterID: c.enc.ID, AttackerID: &caster.ID, TargetID: target.ID, AttackKey: sp.Key, Status: pendingAwaitingRoll,
		DiceCount: clamp32(dmg.Count, 0, 100), DiceSides: clamp32(dmg.Sides, 0, 100), DiceBonus: clamp32(dmg.Bonus, -1000, 1000), DamageType: dmg.DamageType,
		CreatedAt: c.now, CastID: &castID, Healing: healing, Half: half,
	})
	if err != nil {
		return fmt.Errorf("open the pending damage: %w", err)
	}
	if hit.Pending == "" {
		hit.Pending = p.ID
	} else {
		hit.More = append(hit.More, p.ID)
	}
	if healing || sp.AttackType != "" { // a spell attack's dice go on its hit (openSpellAttackHit)
		return nil
	}
	return addCastDies(ctx, c, p.ID, sp.Name, dmg, slices.DeleteFunc(slices.Clone(sp.Dies), func(d link.Die) bool { return d.DamageType != dmg.DamageType }))
}

// spellSaveScene is what the saving throw of a target against a spell needs: the target's sheet, what the combat
// knows of it and what the save is against.
func (s *Service) spellSaveScene(ctx context.Context, c *combatTx, campaignID string, sp link.Spell, target playdb.Combatant, modes *spellModes) (link.Sheet, combat.Creature, []string, error) {
	targetSheet, err := s.sheetOf(ctx, c.tx, campaignID, target)
	if err != nil {
		return link.Sheet{}, combat.Creature{}, nil, err
	}
	creature, _, err := s.saveCreature(ctx, c.tx, campaignID, target, modes.in.sun.read, modes.in.states, targetSheet.Traits)
	if err != nil {
		return link.Sheet{}, combat.Creature{}, nil, err
	}
	against, err := s.spellSaveAgainst(ctx, c, sp)
	return targetSheet, creature, against, err
}

// fightingCaster says the spell gives advantage to a target fighting its caster, and this one is: on the other side,
// in a combat under way (SRD 5.1, Charm Person).
func (s *Service) fightingCaster(ctx context.Context, c *combatTx, sp link.Spell, caster, target playdb.Combatant) (bool, error) {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return false, err
	}
	def, ok := content.CombatSpellEffect(sp.Key)
	return ok && def.FightAdvantage && c.enc.Status == statusActive && oppositeSide(target, caster), nil
}

// spellSaveAgainst is what the saving throw against a spell is against: its own kinds (against.Spell) and the
// conditions its lasting effect puts on a target that fails, which a roll mode against a condition reads.
func (s *Service) spellSaveAgainst(ctx context.Context, c *combatTx, sp link.Spell) ([]string, error) {
	kinds := against.Spell(sp)
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return nil, err
	}
	if def, ok := content.CombatSpellEffect(sp.Key); ok {
		kinds = against.WithConditions(kinds, content.PickedEffect(def, sp.PickedCondition).Conditions)
	}
	return kinds, nil
}
