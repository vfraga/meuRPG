package characters

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/sessiontell"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Preparing spells (SRD 5.1: a class that prepares changes its list after a long rest). The sheet's save is the editor's
// way; SetPreparedSpells changes only prepared_spell_keys, on a locked sheet too, inside the window a long rest opens. The
// master needs no window and spends none.

const (
	// eventCharacterSpellsPrepared is the kind of the session event of a changed list (session_event_kinds). Its payload
	// has the character and two counts, never a spell's name.
	eventCharacterSpellsPrepared = "character_spells_prepared"

	// maxSpellKeyLength bounds a spell key of a request.
	maxSpellKeyLength = 100

	preparedField = "prepared_spell_keys"
)

// preparedRequest is a SetPreparedSpells request whose shape is checked.
type preparedRequest struct {
	id       string
	keys     []string
	revision int32
}

// preparedResult is what the transaction leaves: the row, and how many spells came in and went out.
type preparedResult struct {
	row             charactersdb.Character
	changed, closed bool
	in, out         int
}

// SetPreparedSpells implements charactersv1connect.CharacterServiceHandler.
func (s *Service) SetPreparedSpells(
	ctx context.Context,
	req *connect.Request[charactersv1.SetPreparedSpellsRequest],
) (*connect.Response[charactersv1.SetPreparedSpellsResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	in, err := readPreparedRequest(req.Msg)
	if err != nil {
		return nil, err
	}
	// Read before the transaction too, so a campaign whose content cannot be read answers before any row is locked.
	if _, err := s.contentFor(ctx, nil, m.CampaignID); err != nil {
		return nil, s.dbError(ctx, "read rules content", err)
	}
	var done preparedResult
	var content *rules.Content
	// Under the funnel: the session's row first (the combat check and the history line take it too), then the character's.
	err = s.inSession(ctx, m.CampaignID, func(tx pgx.Tx, t sessiontell.Tell) error {
		var err error
		if content, err = s.contentFor(ctx, tx, m.CampaignID); err != nil {
			return wrap("read rules content", err)
		}
		done, err = s.prepareIn(ctx, tx, content, m, in)
		if err == nil && (done.changed || done.closed) {
			t.VitalsChanged(in.id) // to the master and the character's player only
		}
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "prepare a character's spells", err)
	}
	if done.changed {
		logging.Event(ctx, s.logger, "character.spells_prepared", slog.String("character_id", in.id),
			slog.Int("in", done.in), slog.Int("out", done.out), slog.Bool("by_master", isMaster(m)), slog.String("by_user_id", m.UserID))
	}
	c, err := s.character(ctx, content, done.row, m)
	if err != nil {
		return nil, s.dbError(ctx, "read a character with its spells prepared", err)
	}
	return connect.NewResponse(&charactersv1.SetPreparedSpellsResponse{Character: c}), nil
}

// readPreparedRequest checks what needs no database, in order: the character's id, the revision and the shape of the keys.
func readPreparedRequest(msg *charactersv1.SetPreparedSpellsRequest) (preparedRequest, error) {
	id, ok := uid.Canonical(msg.GetCharacterId())
	if !ok {
		return preparedRequest{}, errCharacterNotFound()
	}
	if msg.GetRevision() < 1 {
		return preparedRequest{}, invalidArgument(fieldErr("revision", "must be at least 1"))
	}
	keys := msg.GetPreparedSpellKeys()
	if len(keys) > rules.MaxPreparedSpells {
		return preparedRequest{}, invalidArgument(fieldErr(preparedField, "must have at most %d entries", rules.MaxPreparedSpells))
	}
	seen := make(map[string]bool, len(keys))
	for i, k := range keys {
		field := preparedField + "[" + strconv.Itoa(i) + "]"
		if !strings.HasPrefix(k, "spell:") || len(k) > maxSpellKeyLength {
			return preparedRequest{}, invalidArgument(fieldErr(field, "is not a spell key"))
		}
		if seen[k] {
			return preparedRequest{}, invalidArgument(fieldErr(field, "repeats an entry"))
		}
		seen[k] = true
	}
	return preparedRequest{id: id, keys: keys, revision: msg.GetRevision()}, nil
}

// prepareIn is one attempt of the transaction. It refuses in this order: the caller does not see the character, the
// revision is stale, the sheet has nothing to prepare, the character is dead, the player is in a combat or has no window,
// the list.
func (s *Service) prepareIn(ctx context.Context, tx pgx.Tx, content *rules.Content, m authz.Membership, in preparedRequest) (preparedResult, error) {
	q := s.queries.WithTx(tx)
	current, err := visibleForUpdate(ctx, q, m, in.id)
	if err != nil {
		return preparedResult{}, err
	}
	if current.Revision != in.revision {
		return preparedResult{}, errStaleRevision()
	}
	full, build, err := s.preparingSheet(ctx, q, content, current)
	if err != nil {
		return preparedResult{}, err
	}
	if current.Status == statusDead {
		return preparedResult{}, errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_CHARACTER_DEAD, current.ID)
	}
	if err := s.mayPrepareNow(ctx, tx, m, current.ID); err != nil {
		return preparedResult{}, err
	}
	next := proto.CloneOf(full)
	next.PreparedSpellKeys = in.keys
	if err := judgePrepared(content, m, current.ID, full, next, build); err != nil {
		return preparedResult{}, err
	}
	came, went := countNew(in.keys, full.GetPreparedSpellKeys()), countNew(full.GetPreparedSpellKeys(), in.keys)
	done := preparedResult{row: current, in: came, out: went}
	if came+went > 0 {
		if done.row, err = s.writePrepared(ctx, tx, content, m, current, full, next); err != nil {
			return preparedResult{}, err
		}
		done.changed = true
		if err := s.logSpellsPrepared(ctx, tx, m, current.ID, came, went); err != nil {
			return preparedResult{}, err
		}
	}
	if isMaster(m) {
		return done, nil // the master spends no window of the player's
	}
	if err := q.SetPrepareOpen(ctx, charactersdb.SetPrepareOpenParams{CharacterID: current.ID, Open: false, Now: s.now()}); err != nil {
		return preparedResult{}, wrap("spend the window to prepare spells", err)
	}
	done.closed = true
	return done, nil
}

