package play

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/deathsave"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The fallen (RN-03, MR-014). A player's character at 0 hit
// points is "Caído": its turn starts with a death save due, and the turn waits
// for it. 10 or more is a success, less a failure, a natural 1 two failures, a
// natural 20 brings it back with 1 hit point. Three successes make it stable;
// three failures make it dying, and the master confirms the death: the engine
// never kills a character by itself. The counts live on the combatant (they stay
// when the combat ends, for the summary) and any healing above 0 resets them
// (changeVitals).

// deathSaveCall is what RollDeathSave reads from its request, checked.
type deathSaveCall struct {
	m           authz.Membership
	key         string
	encounterID string
	combatantID string
	in          rollInput
	msg         *playv1.RollDeathSaveRequest
}

// deathSaveOutcome is what the write of a death save leaves for the answer and the
// publishers after the commit.
type deathSaveOutcome struct {
	made   actionEvent
	vitals *playv1.CharacterVitals // after a natural 20
	viewer combatViewer
	held   *playv1.HeldRollOffer // the d20 was kept for a question: only the held roll is written
	// hookName is the name of the feature whose hook ran on this save.
	hookName string
}

// RollDeathSave implements playv1connect.CombatServiceHandler.
func (s *Service) RollDeathSave(
	ctx context.Context,
	req *connect.Request[playv1.RollDeathSaveRequest],
) (*connect.Response[playv1.RollDeathSaveResponse], error) {
	call, err := readDeathSaveRequest(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	out := deathSaveOutcome{viewer: viewerOf(call.m)}
	res, err := s.write(ctx, combatWrite{m: call.m, key: call.key, hash: idem.Hash(req.Msg), kind: eventDeathSaveRolled, encounterID: call.encounterID}, func(c *combatTx) (any, error) {
		out.vitals, out.held, out.hookName = nil, nil, ""
		return s.deathSaveWrite(ctx, c, call, &out)
	})
	if err != nil {
		return nil, s.dbError(ctx, "roll a death save", err)
	}
	if out.held != nil { // only the held roll was written: the question is the whole answer
		enc, err := s.finish(ctx, call.m, res, s.changed(call.m.CampaignID))
		if err != nil {
			return nil, err
		}
		return connect.NewResponse(&playv1.RollDeathSaveResponse{Encounter: enc, HeldRollOffer: out.held}), nil
	}
	ev, err := resultEvent(res, out.made)
	if err != nil {
		return nil, s.dbError(ctx, "read the death save", err)
	}
	enc, err := s.finish(ctx, call.m, res, func(ctx context.Context, d *encounterData) {
		s.publishEncounterChanged(ctx, call.m.CampaignID, d.enc)
		s.publishLogChanged(ctx, call.m.CampaignID, d.enc.ID, true) // a player is never hidden
		s.publishVitals(ctx, call.m.CampaignID, out.vitals)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.RollDeathSaveResponse{Encounter: enc, DeathSave: deathSaveProto(ev, viewerOf(heldViewer(ctx, call.m)), out.hookName, s.namesFor(ctx, call.m.CampaignID))}), nil
}

// readDeathSaveRequest reads the request in the order the answers are given: who may call,
// the key, the encounter, the combatant, then the roll.
func readDeathSaveRequest(ctx context.Context, req *playv1.RollDeathSaveRequest) (deathSaveCall, error) {
	m, err := heldMember(ctx, req.GetCampaignId()) // a held roll's answer runs this again as the roller
	if err != nil {
		return deathSaveCall{}, err
	}
	key, encID, err := parseCall(req.GetIdempotencyKey(), req.GetEncounterId())
	if err != nil {
		return deathSaveCall{}, err
	}
	call := deathSaveCall{m: m, key: key, encounterID: encID, msg: req}
	if call.combatantID, err = parseCombatID(req.GetCombatantId(), "combatant"); err != nil {
		return deathSaveCall{}, err
	}
	call.in, err = readDeathRoll(req)
	return call, err
}

// readDeathRoll is how the d20 of a death save comes: rolled in the app, one typed face, or d20_faces alone.
func readDeathRoll(req *playv1.RollDeathSaveRequest) (rollInput, error) {
	invalid := func(msg string) (rollInput, error) {
		return rollInput{}, connect.NewError(connect.CodeInvalidArgument, errors.New(msg))
	}
	if faces := req.GetD20Faces(); len(faces) > 0 {
		if req.GetRoll() != nil {
			return invalid("set roll_in_app, d20_face or d20_faces, not two of them")
		}
		typed, err := invalidArgument(apiwords.TypedD20Faces(faces))
		return rollInput{typedFaces: typed}, err
	}
	switch roll := req.GetRoll().(type) {
	case *playv1.RollDeathSaveRequest_RollInApp:
		if !roll.RollInApp {
			return invalid("roll_in_app must be true")
		}
		return rollInput{inApp: true}, nil
	case *playv1.RollDeathSaveRequest_D20Face:
		if roll.D20Face < 1 || roll.D20Face > 20 {
			return invalid("d20_face must be 1 to 20")
		}
		return rollInput{typed: int(roll.D20Face)}, nil
	}
	return invalid("set roll_in_app, d20_face or d20_faces")
}

// deathSaveSources are the circumstances of a death save: a saving throw tied to no ability (SRD 5.1), so what gives
// advantage or disadvantage to every save counts and what is tied to an ability does not. The roll and the screen that asks
// for it both read them here.
func (s *Service) deathSaveSources(ctx context.Context, tx pgx.Tx, campaignID string, who playdb.Combatant, sun sunReading, states map[string][]playdb.CombatantState, traits link.Traits) ([]combat.Source, error) {
	creature, _, err := s.saveCreature(ctx, tx, campaignID, who, sun, states, traits)
	return combat.SaveMode(combat.SaveScene{Creature: creature}), err
}

// deathSaveModes writes on each combatant whose death save is due, which only the master and its own player read, the
// mode the save rolls with and its circumstances.
func (s *Service) deathSaveModes(ctx context.Context, campaignID string, d *encounterData, v combatViewer, names func(string) string, out *playv1.Encounter) error {
	sun := sunlightFrom(d.enc, d.zones, d.cs).read
	for _, p := range out.GetCombatants() {
		if !p.GetDeathSaveDue() {
			continue
		}
		who, _ := combatantByID(d.cs, p.GetId())
		sheet, err := s.sheetOf(ctx, nil, campaignID, who)
		if err != nil {
			return err
		}
		sources, err := s.deathSaveSources(ctx, nil, campaignID, who, sun, statesOf(d.states), sheet.Traits)
		if err != nil {
			return err
		}
		p.DeathSaveMode = advantage.ModeToProto[combat.Resolve(sources)]
		p.DeathSaveSources = v.shownRecs(sourceRecs(sources, hiddenToRoller(statesOf(d.states), who, v.unseen)), names)
	}
	return nil
}

// deathSaveWrite is the transaction of RollDeathSave: who rolls, the roll, the counts and, on
// a natural 20, the hit point the character comes back with.
func (s *Service) deathSaveWrite(ctx context.Context, c *combatTx, call deathSaveCall, out *deathSaveOutcome) (any, error) {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	out.viewer = c.viewer(call.m, cs) // the fog: an NPC the player does not see is not found
	who, err := findCombatant(cs, call.combatantID, out.viewer)
	if err != nil {
		return nil, err
	}
	if err := s.deathSaveGates(ctx, c, call, out.viewer, who); err != nil {
		return nil, err
	}
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, who)
	if err != nil {
		return nil, err
	}
	states, err := s.readStatesAt(ctx, c.tx, c.enc.ID, nil)
	if err != nil {
		return nil, err
	}
	sources, err := s.deathSaveSources(ctx, c.tx, c.session.CampaignID, who, s.sunOnce(ctx, c.q, c.enc, cs...), states, sheet.Traits)
	if err != nil {
		return nil, err
	}
	mode := combat.Resolve(sources)
	// A character that holds a Bardic Inspiration die, or a halfling whose d20 shows a 1, has the d20 kept until the
	// player answers; the answer brings it back with the die added (SRD 5.1).
	// Indomitable (held_indomitable.go) rerolls a death save that fails by the roll. The DC is the fixed 10, and the
	// counts are the owner's even at a table that hides them from the others, so the question may say it failed.
	gate, err := s.heldGate(ctx, s.inspirationGate(c), rollSpec{
		Kind: heldDeathSave, Key: call.key, Request: call.msg, Roller: attackRoller(call.m, who, c.enc.Round), In: call.in,
		Mode: mode, Lucky: sheet.Traits.Lucky, MayAsk: playedBy(who, call.m),
		Save: &saveRule{Death: true}, Floor: floors.For(sheet.Traits, rules.RollAppliesSave, false),
	})
	if err != nil {
		return nil, err
	}
	if gate.Held != nil {
		_, _, out.held = s.outsideOffers(ctx, c.tx, gate.Held)
		return nil, nil
	}
	roll := gate.Roll
	// The rules read the number the die counts as (Value), not the face that came up (Face).
	// A 1 that counts as 10 is an ordinary 10: a success, not the two failures of a natural 1.
	// A die that counts as 20 brings the character back.
	// The event keeps the face as rolled, for the log.
	face, bonus := roll.Value(), roll.Total-roll.Value()
	r, outcome := deathsave.Settle(face, bonus, int(who.DeathSuccesses), int(who.DeathFailures), combat.RegainsNoHitPoints(effectModsOf(states, who.ID)))
	out.made = actionEvent{
		Round: c.enc.Round, Actor: who.ID, D20: clamp32(roll.Face(), 1, 20), countedRoll: countedOf(roll), Modifier: clamp32(bonus, 0, math.MaxInt32), Total: clamp32(roll.Total, 0, math.MaxInt32),
		Physical: roll.Physical, DeathOutcome: outcome, DeathBefore: deathOf(who), DeathHidden: c.rules.DeathSavesHidden,
		Lucky: gate.Lucky, Indomitable: gate.Indomitable,
	}
	if b := gate.Bonus; b != nil { // the die the player added: the log shows it and the undo gives it back
		out.made.Res = &resourceEvent{Kind: resBardicUse, Sides: b.Sides, Face: b.Face, FromID: deref(who.InspirationFrom), ExpiresRound: derefInt32(who.InspirationExpiresRound)}
		if u := gate.Used; u != nil { // the die was spent by an earlier answer: the row kept who gave it
			out.made.Res.FromID, out.made.Res.ExpiresRound = u.From, u.ExpiresRound
		}
	}
	after, err := s.deathCounts(ctx, c, who, sheet, r, out)
	if err != nil {
		return nil, err
	}
	out.made.Death = &after
	out.made.D20B, out.made.Counted = clamp32(roll.otherFace(), 0, 20), clamp32(roll.Index, 0, 1)
	// The dice drawn say how it rolled: a held d20 is settled with the circumstances as they are at the answer.
	rolled, why := deathsave.RolledMode(roll.Faces, roll.Index, sources)
	out.made.SaveSources = sourceRecs(why, hiddenToRoller(states, who, out.viewer.unseen))
	if rolled != combat.ModeNormal { // an empty roll_mode is a normal roll
		out.made.RollMode = advantage.ModeKey(rolled)
	}
	if err := s.writeDeathSaves(ctx, c, who, playdb.SetCombatantDeathSavesParams{
		DeathSuccesses: after.Successes, DeathFailures: after.Failures, DeathSaveRolled: true, Defeated: who.Defeated,
	}); err != nil {
		return nil, fmt.Errorf("save the death save: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	c.characterID = &who.CharacterID
	return out.made, nil
}

// deathCounts works out the counts after the save: the roll's, or a natural 20's return with 1 hit point, or the start
// over of a failed save a hook of the character answered by standing it up. The hook runs before the failure is added, so
// the one that stands the character up keeps the third failure from killing it.
func (s *Service) deathCounts(ctx context.Context, c *combatTx, who playdb.Combatant, sheet link.Sheet, r combat.DeathSaveResult, out *deathSaveOutcome) (deathState, error) {
	after := deathState{Successes: clamp32(r.Successes, 0, 3), Failures: clamp32(r.Failures, 0, 3), Rolled: true}
	switch {
	case r.Outcome == combat.DeathSaveRevived:
		return s.reviveOnNaturalTwenty(ctx, c, who, r, out)
	case deathsave.Failed(out.made.DeathOutcome):
		stood, err := s.deathSaveHook(ctx, c, who, sheet, out)
		if err != nil {
			return after, err
		}
		if stood {
			after = deathState{Rolled: true}
		}
	}
	return after, nil
}

// deathSaveGates checks that the combatant may roll a death save now: its player or the
// master, a player's character, in a combat that runs, on its turn, with a save due, and in
// the way the table rolls.
func (s *Service) deathSaveGates(ctx context.Context, c *combatTx, call deathSaveCall, v combatViewer, who playdb.Combatant) error {
	if err := v.mayAct(who); err != nil {
		return err
	}
	if who.Kind != kindPlayer {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("only a player's character rolls death saves"))
	}
	if err := notEnded(c.enc); err != nil {
		return err
	}
	switch {
	case c.enc.Status != statusActive:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_ACTIVE, "the combat is not running")
	case !actsNow(c.enc, who):
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN, "it is not this combatant's turn")
	}
	now, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, who.CharacterID)
	if err != nil {
		return err
	}
	if !deathSaveDue(who, now) {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DEATH_SAVE_NOT_DUE, "there is no death save to roll now")
	}
	if !v.master {
		return s.mustRollThisWay(ctx, c.tx, call.m, call.in)
	}
	return nil
}

