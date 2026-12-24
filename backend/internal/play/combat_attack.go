package play

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpcerr"
	"github.com/PuraFome/meuRPG/backend/internal/platform/tablerules"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/command"
	"github.com/PuraFome/meuRPG/backend/internal/play/critdice"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollbonus"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// The attack roll (RollAttack), in phases. rollAttack reads the request, runs the transaction as a
// sequence of phases of an attackFlow, each one of the checks or the writes the attack makes, in
// that order, and answers from what the transaction left in an attackOut. The phases keep the order of the
// reads, the dice and the writes, because the scripted dice of the tests and the golden of
// combat_roll_attack_golden_test.go depend on it.

// attackCall is what RollAttack reads from its request, checked.
type attackCall struct {
	key, encounterID, attackerID, targetID string
	// attackKey is the attack the request names; a throw back replaces it with the caught missile.
	attackKey string
	in        rollInput
	// offerID is the opportunity offer the attack answers, catchID the window of a Deflect Missiles throw
	// back (PM-04).
	offerID, catchID string
	// asReaction says the attack is a reaction: an opportunity attack or a throw back (MR-034).
	asReaction bool
	// forfeit says it is the familiar's attack that its warlock gives up one for, set by checkTiming.
	forfeit bool
	// useExtra says it uses the extra action Haste gives (SRD 5.1, Haste).
	useExtra bool
	// legendary is the key of the legendary option the attack is made as (the master's, off the creature's
	// own turn); it spends the option's cost instead of the action.
	legendary string
}

// opportunity says the attack is an opportunity attack: a reaction that is neither a throw back nor a familiar's.
func (call attackCall) opportunity() bool {
	return call.asReaction && call.catchID == "" && !call.forfeit
}

// readAttackCall reads the request, in the order the answers are given: the ids, the roll, the offer.
func readAttackCall(req *playv1.RollAttackRequest) (attackCall, error) {
	call, err := readAttackIDs(req)
	if err != nil {
		return call, err
	}
	if call.in, err = readAttackRoll(req); err != nil {
		return call, err
	}
	if raw := req.GetOpportunityOfferId(); raw != "" {
		if call.offerID, err = parseOfferID(raw); err != nil {
			return call, err
		}
		req.OpportunityOfferId = call.offerID // the held request keeps the one spelling the offer is compared by
	}
	call.catchID = req.GetCatchWindowId()
	call.asReaction = req.GetAsReaction() || call.offerID != "" || call.catchID != ""
	call.useExtra = req.GetUseExtraAction() && !call.asReaction
	if call.legendary = req.GetLegendaryOption(); call.legendary != "" && (call.asReaction || req.GetUseExtraAction()) {
		return call, connect.NewError(connect.CodeInvalidArgument, errors.New("a legendary attack is neither a reaction nor the extra action"))
	}
	return call, nil
}

// readAttackIDs reads the key, the combat, the two combatants and the attack the request names.
func readAttackIDs(req *playv1.RollAttackRequest) (attackCall, error) {
	var call attackCall
	var err error
	if call.key, call.encounterID, err = parseCall(req.GetIdempotencyKey(), req.GetEncounterId()); err != nil {
		return call, err
	}
	if call.attackerID, err = parseCombatID(req.GetAttackerId(), "combatant"); err != nil {
		return call, err
	}
	if call.targetID, err = parseCombatID(req.GetTargetId(), "combatant"); err != nil {
		return call, err
	}
	call.attackKey = req.GetAttackKey()
	if call.attackKey == "" || len(call.attackKey) > maxAttackKeyLength {
		return call, connect.NewError(connect.CodeInvalidArgument, errors.New("attack_key must name one of the attacker's attacks"))
	}
	return call, nil
}

