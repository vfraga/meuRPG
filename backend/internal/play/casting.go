package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/play/castrow"
	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/shaping"
)

// Casting outside a combat (SRD 5.1, "Spellcasting"): rituals, spells that take
// minutes or hours, healing between fights and the spells that last. The rules are
// package rules's (casting time, rituals, durations) and the sheet's reads are
// CombatRoster's (OutsideSpell, CastingOptions); this file records the casts in
// spell_casts and applies what the server knows how to apply. The combat has its own
// CastSpell (combat_spells.go): a character that is in a combat casts there.

// The kinds of session event the casts write (migration 00196). Their payloads hold
// ids and numbers only.
const (
	eventSpellCastOutside     = "spell_cast_outside"
	eventSpellCastStarted     = "spell_cast_started"
	eventSpellCastFinished    = "spell_cast_finished"
	eventSpellCastInterrupted = "spell_cast_interrupted"
	eventSpellCastEnded       = "spell_cast_ended"
)

// The states and endings of a cast, as spell_casts keeps them.
const (
	castCasting = "casting"
	castActive  = "active"
	castEnded   = "ended"
	castFailed  = "failed"

	endInstant       = "instant"
	endDismissed     = "dismissed"
	endConcentration = "concentration"
	endRest          = "rest"
	endInterrupted   = "interrupted"
	endCasterGone    = "caster_gone"
)

// What a cast did to a target, as spell_casts keeps it.
const (
	castHeal      = link.EffectHeal
	castTempHP    = link.EffectTempHP
	castMaxHP     = link.EffectMaxHP
	castArmor     = link.EffectArmorClass
	castNarrated  = link.EffectNarrated
	maxCastsShown = 100 // the log of ListSpellCasts
)

// castTarget is what a cast did to one target. It is stored with the cast.
type castTarget = castrow.Target

// castEvent is the payload of the session events the casts write.
type castEvent struct {
	CastID string `json:"cast_id"`
	Caster string `json:"caster"`
	Key    string `json:"key"`
	// Secret says the master alone reads the cast.
	Secret bool     `json:"secret,omitempty"`
	Slot   *slotRef `json:"slot,omitempty"`
	Ritual bool     `json:"ritual,omitempty"`
	// Minutes is how long the casting takes.
	Minutes   int32        `json:"minutes,omitempty"`
	Targets   []castTarget `json:"targets,omitempty"`
	Ended     []string     `json:"ended,omitempty"`
	Created   []string     `json:"created,omitempty"`
	Dismissed []string     `json:"dismissed,omitempty"`
	Reason    string       `json:"reason,omitempty"`
	// RulesPassed are the rules the master went past in the cast, on the event that records it; the breaker is the caster.
	RulesPassed []playv1.MasterRule `json:"rules_passed,omitempty"`
	// CoverUnknown says the caster's player does not know the total cover of RulesPassed, and reads the rules without it.
	CoverUnknown bool `json:"cover_unknown,omitempty"`
}

func readCastEvent(payload []byte) (castEvent, error) {
	var ev castEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return castEvent{}, fmt.Errorf("read the cast event: %w", err)
	}
	return ev, nil
}

// errCasting is CastingService's failed_precondition, with the CastingBlocked detail
// that tells the app why.
func errCasting(reason playv1.CastingBlockedReason, msg string, edit ...func(*playv1.CastingBlocked)) error {
	err := connect.NewError(connect.CodeFailedPrecondition, errors.New(msg))
	blocked := &playv1.CastingBlocked{Reason: reason}
	for _, e := range edit {
		e(blocked)
	}
	if detail, detailErr := connect.NewErrorDetail(blocked); detailErr == nil {
		err.AddDetail(detail)
	}
	return err
}

func errCastNotFound() error {
	return connect.NewError(connect.CodeNotFound, errors.New("cast not found"))
}

func badCast(msg string) error { return connect.NewError(connect.CodeInvalidArgument, errors.New(msg)) }

// castRoll is how the dice of a cast come: in the app, or the sum of physical dice.
func castRoll(inApp *bool, poolSum *int32) (rollInput, bool, error) {
	switch {
	case inApp != nil && *inApp:
		return rollInput{inApp: true}, true, nil
	case inApp != nil:
		return rollInput{}, false, badCast("roll_in_app must be true")
	case poolSum != nil:
		return rollInput{typed: int(*poolSum), pool: true}, true, nil
	}
	return rollInput{}, false, nil
}

// castGuard is who is casting and the characters it is about, read in the
// transaction.
type castGuard struct {
	caster  link.Character
	targets []link.Character
	// stage are the NPCs on the stage now.
	stage map[string]bool
	// secret says a character the players do not see is in the cast.
	secret bool
}