// reviveOnNaturalTwenty brings the character back with the hit point of a natural 20, through
// the vitals, and resets the counts. It returns the counts after.
func (s *Service) reviveOnNaturalTwenty(ctx context.Context, c *combatTx, who playdb.Combatant, r combat.DeathSaveResult, out *deathSaveOutcome) (deathState, error) {
	hp := clamp32(r.HP, 0, math.MaxInt32)
	before, healed, err := s.vitalsOf(ctx, c, who.CharacterID, &playv1.AdjustCharacterVitalsRequest{HitPointsCurrent: &hp})
	if err != nil {
		return deathState{}, err
	}
	out.vitals = healed
	out.made.Before, out.made.After = new(hpStateOf(before)), new(hpStateOf(healed))
	return deathState{Rolled: true}, nil
}

// deathRoll is the d20 of a death save as an event tells it: with the Bardic Inspiration die as the modifier and the
// d20 the halfling's Lucky rolled again.
func deathRoll(ev actionEvent) *playv1.DiceRoll {
	total, faces := ev.Total, ev.d20Faces()
	if total == 0 {
		total = ev.D20
	}
	roll := diceRoll(clamp32(len(faces), 1, 2), 20, faces, ev.Modifier, total, ev.Physical)
	roll.CountedIndex = ev.Counted
	roll.Rerolled = ev.rerolls()
	return ev.Mark(roll)
}