// readAttackRoll reads how the d20 comes: rolled in the app, one typed face, or the typed faces of a pair.
func readAttackRoll(req *playv1.RollAttackRequest) (rollInput, error) {
	var in rollInput
	switch roll := req.GetRoll().(type) {
	case *playv1.RollAttackRequest_RollInApp:
		if !roll.RollInApp {
			return in, connect.NewError(connect.CodeInvalidArgument, errors.New("roll_in_app must be true"))
		}
		in.inApp = true
	case *playv1.RollAttackRequest_D20Face:
		if len(req.GetD20Faces()) > 0 {
			return in, connect.NewError(connect.CodeInvalidArgument, errors.New("set d20_face or d20_faces, not both"))
		}
		in.typed = int(roll.D20Face)
		if in.typed < 1 || in.typed > 20 {
			return in, connect.NewError(connect.CodeInvalidArgument, errors.New("d20_face must be 1 to 20"))
		}
	default:
		var err error
		if in.typedFaces, err = invalidArgument(apiwords.TypedD20Faces(req.GetD20Faces())); err != nil {
			return in, err
		}
	}
	in.dup, in.dupPin = int(req.GetDuplicateD20Face()), mirror.Pinned(req.GetDuplicatePin(), 0)
	in.dupPinReaders = mirror.PinnedReaders(req.GetDuplicatePin(), 0)
	if err := mirror.CheckTyped(in.inApp, req.GetDuplicateD20Face()); err != nil {
		return in, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return in, nil
}

// attackOut is what the transaction of an attack leaves for its answer.
type attackOut struct {
	made actionEvent
	// shown are the circumstances of the mode, as the caller may read them; reason is why the mode is not
	// the suggestion (the caller's own text, or the master's).
	shown  []*playv1.AdvantageSource
	reason string
	// held is the question a roll that waits for the player's answer asks: Lucky, or a Bardic Inspiration die.
	held *heldOffer
	v    combatViewer
}

// RollAttack implements playv1connect.CombatServiceHandler.
func (s *Service) RollAttack(
	ctx context.Context,
	req *connect.Request[playv1.RollAttackRequest],
) (*connect.Response[playv1.RollAttackResponse], error) {
	req.Msg.PowerAttackPin, req.Msg.DuplicatePin = nil, nil // only the server pins (rerunAttack, a replay), never the caller
	if err := refuseConfirmed(ctx, req.Msg); err != nil {
		return nil, err
	}
	return s.rollAttackAgain(ctx, req)
}

// rollAttackAgain is RollAttack for a request the server keeps: a held roll's answer reruns it with its pinned trade.
func (s *Service) rollAttackAgain(ctx context.Context, req *connect.Request[playv1.RollAttackRequest]) (*connect.Response[playv1.RollAttackResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	return s.rollAttack(ctx, m, req)
}

// rollAttack is RollAttack for a member already authorized: the replay of a held action calls it
// with the member who made the request (combat_reaction_hold.go).
func (s *Service) rollAttack(ctx context.Context, m authz.Membership, req *connect.Request[playv1.RollAttackRequest]) (*connect.Response[playv1.RollAttackResponse], error) {
	call, err := readAttackCall(req.Msg)
	if err != nil {
		return nil, err
	}
	out := &attackOut{v: viewerOf(m)}
	res, err := s.write(ctx, combatWrite{m: m, key: call.key, hash: idem.Hash(req.Msg), kind: eventAttackRolled, encounterID: call.encounterID, sameHeld: retryOfHeld(req.Msg)}, func(c *combatTx) (any, error) {
		return newAttackFlow(s, c, m, req.Msg, call, out).run(ctx)
	})
	if err != nil {
		return nil, s.dbError(ctx, "roll an attack", err)
	}
	return s.attackResponse(ctx, m, req.Msg, res, out)
}

// attackFlow is one run of the attack's transaction: what each phase reads, and the next one uses.
type attackFlow struct {
	s    *Service
	c    *combatTx
	m    authz.Membership
	req  *playv1.RollAttackRequest
	call attackCall
	out  *attackOut

	v                combatViewer
	sees             combatViewer // who picks the target: the attacker's player when the master acts for it
	cs               []playdb.Combatant
	attacker, target playdb.Combatant
	warlock          *playdb.Combatant // who gives up an attack to the familiar that attacks, nil otherwise
	order            order             // what the attack does to the order of a commanded creature
	offer            playdb.OpportunityOffer
	sheet            link.Sheet
	caught           playdb.ReactionWindow
	attack           link.Attack
	attackKey        string
	// legendary is the option of a legendary attack, as checkLegendary found it.
	legendary rules.LegendaryOption
	// plan is the action of the attacker's stat block that the attack is, when it has one.
	plan rules.ActionPlan
	// chosen are the damage figures the attacker has after this attack, figure the kind of the one it rolls ("" for
	// the first; combat_attack_figure.go).
	chosen    []string
	figure    string
	bonusKind combat.BonusKind
	// coverTarget is the target on the square the mode and the cover are read at: where an opportunity
	// attack's mover left the reach.
	coverTarget playdb.Combatant
	cp          coverPair
	spec        rollSpec
	modeIn      attackModeInputs
	names       func(string) string
	truth       modeResult
	// favor is what the Inspiration did to the roll (favor_spend.go): its source is in truth, and the event says so.
	favor     favorUse
	rolled    attackRolled
	bonusFace int
	targetAC  int
	acSum     int // targetAC without the floor, for what adds to the armor class after the roll
	acRead    bool
	result    combat.AttackResult
	// parried is the Parry the server used to turn the hit into a miss (autoParry).
	parried *parryUsed
	extra   []effectDie
	// maneuver is the table die the request names (checked in prepare); maneuverSpent are the resources its roll spent and the power attack's resource.
	maneuver      *link.Maneuver
	maneuverSpent []string
	// readied is the readied attack the catch window fires (ready_answer.go), nil for any other attack.
	readied *readiedUse
	// power is the power attack trade the request names (checked in prepare); its penalty is off the roll's bonus.
	power *link.PowerAttack
	// dup is what the attack meets of the target's Mirror Image (nil for none), and dupReads says the caller reads it.
	dup      *mirror.Roll
	dupReads bool
	// powerHidden says the master had hidden the trade's feature from the players (readPowerHidden).
	powerHidden bool
	// ammoSpent is the kind of ammunition the shot took and ammoLine the id of its line (spendAmmunition), "" for an attack that took none.
	ammoSpent, ammoLine string
}

func newAttackFlow(s *Service, c *combatTx, m authz.Membership, req *playv1.RollAttackRequest, call attackCall, out *attackOut) *attackFlow {
	return &attackFlow{s: s, c: c, m: m, req: req, call: call, out: out, attackKey: call.attackKey}
}

// run is the transaction: the checks, the d20, what it did and what it spent. It answers the event the
// write stores, or nil when the roll waits for the player's answer.
func (f *attackFlow) run(ctx context.Context) (any, error) {
	f.out.held = nil
	if err := f.prepare(ctx); err != nil {
		return nil, err
	}
	if err := f.checkHeld(ctx); err != nil {
		return nil, err
	}
	if err := f.c.settleRules(ctx, f.attacker.ID, f.req.GetConfirmedRules()); err != nil {
		return nil, err
	}
	if held, err := f.holdForWindow(ctx); err != nil {
		return nil, err
	} else if held {
		return f.out.made, nil // a reaction window holds the roll: nothing is rolled yet
	}
	if err := f.rollD20(ctx); err != nil {
		return nil, err
	}
	if f.rolled.Held != nil {
		f.out.held = f.rolled.Held // nothing is resolved, spent or written until the answer
		return nil, nil
	}
	if err := f.writeAttack(ctx); err != nil {
		return nil, err
	}
	return f.out.made, nil
}

// prepare is the part of the attack that checks and reads: who and what, the turn, the attack, the economy
// and the cover. Nothing is written.
func (f *attackFlow) prepare(ctx context.Context) error {
	for _, phase := range []func(context.Context) error{f.findAttacker, f.findTarget, f.checkOffer, f.checkTiming} {
		if err := phase(ctx); err != nil {
			return err
		}
	}
	// What the request chose of the attacker's sheet: on an offer or a readied attack, one that does not pass would leave the
	// question waiting for an answer nobody can give.
	for _, phase := range []func(context.Context) error{f.pickAttack, f.checkLegendary, f.checkLimit, f.checkFigure, f.checkAttack, f.checkManeuver, f.checkPowerAttack} {
		if err := phase(ctx); err != nil {
			return f.onOffer(err)
		}
	}
	// What is found on the map and in the economy: the master can still answer an offer's question (cover does not refuse him),
	// so only a readied attack's refusal is final.
	for _, phase := range []func(context.Context) error{f.checkEconomy, f.checkGrip, f.readCover, f.checkAmmunition} {
		if err := phase(ctx); err != nil {
			return rpcerr.FinalIf(f.readied != nil, err)
		}
	}
	f.applyFigure() // after the cover: the square the target is read at
	return f.s.needDuplicatesFace(ctx, f.c, f.v, f.attacker, f.coverTarget, f.sheet.Senses, f.call.in)
}

// onOffer marks a refusal of an attack on an opportunity offer, or of a readied attack, as one no later try can pass, so that
// the question of the held attack ends with it (rpcerr.Final), also when the fact may change back (a dismounted rider may ride
// again): a new try rolls a new d20. A readied attack is known as one from pickAttack on: what findTarget and checkTiming
// refuse before it ends by pruneQuestions. A common attack keeps its refusal and its question: the end of the turn closes it.
func (f *attackFlow) onOffer(err error) error {
	return rpcerr.FinalIf(f.call.offerID != "" || f.readied != nil, err)
}

// writeAttack is what the settled d20 does: the event, the economy, the damage it opens and the offer it answers.
func (f *attackFlow) writeAttack(ctx context.Context) error {
	// spendPowerAttack stays after resolve: rollExtraDice (in resolve) assigns maneuverSpent, and the power attack's
	// resource is appended to what it left.
	for _, phase := range []func(context.Context) error{
		f.resolve, f.spendAmmunition, f.spendPowerAttack, f.readPowerHidden, f.autoParry, f.record, f.keepFigure, f.spendEconomy, f.spendLimit, f.closeThrow, f.openHitDamage, f.answerOffer, f.settle,
	} {
		if err := phase(ctx); err != nil {
			return err
		}
	}
	return nil
}

// findAttacker reads the combat's combatants as the caller sees them (the fog: an NPC the player does not see
// is not found) and the attacker, who the caller must be able to act for.
func (f *attackFlow) findAttacker(ctx context.Context) error {
	cs, err := listCombatants(ctx, f.c)
	if err != nil {
		return err
	}
	f.cs = cs
	f.v = f.c.viewer(f.m, cs)
	if a, ok := heldReplyOf(ctx); ok && a.maker != nil {
		f.v.makerIsMaster = new(viewerOf(*a.maker).mayGoPast())
	}
	f.out.v = f.v
	if f.attacker, err = findCombatant(cs, f.call.attackerID, f.v); err != nil {
		return err
	}
	f.sees = f.c.actorSight(f.v, cs, f.attacker)
	return f.v.mayAct(f.attacker)
}

// findTarget reads the target. A weapon attack cannot be aimed at its attacker (pickAttack refuses it once the attack
// is known); a spell attack may be (SRD 5.1, Targeting Yourself): a cantrip's line or a creature's Spell Attack action,
// as the turn options list it (listAttackTargets).
func (f *attackFlow) findTarget(ctx context.Context) error {
	target, err := findCombatant(f.cs, f.call.targetID, f.sees)
	if err != nil && f.call.offerID != "" && connect.CodeOf(err) == connect.CodeNotFound {
		if moved, ok := f.movedTarget(ctx); ok {
			target, err = moved, nil
		}
	}
	if err != nil {
		if !slices.ContainsFunc(f.cs, func(x playdb.Combatant) bool { return x.ID == f.call.targetID }) {
			err = f.onOffer(err) // left the combat, not only out of sight
		}
		return err
	}
	f.target = target
	return nil
}

// movedTarget is the mover an opportunity attack is made at, on the square it left: a mover the player saw
// leave is theirs to hit even if it is out of their sight now (an NPC that retreated into the dark).
func (f *attackFlow) movedTarget(ctx context.Context) (playdb.Combatant, bool) {
	o, err := pendingOffer(ctx, f.c, f.call.offerID)
	if err != nil || o.ReactorID != f.attacker.ID || !offerTargets(f.cs, o, f.call.targetID) {
		return playdb.Combatant{}, false
	}
	i := slices.IndexFunc(f.cs, func(x playdb.Combatant) bool { return x.ID == f.call.targetID })
	if i < 0 {
		return playdb.Combatant{}, false
	}
	ground, err := f.s.terrainOf(ctx, f.c.tx, f.m.CampaignID, f.c.enc)
	if err != nil || !f.v.seesAtOffer(ground, f.cs[i], o) {
		return playdb.Combatant{}, false
	}
	return f.cs[i], true
}

// checkOffer reads the opportunity offer an attack answers: the offer is the reactor's, on the mover, and
// still waits. Gone or answered is aborted (the screen reads the combat again); the wrong person was told
// apart before (mayAct).
func (f *attackFlow) checkOffer(ctx context.Context) error {
	if f.call.offerID == "" {
		return nil
	}
	offer, err := pendingOffer(ctx, f.c, f.call.offerID)
	if err != nil {
		return err
	}
	f.offer = offer
	if offer.ReactorID != f.attacker.ID || !offerTargets(f.cs, offer, f.target.ID) {
		return f.onOffer(connect.NewError(connect.CodeInvalidArgument, errors.New("an opportunity attack is made by the offer's reactor on its mover or the mover's rider")))
	}
	// The master's side is warned by the economy (checkEconomy), unless the offer was confirmed for it.
	if f.attacker.ReactionUsed && !f.v.mayGoPast() {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED, "the reaction is used")
	}
	rules, err := offerRules(ctx, f.c, offer.ID)
	if err != nil {
		return err
	}
	f.c.warn.Inherit(f.attacker.ID, rules...)
	// One offer is one attack. The answer to the question of the held one is that attack, as its retry and its replay are (they
	// carry its key).
	if _, answering := heldReplyOf(ctx); answering {
		return nil
	}
	return mustOfferNotBeHeld(ctx, f.c.q, f.c.enc.ID, f.req.GetIdempotencyKey(), offer.ID)
}

// checkTiming checks it is the moment of the attack (the action's turn, or a reaction's), that the target
// stands, the way the caller rolls (RN-18) and that the attacker may attack.
func (f *attackFlow) checkTiming(ctx context.Context) error {
	var err error
	switch {
	case f.call.legendary != "": // its moment is the legendary rule's, checked with the attack once it is picked (checkLegendary)
	case isChainFamiliar(f.attacker) && f.call.asReaction && f.call.offerID == "" && f.call.catchID == "":
		err = f.takeMoment(ctx, true)
	case f.call.asReaction:
		err = f.s.mustReactNow(ctx, f.c, f.attacker, f.call.offerID != "" || f.call.catchID != "")
	case f.attacker.ActsOnOwnerBonus && f.call.useExtra:
		err = unavailable("a creature its owner commands takes no extra action")
	default:
		err = f.takeMoment(ctx, false)
	}
	if err != nil {
		return err
	}
	if f.target.Defeated {
		return f.onOffer(errTargetDefeated())
	}
	if !f.v.master {
		if err := f.s.mustRollThisWay(ctx, f.c.tx, f.m, f.call.in); err != nil {
			return err
		}
	}
	if f.call.forfeit {
		return nil
	}
	return mayAttack(f.attacker)
}

// takeMoment is checkTiming of an attack of the attacker's own turn, or of the one its warlock gives up (forfeit):
// momentOfAttack, and what it found.
func (f *attackFlow) takeMoment(ctx context.Context, forfeit bool) error {
	moment, err := f.s.momentOfAttack(ctx, f.c, f.v, f.cs, f.attacker, forfeit)
	if err != nil {
		return err
	}
	f.order, f.warlock, f.call.forfeit = moment.order, moment.warlock, forfeit
	return nil
}

// pickAttack reads the attacker's sheet and the attack it makes: one of its own, or the missile a Deflect
// Missiles throw back catches. A Cutting Words that took a die off the roll lowers its bonus (PM-04).
func (f *attackFlow) pickAttack(ctx context.Context) error {
	sheet, err := f.s.sheetOf(ctx, f.c.tx, f.m.CampaignID, f.attacker)
	if err != nil {
		return err
	}
	f.sheet = sheet
	if f.call.catchID != "" {
		if err := f.catchMissile(ctx); err != nil {
			return err
		}
	}
	i := slices.IndexFunc(f.sheet.Attacks, func(a link.Attack) bool { return a.Key == f.attackKey })
	if i < 0 {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("attack_key is not one of the attacker's attacks"))
	}
	f.attack = f.sheet.Attacks[i]
	if f.target.ID == f.attacker.ID && !f.attack.Spell {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("an attacker cannot be its own target"))
	}
	if f.c.replay != nil {
		f.attack.ToHit -= int(f.c.replay.reduction)
	}
	return nil
}