// stageMap is the NPCs on the stage of the session: a player never learns an NPC's
// character ID (RN-20), so what a player names an NPC by is its place on the stage.
type stageMap struct {
	// byChar maps a character ID to its place's ID, and byEntry the other way.
	byChar, byEntry map[string]string
}

// stageViewer is the user whose sight of the stage counts: a player's, "" for the master.
func stageViewer(m authz.Membership) string {
	if m.Role == authz.RoleMaster {
		return ""
	}
	return m.UserID
}

// stageMapOf reads the stage of the session as the players see it: an NPC hidden from them is not on it
// (its casts are secret and it is no target a player can pick, RN-10). A player out of a scene open to only
// some players (userID) sees no stage at all; an empty userID is the master's.
func stageMapOf(ctx context.Context, q *playdb.Queries, sessionID, userID string) (stageMap, error) {
	if userID != "" {
		reads, err := q.PlayerReadsScene(ctx, playdb.PlayerReadsSceneParams{SessionID: sessionID, UserID: userID})
		if err != nil {
			return stageMap{}, fmt.Errorf("read who is in the scene: %w", err)
		}
		if !reads {
			return stageMap{byChar: map[string]string{}, byEntry: map[string]string{}}, nil
		}
	}
	rows, err := q.ListShownStage(ctx, sessionID)
	if err != nil {
		return stageMap{}, fmt.Errorf("list the stage: %w", err)
	}
	out := stageMap{byChar: make(map[string]string, len(rows)), byEntry: make(map[string]string, len(rows))}
	for _, r := range rows {
		out.byChar[r.CharacterID], out.byEntry[r.ID] = r.ID, r.CharacterID
	}
	return out, nil
}

// hiddenNPCsOf reads the NPCs on the stage the master hid from the players.
func hiddenNPCsOf(ctx context.Context, q *playdb.Queries, sessionID string) (map[string]bool, error) {
	rows, err := q.ListStage(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list the stage: %w", err)
	}
	out := map[string]bool{}
	for _, r := range rows {
		if r.Hidden {
			out[r.CharacterID] = true
		}
	}
	return out, nil
}

// stageOf reads the NPCs the players see on the stage of the session.
func stageOf(ctx context.Context, q *playdb.Queries, sessionID, userID string) (map[string]bool, error) {
	sm, err := stageMapOf(ctx, q, sessionID, userID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(sm.byChar))
	for id := range sm.byChar {
		out[id] = true
	}
	return out, nil
}

// inCombat says the character is a combatant of the session's combat that is not ended.
func (s *Service) inCombat(ctx context.Context, q *playdb.Queries, sessionID, characterID string) (bool, error) {
	_, cs, found, err := openCombatants(ctx, q, sessionID)
	if err != nil || !found {
		return false, err
	}
	// A defeated combatant still counts; a dismissed one does not.
	return slices.ContainsFunc(cs, func(o playdb.Combatant) bool { return o.CharacterID == characterID && !o.Dismissed }), nil
}

// guardCast reads the caster and the targets of a cast and checks who may cast for
// whom and pick whom (RN-10). The caster is a player's character (its player or the
// master casts) or an NPC (the master). A player picks the player characters and the
// NPCs on the stage; the master any living character but the NPCs kept for monsters.
// A character the caller may not pick is not found, as one that does not exist.
func (s *Service) guardCast(ctx context.Context, c *combatTx, m authz.Membership, casterID string, targetIDs []string) (castGuard, error) {
	g := castGuard{}
	sm, err := stageMapOf(ctx, c.q, c.session.ID, stageViewer(m))
	if err != nil {
		return g, err
	}
	targetIDs, viaStage := namedOnStage(sm, m.Role == authz.RoleMaster, targetIDs)
	ids := append([]string{casterID}, targetIDs...)
	chars, err := s.roster.CombatCharacters(ctx, c.tx, m.CampaignID, ids)
	if err != nil {
		return g, err
	}
	byID := make(map[string]link.Character, len(chars))
	for _, ch := range chars {
		byID[ch.ID] = ch
	}
	g.stage = make(map[string]bool, len(sm.byChar))
	for id := range sm.byChar {
		g.stage[id] = true
	}
	caster, ok := byID[casterID]
	if !ok || caster.CombatOnly {
		return g, errCharacterNotFound()
	}
	if err := mayCastFor(caster, m); err != nil {
		return g, err
	}
	g.caster = caster
	g.secret = !caster.Player && !g.stage[caster.ID]
	err = g.pickTargets(byID, targetIDs, viaStage, m.Role == authz.RoleMaster)
	return g, err
}

// namedOnStage turns what a player named an NPC by, its place on the stage, into the NPC's character
// ID (the character ID of an NPC is the master's, RN-20, and a player who sends it gets what a made-up
// one gets). It returns the IDs and which of them came through the stage. The master names characters.
func namedOnStage(sm stageMap, master bool, targetIDs []string) ([]string, map[string]bool) {
	viaStage := map[string]bool{}
	if master {
		return targetIDs, viaStage
	}
	targetIDs = slices.Clone(targetIDs)
	for i, id := range targetIDs {
		if ch, ok := sm.byEntry[id]; ok {
			targetIDs[i], viaStage[ch] = ch, true
		}
	}
	return targetIDs, viaStage
}

