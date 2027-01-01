package play

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/PuraFome/meuRPG/backend/internal/play/copies"
	"github.com/PuraFome/meuRPG/backend/internal/play/shaping"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/tablerules"
	"github.com/PuraFome/meuRPG/backend/internal/play/beside"
	"github.com/PuraFome/meuRPG/backend/internal/play/distance"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// Names in the write RPCs of a combat. The body of the transaction a handler runs inside
// s.write is `<verb>Write` (startWrite, spendWrite, removePartWrite); the reader of the
// request is `read<Verb>Call` and returns a `<verb>Call` struct (readStartCall,
// readSpendCall); the scratch state a long write keeps between its steps is `<verb>Run`.
// Helpers that only look something up in a value carry `Of` or `From` (movementLeftOf), never
// `In` or `Tx`.

// The kinds of session_events rows a combat writes (session_event_kinds).
// Their payloads hold IDs and numbers only, never a name (docs/privacy.md).
const (
	eventEncounterStarted    = "encounter_started"
	eventInitiativeSubmitted = "initiative_submitted"
	eventInitiativeOrderSet  = "initiative_order_set"
	eventCombatBegun         = "combat_begun"
	eventTurnEnded           = "turn_ended"
	eventCombatantMoved      = "combatant_moved"
	eventCombatantHiddenSet  = "combatant_hidden_set"
	eventCombatantsAdded     = "combatants_added"
	eventCombatantRemoved    = "combatant_removed"
	eventEncounterEnded      = "encounter_ended"
	// The actions of a turn (combat_attack.go, combat_damage.go, combat_take_action.go, combat_undo.go).
	eventAttackRolled      = "attack_rolled"
	eventDamageRolled      = "damage_rolled"
	eventDamageApplied     = "damage_applied"
	eventDamageDiscarded   = "damage_discarded"
	eventActionTaken       = "action_taken"
	eventHitPointsAdjusted = "hit_points_adjusted"
	eventActionUndone      = "action_undone"
	// Spells, reactions, death saves and conditions (combat_spells.go,
	// combat_reactions.go, combat_death.go, combat_conditions.go).
	eventSpellCast        = "spell_cast"
	eventReactionUsed     = "reaction_used"
	eventReactionDeclined = "reaction_declined"
	eventDeathSaveRolled  = "death_save_rolled"
	eventDeathConfirmed   = "death_confirmed"
	eventConditionsSet    = "conditions_set"
	// A lasting effect ended: Escudo at the start of the caster's turn, Ajuda when the
	// master ends it (combat_effects.go).
	eventCombatEffectEnded = "combat_effect_ended"
	// The master spent legendary actions on an option the engine does not resolve (combat_legendary_spend.go).
	eventLegendarySpent = "legendary_action_spent"
	// The server rolled a d6 for a Recharge action at the start of its creature's turn (combat_recharge.go).
	eventRechargeRolled = "recharge_rolled"
	// The master chose how a monster's Parry is decided (combat_parry_auto.go); a line of no log.
	eventMonsterReactionSet = "monster_reaction_mode_set"
	// The master switched the sunlight of the combat (combat_sunlight.go); secret, a line of no log.
	eventSunlightSet = "sunlight_set"
	// A character drew or stowed a piece of gear in a running combat (equip_combat.go): the master's undo takes it back.
	eventGearSwapped = "gear_swapped"
	// A character used a feature that declares a use (UseFeature, features.go): the master's undo takes it back.
	eventFeatureUsed = "feature_used"
	// The master marked a combatant as a willing mount, or took the mark off (SetCombatantMount, combat_mount.go), and a rider got
	// on a mount or off it (the mount and dismount calls). The mark is not undone, as the side is not.
	eventMountKindSet        = "mount_kind_set"
	eventCombatantMounted    = "combatant_mounted"
	eventCombatantDismounted = "combatant_dismounted"
	// A rider's saving throw to stay on its mount was rolled (RollMountSave, combat_mount_save.go): the answer of the window, a closing
	// event; and the rider fell off, written just before it (the fall's own line).
	eventMountSaveRolled = "mount_save_rolled"
	eventRiderThrown     = "rider_thrown"
)

// The kinds of the XP awards (package progression writes them
// through AppendEvent) and the scenes. session_event_kinds lists them
// all, and TestSessionEventKindsMatchTheTable keeps the two in step.
const (
	eventXPAwarded        = "xp_awarded"
	eventXPAwardUndone    = "xp_award_undone"
	eventMilestoneMarked  = "milestone_marked"
	eventSceneOpened      = "scene_opened"
	eventSceneClosed      = "scene_closed"
	eventSceneCheckRolled = "scene_check_rolled"
)

// The kinds of a clue revealed to players (package maps writes it
// through AppendEvent) and the stage changing (MR-031).
const (
	eventClueRevealed = "clue_revealed"
	eventStageChanged = "stage_changed"
)

// The kinds of migration 00083. The master gave a
// character one more attempt at a scene action (scene_attempt_granted,
// MR-015); a member of a joint turn ended their part and the turn goes on
// (turn_part_ended, MR-013). The last part to end writes turn_ended.
const (
	eventSceneAttemptGranted = "scene_attempt_granted"
	eventTurnPartEnded       = "turn_part_ended"
)

// The kinds of migration 00090. Traps and treasure are written by package maps through
// AppendEvent, the rest by this package.
const (
	eventTrapNoticed     = "trap_noticed"
	eventTrapSearched    = "trap_searched"
	eventTrapTriggered   = "trap_triggered"
	eventTrapDisarmed    = "trap_disarmed"
	eventTrapRevealed    = "trap_revealed"
	eventTreasureFound   = "treasure_found"
	eventTreasureUnfound = "treasure_unfound"
	eventCoverSet        = "cover_set"
	eventSideSet         = "side_set"
	// The master chose who reads the name of a combatant's concentration (SetConcentrationNameSeen).
	eventConcentrationNameSet = "concentration_name_set"
	eventOpportunityOffered   = "opportunity_offered"
	// eventHiddenRevealAnswered is the master's answer to the question an area spell
	// of a player left (hidden_reveals): reveal the hidden creatures it hit, or keep
	// them hidden.
	eventHiddenRevealAnswered = "hidden_reveal_answered"
	eventCreatureSummoned     = "creature_summoned"
	eventCreatureDismissed    = "creature_dismissed"
	eventWildShapeStarted     = "wild_shape_started"
	eventWildShapeEnded       = "wild_shape_ended"
	eventFamiliarSight        = "familiar_sight"
)

// The kind of migration 00121: a move opened a closed door (MR-010,
// RN-26). Written by this package, in the move's transaction.
const eventDoorOpened = "door_opened"

// The kinds of the reaction window (migration 00196, PM-04): the answer of a window,
// and a concentration save. A used Shield, Parry or Slow Fall keeps reaction_used, and a
// Shield, Parry or Hellish Rebuke let pass is reaction_declined: their undo knows them.
const (
	eventReactionAnswered        = "reaction_answered"
	eventConcentrationSaveRolled = "concentration_save_rolled"
	// The master asked a concentration save for hit points taken by hand (AskConcentrationSave, concentration_ask.go).
	eventConcentrationSaveAsked = "concentration_save_asked"
	// eventLegendarySaveAnswered is the master's answer to a window that holds nothing, with what it landed.
	eventLegendarySaveAnswered = "legendary_save_answered"
)