// catchMissile adds the caught missile to the attacks: a throw back is made under its own key.
func (f *attackFlow) catchMissile(ctx context.Context) error {
	if readied, err := f.readiedAttackOf(ctx); readied || err != nil {
		return err
	}
	thrown, w, err := f.s.deflectThrow(ctx, f.c, f.call.catchID, f.attacker, f.cs)
	if err != nil {
		return err
	}
	f.caught = w
	f.sheet.Attacks = append(slices.Clone(f.sheet.Attacks), thrown)
	f.attackKey = thrown.Key
	return nil
}

// checkAttack checks the attack is a roll to hit: not a saving throw (CastSpell), and a melee weapon for an
// opportunity attack, thrown or not (a dagger counts), not a bow or a spell.
func (f *attackFlow) checkAttack(context.Context) error {
	if f.attack.Save {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("this attack asks for a saving throw, not an attack roll: use CastSpell"))
	}
	if f.attack.Spell && f.sheet.Traits.ArmorUntrained { // no spells in armor without proficiency
		return errArmorNotProficient()
	}
	if f.call.opportunity() && !f.attack.Melee {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("an opportunity attack is a melee attack"))
	}
	return nil
}

// checkEconomy is RN-18, then the economy, and the reach: a turn has one action (the Attack action's attacks, with Extra
// Attack or a Multiattack), or the reaction. A player is refused past it and the master is warned (#1260). A legendary
// attack has a count of its own (checkLegendary).
func (f *attackFlow) checkEconomy(ctx context.Context) error {
	f.bonusKind = combat.BonusNone
	if f.call.useExtra {
		if err := f.checkExtraAction(ctx); err != nil {
			return err
		}
	}
	if f.call.legendary == "" {
		if err := f.c.takeEconomy(f.v, f.attacker.ID, f.turnEconomy(ctx)); err != nil {
			return err
		}
	}
	return f.checkReach()
}