// mayCastFor checks the caller may cast for the character: its player or the master for a player's
// character, the master alone for an NPC (RN-10; a player's NPC is not found).
func mayCastFor(caster link.Character, m authz.Membership) error {
	master := m.Role == authz.RoleMaster
	switch {
	case caster.Player && !master && caster.PlayerUserID != m.UserID:
		return connect.NewError(connect.CodePermissionDenied, errors.New("only the character's player or the master may cast for it"))
	case !caster.Player && !master:
		return errCharacterNotFound() // an NPC is not a player's to cast for (RN-10)
	}
	return nil
}

// pickTargets adds the characters the cast is aimed at to the guard, and says the cast is secret when
// the master aims at an NPC the players do not see.
func (g *castGuard) pickTargets(byID map[string]link.Character, targetIDs []string, viaStage map[string]bool, master bool) error {
	for _, id := range targetIDs {
		t, ok := byID[id]
		if !ok || t.CombatOnly || (!t.Player && !master && !viaStage[t.ID]) {
			return errCharacterNotFound()
		}
		if !t.Player && !g.stage[t.ID] {
			g.secret = true // the master aims at an NPC the players do not see
		}
		g.targets = append(g.targets, t)
	}
	return nil
}

// CastSpellOutsideCombat implements playv1connect.CastingServiceHandler.
func (s *Service) CastSpellOutsideCombat(
	ctx context.Context,
	req *connect.Request[playv1.CastSpellOutsideCombatRequest],
) (*connect.Response[playv1.CastSpellOutsideCombatResponse], error) {
	if err := refuseConfirmed(ctx, req.Msg); err != nil {
		return nil, err
	}
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	key, err := parseKey(req.Msg.GetIdempotencyKey())
	if err != nil {
		return nil, err
	}
	in, err := readCastRequest(req.Msg)
	if err != nil {
		return nil, err
	}
	var made castOutcome
	res, err := s.writeOutside(ctx, combatWrite{
		m: m, key: key, hash: idem.Hash(req.Msg), kind: eventSpellCastOutside, altKind: eventSpellCastStarted,
	}, func(c *combatTx) (any, error) {
		made = castOutcome{}
		out, err := s.castOutside(ctx, c, m, req.Msg, in)
		if err != nil {
			return nil, err
		}
		made = out
		return out.ev, nil
	})
	if err != nil {
		return nil, s.dbError(ctx, "cast a spell outside a combat", err)
	}
	return s.castAnswer(ctx, m, res, made, func(cast *playv1.OutsideCast, vitals []*playv1.CharacterVitals, o castEvent) *playv1.CastSpellOutsideCombatResponse {
		return &playv1.CastSpellOutsideCombatResponse{
			Cast: cast, Vitals: vitals, CreatureIds: o.Created, DismissedCreatureIds: o.Dismissed, EndedCastIds: o.Ended,
		}
	})
}

// castOutside is the write of CastSpellOutsideCombat, in the transaction: it checks the cast, records
// it, and either takes effect at once or starts a casting that takes time.
func (s *Service) castOutside(ctx context.Context, c *combatTx, m authz.Membership, msg *playv1.CastSpellOutsideCombatRequest, in castRequest) (castOutcome, error) {
	plan, err := s.planOutside(ctx, c, m, msg, in)
	if err != nil {
		return castOutcome{}, err
	}
	// The range is asked here, at the start of a casting that takes time too: finishing it asks nothing.
	if err := c.settleRules(ctx, plan.g.caster.ID, msg.GetConfirmedRules()); err != nil {
		return castOutcome{}, err
	}
	long := plan.minutes > 0
	spent, err := s.spendGrantUse(ctx, c, plan)
	if err != nil {
		return castOutcome{}, err
	}
	var closed earlierConcentration
	if long {
		// Casting takes the caster's concentration from the start (SRD 5.1, "Longer Casting Times"). The old one ends first:
		// a caster has one concentrating cast at a time, and the new row is that one.
		if closed.ended, closed.dismissed, closed.vitals, err = s.endOtherConcentration(ctx, c, plan.g.caster, ""); err != nil {
			return castOutcome{}, err
		}
	}
	if plan.row, err = s.insertCast(ctx, c, m, plan, long); err != nil {
		return castOutcome{}, err
	}
	if long {
		if err := s.endOnSpellCast(ctx, c, stub(plan.g.caster), plan.osp.FeatureSummon); err != nil {
			return castOutcome{}, err
		}
		made, err := s.startLongCast(ctx, c, plan, closed)
		made.vitals = append(spent, made.vitals...)
		made.ev.RulesPassed = c.warn.Past()
		made.ev.CoverUnknown, _ = c.warn.CoverWithheld()
		return made, err
	}
	out, err := s.takeEffect(ctx, c, m, plan)
	if err != nil {
		return castOutcome{}, err
	}
	out.vitals = append(spent, out.vitals...)
	out.guard = plan.g
	out.ev.RulesPassed = c.warn.Past()
	out.ev.CoverUnknown, _ = c.warn.CoverWithheld()
	c.characterID = &plan.g.caster.ID
	return out, nil
}