// The kinds of the attack rolls (migration 00198): a player's request for a better
// mode and the master's answer (roll_mode_answered; it is also the player taking the
// request back), an extra the master took out of a damage, and a state of a combatant
// that began or ended (a rage, a dodge).
const (
	eventRollModeRequested = "roll_mode_requested"
	eventRollModeAnswered  = "roll_mode_answered"
	eventDamagePartRemoved = "damage_part_removed"
	eventStateChanged      = "state_changed"
	eventHitRider          = "hit_rider"
)

// combatWrite describes one change to a combat: who makes it, the idempotency
// key, the kind of event it becomes, and the combat it is about (empty when
// the change creates it).
type combatWrite struct {
	m   authz.Membership
	key string
	// hash is the hash of the whole request but its key (idem.Hash): a retry of the key is
	// the same request, and the same key for another one is refused.
	hash        *string
	kind        string
	encounterID string
	// sightOf is the combat whose sight a change that names none (encounterID) reads: a Wild Shape is made for a
	// character, and the area that follows it may catch creatures.
	sightOf string
	// altKind is the other kind the change may write instead of kind (EndTurn
	// writes turn_part_ended when the turn does not pass yet): a retry of the
	// change under the same key may find either.
	altKind string
	// sameHeld says a request whose hash differs from the stored one is still a retry of the one that made the event:
	// the held attack was written by its answer from the request the hold kept, with the mode and the dice the gate
	// pinned in it, so its hash is the pinned request's. Optional.
	sameHeld func(ctx context.Context, q *playdb.Queries, stored *string) bool
	// replayed adds to h the hints that only this kind of change knows, when the key was found stored: payload is the stored
	// event's. Optional (StartEncounter's current map).
	replayed func(h *hints, session playdb.GameSession, payload []byte)
}

// combatTx is what a change works with inside its transaction: the open
// session, locked, and the combat. characterID, when the closure sets it,
// is the character the event is about.
type combatTx struct {
	tx      pgx.Tx
	q       *playdb.Queries
	session playdb.GameSession
	enc     playdb.Encounter
	now     time.Time
	// hints collects what the change tells the streams once it is saved (Service.tx sends it); nil in the few places that make a
	// combatTx outside write.
	hints       *hints
	characterID *string
	// kind is the kind of the event the change writes: the one in combatWrite,
	// unless the closure sets it to the altKind.
	kind string
	// castID is the id the pending damages of the spell being cast share.
	landClock *landClock // set while a change lands a cast made earlier (combat_quiet_save.go)
	castID    string
	// hits is what the change knows of the effects its hits leave (attack_hit_effect.go).
	hits hitBook
	// roller is whose roll opens windows now; lateAnswer says the change lands a save kept from an earlier cast or the damage
	// of an area (markUnseen), and unheard that it answers a window that holds nothing (combat_quiet_save.go).
	roller              string
	lateAnswer, unheard bool
	// far is the distance the attack in progress was taken at, in a combat without a map (combat_distance.go).
	far distance.Aim
	// dealer is who dealt the damage that is landing, empty for one with no attacker.
	dealer string
	// meta is the Metamagic of the casting in progress (nil without it).
	meta *castMeta
	// sculpted are the creatures the caster's Sculpt Spells spares in the casting in
	// progress (nil without it).
	sculpted map[string]bool
	// actorUserID is who makes the change, for the events it writes besides its own (the creatures it summons or dismisses).
	actorUserID      string
	conditionsBefore // as the change found them (combat_condition_write.go)
	// svc is the service the change runs in, for what a turn starting does (ending a
	// familiar's sight); nil in the few places that make a combatTx outside write.
	svc *Service
	// told are the vitals of characters whose Wild Shape or familiar sight ended: write tells streams and fog after the commit (MR-036).
	told []*playv1.CharacterVitals
	// released are who reads what the concentrations (stopConcentrating) and areas (releaseFrom) that
	// ended changed, and everyone when an asked save waits (askConcentrationWrite).
	released endReaders
	// creaturesLeft are the characters whose creatures a concentration that ended sent away, and setupChanged that the
	// combat in setup changed: a keyed event keeps them, with who was told of the change, for its retry (castrow.Told).
	creaturesLeft []string
	setupChanged  bool
	setupAll      bool     // every player was told of it
	setupUsers    []string // else who was
	// endedAir is, for an undo, where the combatants were whose form ended inside the action taken back.
	endedAir map[string]bool
	// from is what closeBefore takes from: nothing ended yet, but in a replayed action, what the answers ended before it.
	from endedMark
	// zonesMoved says the change put, moved or took away a spell zone that changes what is seen (a cloud, a
	// darkness): write tells the fog after the commit.
	zonesMoved bool
	// master says the master makes the change: the turn that waits for an
	// opportunity attack's answer never stops him.
	master bool
	// by is who makes the change, as a viewer (takeSpent).
	by combatViewer
	// offered is the offer this change makes by hand, whose event is not written yet: pruneOffers leaves it.
	offered string
	// sight is what the players see of the combat's map, read before the
	// transaction opened (nil without the fog of war): it filters what the change
	// tells its caller and stamps who could see the event (combat_fog.go, combat_fog_stamp.go).
	sight *fogSight
	eyes  *eyes // read once by eyesOf
	// mapSight is what the players see of the session's map, read before a player's cast outside a combat opened its transaction
	// (nil for a map without the fog). sightLost says a master's cast could not read it.
	mapSight  maplink.CombatSight
	sightLost bool
	// unseated are the riders the dismissals of the change took off their mounts; the next event that names the dismissed creatures
	// keeps them for the undo (insertEventID).
	unseated []unseat
	// areaTouched says an area asked a creature of the change for a save or slowed it, or followed one to another square
	// (a feature's answer that did any of these and keeps no catch is not undone).
	areaTouched bool
	// stamped is the last event insertEvent stamped with who could see it, and
	// lines every one of them: a change can write several lines (a dropped damage
	// for each attack, a door and the move), each seen by its own players.
	stamped *actionEvent
	lines   []actionEvent
	// endedEffects are the effects the change ended, kept in its event so that the undo puts
	// them back (RN-22), and endedLines the IDs of the "ended" lines it wrote for them
	// (endEffectRows), which the undo takes back with the change. followUps are what those
	// effects left behind (Haste's lethargy) and followUpLines the IDs of their "added"
	// lines (leaveFollowUp), which the undo takes away.
	// hpBefore is the hit points of the combatants before an undoable change, to keep what it left (Holds).
	hpBefore map[string]hpState
	// dropped are who fell to 0 hit points in the change, without a map (fallOnDrop); besideRead who stands beside whom as
	// last read (storedBeside).
	dropped       []string
	besideRead    *beside.State
	endedEffects  []playdb.CombatantState
	ending        *turnEnding         // the turn the change passes or leaves, as it found it (beginEnding)
	endedHolds    []playdb.CombatHold // the grapples the change ended (pruneHolds)
	endedLines    []string
	followUps     []effectRef
	followUpLines []string
	// endedConcentrations are the concentrations the change ended, on a line of their own (endOnItsLine)
	// or by leaving their casting with nobody (releaseEmptyConcentration), kept in its event with the effects.
	endedConcentrations []endedConcentration
	leftWindows         []string // the questions the change closed that its undo opens again
	// endedZones are the areas that ended in the change (with a concentration, or out of time as a turn ends), kept in its event.
	endedZones []string
	// fell are those a fall of the change put Prone on (putConditions, fallOfEffects), kept in its event for the undo and
	// the log (takeFall). holdFall is above 0 while a concentration ends (loseToIncapacity): no line takes them then.
	fell     []string
	holdFall int
	// relabeled are the copies the change showed for the first time or gave another number (relabel), kept in
	// its event for the undo.
	relabeled []copies.Record
	// tempCleared are the temporary hit points the ended effects took off, kept in the event with the ended effects.
	tempCleared []tempCleared
	// madeHold are the quiet windows the change made hold (holdFrom), kept in the event so that the undo makes them quiet.
	madeHold []string
	// zoneOut are the lines of the areas spells keep on the map (a creature caught, an area that moved or
	// ended): written after the change's own event, so the log reads the move and then what it brought.
	zoneOut []zoneLine
	caught  *zoneMoveShot // taken before the areas did anything, until the change's event keeps the difference
	// hash is the request hash kept with the event that carries the change's key.
	hash *string
	pass *passPlan // the server's own pass of a wait, nil for a person's call (reaction_pass.go)
	// rules are the table's rules (RN-24), read in this transaction when it
	// opened: a critical hit and who sees the death saves follow them from the
	// next roll on, and are never kept longer than the change.
	rules tablerules.Rules
	// castHints is where the change notes the casts it altered when it has no hints of its own (casting_hint.go).
	castHints *hints
	// reactionNotes are the reaction windows the change opened or closed, told
	// after the commit to their reactor and the master; replay is set while a held
	// action is replayed (combat_reaction_hold.go); lastAnswered is the reaction the
	// change answered, for the sentence of the windows it closed; tellIDs are the
	// combatants whose character vitals a replayed action changed.
	reactionNotes []reactionNote
	// held are the combatants windowToAnswer read, for a reading that asks for a rider's mount.
	held []playdb.Combatant
	// landed are the riders a dismount or a fall of a window took off their mounts, told to the streams and the fog after the commit.
	landed []riderLanded
	replay *replayState
	// pushed are the forced moves a replayed held action made, published after the commit of the answer that released it.
	pushed       []*forcedMove
	lastAnswered reaction.Kind
	tellIDs      []string
	// answered are the answers of this change whose event waits for what the replay
	// of a held action made of the roll (combat_reaction_hold.go).
	answered []answeredRef
	// cutCheck and cutCheckTotal are the group and total of a check a Cutting Words die came off in this change.
	cutCheck      string
	cutCheckTotal int32
	ranHeld       bool // a held action or a waiting hit went on in this change: a removal then offers no undo
	// spaceTerrain is the terrain the spaces are worked out on, once read (standingNow); nil again when a door opens.
	spaceTerrain *grid.Terrain
	// warn collects the rules a master's change breaks (combat_warning.go).
	warn rulewarn.Collector
}