// preparingSheet is the stored sheet of a character that prepares spells and the build it derives with.
func (s *Service) preparingSheet(ctx context.Context, q *charactersdb.Queries, content *rules.Content, row charactersdb.Character) (*charactersv1.FullSheet, rules.Build, error) {
	stored, err := loadSheet(row.ID, row.Sheet)
	if err != nil {
		return nil, rules.Build{}, err
	}
	full := stored.GetFull()
	if full == nil {
		return nil, rules.Build{}, invalidArgument(fieldErr("character_id", "is a character with a basic sheet, which prepares no spells"))
	}
	build, err := s.infusedBuild(ctx, q, row.ID, full, stateKeysOf(row.ActiveStates))
	if err != nil {
		return nil, rules.Build{}, err
	}
	if !prepares(rules.Derive(build, content)) {
		return nil, rules.Build{}, invalidArgument(fieldErr("character_id", "is a character with no class that prepares spells"))
	}
	return full, build, nil
}

// prepares says a class of the sheet prepares spells (a table's class too): it has a number of spells to prepare.
func prepares(d rules.Derived) bool {
	return slices.ContainsFunc(d.Spellcasting, func(sc rules.Spellcasting) bool { return sc.PreparedMax > 0 })
}

// mayPrepareNow refuses the player in a combat or with no window. The master is never refused.
func (s *Service) mayPrepareNow(ctx context.Context, tx pgx.Tx, m authz.Membership, characterID string) error {
	if isMaster(m) {
		return nil
	}
	inCombat, err := s.characterInCombat(ctx, tx, m.CampaignID, characterID)
	if err != nil {
		return err
	}
	if inCombat {
		return errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_PREPARE_IN_COMBAT, characterID)
	}
	open, err := s.queries.WithTx(tx).GetPrepareOpen(ctx, characterID)
	if err != nil {
		return wrap("read the window to prepare spells", err)
	}
	if !open {
		return errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_PREPARE_NEEDS_LONG_REST, characterID)
	}
	return nil
}

// judgePrepared refuses a list the sheet's own check does not take. A new pick of an entry the table archived or switched
// off is refused as the save refuses it; then the sheet is derived with the new list: over the limit is always refused,
// and a problem with a prepared spell is refused when the stored list did not have it for the same spell.
func judgePrepared(content *rules.Content, m authz.Membership, characterID string, stored, next *charactersv1.FullSheet, build rules.Build) error {
	if err := refuseNewChoices(content, m, pickFit, characterID, stored, next); err != nil {
		return err
	}
	had := map[string]bool{}
	for _, p := range preparedProblems(rules.Derive(build, content), build.SpellsPrepared) {
		had[p.code+"|"+p.spell] = true
	}
	build.SpellsPrepared = next.GetPreparedSpellKeys()
	for _, p := range preparedProblems(rules.Derive(build, content), build.SpellsPrepared) {
		if p.spell == "" || !had[p.code+"|"+p.spell] {
			return invalidArgument(&fieldError{field: p.field, err: errors.New(p.message)})
		}
	}
	return nil
}

// preparedProblem is an issue about the prepared list: spell is empty for the one about the whole list (over the limit).
type preparedProblem struct{ code, spell, field, message string }