// spendGrantUse spends the use a cast through a limited grant costs: one of the grant's resource,
// refused with NO_USES when none is left. Outside a combat an NPC's cast spends no use and no slot; nothing is
// spent for a spell of the classes, an at-will grant or a cast with a slot (a feature's summon pays its slot here).
func (s *Service) spendGrantUse(ctx context.Context, c *combatTx, plan castPlan) ([]*playv1.CharacterVitals, error) {
	g := plan.grant
	if g == nil || g.AtWill || !plan.g.caster.Player {
		return nil, nil
	}
	if plan.slot != nil { // the slot pays where the use would (#874)
		v, err := s.spendSlot(ctx, c, plan.g.caster.ID, *plan.slot, 1)
		return []*playv1.CharacterVitals{v}, err
	}
	v, err := s.spendResource(ctx, c, plan.g.caster.ID, g.Resource, int32(min(max(g.Cost, 1), math.MaxInt32)))
	if err != nil {
		return nil, grantUseError(err)
	}
	return []*playv1.CharacterVitals{v}, nil
}

// grantUseError turns the combat's "no uses left" into the casting's.
func grantUseError(err error) error {
	if ce, ok := errors.AsType[*connect.Error](err); ok {
		for _, d := range ce.Details() {
			if blocked, derr := d.Value(); derr == nil {
				if eb, ok := blocked.(*playv1.EncounterBlocked); ok && eb.GetReason() == playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_USES {
					return errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_NO_USES, "the grant has no use left")
				}
			}
		}
	}
	return err
}

// planOutside reads the caster and the targets, plans the cast against the sheet and checks
// everything the request asks for, before the cast is written.
func (s *Service) planOutside(ctx context.Context, c *combatTx, m authz.Membership, msg *playv1.CastSpellOutsideCombatRequest, in castRequest) (castPlan, error) {
	g, err := s.guardCast(ctx, c, m, in.casterID, in.targetIDs)
	if err != nil {
		return castPlan{}, err
	}
	if err := s.mayCastNow(ctx, c, g.caster); err != nil {
		return castPlan{}, err
	}
	plan, err := s.planCast(ctx, c, m, g, in, msg.GetSlot())
	if err != nil {
		return castPlan{}, err
	}
	plan.in, plan.rolled, plan.pick, plan.beyond = in.roll, in.rolled, msg.GetSummon(), in.beyond
	if plan.ability, err = s.abilityChoiceOf(ctx, c, in.spell, msg.GetAbilityKey()); err != nil {
		return castPlan{}, err
	}
	if plan.mend, err = s.mendPicked(ctx, c, g.caster.ID, in.creature); err != nil {
		return castPlan{}, err
	}
	if _, err = s.conditionPickOf(ctx, c, in.spell, msg.GetConditionKey()); err != nil { // nothing holds it outside a fight: the master narrates the save
		return castPlan{}, err
	}
	if err := s.checkOutsideCast(ctx, c, m, plan); err != nil {
		return castPlan{}, err
	}
	err = s.pickWeaponOutside(ctx, c, m, &plan, msg.GetWeaponKey())
	return plan, err
}

// checkOutsideCast checks the targets, the reach, the cover and, for a cast that takes effect at once, what
// the spell needs from the request.
func (s *Service) checkOutsideCast(ctx context.Context, c *combatTx, m authz.Membership, plan castPlan) error {
	if err := s.checkNotAHitSpell(ctx, c, plan); err != nil {
		return err
	}
	long := plan.minutes > 0
	if long && plan.pick != nil {
		return badCast("summon goes in FinishCast for a spell that takes time")
	}
	if err := s.checkCastTargets(ctx, c, m, plan); err != nil {
		return err
	}
	if err := s.checkOnMap(ctx, c, m, plan); err != nil {
		return err
	}
	if err := s.castOnTheDying(ctx, c, plan, false); err != nil { // before anything is spent
		return err
	}
	if long {
		return nil
	}
	return s.checkCastInput(ctx, c, m, plan)
}

