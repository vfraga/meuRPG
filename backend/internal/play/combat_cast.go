package play

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpcerr"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/landing"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollbonus"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/play/shaping"
	"github.com/PuraFome/meuRPG/backend/internal/play/spelloptions"
	"github.com/PuraFome/meuRPG/backend/internal/play/wall"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// The spell cast (CastSpell), in phases. castSpell reads the request, runs the transaction as a sequence of
// phases of a castFlow, each one of the checks or the writes the cast makes, in that order, and
// answers from what the transaction left in a castOut. The phases keep the order of the reads, the dice and
// the writes, because the scripted dice of the tests and the golden of combat_cast_spell_golden_test.go
// depend on it.

const (
	// maxSpellKeyLen is the longest spell key a request may name.
	maxSpellKeyLen = 100
	// maxDartsPerTarget is the most darts one target of a request may be given.
	maxDartsPerTarget = 20
	// maxShownDarts is the most darts a target shows in the cast's event.
	maxShownDarts = 100
)

// castAim is a target of the request: the combatant and the darts it gets (Magic Missile).
type castAim struct {
	id     string
	darts  int
	beyond bool // the player's mark "beyond reach" (#1475)
}

// castCall is what CastSpell reads from its request, checked.
type castCall struct {
	key, encounterID, casterID, spellKey string
	// grantedBy is the source of the granted_spell effect that casts the spell; "" for the character's classes.
	grantedBy string
	targets   []castAim
	// answering says the cast is the answer of a READIED window (AnswerReaction "Usar"): the window must be open, else the
	// spell is not cast for it. false for CastSpell and for a cast a window held.
	answering bool
	// in is how the dice come; rolled says the request sets them at all.
	in     rollInput
	rolled bool
}

// readCastIDs reads the key, the combat, the caster and the spell the request names.
func readCastIDs(req *playv1.CastSpellRequest) (castCall, error) {
	var call castCall
	var err error
	if call.key, call.encounterID, err = parseCall(req.GetIdempotencyKey(), req.GetEncounterId()); err != nil {
		return call, err
	}
	if call.casterID, err = parseCombatID(req.GetCasterId(), "combatant"); err != nil {
		return call, err
	}
	call.spellKey = req.GetSpellKey()
	if call.spellKey == "" || len(call.spellKey) > maxSpellKeyLen {
		return call, connect.NewError(connect.CodeInvalidArgument, errors.New("spell_key must name one of the caster's spells"))
	}
	if call.grantedBy = req.GetGrantedBy(); len(call.grantedBy) > maxSpellKeyLen {
		return call, connect.NewError(connect.CodeInvalidArgument, errors.New("granted_by must name the trait, feat or feature that grants the spell"))
	}
	return call, nil
}

// readBody reads the targets and the way the dice come, in the order the answers are given.
func (call *castCall) readBody(req *playv1.CastSpellRequest) error {
	if err := call.readTargets(req); err != nil {
		return err
	}
	var err error
	call.in, call.rolled, err = readCastRoll(req)
	return err
}

// readTargets reads the targets: at most one cast takes, each a combatant once, with the darts it gets.
func (call *castCall) readTargets(req *playv1.CastSpellRequest) error {
	if len(req.GetTargets()) > maxSpellTargets {
		return connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("targets must have at most %d entries", maxSpellTargets))
	}
	for i, t := range req.GetTargets() {
		id, err := parseCombatID(t.GetCombatantId(), "combatant")
		if err != nil {
			return err
		}
		if slices.ContainsFunc(call.targets, func(o castAim) bool { return o.id == id }) {
			return connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("targets[%d] repeats a combatant", i))
		}
		if t.GetDarts() < 0 || t.GetDarts() > maxDartsPerTarget {
			return connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("targets[%d].darts must be 0 to %d", i, maxDartsPerTarget))
		}
		call.targets = append(call.targets, castAim{id: id, darts: int(t.GetDarts()), beyond: t.GetBeyondReach()})
	}
	return nil
}

// readCastRoll reads how the dice come: rolled in the app, one typed face, a typed pool or the typed faces
// of a pair; rolled says any of them was set.
func readCastRoll(req *playv1.CastSpellRequest) (in rollInput, rolled bool, err error) {
	if len(req.GetRayRolls()) > 0 {
		return readRayRolls(req)
	}
	switch roll := req.GetRoll().(type) {
	case *playv1.CastSpellRequest_RollInApp:
		if !roll.RollInApp {
			return in, false, connect.NewError(connect.CodeInvalidArgument, errors.New("roll_in_app must be true"))
		}
		in.inApp, rolled = true, true
	case *playv1.CastSpellRequest_D20Face:
		in.typed, rolled = int(roll.D20Face), true
		if in.typed < 1 || in.typed > d20Sides {
			return in, rolled, connect.NewError(connect.CodeInvalidArgument, errors.New("d20_face must be 1 to 20"))
		}
	case *playv1.CastSpellRequest_PoolSum:
		in.typed, in.pool, rolled = int(roll.PoolSum), true, true
	default:
		if len(req.GetD20Faces()) > 0 {
			if in.typedFaces, err = invalidArgument(apiwords.TypedD20Faces(req.GetD20Faces())); err != nil {
				return in, rolled, err
			}
			rolled = true
		}
	}
	return in, rolled, nil
}

// readRayRolls reads the physical d20s of each attack roll (ray) of a spell with several (ray_rolls): they take the place of
// every other way of rolling, and each entry holds one face or the pair of a mode with two dice, 1 to 20 each. Whether the
// spell has that many attack rolls is checked with the spell (checkSpellAttack).
func readRayRolls(req *playv1.CastSpellRequest) (in rollInput, rolled bool, err error) {
	if refused := shaping.RayRollsAlone(req.GetRoll() != nil || len(req.GetD20Faces()) > 0, "roll_in_app, d20_face, pool_sum and d20_faces"); refused != nil {
		return in, false, refused
	}
	for i, r := range req.GetRayRolls() {
		faces, err := invalidArgument(apiwords.TypedD20Faces(r.GetD20Faces()))
		if err != nil {
			return in, false, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("ray_rolls[%d] takes one d20 face, or two for advantage or disadvantage, 1 to 20 each", i))
		}
		in.rays = append(in.rays, faces)
	}
	return in, true, nil
}

// castOut is what the transaction of a cast leaves for its answer.
type castOut struct {
	made actionEvent
	// modes are the d20 rolls of the cast: their modes and circumstances.
	modes *spellModes
	// vitals are the slot spent, if it was a player's, and the characters a hit point spell changed.
	vitals []*playv1.CharacterVitals
	// asked is the question a spell attack waits on: its d20 was rolled and kept for the Bardic Inspiration
	// die or for Lucky.
	asked *outsideAsk
	v     combatViewer
	// hook is the trap hook that fired a trap on the square a teleport landed on: it tells the streams after
	// the commit.
	hook *trapHook
}