// checkLimit reads the action of a stat block the attack is and refuses it when it is spent (a Recharge
// action that has not recharged, an action with no uses left). A beast form's attack has no limit: nothing
// recharges it for a character.
func (f *attackFlow) checkLimit(ctx context.Context) error {
	plan, ok, err := f.s.planOfAttack(ctx, f.c, f.attacker, f.attackKey, true)
	if err != nil || !ok {
		return err
	}
	if f.attacker.Kind == kindPlayer {
		return nil
	}
	f.plan = plan
	return checkActionLimit(plan, f.attacker)
}

// spendLimit spends the use of a limited action in the transaction of the attack.
func (f *attackFlow) spendLimit(ctx context.Context) error {
	var err error
	f.out.made.LimitKey, err = spendActionLimit(ctx, f.c, f.plan, f.attacker)
	return err
}

// checkExtraAction checks the extra action Velocidade gives takes one weapon attack (SRD 5.1, Haste).
func (f *attackFlow) checkExtraAction(ctx context.Context) error {
	if f.attack.Spell {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_EXTRA_ACTION_UNAVAILABLE, "the extra action takes one weapon attack, not a spell")
	}
	return f.s.mustHaveExtraAction(ctx, f.c, f.attacker, "attack")
}

// turnEconomy is what the attack spends of the turn and what it says about the bonus action, or the refusal of a turn
// that has none of it left.
func (f *attackFlow) turnEconomy(ctx context.Context) error {
	switch {
	case f.call.asReaction && f.attacker.ReactionUsed && f.call.catchID == "": // the throw is the reaction already spent
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED, "the reaction is used")
	case f.call.useExtra:
		return nil // spent below, with the extra action: the action and the attacks of the turn stay
	case !f.call.asReaction:
		frenzy, err := f.s.frenzyReadyNow(ctx, f.c, f.attacker)
		if err != nil {
			return err
		}
		f.bonusKind, err = attackEconomy(f.attacker, f.sheet, f.attack, frenzy)
		return err
	}
	return nil
}

// checkReach is RN-21: on a map a player is refused past the attack's reach and the master is warned (REACH, or
// SPELL_RANGE for a spell's line, #1252). A creature with no square is refused to a player alone. The master answering the
// die of a request a player made is asked and refused nothing about the reach: the player's request passed it when it was
// made, and the same holds for any rule checked here later.
func (f *attackFlow) checkReach() error {
	missing, refusal := f.reachRefusal()
	master := f.v.mayGoPast()
	if f.v.answersForPlayer() || (master && missing == 0) {
		return nil
	}
	rule := playv1.MasterRule_MASTER_RULE_REACH
	if f.attack.Spell {
		rule = playv1.MasterRule_MASTER_RULE_SPELL_RANGE
	}
	return f.c.warn.Take(master, rulewarn.Break{Rule: rule, Breaker: f.attacker.ID, Target: f.target.ID, MissingFt: missing}, refusal)
}

// reachRefusal is what a player gets for the attack's reach, and how far it is missed (0 when the distance is not what
// refuses). Without a map (RN-25) nobody has a square and the master judges the reach, so nothing is checked. An
// opportunity attack comes right before the mover leaves the reach, so it asks no distance (the mover has moved already).
func (f *attackFlow) reachRefusal() (int32, error) {
	if isTheatre(f.c.enc) {
		return 0, nil
	}
	if !placed(f.attacker) || !placed(f.target) {
		return 0, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "the attacker and the target must be on the map")
	}
	dist, _ := distanceFt(coverPool(f.cs, f.v), f.attacker, f.target)
	if limit := reach.Attack(f.attack, f.call.opportunity()); f.call.offerID == "" && dist > limit {
		return dist - limit, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH, "the target is beyond the attack's range",
			func(b *playv1.EncounterBlocked) { b.MissingFt = dist - limit })
	}
	return 0, nil
}

// readCover is D4: the cover the target has against this attacker. Total cover (a wall on the line, or the
// master's mark) makes it untargetable for a player; the master's attack is noted (TOTAL_COVER, #1259), measured on
// the real cover, and the master answering the die of a player's request is asked nothing. An opportunity attack
// comes right before the mover leaves the reach: the cover is measured with it on the square it left the
// reach at, not where it stands now (a door it walked through is not between the two).
func (f *attackFlow) readCover(ctx context.Context) error {
	f.coverTarget = f.target
	if f.call.offerID != "" && f.offer.LeftCol != nil && f.offer.LeftRow != nil { // an offer made by hand has no square
		if m := ridingOn(coverPool(f.cs, f.v), f.target); m != nil {
			f.coverTarget.Size = m.Size
		}
		f.coverTarget.EncounterID = "" // a stand-in on the square it left the reach at (spaceOf)
		f.coverTarget.GridCol, f.coverTarget.GridRow = f.offer.LeftCol, f.offer.LeftRow
	}
	terrain, err := f.s.terrainOf(ctx, f.c.tx, f.m.CampaignID, f.c.enc)
	if err != nil {
		return err
	}
	known, err := f.c.sight.knownTerrain(ctx, f.c.tx, f.v)
	if err != nil {
		return err
	}
	if f.coverTarget.EncounterID == "" { // on the square it left, it holds what the terrain there leaves it
		f.coverTarget.SpaceOff = space.Stored(terrain, sizeToGrid[sizeKey(f.coverTarget.Size)], squareOfCombatant(f.coverTarget), false)
	}
	// The real cover sets the armor class; the player is told, and refused, only by what they know of the
	// map and see of the creatures (RN-10, MR-036).
	cp, err := f.c.coverOf(ctx, f.v, terrain, known, f.attacker, f.coverTarget, f.cs)
	if err != nil {
		return err
	}
	// A table feat's ranged_attack effect: half and three-quarters cover give nothing against the attacker's
	// ranged attack of its kind (an opportunity attack is melee).
	if !f.call.opportunity() {
		shape := shapeOfAttack(f.attack)
		dist, placedBoth := distanceFt(f.cs, f.attacker, f.coverTarget)
		cp = cp.ignoring(ignoresCover(f.sheet.Traits, shape, shape.rangedAt(dist, placedBoth && !isTheatre(f.c.enc))))
	}
	f.cp = cp
	return f.checkTotalCover()
}