// checkNotAHitSpell refuses a spell that adds damage to the caster's weapon hits (a weapon_hit_damage): its effect
// is spent on the hits of a combat, and a character outside one has no hit to spend it on.
func (s *Service) checkNotAHitSpell(ctx context.Context, c *combatTx, plan castPlan) error {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	if def, ok := content.CombatSpellEffect(plan.spell); ok {
		if _, hits := effectmods.HitModifier(def.Modifiers); hits {
			return connect.NewError(connect.CodeFailedPrecondition, errors.New("this spell adds damage to weapon hits and works only in a combat"))
		}
	}
	return nil
}

// insertCast writes the cast's row, in the casting state.
func (s *Service) insertCast(ctx context.Context, c *combatTx, m authz.Membership, plan castPlan, long bool) (playdb.SpellCast, error) {
	scene, err := sceneNow(ctx, c)
	if err != nil {
		return playdb.SpellCast{}, err
	}
	row, err := c.q.InsertSpellCast(ctx, playdb.InsertSpellCastParams{
		CampaignID: m.CampaignID, GameSessionID: c.session.ID, CasterID: plan.g.caster.ID, SpellKey: plan.spell, Ritual: plan.ritual,
		SlotLevel: castSlotLevel(plan.slot), SlotPact: plan.slot != nil && plan.slot.Pact, Status: castCasting, Concentrating: long,
		CastingMinutes: clamp32(plan.minutes, 0, 1_000_000), Lasts: plan.osp.Lasts,
		DurationSeconds: castrow.Duration(plan.osp), RestEnds: castrow.Rest(plan.osp), Secret: plan.g.secret, StartedAt: c.now, GrantSource: plan.grant.SourceOf(), Audience: castrow.AtCast(scene),
	})
	if err != nil {
		return playdb.SpellCast{}, fmt.Errorf("insert the cast: %w", err)
	}
	return row, nil
}

// earlierConcentration is what ending a caster's concentration changed: the casts it ended, the creatures it sent away and
// the vitals it touched.
type earlierConcentration struct {
	ended, dismissed []string
	vitals           []*playv1.CharacterVitals
}

// startLongCast starts a casting that takes time: it keeps the chosen targets for ConfirmCastTimePassed. The caster's
// concentration was taken from the start by the caller, before the row was written: closed is what that ended.
func (s *Service) startLongCast(ctx context.Context, c *combatTx, plan castPlan, closed earlierConcentration) (castOutcome, error) {
	g, row := plan.g, plan.row
	// The targets chosen now are the ones ConfirmCastTimePassed takes effect on.
	chosen := make([]castTarget, 0, len(g.targets))
	for _, t := range g.targets {
		chosen = append(chosen, castTarget{ID: t.ID})
	}
	if plan.mend != nil {
		chosen = append(chosen, castrow.Chosen(*plan.mend))
	}
	body, err := json.Marshal(chosen)
	if err != nil {
		return castOutcome{}, fmt.Errorf("encode the cast's targets: %w", err)
	}
	if err := c.q.SetSpellCastTargets(ctx, playdb.SetSpellCastTargetsParams{ID: row.ID, Targets: body}); err != nil {
		return castOutcome{}, fmt.Errorf("keep the cast's targets: %w", err)
	}
	row.Targets = body
	c.castsTold(row)
	ended, dismissed := closed.ended, closed.dismissed
	made := castOutcome{row: row, ended: ended, dismissed: dismissed, vitals: closed.vitals, guard: g}
	made.ev = castEvent{
		CastID: row.ID, Caster: g.caster.ID, Key: plan.spell, Secret: g.secret, Slot: plan.slot, Ritual: plan.ritual,
		Minutes: clamp32(plan.minutes, 0, 1_000_000), Ended: ended, Dismissed: dismissed,
	}
	c.kind, c.characterID = eventSpellCastStarted, &g.caster.ID
	return made, nil
}

// castSlotLevel is the slot level a cast records: 0 without a slot.
func castSlotLevel(slot *slotRef) int32 {
	if slot == nil {
		return 0
	}
	return slot.Level
}

// sceneNow is the scene of the session as the audience of a cast reads it (castrow.Scene).
func sceneNow(ctx context.Context, c *combatTx) (castrow.Scene, error) {
	in, err := sceneViewersOf(ctx, c.q, c.session)
	return castrow.Scene{Open: c.session.OpenScenePointID != nil, Everyone: in.all, Players: in.users}, err
}

// castOutcome is what a change to a cast leaves for the handler: the cast as stored,
// the characters it changed and who it touched.
type castOutcome struct {
	row                       playdb.SpellCast
	vitals                    []*playv1.CharacterVitals
	ended, created, dismissed []string
	targets                   []castTarget
	guard                     castGuard
	reason                    string
	// ev is the payload of the session event the change wrote.
	ev castEvent
}

// event is the payload of the cast's session event.
func (o castOutcome) event() castEvent {
	return castEvent{
		CastID: o.row.ID, Caster: o.row.CasterID, Key: o.row.SpellKey, Secret: o.row.Secret, Ritual: o.row.Ritual,
		Slot: slotOfRow(o.row), Minutes: o.row.CastingMinutes, Targets: castrow.Nameless(o.targets), Ended: o.ended, Created: o.created,
		Dismissed: o.dismissed, Reason: o.reason,
	}
}