// preparedProblems are the issues of the derived sheet about its prepared list.
func preparedProblems(d rules.Derived, keys []string) []preparedProblem {
	var out []preparedProblem
	for _, is := range d.AllIssues() {
		rest, ok := strings.CutPrefix(is.Field, "full."+preparedField)
		if !ok {
			continue
		}
		p := preparedProblem{code: is.Code, field: preparedField + rest, message: is.Message}
		if i, ok := preparedPlace(is.Field, keys); ok {
			p.spell = keys[i]
		}
		out = append(out, p)
	}
	return out
}

// countNew is how many of keys are not in before.
func countNew(keys, before []string) int {
	n := 0
	for _, k := range keys {
		if !slices.Contains(before, k) {
			n++
		}
	}
	return n
}

// writePrepared stores the sheet with the new list, with its known issues kept true.
func (s *Service) writePrepared(ctx context.Context, tx pgx.Tx, content *rules.Content, m authz.Membership, current charactersdb.Character, stored, next *charactersv1.FullSheet) (charactersdb.Character, error) {
	next.KnownIssues = preparedKnownIssues(content, stored, next)
	doc, err := storeJSON.Marshal(&charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: next}})
	if err != nil {
		return current, wrap("encode a sheet", err)
	}
	row, err := s.queries.WithTx(tx).UpdateCharacterSheet(ctx, charactersdb.UpdateCharacterSheetParams{
		CampaignID: m.CampaignID, ID: current.ID, Revision: current.Revision, Name: current.Name, Sheet: doc, Now: s.now(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return current, errStaleRevision()
	}
	if err != nil {
		return current, wrap("update sheet", err)
	}
	return row, nil
}

// preparedKnownIssues is the known issues of the sheet with the new prepared list. An identity holds the place in the
// list, so an issue about a prepared spell is the same one by its problem and spell, as in judgePrepared: the known one
// stays known where its spell moved to, and one nobody acknowledged does not become known.
func preparedKnownIssues(content *rules.Content, stored, next *charactersv1.FullSheet) []string {
	return knownAfter(content, stored, next, preparedIssueKey)
}

// preparedIssueKey is issueByID, but an issue about a prepared spell is told by its code, the spell and its message
// (one spell can hold two warnings of one code; the message holds no place).
func preparedIssueKey(sheet *charactersv1.FullSheet, is rules.Issue) string {
	keys := sheet.GetPreparedSpellKeys()
	if i, ok := preparedPlace(is.Field, keys); ok {
		return is.Code + "|" + preparedField + "|" + keys[i] + "|" + is.Message
	}
	return is.ID()
}

// preparedPlace is the place in the prepared list an issue's field is about.
func preparedPlace(field string, keys []string) (int, bool) {
	rest, ok := strings.CutPrefix(field, "full."+preparedField)
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(strings.Trim(rest, "[]"))
	return i, err == nil && i >= 0 && i < len(keys)
}

// spellsPreparedPayload is what the session event keeps: the character and two counts (docs/privacy.md).
type spellsPreparedPayload struct {
	CharacterID string `json:"character_id"`
	In          int    `json:"in"`
	Out         int    `json:"out"`
}

// logSpellsPrepared writes the change in the history of the open session. No session open, no line.
func (s *Service) logSpellsPrepared(ctx context.Context, tx pgx.Tx, m authz.Membership, characterID string, came, went int) error {
	if s.creatureHost == nil {
		return nil
	}
	body, err := json.Marshal(spellsPreparedPayload{CharacterID: characterID, In: came, Out: went})
	if err != nil {
		return wrap("encode the event payload", err)
	}
	if _, err := s.creatureHost.AppendEvent(ctx, tx, m.CampaignID, eventCharacterSpellsPrepared, m.UserID, body, s.now()); err != nil {
		return wrap("append the prepared spells event", err)
	}
	return nil
}

// fillCanPrepare says whether this caller may call SetPreparedSpells now: the sheet has a class that prepares and the
// character is alive, and for its player the window is open and it is in no combat. False for anyone else.
func (s *Service) fillCanPrepare(ctx context.Context, c *charactersv1.Character, row charactersdb.Character, m authz.Membership) error {
	if row.Status == statusDead || !slices.ContainsFunc(c.GetDerived().GetSpellcasting(), func(sc *rulesv1.Spellcasting) bool { return sc.GetPreparedMax() > 0 }) {
		return nil
	}
	if isMaster(m) {
		c.CanPrepareSpells = true
		return nil
	}
	if row.PlayerUserID == nil || *row.PlayerUserID != m.UserID {
		return nil
	}
	open, err := s.queries.GetPrepareOpen(ctx, row.ID)
	if err != nil {
		return wrap("read the window to prepare spells", err)
	}
	if !open {
		return nil
	}
	var inCombat bool
	if err := db.ReadTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		inCombat, err = s.characterInCombat(ctx, tx, m.CampaignID, row.ID)
		return err
	}); err != nil {
		return err
	}
	c.CanPrepareSpells = !inCombat
	return nil
}