// checkTotalCover asks readCover's rule of the cover it left in f.cp.
func (f *attackFlow) checkTotalCover() error {
	cover := f.cp.shown
	if f.v.mayGoPast() { // the master is measured by what stands there, whoever answers the die
		cover = f.cp.real
	}
	if !cover.total() || f.v.answersForPlayer() {
		return nil
	}
	covered := rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_TOTAL_COVER, Breaker: f.attacker.ID, Target: f.target.ID}
	if err := f.c.warn.Take(f.v.mayGoPast(), covered, errCoverTotal()); err != nil {
		return err
	}
	f.c.warn.NoteCover(f.cp.restricted, f.cp.seenBy)
	return nil
}

// checkHeld refuses, before the master's warning asks anything, what would refuse the roll all the same: a question of the
// attacker that is open and, for the master, an Inspiration the roll cannot take. It makes the roll's spec.
func (f *attackFlow) checkHeld(ctx context.Context) error {
	f.spec = rollSpec{
		Kind: heldWeaponAttack, Key: f.call.key, Window: f.c.replay != nil, Roller: attackRoller(f.m, f.attacker, f.c.enc.Round),
		Lucky:  f.sheet.Traits.Lucky, // a halfling: a d20 of 1 may be rolled again (combat_lucky.go)
		Floor:  floors.For(f.sheet.Traits, rules.RollAppliesAttack, false),
		MayAsk: true,
	}
	if err := f.s.heldBlocked(ctx, combatGate(f.c), f.spec); err != nil {
		return err
	}
	if _, answering := heldReplyOf(ctx); answering || f.c.replay != nil || !f.v.mayGoPast() {
		return nil
	}
	return f.checkFavor(ctx)
}

// holdForWindow is what comes before a roll can be held or rolled. A Cutting Words can change the roll: it
// waits for the windows, and is rolled when they are answered (PM-04, combat_reaction_hold.go). A roll that
// waits for a Lucky or Bardic Inspiration answer comes first: nothing else rolls or opens a window until it
// is answered, and the answer does not open the windows again (they were answered before the d20 was kept,
// combat_inspiration.go). It says the roll is held by a window.
func (f *attackFlow) holdForWindow(ctx context.Context) (bool, error) {
	if _, answering := heldReplyOf(ctx); answering {
		return false, nil
	}
	ev, ok, err := f.s.holdAttackRoll(ctx, f.c, f.m, f.pinnedRequest(), f.cs, f.attacker, f.target, f.attackKey, f.call.catchID != "" && f.readied == nil)
	if err != nil || !ok {
		return false, err
	}
	// The Inspiration is spent by the replay, the roll that is made. A roll that could not take it then is refused now, so that the
	// player does not wait for the windows to learn it (the replay refuses again if it is gone by then: the attack is dropped).
	if err := f.checkFavor(ctx); err != nil {
		return false, err
	}
	f.out.made = ev
	return true, nil
}

// modeShape is the attack as the mode reads it. An opportunity attack is a melee attack made right before the
// mover leaves reach (SRD 5.1): its mode and distance are read with the target on the square it left the
// reach at, never where the move ended (a prone mover that was adjacent is not "beyond 5 ft"), and a
// thrown-capable melee weapon is never ranged with it.
func (f *attackFlow) modeShape() attackShape {
	shape := shapeOfAttack(f.attack)
	if f.call.opportunity() {
		shape.Thrown, shape.RangeFt, shape.LongRangeFt = false, shape.MeleeReachFt, 0
	}
	return shape
}

// rollD20 works the mode out from the combat, never from what the screen showed, settles what the caller
// asked for and rolls one d20 or two (SRD 5.1, advantage and disadvantage): the gate rolls it, or keeps it for
// the question it asks.
func (f *attackFlow) rollD20(ctx context.Context) error {
	if err := f.readTruth(ctx); err != nil {
		return err
	}
	// The Inspiration was chosen with the request, so it comes before what the windows add to the replay (a Protection's
	// disadvantage cancels it, as it cancels any advantage).
	if err := f.applyFavor(ctx); err != nil {
		return err
	}
	if err := f.applyProtection(); err != nil {
		return err
	}
	var err error
	if f.dup, f.dupReads, err = f.s.rollDuplicates(ctx, f.c, f.v, f.attacker, f.coverTarget, f.sheet.Senses, f.call.in); err != nil {
		return err
	}
	f.strokeSpec(ctx) // before the attack's d20, after the duplicates'
	f.attack.ToHit += rollbonus.Total(rollBonusesOf(f.modeIn.states, f.attacker.ID, rules.RollAppliesAttack, ""))
	f.attack.ToHit -= f.powerPenalty() // a held roll's replay reads the bonus the roll was made with, so this counts once
	f.rolled, err = f.s.rollHeldAttack(ctx, f.c, f.v, f.pinnedRequest(), f.spec, f.attacker, f.target, f.attackKey, f.truth.Mode, f.call.in, f.attack.ToHit)
	if err != nil || f.rolled.Held != nil {
		return err
	}
	f.attack.ToHit = f.rolled.ToHit
	f.out.shown, f.out.reason = f.truth.Shown, f.rolled.Choice.Reason
	if f.rolled.Bonus != nil {
		f.bonusFace = int(f.rolled.Bonus.Face) // the die the player added after rolling
	}
	return nil
}

// readTruth works the mode out from the combat: what the roll has before a Protection or the Inspiration.
func (f *attackFlow) readTruth(ctx context.Context) error {
	modeIn, err := f.s.readModeInputs(ctx, f.c, f.cs, &f.v)
	if err != nil {
		return err
	}
	if f.names, err = f.s.namerFor(ctx, f.c.tx, f.m.CampaignID); err != nil {
		return err
	}
	f.modeIn = modeIn
	facts, err := f.s.perceiving(ctx, f.c, modeIn.facts(f.c.enc, f.c.sight), f.attacker, f.coverTarget, f.sheet.Senses)
	if err != nil {
		return err
	}
	f.truth = facts.attackMode(f.attacker, f.coverTarget, f.sheet.Traits, f.modeShape(), actsNow(f.c.enc, f.attacker) && !f.call.asReaction, f.v, f.names)
	return nil
}

// favorAsk is what the attack tells the helper: the attacker's own character, and the sources the truth has.
func (f *attackFlow) favorAsk() favorAsk {
	return favorAsk{
		Want: f.req.GetSpendFavor(), CampaignID: f.m.CampaignID, CharacterID: f.attacker.CharacterID, Own: ownsCharacter(f.v, f.attacker),
		Key: f.call.key, Kind: heldWeaponAttack, Sources: f.truth.Sources, Hide: f.truth.Hide, Rolls: true,
		Asked: f.req.GetRollMode(), AskedRequest: f.req.GetRollModeRequestId(),
	}
}