func slotOfRow(r playdb.SpellCast) *slotRef {
	if r.SlotLevel == 0 {
		return nil
	}
	return &slotRef{Level: r.SlotLevel, Pact: r.SlotPact}
}

// mayCastNow checks the caster is not in a combat (it casts there), is not in a beast
// form and has no cast going.
func (s *Service) mayCastNow(ctx context.Context, c *combatTx, caster link.Character) error {
	if caster.ArmorUntrained {
		return errCastingArmorNotProficient()
	}
	if caster.Player {
		now, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, caster.ID)
		if err != nil {
			return err
		}
		if err := noSpellsIn(now, caster.CastsInBeastForm); err != nil { // no spells in a beast form (MR-037)
			return err
		}
	}
	fighting, err := s.inCombat(ctx, c.q, c.session.ID, caster.ID)
	if err != nil {
		return err
	}
	if fighting {
		return errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_IN_COMBAT, "the character is in a combat: cast the spell there")
	}
	live, err := c.q.ListLiveSpellCastsOfCaster(ctx, caster.ID)
	if err != nil {
		return fmt.Errorf("list the caster's casts: %w", err)
	}
	if slices.ContainsFunc(live, func(r playdb.SpellCast) bool { return r.Status == castCasting }) {
		return errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_CAST_IN_PROGRESS, "the character is already casting a spell: finish it or interrupt it first")
	}
	return nil
}

// castPlan is a cast once checked: who, what, with which slot.
type castPlan struct {
	mend   *link.Creature // the creature Mending mends, nil for none
	g      castGuard
	osp    link.OutsideSpell
	spell  string
	ritual bool
	slot   *slotRef
	// grant is the granted_spell effect the cast goes through; nil for a spell of the
	// character's classes. A cast with a grant and no slot spends a use of the grant's resource.
	grant   *link.OutsideGrant
	minutes int
	in      rollInput
	rolled  bool
	pick    *playv1.SummonChoice
	// ability is the ability an Enhance Ability is cast for (ability_key).
	ability string
	row     playdb.SpellCast
	// beyond marks, by position of g.targets, the targets the player says are beyond the spell's reach.
	beyond reach.Marks
}

// planCast checks the spell and the slot against the caster's sheet: the spell is one
// it can cast, the slot a free one of at least the spell's level, the ritual one the
// caster's class casts as a ritual, and works out how long the casting takes
// (SRD 5.1, "Rituals" and "Casting Time").
func (s *Service) planCast(ctx context.Context, c *combatTx, m authz.Membership, g castGuard, req castRequest, in *playv1.SpellSlot) (castPlan, error) {
	spellKey, ritual := req.spell, req.ritual
	slotLevel := int(in.GetLevel())
	osp, err := s.roster.OutsideSpell(ctx, c.tx, m.CampaignID, g.caster.ID, spellKey, slotLevel)
	if err != nil {
		if connect.CodeOf(err) == connect.CodeNotFound {
			return castPlan{}, badCast("spell_key is not one of the caster's spells")
		}
		return castPlan{}, err
	}
	plan := castPlan{g: g, osp: osp, spell: spellKey, ritual: ritual}
	if req.grantedBy != "" {
		return s.planGranted(ctx, c, m, plan, req.grantedBy, in)
	}
	switch {
	case ritual:
		err = plan.planRitual()
	case !osp.Prepared:
		err = badCast("spell_key is not one of the caster's spells")
	case osp.Spell.Level == 0:
		err = plan.planCantrip(in)
	default:
		err = plan.planSlotted(in)
	}
	return plan, err
}