// deathSaveProto builds the DeathSave an event tells. "Dying" is the master's:
// a player only sees the counts.
func deathSaveProto(ev actionEvent, v combatViewer, hookName string, names func(string) string) *playv1.DeathSave {
	after := ev.Death
	if after == nil {
		after = &deathState{}
	}
	return &playv1.DeathSave{
		Roll:      deathRoll(ev),
		BonusDice: bonusDiceOf(ev),
		Outcome:   deathsave.ToProto[ev.DeathOutcome],
		Successes: after.Successes, Failures: after.Failures,
		Stable: after.Successes >= 3, Dying: v.master && after.Failures >= 3,
		Hook: hookProto(ev.Hook, hookName),
		Mode: advantage.ModeToProto[advantage.ModeOfKey(ev.RollMode)], Sources: v.shownRecs(ev.SaveSources, names),
	}
}

// ConfirmDeath implements playv1connect.CombatServiceHandler.
func (s *Service) ConfirmDeath(
	ctx context.Context,
	req *connect.Request[playv1.ConfirmDeathRequest],
) (*connect.Response[playv1.ConfirmDeathResponse], error) {
	m, key, encID, err := masterCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId())
	if err != nil {
		return nil, err
	}
	combID, err := parseCombatID(req.Msg.GetCombatantId(), "combatant")
	if err != nil {
		return nil, err
	}

	var turnPassed bool
	res, err := s.write(ctx, combatWrite{m: m, key: key, hash: idem.Hash(req.Msg), kind: eventDeathConfirmed, encounterID: encID}, func(c *combatTx) (any, error) {
		turnPassed = false
		return s.confirmDeathWrite(ctx, c, m, combID, &turnPassed)
	})
	if err != nil {
		return nil, s.dbError(ctx, "confirm a death", err)
	}
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		s.publishEncounterChanged(ctx, m.CampaignID, d.enc)
		s.publishLogChanged(ctx, m.CampaignID, d.enc.ID, true)
		if turnPassed {
			s.publishTurnChanged(ctx, m.CampaignID, d)
		}
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.ConfirmDeathResponse{Encounter: out}), nil
}