// applyFavor counts the Inspiration on the truth, before the mode is chosen, so that it shows as the roll's own advantage and not
// as a change the caller made. A held roll remembers it (the hold's favor_spent), and the event says it.
func (f *attackFlow) applyFavor(ctx context.Context) error {
	fv, err := f.s.useFavor(ctx, combatGate(f.c), f.favorAsk())
	if err != nil {
		return err
	}
	if err := favorAgainst(fv, f.req.GetRollMode(), f.req.GetRollModeRequestId()); err != nil {
		return err
	}
	f.truth, f.favor, f.spec.FavorSpent, f.spec.FavorPrompt = f.truth.withFavor(fv, f.names), fv, fv.Used, fv.Prompt
	return nil
}

// checkFavor validates a spend the replay will make: the roll is held by a reaction window, which is no roll yet.
func (f *attackFlow) checkFavor(ctx context.Context) error {
	if !f.req.GetSpendFavor() {
		return nil
	}
	if err := f.readTruth(ctx); err != nil {
		return err
	}
	a := f.favorAsk()
	a.Check = true
	fv, err := f.s.useFavor(ctx, combatGate(f.c), a)
	if err != nil {
		return err
	}
	return favorAgainst(fv, f.req.GetRollMode(), f.req.GetRollModeRequestId())
}

// resolve is what the roll did against the target's armor class (with the +5 of an active Escudo and the
// cover). The class stays on the server (RN-20).
func (f *attackFlow) resolve(ctx context.Context) error {
	if _, err := f.armorClass(ctx); err != nil {
		return err
	}
	// Improved Critical and Superior Critical are for weapon attacks only.
	criticalFrom := f.criticalFrom()
	extraTotal, err := f.rollExtraDice(ctx)
	if err != nil {
		return err
	}
	f.result = combat.ResolveAttackFrom(f.attack.ToHit+f.bonusFace+extraTotal, f.targetAC, f.rolled.D20.Value(), criticalFrom)
	f.strokeHit() // Stroke of Luck: the miss the player turned into a hit
	// A hit on a paralyzed or unconscious creature within 5 ft is a critical hit whatever the die says (SRD 5.1,
	// Conditions).
	if f.result.Hit && f.truth.CriticalOnHit {
		f.result.Critical = true
	}
	if err := f.meetDuplicates(ctx); err != nil {
		return err
	}
	if err := closeRequestsOf(ctx, f.c, f.attacker.ID); err != nil {
		return err
	}
	return f.keepRage(ctx)
}

// meetDuplicates settles the roll against the duplicates: an attack sent to one never hits the target.
func (f *attackFlow) meetDuplicates(ctx context.Context) error {
	if f.dup == nil {
		return nil
	}
	f.dup.Settle(f.rolled.D20.Value(), f.result.Total, f.rolled.Stroke != nil)
	if f.dup.Struck {
		f.result = combat.AttackResult{Total: f.result.Total}
	}
	return f.s.keepDuplicates(ctx, f.c, f.dup)
}

// rollExtraDice rolls the dice added to the attack roll and answers their total: Bênção and Perdição (SRD 5.1), a d4
// added to or taken from it, and then the table die the player declared, whose use is spent now that the attack is written.
func (f *attackFlow) rollExtraDice(ctx context.Context) (int, error) {
	dice := effectDiceFor(f.modeIn.states, f.attacker.ID, rules.RollAppliesAttack)
	if m := f.maneuver; m != nil {
		dice = append(dice, effectDie{Key: m.Key, Faces: m.Sides, Sign: 1, ManeuverResource: m.Resource, CharacterID: f.attacker.CharacterID})
	}
	extra, total, err := f.s.rollEffectDice(f.call.in, dice, f.req.GetExtraDieFaces())
	if err != nil {
		return 0, err
	}
	f.extra = extra
	f.maneuverSpent, err = f.s.spendManeuverDice(ctx, f.c, f.attacker.CharacterID, extra)
	return total, err
}

// checkManeuver checks the table die the request names goes on this attack: a weapon attack of a player's character
// that has the die and a use of its resource left. Nothing is spent here.
func (f *attackFlow) checkManeuver(ctx context.Context) error {
	key := f.req.GetManeuverKey()
	if key == "" {
		return nil
	}
	if f.attacker.Kind != kindPlayer || !backedByCharacter(f.attacker) || f.attack.Spell {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("a maneuver die goes on a weapon attack of a player's character"))
	}
	m, err := f.s.maneuverOfRoll(ctx, f.c.tx, f.m.CampaignID, f.attacker.CharacterID, key, rules.ManeuverAttack, "", "")
	f.maneuver = m
	return err
}

// keepRage keeps the rage of a raging barbarian that attacks a hostile creature (SRD 5.1).
func (f *attackFlow) keepRage(ctx context.Context) error {
	a := f.attacker
	if !hasState(f.modeIn.states, a.ID, stateRage) || f.target.Side == a.Side || (a.AttackedHostile && !a.RageEndPending) {
		return nil
	}
	if err := f.c.q.SetCombatantRageFlags(ctx, playdb.SetCombatantRageFlagsParams{ID: a.ID, AttackedHostile: true, TookDamage: a.TookDamage}); err != nil {
		return fmt.Errorf("note the attack on a hostile creature: %w", err)
	}
	return nil
}

// record is the event of the attack, with what it needs to be undone, and what the attack gives away: the
// attacker's position, hit or miss, and the Help aimed at its target (SRD 5.1, "Unseen Attackers and
// Targets", "Help").
func (f *attackFlow) record(ctx context.Context) error {
	var run int32
	if !f.call.asReaction && f.call.legendary == "" { // a legendary attack is no action of the creature's turn: its running start stays
		var err error
		if run, err = breakRun(ctx, f.c, f.attacker); err != nil {
			return err
		}
	}
	f.out.made = f.attackEvent(run)
	var err error
	if f.out.made.CutGroup, err = f.s.cutGroupOfAnswer(ctx, f.c); err != nil {
		return err
	}
	return f.s.afterAttack(ctx, f.c, f.attacker, f.target, f.cs, &f.out.made)
}