// castSpell is CastSpell for a member already authorized: the replay of a held action calls it
// with the member who made the request (combat_reaction_hold.go).
func (s *Service) castSpell(ctx context.Context, m authz.Membership, req *connect.Request[playv1.CastSpellRequest], answering bool) (*connect.Response[playv1.CastSpellResponse], error) {
	call, err := readCastIDs(req.Msg)
	if err != nil {
		return nil, err
	}
	call.answering = answering
	if castsAsRevival(call.spellKey) { // brings the dead back: its own target, its own checks (revivify.go)
		return s.castRevivify(ctx, req)
	}
	if err := call.readBody(req.Msg); err != nil {
		return nil, err
	}
	out := &castOut{v: viewerOf(heldViewer(ctx, m))}
	res, err := s.write(ctx, combatWrite{m: m, key: call.key, hash: idem.Hash(shaping.WithoutDuplicatePin(req.Msg)), kind: eventSpellCast, altKind: eventTrapTriggered, encounterID: call.encounterID, sameHeld: retryOfHeld(req.Msg)}, func(c *combatTx) (any, error) {
		return newCastFlow(s, c, m, req.Msg, call, out).run(ctx)
	})
	if err != nil {
		return nil, s.dbError(ctx, "cast a spell", err)
	}
	return s.castResponse(ctx, m, res, out)
}

// castFlow is one run of the cast's transaction: what each phase reads, and the next one uses.
type castFlow struct {
	s    *Service
	c    *combatTx
	m    authz.Membership
	req  *playv1.CastSpellRequest
	call castCall
	out  *castOut

	v      combatViewer
	sees   combatViewer // who picks the targets: the caster's player when the master acts for it
	cs     []playdb.Combatant
	caster playdb.Combatant
	// stood is where a kept save's caster stood at the cast, which its push goes away from; nil for a cast made now.
	stood *playdb.Combatant
	// targets and targs are who the cast touches: an area replaces the list, and a retry starts from the
	// request's.
	targets []castAim
	targs   []playdb.Combatant
	cast    castable
	slot    *slotRef
	// slotLevel is the level the spell is cast at: its own for a cantrip.
	slotLevel  int
	sp         link.Spell
	abilityKey string
	meta       *castMeta
	// ticks are the options of the caster's table features ticked on the cast sheet.
	ticks []spelloptions.Tick
	// known is what the player knows of the map, for the cover they are told; terrain is the real one.
	known      *grid.Terrain
	terrain    grid.Terrain
	placedArea bool
	plan       areaPlan
	summon     *summoning
	// steed is the bonded steed the caster rides when the cast asks for it (also_steed), and steedTarget says its lasting effect reaches it.
	steed       *playdb.Combatant
	steedTarget bool
	steedNote   string
	// wall is the wall the request lays, for a spell that lays one.
	wall *wall.Spec
	// hidden says the cast shows a hidden creature: the caster or a target.
	hidden bool
	// landing is the square a teleport puts the caster on (checkTeleport); nil for any other cast.
	landing      *grid.Square
	landing.Miss // the cast is spent and does nothing else
	// landed is the caster on the landing square once the teleport is written.
	landed *playdb.Combatant
	// resist is the savepoint of a cast that a creature's Legendary Resistance may hold; nil for any other.
	resist *resistScope
	// quiet are the targets whose failed save waits quietly, and quietHits the hits kept for it (combat_quiet_save.go).
	quiet     map[string]bool
	quietHits []castHit
	// readied is the readied spell the cast releases (ready_spell.go): its READIED window is open; nil for any other cast.
	readied *readiedUse
	// recorded is an NPC's summoning spell, which the app only records (#1586).
	recorded bool
}

func newCastFlow(s *Service, c *combatTx, m authz.Membership, req *playv1.CastSpellRequest, call castCall, out *castOut) *castFlow {
	return &castFlow{s: s, c: c, m: m, req: req, call: call, out: out, targets: slices.Clone(call.targets)}
}

// run is the transaction: the checks, the questions a reaction or a die may hold the cast for, what the cast
// spends and what it does. It answers the event the write stores, or nil when the d20 waits for the player's
// answer.
func (f *castFlow) run(ctx context.Context) (any, error) {
	f.out.vitals, f.out.asked, f.out.hook = nil, nil, nil
	if err := f.prepare(ctx); err != nil { // as onOffer for a readied spell; what is only out of sight may come back
		return nil, rpcerr.FinalIf(f.readied != nil && connect.CodeOf(err) != connect.CodeNotFound, err)
	}
	if err := f.c.settleRules(ctx, f.caster.ID, f.req.GetConfirmedRules()); err != nil {
		return nil, err
	}
	// A Counterspell, or the master's check of the table rule "Reações dos inimigos", can change the cast: it
	// waits for the windows and happens when they are answered (PM-04, combat_reaction_hold.go).
	if held, err := f.holdForWindow(ctx); err != nil {
		return nil, err
	} else if held {
		return f.out.made, nil
	}
	if err := f.holdForDie(ctx); err != nil || f.out.asked != nil {
		return nil, err
	}
	// A saving throw of a creature with Legendary Resistance may hold the cast for the master (combat_legendary_hold.go).
	var err error
	if f.resist, err = f.guardResistance(ctx); err != nil {
		return nil, err
	}
	payload, err := f.resolve(ctx)
	return f.resist.settle(ctx, f, payload, err)
}

// resolve is what the cast spends and does.
func (f *castFlow) resolve(ctx context.Context) (any, error) {
	if err := f.spend(ctx); err != nil {
		return nil, err
	}
	if f.Failed || (f.c.replay != nil && f.c.replay.countered) {
		return f.settleSpent(ctx)
	}
	if err := f.writeCast(ctx); err != nil {
		return nil, err
	}
	return f.fireTrapOnLanding(ctx, f.out.made)
}

// prepare is the part of the cast that checks and reads: who and what, the turn, the spell and its slot, the
// Metamagic, the targets and the dice. Nothing is written.
func (f *castFlow) prepare(ctx context.Context) error {
	for _, phase := range []func(context.Context) error{
		f.findCaster, f.findTargets, f.pickSpell, f.checkEnabled, f.pickSlot, f.checkSilence, f.applyTableOptions, f.checkTargetsAlive,
		f.applyMetamagic, f.readMap, f.checkTeleport, f.placeArea, f.checkMembers, f.checkTargetList, f.checkWeapon, f.planSummon, f.checkAlsoSteed,
	} {
		if err := phase(ctx); err != nil {
			return err
		}
	}
	f.aimAtCaster()
	f.aimAtSteed()
	for _, phase := range []func(context.Context) error{f.checkHitTargets, f.checkReleaseDice, f.checkPool, f.readModes, f.checkSpellAttack, f.checkDuplicates, f.checkFavor, f.heldBlocked, f.checkFavorHeld} {
		if err := phase(ctx); err != nil {
			return err
		}
	}
	return nil
}

// writeCast is what the cast does once it is spent: the concentration, the creatures it summons, what it
// does to each target and the event's last marks.
func (f *castFlow) writeCast(ctx context.Context) error {
	for _, phase := range []func(context.Context) error{f.concentrate, f.releaseHold, f.markHunters, f.bringSummons, f.affect, f.teleport, f.seal, f.spendReadied} {
		if err := phase(ctx); err != nil {
			return err
		}
	}
	return nil
}

