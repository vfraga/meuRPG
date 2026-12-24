package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/play/effecttext"
	"github.com/PuraFome/meuRPG/backend/internal/play/enchant"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The effects on the characters outside a running combat: how they are read, and how the
// master ends them (RN-22).

// ListCharacterEffects implements playv1connect.LastingEffectServiceHandler.
func (s *Service) ListCharacterEffects(
	ctx context.Context,
	req *connect.Request[playv1.ListCharacterEffectsRequest],
) (*connect.Response[playv1.ListCharacterEffectsResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListCharacterEffectsOfCampaign(ctx, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "list the characters' effects", err)
	}
	chars, owned, err := s.effectCharacters(ctx, m, rows)
	if err != nil {
		return nil, err
	}
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read the rules", err)
	}
	names := s.namesFor(ctx, m.CampaignID)
	master := m.Role == authz.RoleMaster
	out := &playv1.ListCharacterEffectsResponse{}
	for _, r := range rows {
		name, ok := chars[r.CharacterID]
		if !ok {
			continue // reserved or gone, or an NPC for a player
		}
		if !master && !playerReadsCharacterEffect(r, owned[r.CharacterID]) {
			continue
		}
		out.Effects = append(out.Effects, characterEffectProto(r, name, names, content, master, owned[r.CharacterID]))
	}
	return connect.NewResponse(out), nil
}

// effectCharacters reads the names of the characters the rows are on, and which of them the
// caller plays.
func (s *Service) effectCharacters(ctx context.Context, m authz.Membership, rows []playdb.CharacterEffect) (map[string]string, map[string]bool, error) {
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		if !slices.Contains(ids, r.CharacterID) {
			ids = append(ids, r.CharacterID)
		}
	}
	chars := map[string]string{} // id -> name
	owned := map[string]bool{}
	if len(ids) == 0 {
		return chars, owned, nil
	}
	found, err := s.roster.CombatCharacters(ctx, nil, m.CampaignID, ids)
	if err != nil {
		return nil, nil, s.dbError(ctx, "read the characters", err)
	}
	for _, c := range found {
		if !viewerOf(m).sees(playdb.Combatant{Hidden: !c.Player}) {
			continue // an NPC's effects are the master's to read (RN-10)
		}
		chars[c.ID] = c.Name
		owned[c.ID] = c.Player && c.PlayerUserID == m.UserID
	}
	return chars, owned, nil
}

// playerReadsCharacterEffect says a player reads what the master leaves visible, on their own
// characters, and the effects for everyone on the others, but not one whose source is a condition only its owner reads (RN-10).
func playerReadsCharacterEffect(r playdb.CharacterEffect, own bool) bool {
	return r.PlayerVisible && (own || (r.Audience == "all" && !slices.Contains(ownerOnlyConditions, r.SourceKey)))
}

// characterEffectProto is the effect on a character as the caller reads it.
func characterEffectProto(r playdb.CharacterEffect, name string, names func(string) string, content *rules.Content, master, own bool) *playv1.CharacterEffect {
	e := &playv1.CharacterEffect{
		Id: r.ID, CharacterId: r.CharacterID, CharacterName: name, SourceKey: r.SourceKey, SourceNamePt: names(r.SourceKey),
		Concentration: r.Concentration, DurationTextPt: effecttext.GameTime(r.SecondsLeft, r.Concentration),
	}
	e.TitlePt, e.TotalDurationTextPt = effecttext.EffectTitle(content, r.SourceKey, e.SourceNamePt), effecttext.TotalDuration(content, r.SourceKey, r.SourceKind, r.SourceCharacterID != nil, r.SecondsLeft != nil)
	if r.SecondsLeft != nil {
		e.SecondsLeft = r.SecondsLeft
		if r.SourceKey == wildShapeEffect {
			e.DurationTextPt = effecttext.TimeLeft(*r.SecondsLeft)
		}
	}
	for _, k := range r.ConditionKeys {
		if !master && !own && slices.Contains(ownerOnlyConditions, k) {
			continue // no sign on the outside: the owner's and the master's (RN-10)
		}
		e.ConditionNamesPt = append(e.ConditionNamesPt, names(k))
	}
	if !master && !own {
		// Another player's character: the label the master wrote and the conditions, never the numbers (RN-10).
		label := conv.OrZero(r.PlayerLabel)
		if d, ok := content.CombatSpellEffect(r.SourceKey); label == "" && ok {
			label = mirror.Label(d.PlayerLabelPT, storedModifiers(playdb.CombatantState{Modifiers: r.Modifiers}))
		}
		if label != "" {
			e.TagsPt = []string{label}
		}
		return e
	}
	e.TagsPt = append(effectTagsPT(r, content), enchant.NotesPT(modifiersOf(r.Modifiers), name)...)
	if master {
		e.PlayerVisible, e.Audience = r.PlayerVisible, effecttext.AudienceProto(r.Audience)
	}
	return e
}

// endCharacterEnd is what the transaction of endCharacterEffect leaves for the answer: how many effects ended.
type endCharacterEnd struct {
	ended int32
}

// endCharacterEffect is EndLastingEffect for an effect on a character outside a combat: the
// effect goes, or the whole casting does with the cast that held it.
func (s *Service) endCharacterEffect(
	ctx context.Context, m authz.Membership, msg *playv1.EndLastingEffectRequest, key string,
) (*connect.Response[playv1.EndLastingEffectResponse], error) {
	id, ok := uid.Canonical(msg.GetEffectId())
	if !ok {
		return nil, errEffectNotFound()
	}
	hash := idem.Hash(msg)
	var out endCharacterEnd
	err := s.txOpen(ctx, m.CampaignID, func(tx pgx.Tx, h *hints, session playdb.GameSession) error {
		out = endCharacterEnd{}
		return s.endCharacterEffectTx(ctx, tx, h, session, m, msg, id, key, hash, &out)
	})
	if err != nil {
		return nil, s.dbError(ctx, "end an effect", err)
	}
	return connect.NewResponse(&playv1.EndLastingEffectResponse{Ended: out.ended}), nil
}