// combatResult is what a change leaves for the handler: the session, and
// whether the call was a retry of a change already made.
type combatResult struct {
	session playdb.GameSession
	// payload is the payload of the event a retried change wrote the first
	// time, so a handler can answer a retry with the same numbers.
	payload []byte
	// encounterID is the combat the change was about: the one named in the
	// request, or the one StartEncounter created. Empty only for a retried
	// start, whose combat the retry does not know.
	encounterID string
	repeated    bool
	// kind, characterID and event say what the change wrote, for its log line:
	// the kind of session event, the character it is about, and its payload when
	// that is an actionEvent. Empty for a retry, which wrote nothing.
	kind        string
	characterID string
	event       *actionEvent
	// sight is what the players saw of the combat's map before the change (nil without
	// the fog), stamped the last event the change wrote with who could see it and
	// lines all of them: the publishers use them (withFogMemo).
	sight   *fogSight
	stamped *actionEvent
	lines   []actionEvent
	// pushed are the forced moves a replayed held action made, to tell the streams.
	pushed []*forcedMove
	// released is combatTx.released.
	released endReaders
	// seq is the session's hint number the hints of finish carry: the number of the write that made the change, or, for a
	// retry, the number as it stands. 0 (no number) for a change inside a held action's transaction, which has none of its own.
	seq int64
}

// write runs one change to a combat, as AdjustCharacterVitals runs a vitals
// correction: one transaction locks the open session's row, checks the
// idempotency key, lets do change the rows, and appends the session event.
// do returns the event's payload, or nil when nothing changed, and then no
// event is written. Only after the commit does the handler publish.
func (s *Service) write(ctx context.Context, w combatWrite, do func(c *combatTx) (payload any, err error)) (combatResult, error) {
	if a := ambientOf(ctx); a != nil { // the replay of a held action: inside the open transaction
		return s.writeAmbient(ctx, a, w, do)
	}
	// What the players see is read first, never inside the transaction: the maps
	// module asks this one where the combatants stand, and that read would wait for
	// the rows the change has already written. The sight is read with the combat's
	// revision; once the transaction holds the session lock the revision is checked
	// again, and a change that got in between makes the sight stale: it is read again
	// (for as long as Service.staleFor lasts, then the change is aborted).
	var res combatResult
	err := db.RetryStale(ctx, s.staleFor, errSightStale, func() error {
		sight, err := s.sightForWrite(ctx, w)
		if err != nil {
			return s.dbError(ctx, "work out what the players see", err)
		}
		if s.afterSightRead != nil {
			s.afterSightRead(w.encounterID) // a test changes the combat here
		}
		res, err = s.writeOnce(ctx, w, sight, do)
		return err
	})
	if errors.Is(err, errSightStale) {
		return combatResult{}, connect.NewError(connect.CodeAborted, errors.New("the combat keeps changing: try again"))
	}
	if err == nil {
		// Here, after the transaction returned, so a retried transaction
		// logs once.
		s.logCombatEvent(ctx, res)
	}
	return res, err
}

// changeRun is what one try of writeOnce keeps for after the commit.
type changeRun struct {
	res   combatResult
	last  *actionEvent // the last event stamped with who could see it
	ended *combatTx    // the change's transaction, for what it leaves to tell
	// sessionID is the open session the try resolved before the transaction, whose row Service.tx locked first.
	sessionID string
	// h is the collector of the try that committed: its seq is the number the write took (Service.tx sets it after the bump).
	h *hints
}

