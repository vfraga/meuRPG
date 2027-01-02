package play

import (
	"context"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/command"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/npcslots"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/shaping"
	"github.com/PuraFome/meuRPG/backend/internal/play/spellreason"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
	"github.com/PuraFome/meuRPG/backend/internal/play/vitalsdiff"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// What a combatant can do now (GetTurnOptions). The read finds the combatant as the caller sees the fog
// (RN-10: a player never learns of what they cannot see), works the options out and disables them with
// the reason the combatant cannot act, and lists, for each attack and spell, who it can target as the
// viewer sees them. The order of the reads matters: the fog is read before any option, so that nothing
// the viewer cannot see reaches an option, a target or a reason; the terrain and the roll modes come
// before the targets that use them. The golden of combat_turn_options_golden_test.go pins the result by
// viewer.

// turnOptionsCall is what GetTurnOptions reads from its request, checked.
type turnOptionsCall struct {
	encounterID, combatantID string
}

// readTurnOptionsCall reads the request, in the order the answers are given: the ids.
func readTurnOptionsCall(req *playv1.GetTurnOptionsRequest) (turnOptionsCall, error) {
	var call turnOptionsCall
	var err error
	if call.encounterID, err = parseCombatID(req.GetEncounterId(), "encounter"); err != nil {
		return call, err
	}
	call.combatantID, err = parseCombatID(req.GetCombatantId(), "combatant")
	return call, err
}

// GetTurnOptions implements playv1connect.CombatServiceHandler.
func (s *Service) GetTurnOptions(
	ctx context.Context,
	req *connect.Request[playv1.GetTurnOptionsRequest],
) (*connect.Response[playv1.GetTurnOptionsResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	call, err := readTurnOptionsCall(req.Msg)
	if err != nil {
		return nil, err
	}
	d, v, sight, who, err := s.locateTurnOptions(ctx, m, call)
	if err != nil {
		return nil, err
	}
	reads := s.turnReadsOf(m.CampaignID, who)
	opts, code, err := s.workOutOptions(ctx, m, d, v, who, reads)
	if err != nil {
		return nil, err
	}
	res, terrain, err := s.startTurnOptions(ctx, m, d, v, sight, who, opts)
	if err != nil {
		return nil, err
	}
	if err := s.attachMountOptions(ctx, m.CampaignID, d, v, who, terrain, res.GetOptions()); err != nil {
		return nil, err
	}
	if err := s.fillTurnLists(ctx, m, res, d, v, sight, who, opts, reads, code, terrain); err != nil {
		return nil, err
	}
	if err := s.attachAlsoSteed(ctx, m.CampaignID, d, who, res.GetOptions()); err != nil {
		return nil, err
	}
	riderDown, err := s.riderIsDown(ctx, m.CampaignID, d.cs, v, who)
	if err != nil {
		return nil, err
	}
	limitMountOptions(res, d.cs, v, who, riderDown) // last: nothing above turns a row of a mount back on
	if who.ActsOnOwnerBonus {
		command.Without(res)
	}
	return connect.NewResponse(res), nil
}

// fillTurnLists adds to the options of the turn the lists the combatant's sheet and the table give it: its attack and spell
// targets, the damage waiting, the features, the maneuver dice, the power attacks and the contests.
func (s *Service) fillTurnLists(ctx context.Context, m authz.Membership, res *playv1.GetTurnOptionsResponse, d *encounterData, v combatViewer, sight *fogSight, who playdb.Combatant, opts *rulesv1.TurnOptions, reads *turnReads, code rulesv1.DisabledReasonCode, terrain grid.Terrain) error {
	modes, err := s.weighTurnModes(ctx, m, d, v, sight, who)
	if err != nil {
		return err
	}
	listAttackTargets(res, d, v, who, terrain, modes)
	if err := s.listCreatureActionTargets(ctx, m, res, d, v, who, terrain); err != nil {
		return err
	}
	if err := s.fillNPCCasting(ctx, m.CampaignID, res, v, who); err != nil {
		return err
	}
	if err := s.fillFigures(ctx, m.CampaignID, res.GetOptions(), res.GetAttackTargets(), v, who, reads); err != nil {
		return err
	}
	if err := s.listSpellTargets(ctx, m, res, d, v, sight, who, terrain, modes, reads.distant); err != nil {
		return err
	}
	if modes.pairs.Err != nil {
		return s.dbError(ctx, "work out who perceives whom", modes.pairs.Err)
	}
	if err := s.listPendingDamage(ctx, m, res, d, v, who); err != nil {
		return err
	}
	if res.FeatureTargets, err = s.annotateFeatures(ctx, m, d, v, who, reads, res.GetOptions(), code); err != nil {
		return err
	}
	if res.ManeuverDice, err = s.listManeuverDice(ctx, who, reads); err != nil {
		return err
	}
	if err := s.listPowerAttacks(ctx, who, reads, res.GetOptions()); err != nil {
		return err
	}
	res.ContestAttackOptions, res.ContestState, err = s.contestOptionsFor(ctx, m, d, v, who, opts, code)
	if err != nil {
		return s.dbError(ctx, "work out the contests of the turn", err)
	}
	return s.markUnseenTargets(ctx, m, res, d, v, sight, who)
}

// listCreatureActionTargets lists, for the master, who each action of an NPC's stat block that has a distance can pick.
// An action only the turn's economy turns off is listed too: the master is warned and may go ahead.
func (s *Service) listCreatureActionTargets(ctx context.Context, m authz.Membership, res *playv1.GetTurnOptionsResponse, d *encounterData, v combatViewer, who playdb.Combatant, terrain grid.Terrain) error {
	if !v.mayGoPast() || who.Kind != kindNPC {
		return nil
	}
	key, err := s.monsterKeyIn(ctx, nil, m.CampaignID, who)
	if err != nil || key == "" {
		return err
	}
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return err
	}
	if plan, ok := content.MonsterPlan(key); ok {
		res.CreatureActionTargets = statblock.ActionTargets(plan, func(a rules.ActionPlan) bool { return checkActionLimit(a, who) == nil },
			func(rangeFt int32) []*playv1.TargetInReach {
				return targetsFor(terrain, d.cs, who, v, rangeFt, targetScope{theatre: isTheatre(d.enc)})
			})
	}
	return nil
}

// fillNPCCasting gives the master an NPC's slot table and spell attack bonus, from the reading a cast spends from.
func (s *Service) fillNPCCasting(ctx context.Context, campaignID string, res *playv1.GetTurnOptionsResponse, v combatViewer, who playdb.Combatant) error {
	if !v.mayGoPast() || who.Kind != kindNPC {
		return nil
	}
	k, _, err := s.kitOf(ctx, nil, campaignID, who)
	npcslots.Fill(res, k.st, slotsUsedOf(who))
	return err
}

// markUnseenTargets marks, for the master reading the turn of a player's character, the targets
// the character's player does not see: they stay listed (the master knows them) but cannot be
// picked, as the server refuses them for the character (RollAttack, CastSpell).
func (s *Service) markUnseenTargets(ctx context.Context, m authz.Membership, res *playv1.GetTurnOptionsResponse, d *encounterData, v combatViewer, sight *fogSight, who playdb.Combatant) error {
	eyes, _, err := s.actorSightFor(ctx, m, d.enc, d.cs, v, sight, who)
	if err != nil {
		return s.dbError(ctx, "work out what the character sees", err)
	}
	if !v.master || eyes.master {
		return nil
	}
	var lists [][]*playv1.TargetInReach
	for _, a := range res.GetAttackTargets() {
		lists = append(lists, a.GetTargets())
	}
	for _, sp := range res.GetSpellTargets() {
		lists = append(lists, sp.GetTargets())
	}
	for _, r := range res.GetResourceTargets() {
		for _, t := range r.GetTargets() {
			lists = append(lists, []*playv1.TargetInReach{t.GetTarget()})
		}
	}
	for _, list := range lists {
		for _, t := range list {
			if c, ok := combatantByID(d.cs, t.GetCombatantId()); ok && !eyes.sees(c) {
				t.NotSeen, t.Untargetable = true, true
			}
		}
	}
	return nil
}

// locateTurnOptions finds the combatant as the caller sees the fog, and checks the caller may act for it.
func (s *Service) locateTurnOptions(ctx context.Context, m authz.Membership, call turnOptionsCall) (*encounterData, combatViewer, *fogSight, playdb.Combatant, error) {
	_, d, err := s.readEncounter(ctx, m.CampaignID, call.encounterID)
	if err != nil {
		return nil, combatViewer{}, nil, playdb.Combatant{}, err
	}
	v, sight, err := s.viewerWith(ctx, m, d.enc, d.cs)
	if err != nil {
		return nil, v, nil, playdb.Combatant{}, s.dbError(ctx, "work out what the player sees", err)
	}
	who, err := findCombatant(d.cs, call.combatantID, v)
	if err != nil {
		return nil, v, sight, who, err
	}
	return d, v, sight, who, v.mayMove(d.cs, who)
}

// workOutOptions works out the options of the combatant, and disables them all with the reason it cannot
// act. It answers the reason too, which the contests read.
func (s *Service) workOutOptions(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, who playdb.Combatant, reads *turnReads) (*rulesv1.TurnOptions, rulesv1.DisabledReasonCode, error) {
	none := rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED
	opts, err := s.optionsOf(ctx, nil, m.CampaignID, who)
	if err != nil {
		return nil, none, s.dbError(ctx, "work out the turn options", err)
	}
	if opts.GetEconomy() != nil { // the movement left is the number the view shows: at the speed of the surface it stands on
		standing, err := s.standingSurface(ctx, nil, d.enc, v, d.cs, who)
		if err != nil {
			return nil, none, s.dbError(ctx, "read the surface the combatant stands on", err)
		}
		opts.Economy.Movement = movementLeftOf(who, standing)
	}
	if jumps := opts.GetJumps(); jumps != nil {
		jumps.StandUpFirst = v.mustStandUpFirst(who)
	}
	if err := s.attachMetamagic(ctx, reads, who, opts); err != nil {
		return nil, none, s.dbError(ctx, "work out the Metamagic", err)
	}
	if err := s.attachTableOptions(ctx, reads, who, opts); err != nil {
		return nil, none, s.dbError(ctx, "work out the table's cast options", err)
	}
	code, err := s.gate(ctx, nil, m.CampaignID, d.enc, who)
	if err != nil {
		return nil, none, s.dbError(ctx, "check the combatant's turn", err)
	}
	reads.features = featureRowsOf(opts)
	if code, err = s.orderOptions(ctx, m.CampaignID, v, d, who, opts, code); err != nil {
		return nil, none, s.dbError(ctx, "check the order to the creature", err)
	}
	if code != none {
		shaping.DisableAll(opts, code)
		s.explainEffectReason(d, who, v, opts, code, s.namesFor(ctx, m.CampaignID))
	} else {
		spellreason.Explain(opts)
	}
	if isChainFamiliar(who) { // its attacks are its warlock's to give, whoever's turn it is
		attack, _, err := s.familiarAttack(ctx, nil, m.CampaignID, d.enc, d.cs, who)
		if err != nil {
			return nil, none, s.dbError(ctx, "check the familiar's attack", err)
		}
		command.Offer(opts, attack)
		s.explainEffectReason(d, who, v, &rulesv1.TurnOptions{Attacks: opts.Attacks}, attack, s.namesFor(ctx, m.CampaignID))
	}
	return opts, code, nil
}

// startTurnOptions reads the terrain the viewer plans on and the table's rules, and starts the answer. The
// cover a player is shown, and the targets it makes untargetable, come from the terrain they know and the
// creatures they see.
func (s *Service) startTurnOptions(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, sight *fogSight, who playdb.Combatant, opts *rulesv1.TurnOptions) (*playv1.GetTurnOptionsResponse, grid.Terrain, error) {
	terrain, err := s.terrainOf(ctx, nil, m.CampaignID, d.enc)
	if err != nil {
		return nil, grid.Terrain{}, s.dbError(ctx, "read the terrain", err)
	}
	known, err := sight.knownTerrain(ctx, nil, v)
	if err != nil {
		return nil, grid.Terrain{}, s.dbError(ctx, "read the terrain the player knows", err)
	}
	table, err := s.tableRules(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, grid.Terrain{}, s.dbError(ctx, "read the table's rules", err)
	}
	res := &playv1.GetTurnOptionsResponse{Options: opts, YourTurn: actsNow(d.enc, who), CriticalRule: apiwords.TableCriticalRule(table)}
	s.effectTurnInfo(d, who, v, res, s.namesFor(ctx, m.CampaignID))
	return res, planOn(v, terrain, known), nil
}

// weighTurnModes works out the roll modes of the turn. The master's turn options carry no sight (they plan
// on the real terrain), but the mode of an attack depends on who the players see (an NPC they cannot see
// attacks with advantage, SRD 5.1): RollAttack reads it for the master too, so the suggestion must, or the
// typed d20 count is wrong.
func (s *Service) weighTurnModes(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, sight *fogSight, who playdb.Combatant) (turnModes, error) {
	modeSight := sight
	if modeSight == nil && v.master {
		var err error
		if modeSight, err = s.fogSightOf(ctx, m.CampaignID, d.enc); err != nil {
			return turnModes{}, s.dbError(ctx, "work out what the players see", err)
		}
	}
	modes, err := s.turnModes(ctx, m.CampaignID, d, modeSight, v, who)
	if err != nil {
		return turnModes{}, s.dbError(ctx, "work out the roll modes", err)
	}
	return modes, nil
}

// listAttackTargets lists who each attack can target.
func listAttackTargets(res *playv1.GetTurnOptionsResponse, d *encounterData, v combatViewer, who playdb.Combatant, terrain grid.Terrain, modes turnModes) {
	for _, a := range res.GetOptions().GetAttacks() {
		if a.GetEnabled() && choosesNobody(isTheatre(d.enc), who) {
			a.Enabled, a.Reason = false, &rulesv1.DisabledReason{Code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NO_VALID_TARGET, TextPt: noValidTargetText}
		}
		if a.GetAttack().GetSaveDc() > 0 {
			continue // a saving throw, not an attack roll: the spells list
		}
		targets := targetsFor(terrain, d.cs, who, v, reachFt(a.GetAttack().GetRangeFt(), a.GetAttack().GetLongRangeFt()),
			targetScope{theatre: isTheatre(d.enc), ownCaster: a.GetAttack().GetKind() == rulesv1.AttackKind_ATTACK_KIND_SPELL})
		distances := modes.annotate(a.GetAttack().GetKey(), targets)
		modes.dropIgnoredCover(a.GetAttack().GetKey(), targets)
		res.AttackTargets = append(res.AttackTargets, &playv1.AttackTargets{AttackKey: a.GetAttack().GetKey(), Targets: targets, Distances: distances})
	}
}

// listSpellTargets lists who each spell can target, and the targets of the resources. The held spell of a readier is
// listed as its release picks: under the sight of the readier's player, the master's too.
func (s *Service) listSpellTargets(ctx context.Context, m authz.Membership, res *playv1.GetTurnOptionsResponse, d *encounterData, v combatViewer, sight *fogSight, who playdb.Combatant, terrain grid.Terrain, modes turnModes, distant map[string]bool) error {
	scene := spellTargetScene{terrain: terrain, who: who, cs: d.cs, v: v, theatre: isTheatre(d.enc), modes: modes, distant: distant}
	var err error
	if res.SpellTargets, err = s.spellTargetsFor(ctx, m.CampaignID, scene, spellsToList(res.GetOptions(), v.mayGoPast())); err != nil {
		return s.dbError(ctx, "work out the spell targets", err)
	}
	if !actsNow(d.enc, who) { // the window opens off the turn, and on it an ordinary entry of the same spell could be listed too
		if err := s.listHeldTargets(ctx, m, res, d, v, sight, scene); err != nil {
			return err
		}
	}
	res.ResourceTargets = resourceTargetsFor(terrain, d.cs, who, v, res.GetOptions(), d.enc)
	return nil
}

// listHeldTargets adds the targets of the spell the combatant holds readied: the release picks only what the readier's
// player could pick, whoever answers, so the master reads the list of that player's eyes (an NPC they do not see is not in it).
func (s *Service) listHeldTargets(ctx context.Context, m authz.Membership, res *playv1.GetTurnOptionsResponse, d *encounterData, v combatViewer, sight *fogSight, scene spellTargetScene) error {
	entries := heldEntry(d.readied, scene.who)
	if len(entries) == 0 {
		return nil
	}
	eyes, _, err := s.actorSightFor(ctx, m, d.enc, d.cs, v, sight, scene.who)
	if err != nil {
		return s.dbError(ctx, "work out what the readier sees", err)
	}
	scene.v, scene.distant = eyes, nil // a release takes no Metamagic (ready_spell.go): no Distant range
	held, err := s.spellTargetsFor(ctx, m.CampaignID, scene, entries)
	if err != nil {
		return s.dbError(ctx, "work out the held spell's targets", err)
	}
	res.SpellTargets = append(res.SpellTargets, held...)
	return nil
}

// listPendingDamage lists a player their combatant's damage left waiting that they may know of (RN-10); the master, the whole fight's (#1623).
func (s *Service) listPendingDamage(ctx context.Context, m authz.Membership, res *playv1.GetTurnOptionsResponse, d *encounterData, v combatViewer, who playdb.Combatant) error {
	open, err := s.queries.ListOpenPendingDamages(ctx, d.enc.ID)
	if err != nil {
		return s.dbError(ctx, "list the pending damage", err)
	}
	cs, err := withAttackers(ctx, s.queries, d.enc.ID, d.cs, open...)
	if err != nil {
		return s.dbError(ctx, "list who made the pending damage", err)
	}
	for _, p := range open {
		attacker, _ := combatantByID(cs, conv.OrZero(p.AttackerID))
		if v.listsDamageOf(attacker, who) && pendingVisible(p, d.cs, v) {
			res.PendingDamages = append(res.PendingDamages, s.pendingView(ctx, m.CampaignID, p, cs, v))
		}
	}
	if !v.master {
		return s.nameActions(ctx, m.CampaignID, v, res.PendingDamages...) // the attacker's player gets the open ones alone (RN-10)
	}
	p, listed, err := s.takeOutListing(ctx, d, who)
	if err != nil {
		return s.dbError(ctx, "list the damage a take-out could undo", err)
	}
	if listed {
		res.PendingDamages = append(res.PendingDamages, s.pendingView(ctx, m.CampaignID, p, d.cs, v))
	}
	if err := s.markInstantDeaths(ctx, m.CampaignID, d.cs, v, res.PendingDamages...); err != nil {
		return err
	}
	return s.nameActions(ctx, m.CampaignID, v, res.PendingDamages...)
}

// listManeuverDice lists the weapon-attack table dice of a player's character (the ones RollAttack takes as
// maneuver_key), each with the uses left of its resource pool; a die with none left stays listed. Nothing for
// an NPC.
func (s *Service) listManeuverDice(ctx context.Context, who playdb.Combatant, reads *turnReads) ([]*playv1.ManeuverDieOption, error) {
	if who.Kind != kindPlayer || !backedByCharacter(who) {
		return nil, nil
	}
	sheet, err := reads.sheetOf(ctx)
	if err != nil {
		return nil, s.dbError(ctx, "read the character's maneuver dice", err)
	}
	dice := slices.DeleteFunc(slices.Clone(sheet.Traits.Maneuvers), func(m link.Maneuver) bool {
		return !m.Fits(rules.ManeuverAttack, "", "")
	})
	if len(dice) == 0 {
		return nil, nil
	}
	vit, err := reads.vitalsOf(ctx)
	if err != nil {
		return nil, s.dbError(ctx, "read the character's resources", err)
	}
	names := map[string]string{}
	for _, r := range vit.GetResources() {
		names[r.GetKey()] = r.GetNamePt()
	}
	out := make([]*playv1.ManeuverDieOption, 0, len(dice))
	for _, m := range dice {
		left, _ := vitalsdiff.PoolLeft(vit, m.Resource)
		out = append(out, &playv1.ManeuverDieOption{
			Die: &rulesv1.RollDie{
				Key: m.Key, NamePt: m.NamePT, Applies: m.Applies, Sides: clamp32(m.Sides, 0, 100), Resource: m.Resource,
				Targets: m.Targets, Ability: m.Ability, TextPt: m.TextPT,
			},
			ResourceNamePt: names[m.Resource],
			UsesLeft:       max(left, 0),
		})
	}
	return out, nil
}

// targetScope says where an attack's targets are listed: in a theatre (no grid), and whether the attack is a spell attack,
// which may take its own caster (SRD 5.1, Targeting Yourself: a cantrip's line or a creature's Spell Attack action).
type targetScope struct{ theatre, ownCaster bool }

// choosesNobody says the target lists of c are empty: on a map, it has no square.
func choosesNobody(theatre bool, c playdb.Combatant) bool {
	return !theatre && !placed(c)
}

// targetsFor lists who the combatant's attack of the given reach can target,
// as the viewer sees them: not itself (but for a spell attack, which may take its caster), not a defeated one, not a hidden one
// for a player (RN-10), in turn order, each with the distance and whether it
// is too far. In a combat without a grid (theatre) there is no distance and
// nothing is too far: every combatant the rules allow is a target, and the master
// judges the reach (RN-25).
func targetsFor(terrain grid.Terrain, cs []playdb.Combatant, attacker playdb.Combatant, v combatViewer, reach int32, scope targetScope) []*playv1.TargetInReach {
	pool := coverPool(cs, v)
	var out []*playv1.TargetInReach
	for _, t := range cs {
		if choosesNobody(scope.theatre, attacker) || (t.ID == attacker.ID && !scope.ownCaster) || t.Defeated || !v.sees(t) {
			continue
		}
		cover := coverAgainst(terrain, attacker, t, pool)
		target := withCover(&playv1.TargetInReach{CombatantId: t.ID, Label: t.Label, State: stateOf(t)}, cover)
		target.Untargetable = cover.total()
		if scope.theatre {
			out = append(out, target)
			continue
		}
		if dist, ok := distanceFt(pool, attacker, t); ok {
			target.DistanceFt = &dist
			target.TooFar = dist > reach
		} else {
			target.TooFar = !v.master // a player cannot attack what has no square (RollAttack)
		}
		out = append(out, target)
	}
	return out
}

// withCover puts the cover a target has against the attacker on its list entry.
func withCover(t *playv1.TargetInReach, cv coverView) *playv1.TargetInReach {
	t.Cover, t.CoverSource = apiwords.CoverDegree(cv.key()), cv.source
	return t
}
