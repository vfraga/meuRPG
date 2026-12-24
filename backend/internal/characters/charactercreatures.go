package characters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/names"
	"github.com/PuraFome/meuRPG/backend/internal/platform/sessiontell"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The character's creatures (MR-037): the familiar, the animals and
// undead a spell summoned, the creatures the master gave. A creature belongs
// to a player's character and lasts, from one session to the next, until the
// player or the master dismisses it. This file has the CharacterService
// methods and the storage the play module reaches through play.CombatRoster
// (casting a summoning spell, joining a combat, concentration ending, a
// combat writing hit points back). The rules (what a spell may summon, a
// creature's numbers) are package rules's; this file only stores and checks
// who may.
//
// Who sees what (RN-20): the master and the creature's owner's player read a
// creature and its hit points; for everyone else the creature is not found, as
// a character they may not see is.

// maxCreaturesPerCharacter is how many creatures a character keeps at a time:
// a sanity limit above what Conjurar Animais with a 9th circle slot (8
// creatures, four times: 32) and a familiar need together.
const maxCreaturesPerCharacter = 40

// maxCreatureName is the longest creature name, in characters.
const maxCreatureName = 40

// The database's values for a creature's source and dismissal reason
// (character_creatures_source_valid, character_creatures_dismissed_valid).
const (
	creatureSourceFamiliar = "familiar"
	creatureSourceMaster   = "master"
	creatureSourceTable    = "table"
	creatureSourceSteed    = "find_steed"
)

var creatureSourceToProto = map[string]charactersv1.CreatureSource{
	"familiar":           charactersv1.CreatureSource_CREATURE_SOURCE_FAMILIAR,
	"animate_dead":       charactersv1.CreatureSource_CREATURE_SOURCE_ANIMATE_DEAD,
	"conjure_animals":    charactersv1.CreatureSource_CREATURE_SOURCE_CONJURE_ANIMALS,
	creatureSourceMaster: charactersv1.CreatureSource_CREATURE_SOURCE_MASTER,
	creatureSourceTable:  charactersv1.CreatureSource_CREATURE_SOURCE_TABLE,
	creatureSourceSteed:  charactersv1.CreatureSource_CREATURE_SOURCE_FIND_STEED,
}

// creatureAttackNumber is the attack permission as the API's number
// (meurpg.play.v1.CreatureAttack): 1 none, 2 reaction, 3 full.
var creatureAttackNumber = map[string]int32{"none": 1, "reaction": 2, "full": 3}

// CreatureHost is what the characters module needs from the play module to keep
// creatures and combats in step (MR-037). cmd/api connects play.Service
// (SetCreatureHost); without it, a creature still lives on the list and
// nothing reaches a combat, the history or the stream.
type CreatureHost interface {
	// SettlingSight is ReviewHost's: CreaturesLeaving settles the combat.
	SettlingSight(ctx context.Context, campaignID string, run func(context.Context) error) error
	// CreaturesLeaving takes the combatants of these creatures out of the
	// campaign's combat that is not ended, inside tx, and writes the combat's
	// event. It returns the combat's ID, empty when none of them was in one.
	CreaturesLeaving(ctx context.Context, tx pgx.Tx, campaignID, actorUserID string, creatureIDs []string, at time.Time, t sessiontell.Tell) (encounterID string, err error)
	// SpendDismissal spends the action of the owner's combatant for sending a steed away, inside tx: in a running combat that holds the
	// steed it must be the owner's turn with the action unspent, or it answers the combat's refusal. It does nothing when the combat is
	// not running or the steed is not in it.
	SpendDismissal(ctx context.Context, tx pgx.Tx, campaignID, actorUserID, characterID, creatureID string, at time.Time) error
	// LockSession takes the campaign's open session's row inside tx, if there is
	// one. A change to a creature calls it first, as a combat's writes lock the
	// session before the creatures: one lock order, no deadlock.
	LockSession(ctx context.Context, tx pgx.Tx, campaignID string) error
	// CreatureRenamed gives the creature's combatant its new name in the
	// campaign's combat that is not ended, inside tx; it returns that combat's ID,
	// empty when the creature is in none.
	CreatureRenamed(ctx context.Context, tx pgx.Tx, campaignID, creatureID, name string) (encounterID string, err error)
	// CreatureInCombat says whether the creature is a combatant of the
	// campaign's combat that is not ended, inside tx.
	CreatureInCombat(ctx context.Context, tx pgx.Tx, campaignID, creatureID string) (bool, error)
	// CharacterInCombat says whether the character is a combatant of the
	// campaign's combat that is not ended, inside tx (a character in one does
	// not go back to the reserve, MR-049).
	CharacterInCombat(ctx context.Context, tx pgx.Tx, campaignID, characterID string) (bool, error)
	// AppendEvent appends an event to the history of the campaign's open
	// session inside tx; false when no session is open.
	AppendEvent(ctx context.Context, tx pgx.Tx, campaignID, kind, actorUserID string, payload []byte, at time.Time) (bool, error)
	// PublishCreaturesChanged tells the master and the owner's player that
	// their creature lists changed. Call it after the commit.
	PublishCreaturesChanged(campaignID, ownerUserID string)
	// PublishEncounterChanged tells every stream that the combat changed.
	// Call it after the commit.
	PublishEncounterChanged(ctx context.Context, campaignID, encounterID string)
}