// writeOnce is one try of write, with the sight it was given. The open session is read first, with no lock, so Service.tx can
// take its row lock as the first statement of the transaction; the transaction checks that it is still the open one.
func (s *Service) writeOnce(ctx context.Context, w combatWrite, sight *fogSight, do func(c *combatTx) (payload any, err error)) (combatResult, error) {
	open, err := s.queries.GetOpenGameSession(ctx, w.m.CampaignID)
	if errors.Is(err, pgx.ErrNoRows) {
		return combatResult{}, errNoOpenSession() // MR-013: during the session
	}
	if err != nil {
		return combatResult{}, fmt.Errorf("find the open session: %w", err)
	}
	var run changeRun
	err = s.tx(ctx, open.ID, func(tx pgx.Tx, h *hints) error {
		run = changeRun{res: combatResult{encounterID: w.encounterID, sight: sight}, sessionID: open.ID, h: h}
		return s.changeInTx(ctx, tx, h, w, sight, do, &run)
	})
	if err != nil {
		return combatResult{}, err
	}
	run.res.stamped = run.last
	run.res.seq = run.h.seq
	if run.res.repeated && run.res.seq == 0 { // a retry wrote nothing: its hints carry the number as it stands
		if run.res.seq, err = s.queries.GetHintSeq(ctx, open.ID); err != nil {
			return combatResult{}, fmt.Errorf("read the session's hint number: %w", err)
		}
	}
	if run.ended != nil {
		run.res.lines = run.ended.lines
		run.res.pushed, run.res.released = run.ended.pushed, run.ended.releasedNow()
	}
	return run.res, nil
}

// changeInTx is the change inside its transaction: the retry of a key already used, the change itself,
// what follows from it and its event, and what it tells the streams (h, sent by Service.tx after the commit). Service.tx took
// the session's row lock before this ran, so the session is read here without one.
func (s *Service) changeInTx(ctx context.Context, tx pgx.Tx, h *hints, w combatWrite, sight *fogSight, do func(c *combatTx) (payload any, err error), run *changeRun) error {
	q := s.queries.WithTx(tx)
	session, err := stillOpen(ctx, q, w.m.CampaignID, run.sessionID)
	if err != nil {
		return err
	}
	run.res.session = session

	repeated, err := s.replayOfKey(ctx, q, session, w, &run.res)
	if err != nil {
		return err
	}
	if repeated {
		s.tellReplayed(h, w, run.res)
		return nil
	}
	c, err := s.openChange(ctx, tx, h, q, session, w, sight)
	if err != nil {
		return err
	}
	if err := s.snapshotHP(ctx, c, w); err != nil {
		return err
	}
	payload, err := do(c)
	if err != nil || payload == nil {
		return err
	}
	if err := s.settleChange(ctx, c); err != nil {
		return err
	}
	if err := run.record(ctx, c, w, payload); err != nil {
		return err
	}
	s.tellChange(h, w.m.CampaignID, c)
	return nil
}

// snapshotHP keeps the combat's hit points before an undoable change that may move them, for its undo.
func (s *Service) snapshotHP(ctx context.Context, c *combatTx, w combatWrite) (err error) {
	if w.encounterID != "" && slices.Contains(undoableKinds, w.kind) && !slices.Contains(leavesHPAlone, w.kind) {
		c.hpBefore, _, err = s.hpSnapshot(ctx, c)
	}
	return err
}

// stillOpen reads the campaign's open session, which Service.tx locked: it must still be the one the try resolved.
func stillOpen(ctx context.Context, q *playdb.Queries, campaignID, wantID string) (playdb.GameSession, error) {
	return stillOpenOr(ctx, q, campaignID, wantID, errNoOpenSession)
}

// stillOpenOr is stillOpen for a call that refuses with its own error when the session ended since it was read.
func stillOpenOr(ctx context.Context, q *playdb.Queries, campaignID, wantID string, none func() error) (playdb.GameSession, error) {
	session, err := q.GetOpenGameSession(ctx, campaignID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && session.ID != wantID) {
		return session, none() // MR-013: the session ended since it was read
	}
	if err != nil {
		return session, fmt.Errorf("find the open session: %w", err)
	}
	return session, nil
}

// tellChange collects what the committed change leaves to tell: the vitals and the
// fog of a familiar's sight that ended, the fog of the zones that moved, and the reaction windows it opened and closed. The
// change wrote an event, so the session's number moves whatever else it tells.
func (s *Service) tellChange(h *hints, campaignID string, c *combatTx) {
	h.touch()
	// A turn that started ended some familiar's sight (MR-036): the player's vitals
	// and the fog's view change.
	for _, v := range c.told {
		if v != nil {
			h.tell(campaignID, vitalsHint(v))
		}
	}
	if len(c.told) > 0 || c.zonesMoved {
		mapID := conv.OrZero(c.enc.MapID)
		h.after(func(ctx context.Context, _ func(string, live.Event)) { s.maps.VisionChanged(ctx, campaignID, mapID) })
	}
	if landed, enc := c.landed, c.enc; len(landed) > 0 {
		h.after(func(ctx context.Context, _ func(string, live.Event)) {
			for _, l := range landed {
				s.publishCombatantMoved(ctx, campaignID, enc, l.rider, l.from)
				s.positionChanged(ctx, campaignID, enc, l.rider, l.from)
			}
		})
	}
	if notes, tellIDs, encID := c.reactionNotes, c.tellIDs, c.enc.ID; len(notes) > 0 || len(tellIDs) > 0 {
		h.after(func(ctx context.Context, say func(string, live.Event)) {
			s.tellReactions(ctx, say, campaignID, encID, notes, tellIDs)
		})
	}
}

// tellReplayed fills h for a change whose key was found stored, with what the first call would have told, worked out from what
// is stored: the first call may have died between its commit and its sending. Nothing was written, so h only replays (the
// session's number stays as it is). What the first call told is not kept, so this tells a superset, to the audiences the
// first call's would reach at most: the master's casts (a public cast change is not recovered: the casts are not kept), the
// vitals of the combat's players (each to the master and its own player), the open reaction windows (to their reactor and
// the master), and the fog of the combat's map. The windows that closed are not recovered: the combat the retry reads shows them closed.
func (s *Service) tellReplayed(h *hints, w combatWrite, res combatResult) {
	h.replay()
	campaignID := w.m.CampaignID
	if w.replayed != nil {
		w.replayed(h, res.session, res.payload)
	}
	encID := w.encounterID
	if encID == "" {
		encID = shaping.StoredEncounterID(res.payload)
	}
	if encID == "" {
		return
	}
	h.tell(campaignID, castsChangedEvent(true))
	ev, err := readEvent(res.payload)
	secret := err != nil || ev.Secret // an event that cannot be read is told to the master alone
	h.after(func(ctx context.Context, say func(string, live.Event)) {
		s.tellCombatAgain(ctx, say, campaignID, res.session.ID, encID, secret)
	})
}