// attackEvent is the event an attack writes, before its hit is opened: the d20, the mode, the armor class it
// was compared with and what the attacker had spent before.
func (f *attackFlow) attackEvent(run int32) actionEvent {
	a, d20, choice, cover := f.attacker, f.rolled.D20, f.rolled.Choice, f.cp.real
	made := actionEvent{
		RunBefore: run, Round: f.c.enc.Round, Secret: secretOf(a, f.target), Actor: a.ID, Target: f.target.ID, Key: f.attackKey,
		Extra: f.extra, ExtraUsed: f.call.useExtra, ManeuverSpent: f.maneuverSpent, PowerAttack: f.powerEvent(),
		D20: clamp32(d20.Face(), 1, 20), Modifier: conv.Int32(f.attack.ToHit + f.bonusFace), Total: conv.Int32(f.result.Total),
		Physical: d20.Physical, Outcome: outcomeMiss, AsReaction: f.call.asReaction, CriticalMaxRule: f.c.rules.CriticalMaxPlusRoll,
		D20B: clamp32(d20.otherFace(), 0, 20), Counted: clamp32(d20.Index, 0, 1), RollMode: advantage.ModeKey(choice.Mode), SuggestedMode: advantage.ModeKey(choice.Suggested),
		ReasonID: choice.ReasonID, RequestID: choice.RequestID, CritOnHit: f.truth.CriticalOnHit && f.result.Hit,
		ByMaster:     choice.ByMaster && choice.changed(),
		ActionBefore: a.ActionUsed, BonusBefore: a.BonusActionUsed, ReactionBefore: a.ReactionUsed, AttacksBefore: a.AttacksMade,
		AsBonus: f.bonusKind != combat.BonusNone, AttackKeyBefore: conv.OrZero(a.ActionAttackKey), FlurryBefore: a.BonusAttacksLeft,
		// The armor class the roll was compared with (an active Escudo's +5 included): the master's answer
		// shows it, a player's never does.
		TargetAC: clamp32(f.targetAC, 0, math.MaxInt32),
		Cover:    cover.key(), CoverSource: cover.sourceKey(), CoverBonus: clamp32(combat.ShownCover(f.acSum, f.targetAC, cover.bonus()), 0, 5),
		CoverRestricted: f.cp.restricted, CoverSeenBy: f.cp.seenBy, Favor: f.favor.Used, FavorPrompt: f.favor.Prompt, FavorLost: f.favor.Lost,
	}
	if b := f.rolled.Bonus; b != nil {
		made.Res = &resourceEvent{Kind: resBardicUse, Sides: b.Sides, Face: b.Face, FromID: b.From, ExpiresRound: b.ExpiresRound}
	}
	made.countedRoll = countedOf(d20) // the minimum that made the die count as another number: the d20 above is as it came up
	made.D20Reroll = rerollUse(f.rolled.Lucky)
	made.Lucky = f.rolled.Lucky   // the d20 Lucky rolled again: the log says "Sortudo: 1 → 14"
	made.Stroke = f.rolled.Stroke // the use of Stroke of Luck: the log says the miss became a hit, the undo gives it back
	made.ProtectedBy = f.protectedBy()
	made.Parried, made.Duplicate = f.parried, f.dup
	if w := f.warlock; w != nil {
		made.Gave = &command.Given{Warlock: w.ID, Hidden: w.Hidden, Action: w.ActionUsed, Attacks: w.AttacksMade, Key: conv.OrZero(w.ActionAttackKey)}
	}
	made.Ammo, made.AmmoLine = f.ammoSpent, f.ammoLine
	return made
}

// spendEconomy spends what the attack costs: the reaction of an opportunity attack, the extra action, a
// strike of Flurry of Blows, the bonus action or the action of the turn.
func (f *attackFlow) spendEconomy(ctx context.Context) error {
	after := f.attacker
	if err := f.spendTurn(ctx, &after); err != nil {
		return err
	}
	if err := giveOrder(ctx, f.c, f.cs, f.attacker, f.order, &f.out.made); err != nil {
		return err
	}
	if err := f.c.q.SetCombatantEconomy(ctx, playdb.SetCombatantEconomyParams{
		ID: f.attacker.ID, ActionUsed: after.ActionUsed, BonusActionUsed: after.BonusActionUsed, ReactionUsed: after.ReactionUsed, Dashed: after.Dashed,
	}); err != nil {
		return fmt.Errorf("spend the action: %w", err)
	}
	if f.call.opportunity() {
		// The throw back of Deflect Missiles (catchID) spends nothing here: answering Deflect recorded the reaction.
		return recordReaction(ctx, f.c, f.attacker.ID, reactionOpportunity)
	}
	return nil
}

// spendTurn marks in after what the attack spends and writes the counters that are not the economy's own.
func (f *attackFlow) spendTurn(ctx context.Context, after *playdb.Combatant) error {
	a := f.attacker
	switch {
	case f.call.legendary != "":
		return f.spendLegendary(ctx) // the option's cost, and nothing of the creature's turn
	case f.call.asReaction:
		after.ReactionUsed = true
		if f.warlock != nil {
			return spendAttack(ctx, f.c, *f.warlock)
		}
	case f.call.useExtra:
		if err := f.c.q.SetCombatantExtraActionUsed(ctx, playdb.SetCombatantExtraActionUsedParams{ID: a.ID, ExtraActionUsed: true}); err != nil {
			return fmt.Errorf("spend the extra action: %w", err)
		}
	case f.bonusKind == combat.BonusFlurry:
		// The bonus action went to Flurry of Blows: one of its strikes.
		if err := f.c.q.SetCombatantAttackState(ctx, playdb.SetCombatantAttackStateParams{ID: a.ID, ActionAttackKey: a.ActionAttackKey, BonusAttacksLeft: a.BonusAttacksLeft - 1}); err != nil {
			return fmt.Errorf("count the flurry strike: %w", err)
		}
	case f.bonusKind != combat.BonusNone:
		after.BonusActionUsed = true
	default:
		after.ActionUsed = true
		return f.countAttack(ctx)
	}
	return nil
}

// countAttack counts the attack of the Attack action. A cantrip is no attack of the Attack action, but its
// beams are counted (Eldritch Blast), so a cast makes no more than its beams.
func (f *attackFlow) countAttack(ctx context.Context) error {
	a := f.attacker
	if !f.attack.Spell || f.attack.Beams > 1 {
		if err := f.c.q.SetCombatantAttacksMade(ctx, playdb.SetCombatantAttacksMadeParams{ID: a.ID, AttacksMade: a.AttacksMade + 1}); err != nil {
			return fmt.Errorf("count the attack: %w", err)
		}
	}
	if err := f.c.q.SetCombatantAttackState(ctx, playdb.SetCombatantAttackStateParams{ID: a.ID, ActionAttackKey: &f.attack.Key, BonusAttacksLeft: a.BonusAttacksLeft}); err != nil {
		return fmt.Errorf("remember the attack: %w", err)
	}
	return nil
}

// closeThrow spends the ki and closes the window of a Deflect Missiles throw back.
func (f *attackFlow) closeThrow(ctx context.Context) error {
	if f.call.catchID == "" {
		return nil
	}
	if f.readied != nil { // a readied attack: the window, the row and the line of its use
		return f.readied.spend(ctx, f.c, f.attacker, &f.out.made)
	}
	if _, err := f.s.spendResourceOf(ctx, f.c, f.attacker, resKi); err != nil {
		return err
	}
	ct := windowTriggerOf(f.caught)
	_, err := f.s.closeWindow(ctx, f.c, f.caught, windowAnswered, reaction.ReasonNone, windowOutcome{ByMaster: f.c.master, Used: true, Reduction: ct.Reduced, Before: ct.Damage, After: 0}, "")
	return err
}