// planGranted plans a cast through a granted_spell effect. The spell is cast at the grant's cast level (its own
// when it sets none) with no slot, spending a use of the grant's resource unless it is at will; with a slot it is
// the grant's only if it allows one, and nothing is spent but the slot. A grant that is only for rituals casts as
// a ritual and nothing else.
func (s *Service) planGranted(ctx context.Context, c *combatTx, m authz.Membership, plan castPlan, source string, in *playv1.SpellSlot) (castPlan, error) {
	i := slices.IndexFunc(plan.osp.Grants, func(g link.OutsideGrant) bool { return g.Source == source })
	if i < 0 {
		return plan, badCast("granted_by is not a grant of this spell")
	}
	grant := plan.osp.Grants[i]
	plan.grant = &grant
	if err := plan.checkGrantMode(grant); err != nil {
		return plan, err
	}
	level := plan.osp.Spell.Level
	readAt := grant.LevelOr(level)
	if in != nil && !plan.ritual && !plan.osp.FeatureSummon { // a slot casts it at the slot's level
		readAt = int(in.GetLevel())
	}
	sp, err := s.roster.GrantedCombatSpell(ctx, c.tx, m.CampaignID, plan.g.caster.ID, plan.spell, source, readAt, "")
	if err != nil {
		return plan, err
	}
	plan.osp.Spell = sp
	switch {
	case plan.ritual:
		if !plan.osp.Ritual {
			return plan, errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_NOT_A_RITUAL, "this spell does not have the ritual tag")
		}
		plan.minutes = plan.osp.RitualMinutes
	case in != nil && sp.FeatureSummon: // the slot pays in place of the use (#874)
		plan.slot, plan.minutes = &slotRef{Level: in.GetLevel(), Pact: in.GetPact()}, plan.osp.CastMinutes
		return plan, slotPays(sp.SlotMinLevel, in, grant.UsesLeft, grant.Cost)
	case in != nil:
		err = plan.planGrantedSlot(grant, level, in)
		return plan, err
	default:
		plan.minutes = plan.osp.CastMinutes
	}
	if !grant.Ready {
		return plan, errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_NO_USES, "the grant has no use left")
	}
	return plan, nil
}

// checkGrantMode refuses a cast the grant does not allow: a summoning spell (except a feature's summon, which only
// its grant casts), or a ritual cast against a grant that is (or is not) for rituals only.
func (p *castPlan) checkGrantMode(grant link.OutsideGrant) error {
	if p.osp.Effect == link.EffectSummon && !p.osp.FeatureSummon {
		return badCast("a summoning spell is cast with the character's classes, not through a grant")
	}
	if p.ritual != grant.RitualOnly {
		if grant.RitualOnly {
			return badCast("this grant casts the spell only as a ritual")
		}
		return badCast("this grant does not cast the spell as a ritual")
	}
	return nil
}

// planGrantedSlot plans a granted spell cast with a slot, when the grant allows one: the slot
// spends no use of the grant.
func (p *castPlan) planGrantedSlot(grant link.OutsideGrant, level int, in *playv1.SpellSlot) error {
	if level == 0 {
		return badCast("a cantrip is cast with no slot")
	}
	if !grant.AlsoWithSlot {
		return badCast("this grant does not cast the spell with a slot")
	}
	p.grant = nil // a slot spends no use
	return p.planSlotted(in)
}

// planRitual plans a ritual: it spends no slot and cannot be cast at a higher level.
func (p *castPlan) planRitual() error {
	if !p.osp.Ritual {
		return errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_NOT_A_RITUAL, "this spell does not have the ritual tag")
	}
	if !p.osp.CanRitual {
		return errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_CLASS_CANNOT_RITUAL, "the character cannot cast this spell as a ritual")
	}
	p.minutes = p.osp.RitualMinutes
	return nil
}

// planCantrip plans a cantrip: it is cast with no slot.
func (p *castPlan) planCantrip(in *playv1.SpellSlot) error {
	if in != nil {
		return badCast("a cantrip is cast with no slot")
	}
	p.minutes = p.osp.CastMinutes
	return nil
}

// planSlotted plans a spell cast with a slot: one of at least the spell's level that the caster has free.
func (p *castPlan) planSlotted(in *playv1.SpellSlot) error {
	if in == nil || in.GetLevel() < int32(p.osp.Spell.Level) || in.GetLevel() > 9 { //nolint:gosec // a spell level is 1 to 9
		return badCast("slot must be a spell slot of at least the spell's level")
	}
	i := slices.IndexFunc(p.osp.Slots, func(sl link.CastSlot) bool { return sl.Level == int(in.GetLevel()) && sl.Pact == in.GetPact() })
	if i < 0 {
		return badCast("slot is not one the caster has free")
	}
	p.slot = &slotRef{Level: in.GetLevel(), Pact: in.GetPact()}
	p.minutes = p.osp.CastMinutes
	return nil
}

// checkCastTargets checks how many targets the spell takes: a player is held to the number and the master's cast past it
// is noted (checkCount); a spell that reaches only the caster takes the caster by itself.
func (s *Service) checkCastTargets(_ context.Context, c *combatTx, m authz.Membership, plan castPlan) error {
	sp := plan.osp.Spell
	switch {
	case plan.osp.Effect == link.EffectSummon && !plan.osp.NPC:
		if len(plan.g.targets) > 0 {
			return badCast("a summoning spell takes no targets: the creatures appear next to the caster")
		}
	case sp.SelfOnly():
		if slices.ContainsFunc(plan.g.targets, func(t link.Character) bool { return t.ID != plan.g.caster.ID }) {
			return badCast("this spell reaches the caster alone: leave the targets out")
		}
	default:
		if !sp.Area && len(plan.g.targets) == 0 && (plan.osp.Effect != link.EffectNarrated || sp.Picked) {
			return badCast("this spell needs a target")
		}
		limit := sp.MaxTargetsAt(levelOf(plan))
		refusal := badCast(fmt.Sprintf("this spell takes at most %d targets with this slot", limit))
		return checkCount(&c.warn, viewerOf(m), plan.g.caster.ID, len(plan.g.targets), limit, refusal)
	}
	return nil
}