// SetCreatureHost connects the play module.
func (s *Service) SetCreatureHost(h CreatureHost) { s.creatureHost = h }

// SetSessionHost connects the play module's funnel. Without it, the creature writes run in a transaction of their own and tell the
// streams through the CreatureHost, with no number.
func (s *Service) SetSessionHost(h sessiontell.Host) { s.sessionHost = h }

// localTold is the Tell of a write that runs without the funnel (no play module connected: a tool, a test): it keeps what the write
// told, and publish sends it through the hosts (Live, ReviewHost, CreatureHost) once the transaction committed, with no number.
type localTold struct {
	sessiontell.None
	owner, encounterID string
	creatures          bool
	replayed           bool
	xp                 bool
	vitals             []string
	events             []localEvent
	steps              []func(ctx context.Context, out sessiontell.Out)
}

// localEvent is a CharacterEvent a write told.
type localEvent struct{ owner, characterID, event string }

func (c *localTold) CreaturesChanged(owner string) { c.owner, c.creatures = owner, true }
func (c *localTold) EncounterChanged(id string)    { c.encounterID = id }
func (c *localTold) XPChanged()                    { c.xp = true }
func (c *localTold) VitalsChanged(id string)       { c.vitals = append(c.vitals, id) }
func (c *localTold) CharacterEvent(owner, id, event string) {
	c.events = append(c.events, localEvent{owner, id, event})
}

func (c *localTold) After(fn func(ctx context.Context, out sessiontell.Out)) {
	c.steps = append(c.steps, fn)
}

// Replay marks the repeat of a write already made: with no funnel there is no number to tell it with, so the repeat tells nothing.
func (c *localTold) Replay() { c.replayed = true }

// discardOut is the Out of the steps of a write with no funnel: nothing is sent.
type discardOut struct{}

func (discardOut) Send(context.Context, sessiontell.Audience, proto.Message) {}

// publishLocal sends what a write with no funnel told, once its transaction committed.
func (s *Service) publishLocal(ctx context.Context, campaignID string, told *localTold) {
	if told.replayed {
		return
	}
	if told.xp && s.live != nil {
		s.live.PublishXPChanged(campaignID)
	}
	if s.live != nil {
		for _, id := range told.vitals {
			s.live.PublishVitalsChanged(ctx, campaignID, id)
		}
	}
	if s.reviewHost != nil {
		for _, e := range told.events {
			s.reviewHost.PublishCharacterEvent(ctx, campaignID, e.owner, e.characterID, e.event)
		}
	}
	switch {
	case told.creatures:
		s.publishCreatureChange(ctx, campaignID, told.owner, told.encounterID)
	case told.encounterID != "" && s.reviewHost != nil:
		s.reviewHost.PublishEncounterChanged(ctx, campaignID, told.encounterID)
	}
	for _, step := range told.steps {
		step(ctx, discardOut{})
	}
}

// settler is the hosts' SettlingSight.
type settler interface {
	SettlingSight(ctx context.Context, campaignID string, run func(context.Context) error) error
}

// settlingSight runs a write that may settle a combat through the host, or alone with no host connected.
func (s *Service) settlingSight(ctx context.Context, host settler, campaignID string, run func(context.Context) error) error {
	if host == nil {
		return run(ctx)
	}
	return host.SettlingSight(ctx, campaignID, run)
}

// inSession runs fn on a transaction of the campaign's session, through the funnel when it is connected: the session's row is taken
// first, the write moves the session's number once and what it told goes out with it. Without the funnel fn runs in a transaction of
// its own and what it told goes out after the commit through the hosts, with no number.
func (s *Service) inSession(ctx context.Context, campaignID string, fn func(tx pgx.Tx, t sessiontell.Tell) error) error {
	if s.sessionHost != nil {
		return s.sessionHost.InSession(ctx, campaignID, fn)
	}
	var told localTold
	if err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		told = localTold{}
		return fn(tx, &told)
	}); err != nil {
		return err
	}
	s.publishLocal(ctx, campaignID, &told)
	return nil
}

// creatureView is a creature row with its owner's player.
type creatureView struct {
	charactersdb.CharacterCreature
	ownerUserID *string
}

func (v creatureView) live() bool { return v.DismissedAt == nil }

// Reasons a creature that fell in the fight is dismissed for: the steed of Find Steed disappears (its bond stays for the next cast).
const (
	dismissedDefeated    = "defeated"
	dismissedDisappeared = "disappeared"
	dismissedKeepsBond   = "dismissed"
)

// fallenReason is the reason a creature at 0 hit points is dismissed with.
func fallenReason(source string) string {
	if source == creatureSourceSteed {
		return dismissedDisappeared
	}
	return dismissedDefeated
}