// openHitDamage opens the damage of a hit: the dice of the weapon, what a critical hit adds, the parts of the
// damage and the riders the hit offers. A hit with nothing to roll opens a row all the same (combat_attack_empty.go).
func (f *attackFlow) openHitDamage(ctx context.Context) error {
	dies, err := f.cantripDies(ctx) // on a miss too: the next beam of the casting reads its id
	if err != nil || !f.result.Hit {
		return err
	}
	f.out.made.Outcome = outcomeHit
	if f.result.Critical {
		f.out.made.Outcome = outcomeCrit
	}
	bonus := f.damageBonus()
	savage := critdice.SavageDice(f.attacker.Kind, f.attack, f.sheet, f.result.Critical)
	extra := critdice.BrutalDice(f.attacker.Kind, f.attack, f.sheet, f.result.Critical) + savage
	dmg := link.Dice{Count: f.attack.DiceCount, Sides: f.attack.DiceSides, Bonus: bonus, DamageType: f.attack.DamageType, Figure: f.figure}
	p, err := f.s.openHit(ctx, f.c, f.cs, f.attacker, f.target, f.attackKey, dmg, f.result.Critical, extra, savage, f.result.Total, f.acSum)
	if err != nil {
		return err
	}
	if p.Parts, err = f.writeHitParts(ctx, bonus, p.ID, dies); err != nil {
		return err
	}
	f.out.made.Pending, f.out.made.NoDamage = p.ID, emptyHit(p)
	if err := f.s.offerRiders(ctx, f.c, f.attacker, f.target, f.attack, f.sheet, f.bonusKind == combat.BonusFlurry); err != nil {
		return err
	}
	return markMeleeHit(ctx, f.c, f.attacker, f.attack, &f.out.made)
}

// damageBonus is the bonus of the weapon's damage. The off-hand attack adds no ability modifier to its damage
// (unless it is negative, or the character fights with two weapons).
func (f *attackFlow) damageBonus() int {
	if f.bonusKind == combat.BonusTwoWeapon {
		return combat.OffHandBonus(f.attack.DiceBonus, f.attack.AbilityMod, f.sheet.TwoWeaponFighting)
	}
	return f.attack.DiceBonus
}

// writeHitParts writes the parts of the damage of a hit and gives them as the row keeps them.
func (f *attackFlow) writeHitParts(ctx context.Context, bonus int, pendingID string, dies []partRecord) ([]byte, error) {
	disadvantage := slices.ContainsFunc(f.truth.Sources, func(s combat.Source) bool { return s.Effect == combat.ModeDisadvantage })
	return f.s.hitParts(ctx, f.c, f.m.CampaignID, f.v, f.modeIn, f.attacker, f.coverTarget, f.sheet, f.attack, bonus, f.rolled.Choice.Mode, disadvantage, f.call.opportunity(), pendingID, f.powerEvent(), dies)
}

// answerOffer answers the opportunity offer the attack was made on, with the damage it opened (the 0 hit
// points rule finds the offer by it).
func (f *attackFlow) answerOffer(ctx context.Context) error {
	if f.call.offerID == "" {
		return nil
	}
	var damage *string
	if f.out.made.Pending != "" {
		damage = &f.out.made.Pending
	}
	if _, err := f.c.q.SetOpportunityOfferState(ctx, playdb.SetOpportunityOfferStateParams{ID: f.offer.ID, State: offerAttacked, AttackPendingID: damage, AnsweredAt: &f.c.now}); err != nil {
		return fmt.Errorf("answer the opportunity offer: %w", err)
	}
	f.out.made.OfferID = f.offer.ID
	if f.offer.LeftCol != nil && f.offer.LeftRow != nil {
		f.out.made.Col, f.out.made.Row = *f.offer.LeftCol, *f.offer.LeftRow // where the mover was when it was attacked
	}
	return nil
}

// settle moves the combat's revision and says whose character acted.
func (f *attackFlow) settle(ctx context.Context) error {
	if err := touch(ctx, f.c); err != nil {
		return err
	}
	f.c.characterID = &f.attacker.CharacterID
	return nil
}

// attackResponse answers from what the transaction left: the question of a roll that waits, the fact that a
// reaction window holds the roll, or the attack with its pending damage.
func (s *Service) attackResponse(ctx context.Context, m authz.Membership, req *playv1.RollAttackRequest, res combatResult, out *attackOut) (*connect.Response[playv1.RollAttackResponse], error) {
	v, err := s.viewerAfter(ctx, m, res, out.v) // a replay never ran the closure: the fog filter still holds
	if err != nil {
		return nil, s.dbError(ctx, "work out what the player sees", err)
	}
	if out.held != nil {
		return s.heldAttackResponse(ctx, m, res, out.held, req)
	}
	ev, err := resultEvent(res, out.made)
	if err != nil {
		return nil, s.dbError(ctx, "read the attack", err)
	}
	enc, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		s.publishEncounterChanged(ctx, m.CampaignID, d.enc)
		s.publishLogChanged(ctx, m.CampaignID, d.enc.ID, !ev.Secret)
	})
	if err != nil {
		return nil, err
	}
	if ev.Reaction != nil && ev.Reaction.Hold { // a reaction window holds the roll: nothing was rolled yet
		return connect.NewResponse(&playv1.RollAttackResponse{Encounter: enc, Roll: &playv1.AttackRoll{
			AttackerId: ev.Actor, TargetId: ev.Target, AttackKey: ev.Key, HeldForReaction: true,
		}}), nil
	}
	pending, err := s.pendingFor(ctx, res, ev.Pending, v)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.RollAttackResponse{Encounter: enc, PendingDamage: pending, Roll: s.attackRollOf(ctx, m, ev, v, out)}), nil
}

// attackRollOf is the roll of an attack as the caller may read it: the d20, the outcome, the mode and why,
// the cover and, for the master only, the armor class it was compared with.
func (s *Service) attackRollOf(ctx context.Context, m authz.Membership, ev actionEvent, v combatViewer, out *attackOut) *playv1.AttackRoll {
	roll := &playv1.AttackRoll{
		AttackerId: ev.Actor, TargetId: ev.Target, AttackKey: ev.Key,
		D20: d20Proto(ev), Outcome: outcomeToProto[ev.Outcome],
		CriticalRule: apiwords.TableCriticalRule(tablerules.Rules{CriticalMaxPlusRoll: ev.CriticalMaxRule}),
		Mode:         advantage.ModeToProto[advantage.ModeOfKey(ev.RollMode)], SuggestedMode: advantage.ModeToProto[advantage.ModeOfKey(ev.SuggestedMode)], CriticalOnHit: ev.CritOnHit,
		BonusDice: bonusDiceOf(ev),
	}
	roll.Sources, roll.ModeReason = out.shown, out.reason
	roll.DuplicateRoll = v.duplicatesRead(ev.Duplicate, true)
	roll.D20.ExtraDice = extraDiceProto(ev.Extra, v.master, s.namesFor(ctx, m.CampaignID))
	coverKey, coverSource := ev.coverFor(v)
	roll.Cover, roll.CoverSource = apiwords.CoverDegree(coverKey), apiwords.CoverSource(coverSource)
	if v.master {
		roll.TargetArmorClass = new(ev.TargetAC) // "Acertou contra CA 18": never a player's
	}
	return roll
}