// findCaster reads the combat's combatants as the caller sees them (the fog: an NPC the player does not see
// is not found) and the caster, who the caller must be able to act for and who must be able to cast now.
func (f *castFlow) findCaster(ctx context.Context) error {
	cs, err := listCombatants(ctx, f.c)
	if err != nil {
		return err
	}
	f.cs = cs
	f.v = f.c.viewer(f.m, cs)
	f.out.v = f.c.viewer(heldViewer(ctx, f.m), cs) // what the response reads is the answerer's
	if f.caster, err = findCombatant(cs, f.call.casterID, f.v); err != nil {
		return err
	}
	if err := f.v.mayMove(cs, f.caster); err != nil {
		return err
	}
	f.sees = f.c.actorSight(f.v, cs, f.caster)
	if err := f.mayCastNow(ctx); err != nil { // on its turn, or the release of its readied spell (ready_spell.go)
		return err
	}
	if err := f.s.refuseInShape(ctx, f.c, f.caster); err != nil { // no spells in a beast form (MR-037)
		return err
	}
	return f.s.refuseWhileRaging(ctx, f.c, f.caster, f.v.master) // no spells in a rage (SRD)
}

// findTargets reads the targets the request lists. An area placed on the map says who it touches itself: the
// list is not read.
func (f *castFlow) findTargets(context.Context) error {
	if f.req.GetArea() != nil {
		return nil
	}
	f.targs = make([]playdb.Combatant, len(f.targets))
	for i, t := range f.targets {
		var err error
		if f.targs[i], err = findCombatant(f.cs, t.id, f.sees); err != nil {
			return err
		}
		// A dead player's character waits for the spell: a healing says it is dead.
		if f.targs[i].Defeated && f.targs[i].Kind != kindPlayer {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_DEFEATED, "a target is defeated")
		}
	}
	return nil
}

// pickSpell finds the spell among the ones the caster may cast now, as its turn options list them (a declared cast's is
// listed even when since unprepared). Quickened Spell makes it a bonus action: a spent action does not stop it.
func (f *castFlow) pickSpell(ctx context.Context) error {
	_, answering := heldReplyOf(ctx) // readied, held for a reaction or for a die: declared already
	opts, err := f.s.optionsOf(link.Declaring(ctx, f.call.spellKey, answering || f.readied != nil || f.c.replay != nil), f.c.tx, f.m.CampaignID, f.caster)
	if err != nil {
		return err
	}
	if f.cast, err = castableOf(opts, f.call.spellKey, f.call.grantedBy); err != nil {
		return err
	}
	quick := slices.ContainsFunc(f.req.GetMetamagic(), func(mc *playv1.MetamagicChoice) bool { return mc.GetKey() == rules.MetamagicQuickened })
	if quick && !f.cast.enabled && f.cast.reason.GetCode() == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ACTION_USED {
		f.cast.enabled = true
	}
	return f.s.featureSlot(ctx, f.c.tx, f.m.CampaignID, f.caster.CharacterID, f.call.spellKey, f.call.grantedBy, &f.cast, f.req.GetSlot())
}

// checkEnabled refuses a spell the caster may not cast now. A spent economy warns the master (#1260).
func (f *castFlow) checkEnabled(ctx context.Context) error {
	if f.cast.enabled || f.readied != nil { // a readied spell was checked when it was cast, at Ready
		return nil
	}
	// A summoning spell that takes too long is refused with a reason the screen can say ("Leva 1 hora:
	// conjure fora do combate").
	if f.cast.reason.GetCode() == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_CASTING_TIME_TOO_LONG {
		if long, err := f.s.roster.CombatSpell(ctx, f.c.tx, f.m.CampaignID, f.caster.CharacterID, f.call.spellKey, int(f.cast.level), ""); err == nil && long.Summon {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CASTING_TIME_TOO_LONG,
				"this spell takes too long to cast in a fight: cast it outside the combat")
		}
	}
	return cmp.Or(f.c.takeEconomy(f.v, f.caster.ID, castError(f.cast.reason, false)), f.behindEconomy(ctx))
}

// behindEconomy is what the options' one reason hides: the bonus action spell limit (warned too) and a spent grant.
func (f *castFlow) behindEconomy(ctx context.Context) error {
	if f.cast.paid == nil && combat.SpellLimited(combat.TurnState{SpellCast: f.caster.SpellCast, BonusSpellCast: f.caster.BonusSpellCast}, economyWordOf(f.cast.economy), int(f.cast.level)) {
		f.c.warn.Note(rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_BONUS_ACTION_SPELL_LIMIT, Breaker: f.caster.ID})
	}
	if g := f.cast.grant; f.req.GetSlot() == nil {
		return f.s.spentUses(ctx, f.c, f.caster, g.GetResource(), g.GetUsesLeft(), g.GetUsesCost())
	}
	return nil
}

// pickSlot checks the slot the caster chose and reads the spell as it is at that level, with the damage type
// and the ability the caster picked.
func (f *castFlow) pickSlot(ctx context.Context) error {
	if err := f.readSpellAtSlot(ctx); err != nil {
		return err
	}
	var err error
	if f.abilityKey, err = f.s.abilityChoiceOf(ctx, f.c, f.call.spellKey, f.req.GetAbilityKey()); err != nil {
		return err
	}
	if err := f.pickCondition(ctx); err != nil {
		return err
	}
	if f.c.replay != nil { // the die a Cutting Words took off the spell attack roll (PM-04)
		f.sp.ToHit -= int(f.c.replay.reduction)
	}
	// An NPC's summoning spell is only recorded (#1586): no creature is made, the master adds them.
	if f.sp.Summon && f.caster.Kind == kindNPC && !f.sp.FeatureSummon {
		f.sp.Summon, f.recorded = false, true
	}
	if pick := f.req.GetDamageTypeKey(); pick != "" && !slices.Contains(f.sp.DamageTypes, pick) {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("damage_type_key must be one of the damage types of a spell that lets the caster choose"))
	}
	return nil
}

// readSpellAtSlot checks the slot the caster chose and reads the spell as it is at that level, with the damage type the
// caster picked.
func (f *castFlow) readSpellAtSlot(ctx context.Context) error {
	var err error
	if f.slot, err = f.chosenSlot(); err != nil {
		return err
	}
	f.slotLevel = f.cast.levelWith(f.slot)
	f.sp, err = f.s.roster.GrantedCombatSpell(ctx, f.c.tx, f.m.CampaignID, f.caster.CharacterID, f.call.spellKey, f.call.grantedBy, f.slotLevel, f.req.GetDamageTypeKey())
	return err
}

// applyTableOptions gives the spell what the options of the caster's table features change in its damage.
func (f *castFlow) applyTableOptions(ctx context.Context) error {
	var err error
	f.sp, f.ticks, err = f.s.applyTableSpellOptions(ctx, f.c, f.m.CampaignID, f.caster, f.req.GetSpellOptions(), f.sp, f.slotLevel)
	return err
}