// visibleTo says whether the caller may see the creature: the master, or the
// owner's player.
func (v creatureView) visibleTo(m authz.Membership) bool {
	return isMaster(m) || (v.ownerUserID != nil && *v.ownerUserID == m.UserID)
}

// characterCreatureToProto builds the CharacterCreature the caller sees. The caller may
// see it (visibleTo).
func characterCreatureToProto(content *rules.Content, c charactersdb.CharacterCreature) *charactersv1.CharacterCreature {
	d, _ := monsterDerivedOf(content, c.MonsterKey, c.StatBlock) // not in the content: no armor class
	return &charactersv1.CharacterCreature{
		Id: c.ID, CharacterId: c.CharacterID, MonsterKey: c.MonsterKey, MonsterNamePt: content.NamePT(c.MonsterKey), Name: c.Name,
		Source: creatureSourceToProto[c.Source], Attack: creatureAttackNumber[c.Attack], SummonGroupId: c.SummonGroupID,
		DependsOnConcentration: c.ConcentrationCastID != nil,
		HitPointsCurrent:       c.HpCurrent, HitPointsMax: c.HpMax, CreatedAt: timestamppb.New(c.CreatedAt), ArmorClass: i32(d.ArmorClass),
		CreatureType: c.CreatureType, Bonded: c.Bonded, StaysPt: staysPt(content, c),
	}
}

// staysPt says until when a summoned creature stays; "" for one with no time (the master's gift among them).
func staysPt(content *rules.Content, c charactersdb.CharacterCreature) string {
	rule, _ := content.SummonRule(conv.OrZero(c.SummonKey))
	return rule.Duration.StaysPt()
}

// creatureOf is the link.Creature of a row: the numbers a combat copies come
// from the stat block (its Dexterity modifier, its speeds).
func creatureOf(content *rules.Content, v creatureView) link.Creature {
	out := link.Creature{
		ID: v.ID, CharacterID: v.CharacterID, OwnerUserID: conv.OrZero(v.ownerUserID), MonsterKey: v.MonsterKey, Name: v.Name,
		Source: v.Source, SummonKey: conv.OrZero(v.SummonKey), Attack: v.Attack, GroupID: v.SummonGroupID, DependsOnConcentration: v.ConcentrationCastID != nil,
		HitPointsCurrent: int(v.HpCurrent), HitPointsMax: int(v.HpMax), CreatureType: v.CreatureType, Bonded: v.Bonded,
	}
	if d, ok := content.MonsterDerived(v.MonsterKey); ok {
		out.InitiativeBonus = d.Initiative
		// Every speed of the stat block, each the limit of its own way of moving (SRD 5.1, "Using Different
		// Speeds"): one that walks and flies chooses, and the swim and climb speeds count on their surfaces.
		out.SpeedFt, out.SpeedFlyFt = d.SpeedWalkFt, d.SpeedFlyFt
		out.Hovers = d.Hover
		out.SpeedSwimFt, out.SpeedClimbFt, out.SpeedBurrowFt = d.SpeedSwimFt, d.SpeedClimbFt, d.SpeedBurrowFt
		jumps := combat.JumpLimits(d)
		out.JumpLongDFt, out.JumpHighDFt = jumps.LongRunning, jumps.HighRunning
	}
	if c, ok := content.CreatureByKey(v.MonsterKey); ok {
		out.Size = strings.ToLower(c.Size)
	}
	if rule, ok := content.SummonRule(out.SummonKey); ok {
		out.ActsOnOwnerBonus, out.CommandRangeFt, out.Duration = rule.TurnMode == rules.SummonTurnOwnerBonusAction, rule.CommandRangeFt, rule.Duration
	}
	out.TextActions, out.MendingDice = content.CreatureTextActions(v.MonsterKey)
	return out
}

func viewOfRow(r charactersdb.GetCharacterCreatureRow) creatureView {
	return creatureView{CharacterCreature: r.CharacterCreature, ownerUserID: r.PlayerUserID}
}

// findCreature reads a creature of the campaign that the caller may see and
// that is still with its owner; not found otherwise. With lock, it locks the
// row.
func (s *Service) findCreature(ctx context.Context, q *charactersdb.Queries, m authz.Membership, rawID string, lock bool) (creatureView, error) {
	id, ok := uid.Canonical(rawID)
	if !ok {
		return creatureView{}, errCreatureNotFound()
	}
	var v creatureView
	if lock {
		row, err := q.GetCharacterCreatureForUpdate(ctx, charactersdb.GetCharacterCreatureForUpdateParams{CampaignID: m.CampaignID, ID: id})
		if err != nil {
			return creatureView{}, notFoundOr(err, "read a creature")
		}
		v = creatureView{CharacterCreature: row.CharacterCreature, ownerUserID: row.PlayerUserID}
	} else {
		row, err := q.GetCharacterCreature(ctx, charactersdb.GetCharacterCreatureParams{CampaignID: m.CampaignID, ID: id})
		if err != nil {
			return creatureView{}, notFoundOr(err, "read a creature")
		}
		v = viewOfRow(row)
	}
	if !v.live() || !v.visibleTo(m) {
		return creatureView{}, errCreatureNotFound()
	}
	return v, nil
}