// confirmDeathWrite is the transaction of ConfirmDeath: the character must have failed three
// death saves, its effects end, it dies in the characters module and leaves the order.
func (s *Service) confirmDeathWrite(ctx context.Context, c *combatTx, m authz.Membership, combID string, turnPassed *bool) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	who, err := findCombatant(cs, combID, viewerOf(m))
	if err != nil {
		return nil, err
	}
	if err := s.mustBeDying(ctx, c, who); err != nil {
		return nil, err
	}
	// Death ends what is on the character and the concentration it held (SRD 5.1, Dropping
	// to 0 Hit Points; Duration): the effects go, and living again brings back none of them.
	if err := s.endEffectsOfTheDead(ctx, c, cs, who); err != nil {
		return nil, err
	}
	// The character is dead in the characters module, as MarkCharacterDead
	// leaves it: its player may create another (RN-03).
	if err := s.roster.MarkDeadInCombat(ctx, c.tx, m.CampaignID, who.CharacterID, c.now, c.enc.Round, c.enc.ID); err != nil {
		return nil, err
	}
	if err := s.writeDeathSaves(ctx, c, who, playdb.SetCombatantDeathSavesParams{
		DeathSuccesses: who.DeathSuccesses, DeathFailures: who.DeathFailures, DeathSaveRolled: who.DeathSaveRolled, Defeated: true,
	}); err != nil {
		return nil, fmt.Errorf("take the character out of the order: %w", err)
	}
	if err := takeOutOfTheTurn(ctx, c, cs, who, turnPassed); err != nil {
		return nil, err
	}
	c.characterID = &who.CharacterID
	return actionEvent{Round: c.enc.Round, Actor: who.ID, DeathBefore: deathOf(who), Death: &deathState{Successes: who.DeathSuccesses, Failures: who.DeathFailures, Dead: true}}, nil
}