// checkTargetsAlive refuses a spell aimed at the dead. A dead creature regains no hit points (SRD 5.1), so a
// healing or a stabilizing aimed at one is refused before the slot or the action is spent.
func (f *castFlow) checkTargetsAlive(ctx context.Context) error {
	if needsTheLiving(f.sp) {
		if err := f.s.refuseTheDead(ctx, f.c, f.targs); err != nil {
			return err
		}
	}
	for _, t := range f.targs {
		if t.Defeated {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_DEFEATED, "a target is defeated")
		}
	}
	return nil
}

// applyMetamagic checks the Metamagic against the spell and the points: it changes the range and the casting
// time, and Twinned Spell adds its second target.
func (f *castFlow) applyMetamagic(ctx context.Context) error {
	meta, err := f.s.prepareMetamagic(ctx, f.c, f.m, f.v, f.caster, f.req.GetMetamagic(), f.call.spellKey, f.slotLevel, f.sp, f.targs, f.cs)
	if err != nil {
		return err
	}
	f.sp, f.c.meta, f.meta = meta.apply(f.sp), meta, meta
	if meta != nil && meta.second.ID != "" {
		f.targs, f.targets = append(f.targs, meta.second), append(f.targets, castAim{id: meta.second.ID, beyond: meta.secondBeyond})
	}
	return nil
}

// readMap reads the map the targets are on: what the player knows of it, for the cover they are told, and the
// real one.
func (f *castFlow) readMap(ctx context.Context) error {
	known, err := f.c.sight.knownTerrain(ctx, f.c.tx, f.v)
	if err != nil {
		return err
	}
	f.known = known
	f.terrain, err = f.s.terrainOf(ctx, f.c.tx, f.m.CampaignID, f.c.enc)
	return err
}

// placeArea works out who an area spell on a map touches: the caster places it and the server says who is
// inside (planArea); without a map the caster lists them and the master judges.
func (f *castFlow) placeArea(ctx context.Context) error {
	var err error
	if f.wall, err = f.wallOfRequest(); err != nil {
		return err
	}
	if f.call.answering && laysZoneOnMap(f.sp, f.c.enc) { // the answer carries no point to lay it at (ready_spell.go)
		return badArea("this spell lays a zone on the map, which the answer cannot place")
	}
	// A spell that keeps its area on the map lays it only when the request chooses a point: a cast without one is the
	// spell as it was before the zones (its targets, its effects), and lays nothing.
	if _, ok := zonedef.OfSpell(f.sp); ok && f.req.GetOrigin() != nil && !isTheatre(f.c.enc) {
		f.sp.ZoneLaid = true
		f.sp = zonedef.WithSize(f.sp, f.slotLevel)
	}
	f.placedArea = zonedef.PlacementOf(f.sp) != playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED && !isTheatre(f.c.enc)
	switch {
	case f.placedArea:
		return f.planPlacedArea(ctx)
	case f.req.GetArea() != nil:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("this spell has no area to place on this map: list its targets"))
	}
	return nil
}

// wallOfRequest reads the wall of the request.
// A combat without a map lays nothing, so a wall has no place there.
func (f *castFlow) wallOfRequest() (*wall.Spec, error) {
	if isTheatre(f.c.enc) {
		if f.req.GetWall() != nil {
			return nil, badArea("a combat without a map has no wall to place: the master decides who is inside")
		}
		return nil, nil
	}
	return wallFor(f.sp, f.req.GetWall(), f.req.GetOrigin())
}

// planPlacedArea places the area the request chose and takes its creatures as the targets.
func (f *castFlow) planPlacedArea(ctx context.Context) error {
	choice, err := areaChoiceOf(f.req.GetOrigin(), f.req.GetDirection(), grid.Grid{Columns: int(f.c.enc.GridColumns), Rows: int(f.c.enc.GridRows)})
	if err != nil {
		return err
	}
	if f.sp.ZoneLaid && zonedef.PlacementOf(f.sp) == playv1.AreaPlacement_AREA_PLACEMENT_CASTER {
		choice = areaChoice{} // centered on the caster: the point only says the cast lays the zone
	}
	if f.plan, err = planArea(areaInput{
		v: f.v, terrain: f.terrain, cs: f.cs, caster: f.caster, sp: f.sp, choice: choice, wall: f.wall,
		cover: func(origin, target playdb.Combatant) (coverPair, error) {
			return f.c.coverOf(ctx, f.v, f.terrain, f.known, origin, target, f.cs)
		},
	}); err != nil {
		return err
	}
	if f.plan.missingFt > 0 {
		f.c.warn.Note(rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_SPELL_RANGE, Breaker: f.caster.ID, MissingFt: f.plan.missingFt})
	}
	f.targs, f.targets = make([]playdb.Combatant, len(f.plan.targets)), make([]castAim, len(f.plan.targets))
	for i, t := range f.plan.targets {
		f.targs[i], f.targets[i] = t.who, castAim{id: t.who.ID}
	}
	return nil
}

// checkMembers checks the creatures Careful Spell protects and Sculpt Spells spares are among the targets:
// an area spell on a map only knows its targets once the area is placed.
func (f *castFlow) checkMembers(context.Context) error {
	if err := f.meta.membersIn(f.targs); err != nil {
		return err
	}
	var err error
	f.c.sculpted, err = sculptedOf(f.req.GetSculptedIds(), f.sp, f.slotLevel, f.caster, f.targs, f.v)
	return err
}

// checkTargetList checks who the spell may touch: a summoning spell takes none, and the others are held to
// their number, their darts and their range.
func (f *castFlow) checkTargetList(ctx context.Context) error {
	if f.sp.Summon != (f.req.GetSummon() != nil) {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("summon is for a summoning spell, and a summoning spell needs it"))
	}
	if f.sp.Summon {
		if len(f.targs) > 0 {
			return connect.NewError(connect.CodeInvalidArgument, errors.New("a summoning spell takes no targets: the creatures appear next to the caster"))
		}
		return nil
	}
	if f.placedArea || f.recorded && len(f.targs) == 0 { // a recorded summon needs no target
		return nil
	}
	dartList := make([]int, len(f.targets))
	for i, t := range f.targets {
		dartList[i] = t.darts
	}
	theatre := isTheatre(f.c.enc)
	if err := f.s.checkMetaTargets(&f.c.warn, f.meta, f.v, planOn(f.v, f.terrain, f.known), f.cs, f.sp, f.caster, f.targs, dartList, f.sp.DartsAt(f.slotLevel), f.slotLevel, theatre); err != nil {
		return err
	}
	if err := f.noteCovers(ctx); err != nil {
		return err
	}
	return f.checkMarks(theatre)
}

// noteCovers reads who knows each total cover checkTargetList noted against the master's cast.
func (f *castFlow) noteCovers(ctx context.Context) error {
	for _, t := range f.targs {
		if !f.c.warn.Broke(playv1.MasterRule_MASTER_RULE_TOTAL_COVER, t.ID) {
			continue
		}
		cp, err := f.c.coverOf(ctx, f.v, f.terrain, nil, f.caster, t, f.cs)
		if err != nil {
			return err
		}
		f.c.warn.NoteCover(cp.restricted, cp.seenBy)
	}
	return nil
}