func notFoundOr(err error, what string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return errCreatureNotFound()
	}
	return wrap(what, err)
}

func errCreatureNotFound() error {
	return connect.NewError(connect.CodeNotFound, errors.New("creature not found"))
}

// cleanCreatureName checks a creature's name: 1 to 40 characters on one line.
func cleanCreatureName(raw string) (string, error) {
	name, err := names.Clean(raw, maxCreatureName)
	if err != nil {
		return "", invalidArgument(fieldErr("name", "%s", err.Error()))
	}
	return name, nil
}

// lockSession takes the session's lock before any creature row (see
// CreatureHost.LockSession).
func (s *Service) lockSession(ctx context.Context, tx pgx.Tx, campaignID string) error {
	if s.creatureHost == nil {
		return nil
	}
	return s.creatureHost.LockSession(ctx, tx, campaignID)
}

// ListCharacterCreatures implements charactersv1connect.CharacterServiceHandler.
func (s *Service) ListCharacterCreatures(
	ctx context.Context,
	req *connect.Request[charactersv1.ListCharacterCreaturesRequest],
) (*connect.Response[charactersv1.ListCharacterCreaturesResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	id, ok := uid.Canonical(req.Msg.GetCharacterId())
	if !ok {
		return nil, errCharacterNotFound()
	}
	row, err := s.queries.GetCharacter(ctx, charactersdb.GetCharacterParams{CampaignID: m.CampaignID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errCharacterNotFound()
	}
	if err != nil {
		return nil, s.dbError(ctx, "read a character", err)
	}
	if !canSee(m, row.Kind, row.Status, row.PlayerUserID) {
		return nil, errCharacterNotFound()
	}
	if row.Kind != kindPlayer {
		return nil, invalidArgument(fieldErr("character_id", "is an NPC: only a player's character has creatures"))
	}
	rows, err := s.queries.ListLiveCreaturesOfCharacters(ctx, charactersdb.ListLiveCreaturesOfCharactersParams{CampaignID: m.CampaignID, CharacterIds: []string{id}})
	if err != nil {
		return nil, s.dbError(ctx, "list the creatures", err)
	}
	content, err := s.contentFor(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read rules content", err)
	}
	out := &charactersv1.ListCharacterCreaturesResponse{}
	for _, r := range rows {
		out.Creatures = append(out.Creatures, characterCreatureToProto(content, r.CharacterCreature))
	}
	return connect.NewResponse(out), nil
}

// creatureGift is a GiveCreature request that passed the checks made before the
// transaction.
type creatureGift struct {
	m           authz.Membership
	characterID string
	monsterKey  string
	name        string
	content     *rules.Content
	// scopedKey and requestHash are the idempotency key as it is kept and the hash
	// of the whole request: a retry returns the first creature and gives no other.
	scopedKey, requestHash *string
}

// GiveCreature implements charactersv1connect.CharacterServiceHandler.
func (s *Service) GiveCreature(
	ctx context.Context,
	req *connect.Request[charactersv1.GiveCreatureRequest],
) (*connect.Response[charactersv1.GiveCreatureResponse], error) {
	g, err := s.readCreatureGift(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	var created charactersdb.CharacterCreature
	err = s.inSession(ctx, g.m.CampaignID, func(tx pgx.Tx, t sessiontell.Tell) error {
		var (
			ownerUser string
			replayed  bool
			err       error
		)
		created, ownerUser, replayed, err = s.giveCreatureInTx(ctx, tx, g)
		if err == nil {
			if replayed {
				t.Replay() // the first call may have died before it told: the lists go out again with the number as it stands
			}
			t.CreaturesChanged(ownerUser)
		}
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "give a creature", err)
	}
	return connect.NewResponse(&charactersv1.GiveCreatureResponse{Creature: characterCreatureToProto(g.content, created)}), nil
}

// readCreatureGift checks a gift in the order the client is told about it: the
// caller, the character's ID, the creature, the name and the idempotency key.
func (s *Service) readCreatureGift(ctx context.Context, msg *charactersv1.GiveCreatureRequest) (creatureGift, error) {
	m, err := authz.RequireCampaignRole(ctx, msg.GetCampaignId(), authz.RoleMaster)
	if err != nil {
		return creatureGift{}, err
	}
	id, ok := uid.Canonical(msg.GetCharacterId())
	if !ok {
		return creatureGift{}, errCharacterNotFound()
	}
	content, err := s.contentFor(ctx, nil, m.CampaignID)
	if err != nil {
		return creatureGift{}, s.dbError(ctx, "read rules content", err)
	}
	key := msg.GetMonsterKey()
	if _, ok := content.CreatureByKey(key); !ok {
		return creatureGift{}, invalidArgument(fieldErr("monster_key", "is not an SRD creature"))
	}
	name, err := optionalCreatureName(msg.GetName())
	if err != nil {
		return creatureGift{}, err
	}
	idemKey, err := cleanCreatureCreateKey(msg.GetIdempotencyKey())
	if err != nil {
		return creatureGift{}, err
	}
	return creatureGift{
		m: m, characterID: id, monsterKey: key, name: name, content: content,
		scopedKey: idem.Scope(m.CampaignID, idemKey), requestHash: idem.Hash(msg),
	}, nil
}

// optionalCreatureName is cleanCreatureName for a name the request may leave
// empty (the creature then takes its Portuguese name).
func optionalCreatureName(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	return cleanCreatureName(raw)
}

// cleanCreatureCreateKey checks a gift's idempotency key: none, or a UUID.
func cleanCreatureCreateKey(raw string) (string, error) {
	key, err := idem.Clean(raw)
	if err != nil {
		return "", err
	}
	if key != "" {
		if _, ok := uid.Canonical(key); !ok {
			return "", invalidArgument(fieldErr("idempotency_key", "must be a UUID"))
		}
	}
	return key, nil
}

// giveCreatureInTx locks, finds the owner and makes the creature, or finds the
// one an earlier call with the same key made (replayed). It also returns the
// owner's player.
func (s *Service) giveCreatureInTx(ctx context.Context, tx pgx.Tx, g creatureGift) (created charactersdb.CharacterCreature, ownerUser string, replayed bool, err error) {
	q := s.queries.WithTx(tx)
	// The session first, as every combat write does (the gift writes a session
	// event); then the owner, so two calls for the same character take turns.
	if err := s.lockSession(ctx, tx, g.m.CampaignID); err != nil {
		return created, "", false, err
	}
	owner, err := visibleForUpdate(ctx, q, g.m, g.characterID)
	if err != nil {
		return created, "", false, err
	}
	created, replayed, err = idem.Create(ctx, g.scopedKey, g.requestHash, q.GetCharacterCreatureByCreateKey,
		func(c charactersdb.CharacterCreature) *string { return c.CreateHash },
		func() (charactersdb.CharacterCreature, error) { return s.insertCreatureGift(ctx, tx, q, g, owner) })
	return created, conv.OrZero(owner.PlayerUserID), replayed, err
}

// insertCreatureGift makes the gift: one creature of the master, at full hit
// points and free to attack, with its key kept and its event written.
func (s *Service) insertCreatureGift(ctx context.Context, tx pgx.Tx, q *charactersdb.Queries, g creatureGift, owner charactersdb.Character) (charactersdb.CharacterCreature, error) {
	var none charactersdb.CharacterCreature
	if owner.Kind != kindPlayer || owner.Status != statusActive {
		return none, invalidArgument(fieldErr("character_id", "is not a living player's character"))
	}
	res, err := s.SummonCreatures(ctx, tx, link.Summon{
		CampaignID: g.m.CampaignID, CharacterID: g.characterID, Source: creatureSourceMaster, GroupID: uuid.New().String(),
		Creatures: []link.CreatureSpec{{MonsterKey: g.monsterKey, Name: g.name, Attack: "full"}},
	})
	if err != nil {
		return none, err
	}
	if g.scopedKey != nil {
		if err := q.SetCharacterCreatureCreateKey(ctx, charactersdb.SetCharacterCreatureCreateKeyParams{
			CampaignID: g.m.CampaignID, ID: res.Created[0].ID, CreateKey: g.scopedKey, CreateHash: g.requestHash,
		}); err != nil {
			return none, wrap("keep the creature's idempotency key", err)
		}
	}
	row, err := q.GetCharacterCreature(ctx, charactersdb.GetCharacterCreatureParams{CampaignID: g.m.CampaignID, ID: res.Created[0].ID})
	if err != nil {
		return none, wrap("read the new creature", err)
	}
	return row.CharacterCreature, s.logCreatureEvent(ctx, tx, g.m, "creature_summoned", map[string]any{
		"character_id": g.characterID, "creature_ids": []string{row.CharacterCreature.ID}, "monster_keys": []string{g.monsterKey}, "source": creatureSourceMaster,
	})
}

// logCreatureEvent writes a creature event to the open session's history, when
// there is a session and a host to write it (ADR-0007: ids and keys only).
func (s *Service) logCreatureEvent(ctx context.Context, tx pgx.Tx, m authz.Membership, kind string, payload map[string]any) error {
	if s.creatureHost == nil {
		return nil
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode the event payload: %w", err)
	}
	if _, err := s.creatureHost.AppendEvent(ctx, tx, m.CampaignID, kind, m.UserID, body, s.now()); err != nil {
		return wrap("append the creature event", err)
	}
	return nil
}

// publishCreatureChange tells the master and the owner's player that the
// creatures changed and, when encounterID names a combat, every stream of it.
// It runs after the commit; without the play module nobody is told.
func (s *Service) publishCreatureChange(ctx context.Context, campaignID, ownerUserID, encounterID string) {
	if s.creatureHost == nil {
		return
	}
	s.creatureHost.PublishCreaturesChanged(campaignID, ownerUserID)
	if encounterID != "" {
		s.creatureHost.PublishEncounterChanged(ctx, campaignID, encounterID)
	}
}

// RenameCreature implements charactersv1connect.CharacterServiceHandler.
func (s *Service) RenameCreature(
	ctx context.Context,
	req *connect.Request[charactersv1.RenameCreatureRequest],
) (*connect.Response[charactersv1.RenameCreatureResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	name, err := cleanCreatureName(req.Msg.GetName())
	if err != nil {
		return nil, err
	}
	content, err := s.contentFor(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read rules content", err)
	}
	var v creatureView
	var encounterID string
	err = s.inSession(ctx, m.CampaignID, func(tx pgx.Tx, t sessiontell.Tell) error {
		var err error
		v, encounterID, err = s.renameCreatureInTx(ctx, tx, m, req.Msg.GetCreatureId(), name)
		if err == nil {
			t.CreaturesChanged(conv.OrZero(v.ownerUserID))
			t.EncounterChanged(encounterID)
		}
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "rename a creature", err)
	}
	return connect.NewResponse(&charactersv1.RenameCreatureResponse{Creature: characterCreatureToProto(content, v.CharacterCreature)}), nil
}

// renameCreatureInTx renames the creature and its combatant; it returns the
// creature as renamed and the combat it is in ("" for none).
func (s *Service) renameCreatureInTx(ctx context.Context, tx pgx.Tx, m authz.Membership, rawID, name string) (v creatureView, encounterID string, err error) {
	q := s.queries.WithTx(tx)
	if err := s.lockSession(ctx, tx, m.CampaignID); err != nil {
		return v, "", err
	}
	if v, err = s.findCreature(ctx, q, m, rawID, true); err != nil {
		return v, "", err
	}
	if s.creatureHost != nil {
		if encounterID, err = s.creatureHost.CreatureRenamed(ctx, tx, m.CampaignID, v.ID, name); err != nil {
			return v, "", err
		}
	}
	if err := q.SetCharacterCreatureName(ctx, charactersdb.SetCharacterCreatureNameParams{CampaignID: m.CampaignID, ID: v.ID, Name: name}); err != nil {
		return v, "", wrap("rename a creature", err)
	}
	v.Name = name
	return v, encounterID, nil
}

// creatureDismissal is the reason a caller dismisses a creature with: the
// master's, or the owner's player's.
func creatureDismissal(m authz.Membership) string {
	if isMaster(m) {
		return "master"
	}
	return "owner"
}

// DismissCreature implements charactersv1connect.CharacterServiceHandler.
func (s *Service) DismissCreature(
	ctx context.Context,
	req *connect.Request[charactersv1.DismissCreatureRequest],
) (*connect.Response[charactersv1.DismissCreatureResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	reason, how := creatureDismissal(m), req.Msg.GetDismissal()
	var v creatureView
	var encounterID string
	gone := false
	err = s.settlingSight(ctx, s.creatureHost, m.CampaignID, func(ctx context.Context) error {
		return s.inSession(ctx, m.CampaignID, func(tx pgx.Tx, t sessiontell.Tell) error {
			var err error
			v, encounterID, gone, err = s.dismissCreatureInTx(ctx, tx, t, m, req.Msg.GetCreatureId(), reason, how)
			if err == nil && !gone {
				t.CreaturesChanged(conv.OrZero(v.ownerUserID))
				t.EncounterChanged(encounterID)
			}
			return err
		})
	})
	if err != nil {
		return nil, s.dbError(ctx, "dismiss a creature", err)
	}
	return connect.NewResponse(&charactersv1.DismissCreatureResponse{}), nil
}

// dismissCreatureInTx takes the creature out of its combat and away from its
// owner, with its event; it returns the creature and the combat it left ("" for
// none). gone says it was dismissed already, which changes nothing.
func (s *Service) dismissCreatureInTx(ctx context.Context, tx pgx.Tx, t sessiontell.Tell, m authz.Membership, rawID, reason string, how charactersv1.CreatureDismissal) (v creatureView, encounterID string, gone bool, err error) {
	q := s.queries.WithTx(tx)
	if err := s.lockSession(ctx, tx, m.CampaignID); err != nil {
		return v, "", false, err
	}
	if v, err = s.findCreature(ctx, q, m, rawID, true); err != nil {
		// A creature that is gone already changes nothing, for the master and
		// the owner alike; one the caller may not see is not found.
		if gone, ok := s.dismissedView(ctx, q, m, rawID); connect.CodeOf(err) == connect.CodeNotFound && ok {
			ended, err := s.releaseDismissed(ctx, q, m, gone, how)
			return gone, "", !ended, err
		}
		return v, "", false, err
	}
	if reason, encounterID, err = s.leaveCombat(ctx, tx, t, m, v, reason, how); err != nil {
		return v, "", false, err
	}
	if _, err := q.DismissCreatures(ctx, charactersdb.DismissCreaturesParams{CampaignID: m.CampaignID, Ids: []string{v.ID}, Reason: reason, At: s.now()}); err != nil {
		return v, encounterID, false, wrap("dismiss a creature", err)
	}
	if how == charactersv1.CreatureDismissal_CREATURE_DISMISSAL_RELEASE {
		if _, err := q.EndBond(ctx, charactersdb.EndBondParams{CampaignID: m.CampaignID, ID: v.ID}); err != nil {
			return v, encounterID, false, wrap("end the bond of a steed", err)
		}
	}
	return v, encounterID, false, s.logCreatureEvent(ctx, tx, m, "creature_dismissed", map[string]any{
		"character_id": v.CharacterID, "creature_ids": []string{v.ID}, "reason": reason,
	})
}

// leaveCombat takes the creature out of its combat and answers the reason it is dismissed with and the combat it left: a steed's
// dismissal costs the owner's player the action of its turn in a combat that holds it.
func (s *Service) leaveCombat(ctx context.Context, tx pgx.Tx, t sessiontell.Tell, m authz.Membership, v creatureView, reason string, how charactersv1.CreatureDismissal) (string, string, error) {
	reason, err := steedDismissal(v, reason, how)
	if err != nil || s.creatureHost == nil {
		return reason, "", err
	}
	if v.Source == creatureSourceSteed && !isMaster(m) {
		if err := s.creatureHost.SpendDismissal(ctx, tx, m.CampaignID, m.UserID, v.CharacterID, v.ID, s.now()); err != nil {
			return reason, "", err
		}
	}
	encounterID, err := s.creatureHost.CreaturesLeaving(ctx, tx, m.CampaignID, m.UserID, []string{v.ID}, s.now(), t)
	return reason, encounterID, err
}

// steedDismissal is the reason a creature is dismissed with: a steed that is dismissed (not released) keeps its bond, and its reason
// says so ("dismissed"). Releasing a creature that is not a bonded steed is refused.
func steedDismissal(v creatureView, reason string, how charactersv1.CreatureDismissal) (string, error) {
	switch {
	case how == charactersv1.CreatureDismissal_CREATURE_DISMISSAL_RELEASE && !v.Bonded:
		return "", connect.NewError(connect.CodeInvalidArgument, errors.New("only a bonded steed can be released"))
	case how != charactersv1.CreatureDismissal_CREATURE_DISMISSAL_RELEASE && v.Bonded:
		return dismissedKeepsBond, nil
	}
	return reason, nil
}

// releaseDismissed ends the bond of a steed that was dismissed already, when the request releases it: a dismissed steed keeps its bond
// until it is released. It says whether it ended one. Any other request changes nothing, and releasing what is not a bonded steed is refused.
func (s *Service) releaseDismissed(ctx context.Context, q *charactersdb.Queries, m authz.Membership, v creatureView, how charactersv1.CreatureDismissal) (bool, error) {
	if how != charactersv1.CreatureDismissal_CREATURE_DISMISSAL_RELEASE {
		return false, nil
	}
	if v.Source != creatureSourceSteed {
		return false, connect.NewError(connect.CodeInvalidArgument, errors.New("only a bonded steed can be released"))
	}
	n, err := q.EndBond(ctx, charactersdb.EndBondParams{CampaignID: m.CampaignID, ID: v.ID})
	if err != nil {
		return false, wrap("end the bond of a steed", err)
	}
	return n > 0, nil
}

// dismissedView is the creature when it exists, belongs to someone the caller may see and was dismissed: dismissing it again is not an
// error.
func (s *Service) dismissedView(ctx context.Context, q *charactersdb.Queries, m authz.Membership, rawID string) (creatureView, bool) {
	id, ok := uid.Canonical(rawID)
	if !ok {
		return creatureView{}, false
	}
	row, err := q.GetCharacterCreature(ctx, charactersdb.GetCharacterCreatureParams{CampaignID: m.CampaignID, ID: id})
	if err != nil {
		return creatureView{}, false
	}
	v := viewOfRow(row)
	return v, !v.live() && v.visibleTo(m)
}

// The kinds of the master's correction of a creature's hit points. Each is also
// the name of the field a refused amount is reported under.
const (
	creatureDamage = "damage"
	creatureHeal   = "heal"
	creatureSetHP  = "set"
)

// maxCreatureHitPointsChange is the largest damage or heal one correction takes.
const maxCreatureHitPointsChange = 9999

// creatureHitPointsChange reads the correction a request asks for: its kind and
// its amount.
func creatureHitPointsChange(msg *charactersv1.AdjustCreatureHitPointsRequest) (string, int32, error) {
	var mode string
	var amount int32
	switch change := msg.GetChange().(type) {
	case *charactersv1.AdjustCreatureHitPointsRequest_Damage:
		mode, amount = creatureDamage, change.Damage
	case *charactersv1.AdjustCreatureHitPointsRequest_Heal:
		mode, amount = creatureHeal, change.Heal
	case *charactersv1.AdjustCreatureHitPointsRequest_HitPoints:
		mode, amount = creatureSetHP, change.HitPoints
	default:
		return "", 0, invalidArgument(fieldErr("change", "set damage, heal or hit_points"))
	}
	if amount < 0 || (mode != creatureSetHP && amount > maxCreatureHitPointsChange) {
		return "", 0, invalidArgument(fieldErr(mode, "must be 0 to 9999"))
	}
	return mode, amount, nil
}

// AdjustCreatureHitPoints implements charactersv1connect.CharacterServiceHandler.
func (s *Service) AdjustCreatureHitPoints(
	ctx context.Context,
	req *connect.Request[charactersv1.AdjustCreatureHitPointsRequest],
) (*connect.Response[charactersv1.AdjustCreatureHitPointsResponse], error) {
	m, err := authz.RequireCampaignRole(ctx, req.Msg.GetCampaignId(), authz.RoleMaster)
	if err != nil {
		return nil, err
	}
	mode, amount, err := creatureHitPointsChange(req.Msg)
	if err != nil {
		return nil, err
	}

	content, err := s.contentFor(ctx, nil, m.CampaignID) // before the write: a failure after the commit would make the client retry it
	if err != nil {
		return nil, s.dbError(ctx, "read rules content", err)
	}
	var v creatureView
	defeated := false
	err = s.inSession(ctx, m.CampaignID, func(tx pgx.Tx, t sessiontell.Tell) error {
		var err error
		v, defeated, err = s.adjustCreatureInTx(ctx, tx, m, req.Msg.GetCreatureId(), mode, amount)
		if err == nil {
			t.CreaturesChanged(conv.OrZero(v.ownerUserID))
		}
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "adjust a creature's hit points", err)
	}
	out := &charactersv1.AdjustCreatureHitPointsResponse{}
	if !defeated {
		out.Creature = characterCreatureToProto(content, v.CharacterCreature)
	}
	return connect.NewResponse(out), nil
}

// adjustCreatureInTx applies the correction to a creature that is in no combat;
// at 0 hit points the creature is defeated and dismissed.
func (s *Service) adjustCreatureInTx(ctx context.Context, tx pgx.Tx, m authz.Membership, rawID, mode string, amount int32) (v creatureView, defeated bool, err error) {
	q := s.queries.WithTx(tx)
	if err := s.lockSession(ctx, tx, m.CampaignID); err != nil {
		return v, false, err
	}
	if v, err = s.findCreature(ctx, q, m, rawID, true); err != nil {
		return v, false, err
	}
	if err := s.refuseCreatureInCombat(ctx, tx, m.CampaignID, v); err != nil {
		return v, false, err
	}
	hp, err := correctedHitPoints(v, mode, amount)
	if err != nil {
		return v, false, err
	}
	if hp == 0 {
		// Out of the fight: it is dismissed (the master's correction may be undone
		// by a heal only while it is in a combat).
		if _, err := q.DismissCreatures(ctx, charactersdb.DismissCreaturesParams{CampaignID: m.CampaignID, Ids: []string{v.ID}, Reason: fallenReason(v.Source), At: s.now()}); err != nil {
			return v, true, wrap("dismiss a defeated creature", err)
		}
		return v, true, s.logCreatureEvent(ctx, tx, m, "creature_dismissed", map[string]any{
			"character_id": v.CharacterID, "creature_ids": []string{v.ID}, "reason": fallenReason(v.Source),
		})
	}
	if err := q.SetCharacterCreatureHitPoints(ctx, charactersdb.SetCharacterCreatureHitPointsParams{CampaignID: m.CampaignID, ID: v.ID, HpCurrent: hp}); err != nil {
		return v, false, wrap("set a creature's hit points", err)
	}
	v.HpCurrent = hp
	return v, false, nil
}

// refuseCreatureInCombat blocks the correction of a creature in a combat: the
// combat keeps its hit points.
func (s *Service) refuseCreatureInCombat(ctx context.Context, tx pgx.Tx, campaignID string, v creatureView) error {
	if s.creatureHost == nil {
		return nil
	}
	inCombat, err := s.creatureHost.CreatureInCombat(ctx, tx, campaignID, v.ID)
	if err != nil {
		return err
	}
	if inCombat {
		return errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_CREATURE_IN_COMBAT, v.CharacterID)
	}
	return nil
}

// correctedHitPoints is the creature's hit points after the correction: a damage
// stops at 0, a heal at the maximum, and a set above the maximum is refused.
func correctedHitPoints(v creatureView, mode string, amount int32) (int32, error) {
	switch mode {
	case creatureDamage:
		return max(v.HpCurrent-amount, 0), nil
	case creatureHeal:
		return min(v.HpCurrent+amount, v.HpMax), nil
	case creatureSetHP:
		if amount > v.HpMax {
			return 0, invalidArgument(fieldErr("hit_points", "must be 0 to %d", v.HpMax))
		}
		return amount, nil
	}
	return v.HpCurrent, nil
}