// endCharacterEffectTx is the transaction of endCharacterEffect (the session is locked): answer a retry from the event it wrote,
// end the effect or its casting, write the event, and collect what the streams are told.
func (s *Service) endCharacterEffectTx(ctx context.Context, tx pgx.Tx, h *hints, session playdb.GameSession, m authz.Membership, msg *playv1.EndLastingEffectRequest, id, key string, hash *string, out *endCharacterEnd) error {
	q := s.queries.WithTx(tx)
	done, again, err := eventByKey(ctx, q, session.ID, key, eventLastingEnded, hash)
	if err != nil {
		return err
	}
	if again {
		var ev gameTimeEvent
		_ = json.Unmarshal(done.Payload, &ev)
		out.ended = ev.Ended
		h.replay()
		return s.tellEffects(ctx, tx, h, m.CampaignID, ev.Told, nil)
	}
	row, err := q.GetCharacterEffect(ctx, playdb.GetCharacterEffectParams{ID: id, CampaignID: m.CampaignID})
	if errors.Is(err, pgx.ErrNoRows) {
		return errEffectNotFound()
	}
	if err != nil {
		return fmt.Errorf("find the effect: %w", err)
	}
	c, err := s.openTx(ctx, combatTx{tx: tx, q: q, session: session, now: s.now(), kind: eventLastingEnded, actorUserID: m.UserID, svc: s, master: true, hints: h})
	if err != nil {
		return err
	}
	if msg.GetScope() == playv1.EffectEndScope_EFFECT_END_SCOPE_CONCENTRATION_GROUP {
		out.ended, err = s.endCharacterCasting(ctx, c, row)
	} else {
		out.ended, err = s.endOneCharacterEffect(ctx, c, row)
	}
	if err != nil {
		return err
	}
	told, err := s.toldBy(ctx, c)
	if err != nil {
		return err
	}
	if err := s.appendKeyedEvent(ctx, q, keyedEvent{sessionID: session.ID, kind: eventLastingEnded, userID: m.UserID, key: key, hash: hash}, gameTimeEvent{Ended: out.ended, Told: told}); err != nil {
		return err
	}
	return s.tellEffects(ctx, tx, h, m.CampaignID, told, c.told)
}

// endCharacterCasting ends every effect of a casting on the characters, and the cast that held
// them; it answers how many ended.
func (s *Service) endCharacterCasting(ctx context.Context, c *combatTx, row playdb.CharacterEffect) (int32, error) {
	gone, err := c.q.DeleteCharacterEffectsOfGroup(ctx, playdb.DeleteCharacterEffectsOfGroupParams{CampaignID: c.session.CampaignID, GroupID: row.GroupID})
	if err != nil {
		return 0, fmt.Errorf("end the casting: %w", err)
	}
	c.news().effectsTold(characterEffects(gone)...)
	ended := int32(len(gone)) //nolint:gosec // a handful of effects
	if err := s.afterCharacterEffectsGone(ctx, c, characterEffects(gone), endedMasterEnded); err != nil {
		return 0, err
	}
	var touched []string
	for _, g := range gone {
		touched = append(touched, g.CharacterID)
	}
	if err := s.syncArmorBase(ctx, c, touched...); err != nil {
		return 0, err
	}
	if cast, err := c.q.GetSpellCast(ctx, playdb.GetSpellCastParams{ID: row.GroupID, CampaignID: c.session.CampaignID}); err == nil && cast.Status == castActive {
		if _, _, _, err := s.closeCast(ctx, c, cast, castEnded, endDismissed); err != nil {
			return 0, err
		}
	}
	return ended, nil
}

// endOneCharacterEffect ends one effect on a character; it answers how many ended (one).
func (s *Service) endOneCharacterEffect(ctx context.Context, c *combatTx, row playdb.CharacterEffect) (int32, error) {
	if err := c.q.DeleteCharacterEffect(ctx, row.ID); err != nil {
		return 0, fmt.Errorf("end the effect: %w", err)
	}
	c.news().effectsTold(row)
	if err := s.afterCharacterEffectsGone(ctx, c, []playdb.CharacterEffect{row}, endedMasterEnded); err != nil {
		return 0, err
	}
	if err := s.syncArmorBase(ctx, c, row.CharacterID); err != nil {
		return 0, err
	}
	return 1, nil
}

// effectTagsPT are the tags the owner and the master read: the catalog's, then the modifiers' and the notes.
func effectTagsPT(r playdb.CharacterEffect, content *rules.Content) []string {
	var tags, changes []string
	mods := modifiersOf(r.Modifiers)
	if d, ok := content.CombatEffect(r.SourceKey); ok {
		tags = d.TagsPT
	} else if d, ok := content.CombatSpellEffect(r.SourceKey); ok {
		tags, changes = effectmods.RowTags(d, mods), d.ChangesPT
	}
	tags = append(append([]string{}, tags...), effecttext.ModifierTagsPT(r.SourceKey, mods)...)
	return append(append(append(tags, enchant.TagsPT(mods)...), content.PotionChipsPT(r.SourceKey)...), append(effecttext.NarratedNotesPT(r.SourceKey, mods), changes...)...)
}