// checkMarks refuses a player's spell without an attack roll at a target the table marks beyond its reach, where no grid says how far it is (#1475); the master is not held (readsKnownWalls: the player).
func (f *castFlow) checkMarks(theatre bool) error {
	for i, t := range f.targets { // readsKnownWalls stands for "the caller is a player": the mark needs no wall
		if theatre && f.v.readsKnownWalls() && i < len(f.targs) && reach.MarkHolds(f.sp, i, t.beyond, f.targs[i].ID == f.caster.ID) {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH, "the target is marked beyond the spell's range")
		}
	}
	return nil
}

// planSummon works out the creatures a summoning spell brings.
func (f *castFlow) planSummon(ctx context.Context) error {
	if !f.sp.Summon {
		return nil
	}
	var err error
	f.summon, err = f.s.prepareSummon(ctx, f.c, f.m, f.v, f.caster, f.call.spellKey, f.slotLevel, f.req.GetSummon(), f.call.in, f.call.rolled, f.sp.Concentration, f.call.grantedBy != "" && (f.slot == nil || f.cast.paid != nil))
	return err
}

// aimAtCaster makes the caster the target of a spell that reaches the caster alone and makes no attack roll.
func (f *castFlow) aimAtCaster() {
	if len(f.targs) == 0 && f.sp.SelfOnly() && f.sp.AttackType == "" { // an attack spell hits its caster only when named (#1210)
		f.targs, f.targets = []playdb.Combatant{f.caster}, []castAim{{id: f.caster.ID}}
	}
}

// checkReleaseDice refuses, on the release of a readied spell, the dice the spell does not use: a cast leaves them out
// (pool_sum on a spell with no pool, d20_faces or a mode on a spell with no attack roll or pool), an answer never drops
// what it carries. The d20_face of an old client is left out: the cast ignores it for a spell with no attack roll.
func (f *castFlow) checkReleaseDice(context.Context) error {
	if f.readied == nil {
		return nil
	}
	pool := f.sp.HP != nil && (f.sp.HP.Kind == rules.SpellKindHPPool || f.sp.HP.Kind == rules.SpellKindTempHP)
	switch {
	case f.call.in.pool && !pool:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("pool_sum is for a spell that rolls a pool of dice"))
	case f.sp.AttackType == "" && (len(f.req.GetD20Faces()) > 0 || f.req.GetRollMode() != playv1.RollMode_ROLL_MODE_UNSPECIFIED || f.req.GetModeReason() != ""):
		return connect.NewError(connect.CodeInvalidArgument, errors.New("this spell rolls no d20: leave d20_faces and the mode out"))
	}
	return nil
}

// checkPool checks the pool of a spell that rolls one was set.
func (f *castFlow) checkPool(ctx context.Context) error {
	hp := f.sp.HP
	if hp == nil || (hp.Kind != rules.SpellKindHPPool && hp.Kind != rules.SpellKindTempHP) {
		return nil
	}
	if err := f.s.mustRollPool(ctx, f.c.tx, f.m, f.call.in, f.call.rolled); err != nil {
		return err
	}
	if f.call.in.inApp {
		return nil
	}
	// The sum is checked against the dice the spell rolls at this slot before any window can hold the cast: a replay
	// would meet it only after the windows were answered.
	_, err := shaping.PhysicalPool(hp.Pool, f.call.in.typed)
	return err
}

// readModes reads the combat for the d20 rolls of the cast.
func (f *castFlow) readModes(ctx context.Context) error {
	var err error
	f.out.modes, err = f.s.spellModes(ctx, f.c, f.m, f.v, f.cs, f.caster, f.req, f.call.key)
	if err == nil {
		f.sp.ToHit += rollbonus.Total(rollBonusesOf(f.out.modes.in.states, f.caster.ID, rules.RollAppliesAttack, ""))
	}
	return err
}

// checkRayRolls checks the physical d20s of the attack rolls (rays) of a spell attack: a single one takes d20_face or d20_faces,
// several (one for each ray of Scorching Ray, or for each target of a spell that attacks several) take a ray_rolls entry each
// (the in-app roll takes none). The faces of each entry are checked against the mode of its ray
// when it is rolled (d20With).
func checkRayRolls(in rollInput, rays int) error {
	switch {
	case len(in.rays) > 0 && rays < 2:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("ray_rolls are for a spell with several attack rolls (rays): use d20_face for a single one"))
	case len(in.rays) > 0 && len(in.rays) != rays:
		return connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("ray_rolls takes one entry for each of the %d attack rolls (rays), got %d", rays, len(in.rays)))
	case !in.inApp && rays != 1 && len(in.rays) == 0:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("d20_face fits a single attack roll (ray): type ray_rolls for several, or use roll_in_app"))
	}
	return nil
}

// checkSpellAttack checks the dice of a spell attack: a d20 for each target, and the way the caller rolls
// (RN-18).
func (f *castFlow) checkSpellAttack(ctx context.Context) error {
	if f.sp.AttackType == "" {
		if len(f.call.in.rays) > 0 {
			return connect.NewError(connect.CodeInvalidArgument, errors.New("this spell rolls no d20: leave ray_rolls out"))
		}
		return nil
	}
	in := f.call.in
	if in.pool {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("pool_sum is for a spell that rolls a pool of dice"))
	}
	if !f.call.rolled {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("set roll_in_app or d20_face for a spell attack"))
	}
	if err := checkRayRolls(in, len(raysAt(f.sp, f.targets))); err != nil {
		return err
	}
	if f.v.master {
		return nil
	}
	return f.s.mustRollThisWay(ctx, f.c.tx, f.m, in)
}

// checkFavor refuses a spend on a cast that makes no single attack roll (a save, an area, Magic Missile, a spell with several rays):
// there is no one d20 to spend the Inspiration on.
func (f *castFlow) checkFavor(context.Context) error {
	if !f.req.GetSpendFavor() || (f.sp.AttackType != "" && len(raysAt(f.sp, f.targets)) == 1) {
		return nil
	}
	return favorRefusal(favorAsk{Own: ownsCharacter(f.v, f.caster)})
}

// checkFavorHeld validates the spend of a cast a reaction window holds, before anything is asked or held: the replay makes the roll that spends it (and is no hold, so it
// has nothing to validate: if the Inspiration cannot be spent by then, the roll is made without it).
func (f *castFlow) checkFavorHeld(ctx context.Context) error {
	if !f.req.GetSpendFavor() || f.c.replay != nil {
		return nil
	}
	_, err := f.s.spellAttackTruth(ctx, f.c, f.out.modes, f.sp, f.caster, f.targs[0], true)
	return err
}

// holdForWindow lets the cast wait for a reaction window: it answers true, with the event that holds it, when
// it does.
func (f *castFlow) holdForWindow(ctx context.Context) (bool, error) {
	if f.sp.FeatureSummon {
		return false, nil // a feature's summon is no spell to counter
	}
	held, ok, err := f.s.holdCast(ctx, f.c, f.m, f.req, f.cs, f.caster, f.call.spellKey, int32(f.slotLevel), f.targs, f.sp.AttackType != "") //nolint:gosec // a slot level, 0 to 9
	if err != nil {
		return false, err
	}
	if ok {
		f.out.made = held
		return true, nil
	}
	return false, nil
}