// checkCastInput checks what a spell that takes effect needs from the request: the
// dice of a spell that rolls them (RN-18), the summoning choice of a summoning spell
// and no armor on a Mage Armor target.
func (s *Service) checkCastInput(ctx context.Context, c *combatTx, m authz.Membership, plan castPlan) error {
	if plan.mend != nil {
		return s.mustRollPool(ctx, c.tx, m, plan.in, plan.rolled)
	}
	switch plan.osp.Effect {
	case link.EffectHeal, link.EffectTempHP:
		if shaping.RollsDice(plan.osp) {
			if err := s.mustRollPool(ctx, c.tx, m, plan.in, plan.rolled); err != nil {
				return err
			}
		}
	case link.EffectArmorClass:
		if err := s.checkNoArmor(ctx, c, m, plan); err != nil {
			return err
		}
	}
	if plan.pick != nil != (plan.osp.Effect == link.EffectSummon && !plan.osp.NPC) {
		return badCast("summon is for a summoning spell, and a summoning spell needs it")
	}
	return nil
}

// checkNoArmor checks no Mage Armor target wears armor.
func (s *Service) checkNoArmor(ctx context.Context, c *combatTx, m authz.Membership, plan castPlan) error {
	for _, t := range s.effectTargets(plan) {
		mage, err := s.roster.MageArmorAC(ctx, c.tx, m.CampaignID, t.ID)
		if err != nil {
			return err
		}
		if mage.Applies && mage.Wears {
			return errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_TARGET_WEARS_ARMOR, "Mage Armor asks for a creature that wears no armor")
		}
	}
	return nil
}

// effectTargets are the characters the server applies the spell's effect to: the
// player characters among the targets (an NPC keeps no hit points or armor class
// outside a combat), and the caster for a spell that reaches only the caster.
func (s *Service) effectTargets(plan castPlan) []link.Character {
	targets := plan.g.targets
	if len(targets) == 0 && plan.osp.Spell.SelfOnly() {
		targets = []link.Character{plan.g.caster}
	}
	return slices.DeleteFunc(slices.Clone(targets), func(t link.Character) bool { return !t.Player })
}

// castRequest is what a CastSpellOutsideCombat request says, checked for its shape.
type castRequest struct {
	casterID, spell string
	targetIDs       []string
	beyond          reach.Marks // the targets the player marks beyond reach (#1475)
	ritual, rolled  bool
	roll            rollInput
	// grantedBy is the source of the granted_spell effect that casts the spell ("" for a spell
	// of the character's classes).
	grantedBy string
	creature  string // the caster's creature Mending is aimed at
}

// readCastRequest checks the shape of a request: the ids, the spell, the targets (no more than
// the most a cast takes, none repeated) and the roll.
func readCastRequest(msg *playv1.CastSpellOutsideCombatRequest) (castRequest, error) {
	var in castRequest
	var ok bool
	if in.casterID, ok = uid.Canonical(msg.GetCasterCharacterId()); !ok {
		return in, errCharacterNotFound()
	}
	in.spell = msg.GetSpellKey()
	if in.spell == "" || len(in.spell) > 100 {
		return in, badCast("spell_key must name one of the caster's spells")
	}
	ids, marks, why := reach.ReadTargets(msg.GetTargetIds(), msg.GetBeyondReachIds(), maxSpellTargets, uid.Canonical)
	switch why {
	case "":
		in.targetIDs, in.beyond = ids, marks
	case reach.NotFound:
		return in, errCharacterNotFound()
	default:
		return in, badCast(why)
	}
	if in.creature, why = castrow.ReadCreature(in.spell, msg.GetTargetCreatureIds(), len(in.targetIDs)); why != "" {
		return in, badCast(why)
	}
	var inApp *bool
	var typed *int32
	switch roll := msg.GetRoll().(type) {
	case *playv1.CastSpellOutsideCombatRequest_RollInApp:
		inApp = &roll.RollInApp
	case *playv1.CastSpellOutsideCombatRequest_TypedSum:
		typed = &roll.TypedSum
	}
	var err error
	if in.roll, in.rolled, err = castRoll(inApp, typed); err != nil {
		return in, err
	}
	if in.ritual = msg.GetAsRitual(); in.ritual && msg.GetSlot() != nil {
		return in, badCast("a ritual is cast with no slot")
	}
	if in.grantedBy = msg.GetGrantedBy(); len(in.grantedBy) > maxSpellKeyLen {
		return in, badCast("granted_by must name the trait, feat or feature that grants the spell")
	}
	return in, nil
}