// tellCombatAgain is the after-commit step of a replay: it reads the combat as it stands and tells the vitals of its players,
// its open reaction windows and the fog of its map. A replay of a change only the master reads (secret: the stored event is
// one a hidden combatant is in) reaches the master alone, as the first call did: the vitals go to him only, and the windows and
// the fog, which are the players', are left to the next change.
func (s *Service) tellCombatAgain(ctx context.Context, say func(string, live.Event), campaignID, sessionID, encounterID string, secret bool) {
	enc, err := s.queries.GetEncounterInSession(ctx, playdb.GetEncounterInSessionParams{GameSessionID: sessionID, ID: encounterID})
	if err != nil {
		s.logger.WarnContext(ctx, "play: cannot read the combat to tell a repeated change", "error", err)
		return
	}
	cs, err := s.queries.ListCombatants(ctx, enc.ID)
	if err != nil {
		s.logger.WarnContext(ctx, "play: cannot read the combatants to tell a repeated change", "error", err)
		return
	}
	var tellIDs []string
	for _, x := range cs {
		if x.Kind == kindPlayer {
			tellIDs = append(tellIDs, x.ID)
		}
	}
	if secret {
		s.tellMasterVitalsAgain(ctx, say, campaignID, cs, tellIDs)
		return
	}
	open, err := s.queries.ListOpenReactionWindows(ctx, enc.ID)
	if err != nil {
		s.logger.WarnContext(ctx, "play: cannot read the reaction windows to tell a repeated change", "error", err)
	}
	notes := make([]reactionNote, 0, len(open))
	for _, w := range open {
		notes = append(notes, reactionNote{opened: true, window: w})
	}
	s.tellReactions(ctx, say, campaignID, enc.ID, notes, tellIDs)
	s.maps.VisionChanged(ctx, campaignID, conv.OrZero(enc.MapID))
}

// tellMasterVitalsAgain is the vitals step of the replay of a change only the master reads: the vitals of the combat's players
// go to him alone.
func (s *Service) tellMasterVitalsAgain(ctx context.Context, say func(string, live.Event), campaignID string, cs []playdb.Combatant, ids []string) {
	for _, id := range ids {
		x, ok := combatantByID(cs, id)
		if !ok || x.CharacterID == "" {
			continue
		}
		if v, err := s.vitals.GetVitals(ctx, campaignID, x.CharacterID); err == nil && v != nil {
			hint := vitalsHint(v)
			hint.Audience = live.Audience{Master: true}
			say(campaignID, hint)
		}
	}
}

// keyAuthorOnly refuses a stored event to anyone but the user who made the first call. A key is its author's: another
// member, the master, or whoever plays the character now, replaying it would be handed the answer to a change that was not
// theirs (the vitals of someone else's character, a roll). It is `invalid_argument`, like any key used for another change.
func keyAuthorOnly(done playdb.GetSessionEventByIdempotencyKeyRow, userID string) error {
	if done.ActorUserID == nil || *done.ActorUserID != userID {
		return errKeyReused()
	}
	return nil
}