// heldBlocked refuses a spell attack that may be asked about while a question of the caster waits, before a window can hold it: the
// replay would be refused by the open question and the cast dropped when the windows were answered, as a weapon attack is refused
// at once (attackFlow.holdForWindow).
func (f *castFlow) heldBlocked(ctx context.Context) error {
	if !spellMayAsk(f.caster, f.m, f.sp, f.targs) {
		return nil
	}
	return f.s.heldBlocked(ctx, combatGate(f.c), rollSpec{
		Kind: heldSpellAttack, Key: f.call.key, Window: f.c.replay != nil, Lucky: f.out.modes.traits.Lucky,
		Roller: heldRoller{CampaignID: f.m.CampaignID, CharacterID: f.caster.CharacterID, UserID: f.m.UserID},
	})
}

// holdForDie asks the player of a spell attack against one target, when the character holds a Bardic
// Inspiration die or is a halfling: the d20 is rolled now (and kept, for the die, or for the Lucky question
// of a 1), before anything is spent, and the player decides before the result is told (inspiration_held.go).
// The answer runs the cast again with the d20 already rolled. A cast that waited for a reaction window is asked when the
// window's replay reaches this point, and its question is the window's own (inspiration_held.go).
func (f *castFlow) holdForDie(ctx context.Context) error {
	if f.c.replay != nil && f.c.replay.countered {
		return nil // a countered cast rolls nothing: it is written as countered (settleSpent), and an answer would cast it again
	}
	var err error
	f.out.asked, err = f.s.holdSpellAttack(ctx, f.c, f.m, f.req, f.call.key, f.caster, rayCombatants(f.sp, f.targets, f.targs), f.sp, f.rayInput(0), f.out.modes, f.strokeArmor(ctx))
	return err
}

// spend is the cast spending the slot and the economy at once (MR-014).
func (f *castFlow) spend(ctx context.Context) error {
	run, err := breakRun(ctx, f.c, f.caster)
	if err != nil {
		return err
	}
	f.out.made = actionEvent{
		RunBefore: run, Round: f.c.enc.Round, Actor: f.caster.ID, Key: f.call.spellKey, CastID: f.castID(), Slot: f.slot, Weapon: f.sp.WeaponName, CastLevel: clamp32(link.GrantCastLevel(f.slot == nil, f.slotLevel, int(f.cast.level)), 0, 9),
		ActionBefore: f.caster.ActionUsed, BonusBefore: f.caster.BonusActionUsed, ReactionBefore: f.caster.ReactionUsed, DashedBefore: f.caster.Dashed,
		SpellCastBefore: f.caster.SpellCast, BonusSpellBefore: f.caster.BonusSpellCast,
	}
	if f.out.made.CutGroup, err = f.s.cutGroupOfAnswer(ctx, f.c); err != nil {
		return err
	}
	for _, phase := range []func(context.Context) error{f.spendCastSlot, f.spendGrantUse, f.spendPoints, f.spendTableOptions, f.spendEconomy, f.noteSpellCast, f.endOnCast} {
		if err := phase(ctx); err != nil {
			return err
		}
	}
	return nil
}

// spendCastSlot spends the slot of the caster.
func (f *castFlow) spendCastSlot(ctx context.Context) error {
	if f.slot == nil || f.readied != nil { // a readied spell's slot was spent at Ready
		return nil
	}
	// A player's slot is spent from its vitals, an NPC's is counted on the combatant (one rule for both).
	slotVitals, err := f.s.spendSlotOf(ctx, f.c, f.caster, *f.slot)
	if err != nil {
		return err
	}
	if slotVitals != nil {
		f.out.vitals = append(f.out.vitals, slotVitals)
	}
	f.out.made.SlotCounted = f.caster.Kind != kindPlayer
	return nil
}

// spendGrantUse spends the use a spell cast through a limited grant costs: one of the grant's
// resource, kept in the event for the undo. A cast with a slot and an at-will grant spend none. An NPC's use is
// counted on the combatant.
func (f *castFlow) spendGrantUse(ctx context.Context) error {
	g := f.cast.grant
	if g == nil || f.slot != nil || g.GetAtWill() {
		return nil
	}
	v, err := f.s.spendResourcesOf(ctx, f.c, f.caster, g.GetResource(), max(g.GetUsesCost(), 1))
	if err != nil {
		return err
	}
	if v != nil {
		f.out.vitals = append(f.out.vitals, v)
	}
	f.out.made.GrantUse, f.out.made.GrantCost = g.GetResource(), grantCostOf(g.GetUsesCost())
	return nil
}

// spendPoints spends the sorcery points the Metamagic costs, with the slot.
func (f *castFlow) spendPoints(ctx context.Context) error {
	if f.meta == nil {
		return nil
	}
	cost := clamp32(f.meta.cost, 0, math.MaxInt32)
	pointsVitals, err := f.s.spendResource(ctx, f.c, f.caster.CharacterID, rules.SorceryPointsKey, cost)
	if err != nil {
		return err
	}
	f.out.vitals = append(f.out.vitals, pointsVitals)
	f.out.made.Res = &resourceEvent{Kind: resMetamagic, Spent: cost, Keys: f.meta.keys}
	return nil
}

// spendEconomy spends the bonus action of a bonus action spell, the action of the others.
func (f *castFlow) spendEconomy(ctx context.Context) error {
	after := f.caster
	switch {
	case f.readied != nil: // the release of a readied spell is the reaction (SRD 5.1, "Ready")
		after.ReactionUsed = true
	case f.sp.Economy == rules.EconomyBonusAction:
		after.BonusActionUsed = true
	default:
		after.ActionUsed = true
	}
	if err := f.c.q.SetCombatantEconomy(ctx, playdb.SetCombatantEconomyParams{
		ID: f.caster.ID, ActionUsed: after.ActionUsed, BonusActionUsed: after.BonusActionUsed, ReactionUsed: after.ReactionUsed, Dashed: after.Dashed,
	}); err != nil {
		return fmt.Errorf("spend the economy: %w", err)
	}
	return nil
}

// noteSpellCast notes the kind of spell it was, for the bonus action spell limit: a cantrip of 1 action leaves
// the turn's spells as they were.
func (f *castFlow) noteSpellCast(ctx context.Context) error {
	sp, caster := f.sp, f.caster
	if sp.FeatureSummon || combat.IsFreeCantrip(sp.Economy, sp.Level) || f.readied != nil { // a readied spell was noted at Ready
		return nil
	}
	spellCast, bonusSpellCast := caster.SpellCast || sp.Economy != rules.EconomyBonusAction, caster.BonusSpellCast || sp.Economy == rules.EconomyBonusAction
	if err := f.c.q.SetCombatantSpellsCast(ctx, playdb.SetCombatantSpellsCastParams{ID: caster.ID, SpellCast: spellCast, BonusSpellCast: bonusSpellCast}); err != nil {
		return fmt.Errorf("note the spell cast: %w", err)
	}
	return nil
}