// mustBeDying refuses a death for anything but a player's character that failed three death
// saves, is dead by them (isDead) and is not confirmed yet.
func (s *Service) mustBeDying(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	if who.Kind != kindPlayer {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("only a player's character dies: an NPC is defeated"))
	}
	if dead, err := s.isDead(ctx, c.tx, c.session.CampaignID, who); err != nil || !dead || who.Defeated || who.DeathFailures < 3 {
		return cmp.Or(err, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_DYING, "the character has not failed three death saves, or is dead already"))
	}
	return nil
}

// takeOutOfTheTurn takes the dead out of the order: in a running combat it leaves the turn
// first, and the turn passes when nobody who acts is left in its group; before the combat
// runs the combat is only touched.
func takeOutOfTheTurn(ctx context.Context, c *combatTx, cs []playdb.Combatant, who playdb.Combatant, turnPassed *bool) error {
	if c.enc.Status != statusActive {
		return touch(ctx, c)
	}
	if _, err := leaveTurn(ctx, c, cs, who); err != nil {
		return err
	}
	*turnPassed = inTurn(c.enc, who)
	return nil
}

// writeDeathSaves writes a combatant's death saves and, for a player's character, the counts kept
// with its vitals. A character with hit points keeps none, so a change of hit points comes first.
func (s *Service) writeDeathSaves(ctx context.Context, c *combatTx, who playdb.Combatant, p playdb.SetCombatantDeathSavesParams) error {
	p.ID = who.ID
	if err := c.q.SetCombatantDeathSaves(ctx, p); err != nil || who.Kind != kindPlayer {
		return err
	}
	return s.vitals.SetKeptDeathSaves(ctx, c.tx, who.CharacterID, p.DeathSuccesses, p.DeathFailures)
}