// replayOfKey says whether the key was used for this very change already, and then
// leaves the first try's payload in res: a retry changes nothing. A key used for
// another change is refused.
func (s *Service) replayOfKey(ctx context.Context, q *playdb.Queries, session playdb.GameSession, w combatWrite, res *combatResult) (bool, error) {
	done, err := q.GetSessionEventByIdempotencyKey(ctx, playdb.GetSessionEventByIdempotencyKeyParams{
		GameSessionID: session.ID, IdempotencyKey: &w.key,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find the event of this idempotency key: %w", err)
	}
	quietAnswer := w.kind == eventReactionAnswered && done.Kind == eventLegendarySaveAnswered
	if done.Kind != w.kind && !quietAnswer && (w.altKind == "" || done.Kind != w.altKind) {
		return false, errKeyReused()
	}
	// The key was used for another request of the same kind: a retry has the very same
	// one. An event from before the hash was kept has none, and is replayed as it was.
	if hashDiffers(done.IdempotencyHash, w.hash) && (w.sameHeld == nil || !w.sameHeld(ctx, q, done.IdempotencyHash)) {
		return false, errKeyReused()
	}
	if err := keyAuthorOnly(done, w.m.UserID); err != nil {
		return false, err
	}
	res.repeated = true // a retry of a change already made
	res.payload = done.Payload
	return true, nil
}

// openChange builds the change's transaction state: the table's rules and the combat
// the change is about, found in the session and checked against the sight.
func (s *Service) openChange(ctx context.Context, tx pgx.Tx, h *hints, q *playdb.Queries, session playdb.GameSession, w combatWrite, sight *fogSight) (*combatTx, error) {
	c := &combatTx{tx: tx, q: q, session: session, now: s.now(), kind: w.kind, actorUserID: w.m.UserID, svc: s, master: w.m.Role == authz.RoleMaster, by: viewerOf(w.m), sight: sight, hash: w.hash, pass: passOf(ctx), hints: h}
	var err error
	if c.rules, err = s.tableRules(ctx, tx, w.m.CampaignID); err != nil {
		return nil, err
	}
	id := cmp.Or(w.encounterID, w.sightOf)
	if id == "" {
		return c, nil
	}
	enc, err := q.GetEncounterInSession(ctx, playdb.GetEncounterInSessionParams{GameSessionID: session.ID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("encounter not found"))
	}
	if err != nil {
		return nil, fmt.Errorf("find the encounter: %w", err)
	}
	if sight != nil && enc.Revision != sight.rev {
		return nil, errSightStale
	}
	if w.encounterID == "" {
		return c, nil
	}
	c.enc = enc
	return c, s.settleSpaces(ctx, c) // the terrain may have changed since the last change
}

// settleChange follows what the change did through the rest of the combat, before the
// change's own event is written.
func (s *Service) settleChange(ctx context.Context, c *combatTx) error {
	// Where the change left the creatures, for what follows and, once a rider may have fallen, for who reads next.
	if err := s.settleSpaces(ctx, c); err != nil {
		return err
	}
	if err := s.settleRest(ctx, c); err != nil {
		return err
	}
	return s.settleSpaces(ctx, c)
}

// settleRest is settleChange between the two times the spaces are worked out. pruneOffers, pruneHolds and pruneQuestions
// note in c.released who reads what they end. A window is told by its note (changedWaits), a turn that passes by
// releaseHeldTurn, and a rider that falls with no window by its own move.
func (s *Service) settleRest(ctx context.Context, c *combatTx) error {
	// A change to a combatant's hit points may defeat a creature or give one back
	// (MR-037): the creatures follow.
	if err := s.syncCreatures(ctx, c); err != nil {
		return err
	}
	// A mount at 0 hit points under its rider asks the rider for its dismount.
	if err := s.openDefeatedMounts(ctx, c); err != nil {
		return err
	}
	// The offers nobody can answer any more stop holding the mover's turn.
	if err := s.pruneOffers(ctx, c); err != nil {
		return err
	}
	// A grapple ends when its grappler is incapacitated or the grappled creature leaves its reach.
	if err := s.pruneHolds(ctx, c, ""); err != nil {
		return err
	}
	// An area that holds only who is in it (Web) lets go of who the change left outside.
	if err := s.releaseLeavers(ctx, c); err != nil {
		return err
	}
	// The reaction windows that stopped being valid close, what the ones that are all answered held goes on, and the
	// questions that wait for nothing any more end.
	if err := s.settleReactions(ctx, c); err != nil {
		return err
	}
	// A readier the change defeated (or that a replayed action defeated) loses its readied action, and a held spell goes
	// with its concentration, and the concentration with the held spell. The windows of the rows that stopped waiting
	// close now (readiedGone), so the table does not wait for them.
	ended, err := settleReadied(ctx, c)
	if err != nil {
		return err
	}
	if ended {
		if err := s.settleReactions(ctx, c); err != nil {
			return err
		}
	}
	// A hit with no damage that no window holds any more closes, and what follows it is offered (combat_attack_empty.go).
	return s.closeEmptyHits(ctx, c)
}

// record writes the change's event and keeps in the result what the handlers and the log
// line read of it.
func (r *changeRun) record(ctx context.Context, c *combatTx, w combatWrite, payload any) error {
	r.res.encounterID = c.enc.ID
	r.res.kind = c.kind
	r.res.characterID = conv.OrZero(c.characterID)
	r.res.event = nil
	if ev, ok := payload.(actionEvent); ok {
		r.res.event = &ev
	}
	r.ended = c
	c.stamped = nil
	payload, err := c.svc.withHolds(ctx, c, payload)
	if err != nil {
		return err
	}
	if payload, err = sayDropped(ctx, c, c.kind, payload); err != nil {
		return err
	}
	if payload, err = c.keepTurn(ctx, payload); err != nil {
		return err
	}
	if err := insertEvent(ctx, c, c.kind, &w.m.UserID, &w.key, c.keepRules(withEndedEffects(c, payload))); err != nil {
		return err
	}
	r.last = c.stamped
	return flushZoneLines(ctx, c)
}

// endedMark is how much the change had ended at one point of it (withEndedEffects).
type endedMark struct{ effects, lines, followUps, followUpLines, temp, concentrations, zones, grapples, holds, windows, relabels int }

func (c *combatTx) endedMark() endedMark {
	return endedMark{
		len(c.endedEffects), len(c.endedLines), len(c.followUps), len(c.followUpLines), len(c.tempCleared),
		len(c.endedConcentrations), len(c.endedZones), len(c.endedHolds), len(c.madeHold), len(c.leftWindows), len(c.relabeled),
	}
}

// setFellAside gives a replayed action an empty list of who fell, so that its lines and its event name its own falls alone
// (takeFall empties the list), and of who dropped to 0 (sayDropped). restore puts the ones of before back, then those the
// replay left unsaid.
func (c *combatTx) setFellAside() (restore func()) {
	before, dropped := slices.Clip(c.fell), slices.Clip(c.dropped)
	c.fell, c.dropped = nil, nil
	return func() { c.fell, c.dropped = append(before, c.fell...), append(dropped, c.dropped...) }
}

// takeEnded puts in an event what the change ended since the mark and the windows it made hold, for the undo of that event, and
// takes them out of the change, so that a later event does not put them back a second time. An event that is not taken back
// leaves them, but for who fell prone where it is a line of the log: that line names them.
func (c *combatTx) takeEnded(m endedMark, ev actionEvent) any {
	if !c.takenBack() {
		if ownLine(c.kind) || (ev.Reaction != nil && ev.Reaction.Used) {
			ev.Fell, c.fell = c.fell, nil
		}
		return ev
	}
	moveSince(&ev.Restore, &c.endedEffects, m.effects)
	moveSince(&ev.EndedLines, &c.endedLines, m.lines)
	moveSince(&ev.FollowUps, &c.followUps, m.followUps)
	moveSince(&ev.FollowUpLines, &c.followUpLines, m.followUpLines)
	moveSince(&ev.TempCleared, &c.tempCleared, m.temp)
	moveSince(&ev.EndedConcentrations, &c.endedConcentrations, m.concentrations)
	moveSince(&ev.EndedZones, &c.endedZones, m.zones)
	moveSince(&ev.EndedHolds, &c.endedHolds, m.grapples)
	moveSince(&ev.ClosedWindows, &c.leftWindows, m.windows)
	moveSince(&ev.MadeHold, &c.madeHold, m.holds)
	moveSince(&ev.Relabeled, &c.relabeled, m.relabels)
	ev.Fell, c.fell = c.fell, nil
	return ev
}

// combatEventNames are the names of the combat's log events, where the kind
// of the session event does not already read well as `combat.<kind>`.
var combatEventNames = map[string]string{
	eventEncounterStarted: "combat.started",
	eventCombatBegun:      "combat.begun",
	eventEncounterEnded:   "combat.ended",
	eventTurnEnded:        "combat.turn_passed",
	eventAttackRolled:     "combat.attack_resolved",
	eventSpellCast:        "combat.spell_resolved",
}

// logCombatEvent writes the DEBUG `event` line of a combat change that was
// committed (not a retry, which changed nothing). One place covers every
// change that goes through write: the session event's kind is the name, and
// the line carries ids and the attack's outcome only, never a name.
func (s *Service) logCombatEvent(ctx context.Context, res combatResult) {
	if res.kind == "" || res.repeated {
		return
	}
	name, ok := combatEventNames[res.kind]
	if !ok {
		name = "combat." + res.kind
	}
	attrs := []slog.Attr{slog.String("session_id", res.session.ID), slog.String("encounter_id", res.encounterID)}
	if res.characterID != "" {
		attrs = append(attrs, slog.String("character_id", res.characterID))
	}
	if ev := res.event; ev != nil {
		if ev.Actor != "" {
			attrs = append(attrs, slog.String("combatant_id", ev.Actor))
		}
		if ev.Target != "" {
			attrs = append(attrs, slog.String("target_id", ev.Target))
		}
		if ev.Outcome != "" {
			attrs = append(attrs, slog.String("outcome", ev.Outcome))
		}
		if ev.Round > 0 {
			attrs = append(attrs, slog.Int("round", int(ev.Round)))
		}
	}
	logging.Event(ctx, s.logger, name, attrs...)
}

// eventPayloadBudget is how many bytes of payload a trap's firing or a list of the
// monsters put in a combat takes before it is written as several events: the table
// (session_events) refused more than 4096 when it was made (migration 00024), with room
// left for the fog's stamp. It allows 16 KiB since migration 00200; what keeps any other
// event under that is undoHelpersBudget (combat_event_budget.go).
const eventPayloadBudget = 3500

// insertEvent appends a session event inside the change's transaction. A firing
// of a trap whose caught creatures do not fit one event is written as several
// (insertFiringInParts).
func insertEvent(ctx context.Context, c *combatTx, kind string, actor, key *string, payload any) error {
	_, err := insertEventID(ctx, c, kind, actor, key, payload)
	return err
}

// keepUnseated puts the riders the change's dismissals took off their mounts on the event that names the dismissed creatures.
func (c *combatTx) keepUnseated(ev actionEvent) actionEvent {
	if len(ev.Dismissed) > 0 && len(ev.Unseated) == 0 && len(c.unseated) > 0 {
		ev.Unseated, c.unseated = c.unseated, nil
	}
	return ev
}

// causeKinds are the lines that say what made a creature fall, for a change whose own event is no line.
var causeKinds = []string{eventLastingAdded, eventLastingChanged, eventLastingSaved, eventLastingTriggered, eventZoneTriggered, eventHitRider}

// ownLine says the change's own event is a line of the log, which then says whom the change made fall. An answered window
// is one only when the reaction was used.
func ownLine(kind string) bool {
	_, ok := logHandlers[kind]
	return ok && kind != eventReactionAnswered
}

// takeFall puts the falls of a change whose own event is no line on the line of their cause. A line written while a
// concentration ends (holdFall) is what the fall ended or left behind.
func (c *combatTx) takeFall(kind string, ev actionEvent) actionEvent {
	if slices.Contains(causeKinds, kind) && !ownLine(c.kind) && c.holdFall == 0 && ev.Fell == nil && c.kind != eventActionUndone {
		ev.Fell, c.fell = c.fell, nil
	}
	return ev
}

// insertEventID is insertEvent that returns the event's ID (a firing written as
// several events, the first one's), for a change whose own event names it.
func insertEventID(ctx context.Context, c *combatTx, kind string, actor, key *string, payload any) (string, error) {
	if ev, ok := payload.(actionEvent); ok {
		if ev.Beside != nil && !slices.Contains(besideKinds, kind) { // the reading asks for these kinds alone
			return "", fmt.Errorf("an event of kind %s cannot say who stands beside whom", kind)
		}
		ev.ByZoneMove = ev.ByZoneMove || c.areaAnswer() // a line it wrote goes back with it
		var err error
		ev = c.nameCheckCut(c.keepUnseated(c.takeFall(kind, ev)))
		if ev, err = c.stampLine(ctx, kind, ev); err != nil { // who could see it, on a fog map
			return "", err
		}
		c.stamped, c.besideRead = &ev, nil
		c.keepAudience(kind, ev)
		payload = ev
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode the event payload: %w", err)
	}
	if ev, ok := payload.(actionEvent); ok && len(body) > eventPayloadBudget && ev.Trap != nil && len(ev.Trap.Caught) > 1 {
		return insertFiringInParts(ctx, c, kind, actor, key, ev)
	}
	// An action never fails because of what only its undo needs (combat_event_budget.go).
	if ev, ok := payload.(actionEvent); ok && len(body) > undoHelpersBudget {
		if body, err = c.fitBudget(ctx, kind, ev); err != nil {
			return "", err
		}
	}
	return insertRaw(ctx, c, kind, actor, key, body)
}

// The request hash of a change and whether a kept one differs (play/shaping).
var requestHash, hashDiffers = shaping.RequestHash, shaping.HashDiffers

// hashOf is the request hash to keep with an event: the change's own, on the event that
// carries its key.
func hashOf(c *combatTx, key *string) *string {
	if key == nil {
		return nil
	}
	return c.hash
}

// insertRaw writes an encoded event and returns its ID.
func insertRaw(ctx context.Context, c *combatTx, kind string, actor, key *string, body []byte) (string, error) {
	return insertRawAs(ctx, c, kind, actor, c.characterID, key, body)
}

// insertRawAs is insertRaw for an event whose author is not the change's: the user and the character it names.
func insertRawAs(ctx context.Context, c *combatTx, kind string, actor, character, key *string, body []byte) (string, error) {
	seq, err := c.q.NextSessionEventSeq(ctx, c.session.ID)
	if err != nil {
		return "", fmt.Errorf("next event number: %w", err)
	}
	// The combat log and the undo find the event by its combat.
	var encounterID *string
	if c.enc.ID != "" {
		encounterID = &c.enc.ID
	}
	row, err := insertSessionEvent(ctx, c.q, playdb.InsertSessionEventParams{
		GameSessionID: c.session.ID, Seq: seq, Kind: kind, ActorUserID: actor, CharacterID: character,
		Payload: body, IdempotencyKey: key, CreatedAt: c.now, EncounterID: encounterID, IdempotencyHash: hashOf(c, key),
	})
	if err != nil {
		return "", fmt.Errorf("insert session event: %w", err)
	}
	c.keepLine(kind, row.ID)
	return row.ID, nil
}

// insertFiringInParts writes a trap's firing whose creatures do not fit one event
// as several, back to back: the first carries the firing (and the idempotency key,
// so a retry finds it), and each next one adds the creatures that did not fit to
// it, as the master's own "add creatures to a firing" does (ExtendsID), marked as a
// part (trapFireEvent.Part) so that an undo takes the whole firing back at once. It
// returns the ID of the first event, the firing's.
func insertFiringInParts(ctx context.Context, c *combatTx, kind string, actor, key *string, ev actionEvent) (string, error) {
	caught := ev.Trap.Caught
	with := func(base actionEvent, trap trapFireEvent, from, to int) ([]byte, actionEvent, error) {
		trap.Caught = caught[from:to]
		base.Trap = &trap
		body, err := json.Marshal(base)
		if err != nil {
			return nil, base, fmt.Errorf("encode the event payload: %w", err)
		}
		return body, base, nil
	}
	size := func(base actionEvent, trap trapFireEvent, from int) func(count int) bool {
		return func(count int) bool {
			body, _, err := with(base, trap, from, from+count)
			return err == nil && len(body) <= eventPayloadBudget
		}
	}
	n := shaping.FitPrefix(len(caught), size(ev, *ev.Trap, 0))
	body, _, err := with(ev, *ev.Trap, 0, n)
	if err != nil {
		return "", err
	}
	hostID, err := insertRaw(ctx, c, kind, actor, key, body)
	if err != nil {
		return "", err
	}
	group := ev.Trap.ExtendsID // the firing the parts add to: this one, unless it extends another
	if group == "" {
		group = hostID
	}
	part := actionEvent{Round: ev.Round, Secret: ev.Secret, Fogged: ev.Fogged, SeenBy: ev.SeenBy, Actor: ev.Actor}
	trap := trapFireEvent{PointID: ev.Trap.PointID, MapID: ev.Trap.MapID, Manual: ev.Trap.Manual, ExtendsID: group, Part: true}
	for at := n; at < len(caught); at += n {
		n = shaping.FitPrefix(len(caught)-at, size(part, trap, at))
		body, _, err := with(part, trap, at, at+n)
		if err != nil {
			return "", err
		}
		if _, err := insertRaw(ctx, c, kind, actor, nil, body); err != nil {
			return "", err
		}
	}
	return hostID, nil
}

// publishTimeout bounds what finish reads and publishes after a commit, which
// no longer depends on the caller's patience.
const publishTimeout = 10 * time.Second

// afterCommit is the context for telling the streams about a change already committed:
// the request's values (the fog memo, the log fields) without its cancellation, bounded
// by publishTimeout. Call stop when done.
func afterCommit(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
}

// finish builds the handler's answer after a change: it reads the combat
// the change was about (the session's latest, for a retried start), lets
// publish tell the streams, and returns the combat as the caller sees it.
//
// The change is already committed, so the reading and the telling run on a
// context that outlives the call: a client that hangs up, or a deadline that
// passes, must not leave the master and the players without the hint. A retry
// of a change already made (a repeated key) tells the streams too, with the
// hints every change gives, because the first call may have died before
// telling: a hint only says "read again", so a second one is harmless.
func (s *Service) finish(ctx context.Context, m authz.Membership, res combatResult, publish func(ctx context.Context, d *encounterData)) (*playv1.Encounter, error) {
	pctx, stop := afterCommit(ctx)
	defer stop()
	var enc playdb.Encounter
	var err error
	if res.encounterID != "" {
		enc, err = s.queries.GetEncounterInSession(pctx, playdb.GetEncounterInSessionParams{GameSessionID: res.session.ID, ID: res.encounterID})
	} else {
		enc, err = s.queries.GetLatestEncounter(pctx, res.session.ID)
	}
	if err != nil {
		return nil, s.dbError(ctx, "find the encounter", err)
	}
	d, err := loadEncounter(pctx, s.queries, enc, s.d20Rerolls)
	if err != nil {
		return nil, s.dbError(ctx, "read the encounter", err)
	}
	// The sight read after the commit is read once for the publishers and the answer;
	// the one read before it says who could see the old squares.
	pctx = withSay(withFogMemo(pctx, res.sight, res.lines), s.sayWith(res.seq))
	switch {
	case publish == nil:
	case res.repeated:
		s.publishRetried(pctx, m.CampaignID, res, d)
	default:
		publish(pctx, d)
	}
	return s.viewFor(withFogMemo(ctx, res.sight, res.lines), m, d)
}

// publishRetried is what a retry of a committed change tells the streams: the
// combat changed and its log did, to the players only when the first call's
// event was not one a hidden combatant is in. It tells the forced moves the stored event made again.
func (s *Service) publishRetried(ctx context.Context, campaignID string, res combatResult, d *encounterData) {
	ev, err := readEvent(res.payload)
	if err != nil || ev.Secret {
		s.publishEncounterChangedToMaster(ctx, campaignID, d.enc) // the players were not told of the first call: nor of its replay
	} else {
		s.publishEncounterChanged(ctx, campaignID, d.enc)
	}
	s.publishLogChange(ctx, campaignID, d.enc.ID, err == nil && !ev.Secret, err == nil && ev.Undone != "") // a retried undo rewrote the log too
	if err == nil {                                                                                        // the forced moves the stored event made: the first call may have died before it told them
		moves := pushesOf(ev.Hits)
		if ev.Rider != nil {
			moves = append(moves, ev.Rider.Pushed)
		}
		s.publishPushed(ctx, campaignID, d, moves)
	}
}

// changed is the usual publish: a hint that the combat changed.
func (s *Service) changed(campaignID string) func(ctx context.Context, d *encounterData) {
	return func(ctx context.Context, d *encounterData) { s.publishEncounterChanged(ctx, campaignID, d.enc) }
}

// parseCall reads what every combat call carries after the caller is known: the
// idempotency key, then the combat. The order is the order of the refusals.
func parseCall(keyRaw, encounterRaw string) (key, encID string, err error) {
	if key, err = parseKey(keyRaw); err != nil {
		return "", "", err
	}
	if encID, err = parseCombatID(encounterRaw, "encounter"); err != nil {
		return "", "", err
	}
	return key, encID, nil
}

// memberCall reads the head of a request any member of the campaign may make, in the
// order the refusals are given: who may call, the key, then the combat.
func memberCall(ctx context.Context, campaignID, keyRaw, encounterRaw string) (m authz.Membership, key, encID string, err error) {
	if m, err = authz.RequireCampaignMember(ctx, campaignID); err != nil {
		return m, "", "", err
	}
	key, encID, err = parseCall(keyRaw, encounterRaw)
	return m, key, encID, err
}

// masterCall reads the head of a request only the master may make, in the order the
// refusals are given: who may call, the key, then the combat.
func masterCall(ctx context.Context, campaignID, keyRaw, encounterRaw string) (m authz.Membership, key, encID string, err error) {
	if m, err = authz.RequireCampaignRole(ctx, campaignID, authz.RoleMaster); err != nil {
		return m, "", "", err
	}
	key, encID, err = parseCall(keyRaw, encounterRaw)
	return m, key, encID, err
}

// listCombatants reads the combatants of the combat c.enc.
func listCombatants(ctx context.Context, c *combatTx) ([]playdb.Combatant, error) {
	cs, err := c.q.ListCombatants(ctx, c.enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the combatants: %w", err)
	}
	if c.svc == nil {
		return cs, nil
	}
	return c.svc.standingNow(ctx, c, cs) // a move of this change may have left a row behind
}

// touch bumps the encounter's revision, as every change of a combat does, and keeps
// the new row in c.enc.
func touch(ctx context.Context, c *combatTx) error {
	enc, err := c.q.TouchEncounter(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("touch the encounter: %w", err)
	}
	c.enc = enc
	return nil
}

// parseKey reads an idempotency key.
func parseKey(raw string) (string, error) {
	key, err := uuid.Parse(raw)
	if err != nil {
		return "", connect.NewError(connect.CodeInvalidArgument, errors.New("idempotency_key must be a UUID"))
	}
	return key.String(), nil
}

// parseCombatID reads an ID of a combat or a combatant: not a UUID names
// nothing.
func parseCombatID(raw, what string) (string, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return "", connect.NewError(connect.CodeNotFound, errors.New(what+" not found"))
	}
	return id.String(), nil
}