// settleSpent ends a cast that a Counterspell countered, or that failed: the slot and the action are spent, as
// casting it expended them, and nothing else happens (SRD, Counterspell).
func (f *castFlow) settleSpent(ctx context.Context) (any, error) {
	made := &f.out.made
	made.Secret = f.caster.Hidden
	if f.c.replay != nil && f.c.replay.countered {
		made.Reaction = &reactionEvent{Kind: string(reaction.CounterspellKind), Countered: true, Spell: f.call.spellKey, Level: int32(f.slotLevel)} //nolint:gosec // a slot level, 0 to 9
	} else {
		made.Miss = f.Miss
		if err := f.giveAway(ctx); err != nil {
			return nil, err
		}
	}
	// A readied spell that ends here is spent: its slot is gone and its row fired.
	if err := f.spendReadied(ctx); err != nil {
		return nil, err
	}
	if err := touch(ctx, f.c); err != nil {
		return nil, err
	}
	f.c.characterID = &f.caster.CharacterID
	return *made, nil
}

// giveAway ends the caster's hiding for a spell with a verbal component, by its noise (combat_hide.go).
func (f *castFlow) giveAway(ctx context.Context) (err error) {
	if f.sp.Verbal {
		f.out.made.HidBefore, err = f.s.endHiding(ctx, f.c, f.caster)
	}
	return err
}

// concentrate makes the spell the caster's concentration, if it asks for one. A new concentration spell ends
// the old one, and the creatures that lasted only while it did (MR-037, RN-22).
func (f *castFlow) concentrate(ctx context.Context) error {
	if !f.sp.Concentration {
		return nil
	}
	return f.concentrateOn(ctx, f.call.spellKey)
}

// concentrateOn makes key the caster's concentration, ending the one it had. The release of a readied spell ends
// nothing: the concentration it held was the spell's own.
func (f *castFlow) concentrateOn(ctx context.Context, key string) error {
	made := &f.out.made
	made.Concentrate, made.ConcBefore = true, conv.OrZero(f.caster.ConcentrationSpell)
	made.ConcEnded = made.ConcBefore
	if f.readied != nil {
		made.ConcEnded = ""
	}
	var err error
	if made.Dismissed, err = f.s.endSummons(ctx, f.c, f.caster); err != nil {
		return err
	}
	if err := f.s.endZonesOf(ctx, f.c, f.caster, zoneEndReplaced); err != nil { // the areas it kept on the map: the line says why
		return err
	}
	if err := f.s.endConcentrationEffects(ctx, f.c, f.caster, endConcentration); err != nil { // its effects end with it (RN-22)
		return err
	}
	if err := f.c.q.SetCombatantConcentration(ctx, playdb.SetCombatantConcentrationParams{ID: f.caster.ID, ConcentrationSpell: &key}); err != nil {
		return fmt.Errorf("set the concentration: %w", err)
	}
	return nil
}

// markHunters moves the Hunter's Mark: the old concentration's mark goes, and a new Hunter's Mark marks its
// target.
func (f *castFlow) markHunters(ctx context.Context) error {
	if !f.sp.Concentration {
		return nil
	}
	made := &f.out.made
	if made.ConcBefore == huntersMark {
		if err := f.s.clearHuntersMark(ctx, f.c, f.caster, made); err != nil {
			return err
		}
	}
	if f.call.spellKey == huntersMark && len(f.targs) == 1 {
		return f.s.markHuntersMark(ctx, f.c, f.caster, f.targs[0], made)
	}
	return nil
}

// bringSummons brings the creatures a summoning spell made into the combat.
func (f *castFlow) bringSummons(ctx context.Context) error {
	if f.summon == nil {
		return nil
	}
	return f.s.joinSummon(ctx, f.c, f.caster, f.call.spellKey, f.summon, &f.out.made)
}

// affect is what the cast does to each target.
func (f *castFlow) affect(ctx context.Context) error {
	f.c.castID = f.out.made.CastID
	f.c.hits.terms = hitTerms{SlotAbove: clamp32(f.slotLevel-f.sp.Level, 0, 9), CasterDC: clamp32(f.sp.CasterDC, 0, 40)}
	defer func() { f.c.hits.terms = hitTerms{} }()
	f.hidden = f.caster.Hidden
	f.out.made.revealChoice = f.req.RevealHidden                // an area's catch reads it (zones_save.go)
	if err := f.refreshedConditions(ctx, f.targs); err != nil { // the caster's own copy stays as read: its attack rolls with it
		return err
	}
	if f.sp.HP != nil {
		return f.affectHitPoints(ctx)
	}
	if def, ok := zonedef.OfSpell(f.sp); ok && f.sp.ZoneLaid { // the area stays on the map (zones_cast.go)
		return f.affectZone(ctx, def)
	}
	for k, i := range raysAt(f.sp, f.targets) { // a ray of Scorching Ray is an attack of its own
		if err := f.hitTarget(ctx, i, f.targs[i], f.rayInput(k)); err != nil {
			return err
		}
	}
	if err := f.offerResistance(ctx); err != nil { // a target with Legendary Resistance and a use left: the master decides first
		return err
	}
	if err := f.pushFailedSaves(ctx); err != nil { // the forced move of a failed save (combat_forced.go)
		return err
	}
	// What a spell that lasts leaves on the targets it took hold of (RN-22).
	if err := f.s.applyLastingSpell(ctx, f.c, f.cs, f.sp, f.slotLevel, f.caster, f.landedTargets(), f.abilityKey, &f.out.made); err != nil {
		return err
	}
	return f.openQuiet(ctx)
}

// affectHitPoints is a hit point spell (a pool of dice that sleeps, or hit points that change).
func (f *castFlow) affectHitPoints(ctx context.Context) error {
	hits, changed, err := f.s.castHPSpell(ctx, f.c, f.sp, f.targs, f.call.in, &f.out.made)
	if err != nil {
		return err
	}
	f.out.made.Hits = hits
	f.out.vitals = append(f.out.vitals, changed...)
	if f.sp.HP.Kind == rules.SpellKindHPPool {
		if err := f.putPoolEffects(ctx); err != nil {
			return err
		}
	}
	for _, t := range f.targs {
		f.hidden = f.hidden || t.Hidden
	}
	return nil
}

// rayInput is how the d20 of the k-th ray comes: the cast's own, or, with ray_rolls, the physical d20s typed for that ray.
func (f *castFlow) rayInput(k int) rollInput {
	in := f.call.in
	in.dup, in.dupPin = int(f.req.GetDuplicateD20Face()), mirror.Pinned(f.req.GetDuplicatePin(), k)
	in.dupPinReaders = mirror.PinnedReaders(f.req.GetDuplicatePin(), k)
	if k < len(in.rays) {
		in.typed, in.typedFaces, in.ray = 0, in.rays[k], k+1
		in.dup = int(f.req.GetRayRolls()[k].GetDuplicateD20Face())
	}
	return in
}