// playerJoined ends the familiar's sight a joining player's character had (MR-036: an action of a turn there) and puts
// on its combatant the death save counts it kept at 0 hit points, the turn's save not rolled.
func (s *Service) playerJoined(ctx context.Context, c *combatTx, who playdb.Combatant) (playdb.Combatant, error) {
	if err := s.endSight(ctx, c, who, sightCombatJoined, false); err != nil {
		return who, err
	}
	successes, failures, err := s.vitals.KeptDeathSaves(ctx, c.tx, who.CharacterID)
	if err != nil || successes == 0 && failures == 0 {
		return who, err
	}
	who.DeathSuccesses, who.DeathFailures = successes, failures
	return who, s.writeDeathSaves(ctx, c, who, playdb.SetCombatantDeathSavesParams{
		DeathSuccesses: successes, DeathFailures: failures, Defeated: who.Defeated,
	})
}

// addDeathFailures writes what a damage does to the death saves of a character
// at 0 hit points, or killed outright (combat.DamageAtZero). left is what got
// through the temporary hit points. It returns the state before and after, and
// the failures added; nothing changes when nothing got through.
func (s *Service) addDeathFailures(ctx context.Context, c *combatTx, target playdb.Combatant, critical, kills bool, left int32) (before, after *deathState, added int32, err error) {
	before = deathOf(target)
	if left <= 0 {
		return before, before, 0, nil
	}
	r, n := combat.DamageAtZero(int(target.DeathSuccesses), int(target.DeathFailures), critical, kills)
	// A character killed outright owes no save this turn: the mark of a drop on its own turn stays.
	after = &deathState{Successes: clamp32(r.Successes, 0, 3), Failures: clamp32(r.Failures, 0, 3), Rolled: target.DeathSaveRolled || kills, Dead: target.Defeated}
	if err := s.writeDeathSaves(ctx, c, target, playdb.SetCombatantDeathSavesParams{
		DeathSuccesses: after.Successes, DeathFailures: after.Failures, DeathSaveRolled: after.Rolled, Defeated: after.Dead,
	}); err != nil {
		return nil, nil, 0, fmt.Errorf("add the death save failures: %w", err)
	}
	return before, after, clamp32(n, 0, math.MaxInt32), nil
}