func errCombatantNotFound() error {
	return connect.NewError(connect.CodeNotFound, errors.New("combatant not found"))
}

// errEncounter is CombatService's failed_precondition, with the
// EncounterBlocked detail that tells the app why. edit fills the detail's
// extra fields.
func errEncounter(reason playv1.EncounterBlockedReason, msg string, edit ...func(*playv1.EncounterBlocked)) error {
	blocked := &playv1.EncounterBlocked{Reason: reason}
	for _, e := range edit {
		e(blocked)
	}
	detail, _ := connect.NewErrorDetail(blocked)
	return blockedError(msg, detail)
}

// findCombatant returns the combatant with the ID, or `not_found`; for a
// player, a hidden one is not found either (RN-10), and one that is not
// theirs is `permission_denied`.
func findCombatant(cs []playdb.Combatant, id string, v combatViewer) (playdb.Combatant, error) {
	for _, c := range cs {
		if c.ID != id {
			continue
		}
		if !v.sees(c) {
			return playdb.Combatant{}, errCombatantNotFound()
		}
		return c, nil
	}
	return playdb.Combatant{}, errCombatantNotFound()
}

// mayAct checks that the viewer may act for the combatant: the master for
// anyone, a player for their own character only.
func (v combatViewer) mayAct(c playdb.Combatant) error {
	if v.master || v.owns(c) {
		return nil
	}
	return connect.NewError(connect.CodePermissionDenied, errors.New("only the combatant's player or the master may do this"))
}

// notEnded fails with ENCOUNTER_ENDED when the combat is over.
func notEnded(e playdb.Encounter) error {
	if e.Status == statusEnded {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ENCOUNTER_ENDED, "the combat has ended")
	}
	return nil
}