// checkDuplicates refuses a bad duplicates' d20, and a typed spell attack that brings none for a ray that would meet them.
func (f *castFlow) checkDuplicates(ctx context.Context) error {
	faces := []int32{f.req.GetDuplicateD20Face()}
	for _, r := range f.req.GetRayRolls() {
		faces = append(faces, r.GetDuplicateD20Face())
	}
	if err := mirror.CheckTyped(f.call.in.inApp, faces...); err != nil {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	if f.sp.AttackType == "" {
		return nil
	}
	for k, i := range raysAt(f.sp, f.targets) {
		if err := f.s.needDuplicatesFace(ctx, f.c, f.v, f.caster, f.targs[i], f.out.modes.senses, f.rayInput(k)); err != nil {
			return err
		}
	}
	return nil
}

// hitTarget is the spell on one target: its cover, and the attack or the save it asks. in is how its d20 comes.
func (f *castFlow) hitTarget(ctx context.Context, i int, t playdb.Combatant, in rollInput) error {
	hit := castHit{Target: t.ID, Darts: shownDarts(f.sp, f.targets[i]), waits: f.quiet[t.ID]}
	var cp coverPair
	if f.placedArea {
		cp = f.plan.targets[i].cp // measured from the point of origin
	} else {
		var err error
		if cp, err = f.c.coverOf(ctx, f.v, f.terrain, f.known, f.caster, t, f.cs); err != nil {
			return err
		}
	}
	if err := f.s.resolveOnTarget(ctx, f.c, f.m, f.sp, f.caster, t, f.slotLevel, in, cp, &hit, f.out.modes, &f.out.made); err != nil {
		return err
	}
	if hit.waits && hit.Save != nil && !hit.Save.Saved { // nothing of it lands now, and the cast reads as one that did not reach it
		hit.HiddenAtCast = f.placedArea && t.Hidden
		f.quietHits = append(f.quietHits, hit)
		return nil
	}
	hit.waits = false // from here it means a failed save that waits: what passed lands whole at the cast, the reveal too
	f.out.made.Hits = append(f.out.made.Hits, hit)
	f.hidden = f.hidden || t.Hidden
	return nil
}

// seal writes the last marks of the event: the cover seen, the die used, who it is secret from, the area, the
// hidden creatures it hit and the caster who gave its place away by its noise.
func (f *castFlow) seal(ctx context.Context) error {
	made := &f.out.made
	packCoverSeen(made)
	made.Die = f.out.modes.dieUsed()
	made.D20Reroll = rerollUse(f.out.modes.luckyUsed())
	made.Stroke = f.out.modes.strokeUsed() // the miss the caster turned into a hit: the undo gives the use back
	made.Secret = f.hidden
	made.SteedNote = f.steedNote
	if f.placedArea {
		if err := f.sealPlaced(ctx); err != nil {
			return err
		}
	}
	if err := f.giveAway(ctx); err != nil {
		return err
	}
	if err := touch(ctx, f.c); err != nil {
		return err
	}
	f.c.characterID = &f.caster.CharacterID
	return nil
}

// sealPlaced marks the event of a cast with a placed area: where it landed, and what the hidden creatures it
// hit are told. The line is the players', without the hidden creatures the area hit; only a hidden caster
// makes it the master's alone.
func (f *castFlow) sealPlaced(ctx context.Context) error {
	made := &f.out.made
	made.Secret, made.Placed = f.caster.Hidden, true
	if choice := f.req.GetOrigin(); choice != nil {
		made.AreaCol, made.AreaRow = choice.GetCol(), choice.GetRow()
	}
	if dir := f.req.GetDirection(); dir != nil {
		made.Dx, made.Dy = dir.GetDx(), dir.GetDy()
	}
	made.Wall = f.wall
	return f.s.settleHidden(ctx, f.c, f.m, f.v, f.plan, f.call.spellKey, f.req.RevealHidden, f.quietHidden(), made)
}

// castResponse answers the cast from what the transaction left: the question a spell attack waits on, the
// combat held by a reaction window, or the cast itself.
func (s *Service) castResponse(ctx context.Context, m authz.Membership, res combatResult, out *castOut) (*connect.Response[playv1.CastSpellResponse], error) {
	if out.asked != nil { // nothing was spent or written: the question is the whole answer
		enc, err := s.finish(ctx, m, res, nil)
		if err != nil {
			return nil, err
		}
		return connect.NewResponse(&playv1.CastSpellResponse{Encounter: enc, InspirationOffer: out.asked.Offer, LuckyOffer: out.asked.Lucky, HeldRollOffer: out.asked.Held}), nil
	}
	var err error
	if out.v, err = s.viewerAfter(ctx, m, res, out.v); err != nil { // a replay never ran the closure: the fog filter still holds
		return nil, s.dbError(ctx, "work out what the player sees", err)
	}
	ev, err := resultEvent(res, out.made)
	if err != nil {
		return nil, s.dbError(ctx, "read the spell", err)
	}
	enc, err := s.finish(ctx, m, res, s.castPublisher(m, ev, out))
	if err != nil {
		return nil, err
	}
	if ev.Reaction != nil && ev.Reaction.Hold { // a reaction window holds the cast: nothing of it happened yet
		return connect.NewResponse(&playv1.CastSpellResponse{Encounter: enc}), nil
	}
	return s.castReply(ctx, res, ev, out, enc)
}

// castPublisher tells the streams what the cast changed: the combat and its log, the vitals it moved, the
// hidden hit question and the turn a revealed creature joined.
func (s *Service) castPublisher(m authz.Membership, ev actionEvent, out *castOut) func(ctx context.Context, d *encounterData) {
	return func(ctx context.Context, d *encounterData) {
		s.publishTeleport(ctx, m.CampaignID, d, ev)
		s.publishEncounterChanged(ctx, m.CampaignID, d.enc)
		s.publishLogChanged(ctx, m.CampaignID, d.enc.ID, !ev.Secret)
		s.publishPushed(ctx, m.CampaignID, d, pushesOf(ev.Hits))
		out.hook.after(ctx, m.CampaignID, d.enc) // the trap a teleport landed on
		for _, vit := range out.vitals {
			s.publishVitals(ctx, m.CampaignID, vit)
		}
		if ev.PendingReveal != "" { // the master alone is told a question waits
			s.publishHiddenHitPending(m.CampaignID, d.enc.ID, ev.PendingReveal)
		}
		if anyInTurn(d, ev.revealedIDs()) { // a creature of the turn that appeared changes the players' copy of it
			s.publishTurnChanged(ctx, m.CampaignID, d)
		}
	}
}

// castReply is the answer of a cast that happened: the cast as the viewer reads it, the creatures it made and
// the area it landed on.
func (s *Service) castReply(ctx context.Context, res combatResult, ev actionEvent, out *castOut, enc *playv1.Encounter) (*connect.Response[playv1.CastSpellResponse], error) {
	spell, err := s.castProto(ctx, res, ev, out.v)
	if err != nil {
		return nil, err
	}
	out.modes.attach(spell)
	resp := &playv1.CastSpellResponse{Encounter: enc, Cast: spell, SummonedCombatantIds: s.combatantsOfCreatures(ctx, res, ev.Created)}
	if resp.Area, err = s.areaProto(ctx, res, ev, out.v); err != nil {
		return nil, err
	}
	if out.v.master { // what the hidden creatures the cast hit are is the master's alone (RN-10)
		for _, h := range ev.Hits {
			if h.HiddenAtCast {
				resp.HiddenHits = append(resp.HiddenHits, h.Target)
			}
		}
		resp.PendingRevealId = ev.PendingReveal
	}
	return connect.NewResponse(resp), nil
}
