package play

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/play/castrow"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The hint spell_casts_changed (RN-10): the write notes the casts, the effects on characters and the Inspiration dice it
// changed, and who hears it is worked out from them, once, after the commit. A stream gets it at most once for a write.

// castNews is what a write changed; it names its campaign once there is something to tell.
type castNews struct {
	campaignID string
	casts      []playdb.SpellCast
	effects    []playdb.CharacterEffect
	dice       bool // an Inspiration die held outside a combat changed, which everyone hears, as when one is given or spent
}

// news is where the change notes what it altered, nil with nowhere to tell it.
func (c *combatTx) news() *hints { return cmp.Or(c.castHints, c.hints) }

// castsTold notes a cast this change ended or altered. The master hears of any.
func (c *combatTx) castsTold(r playdb.SpellCast) {
	if h := c.news(); h != nil {
		h.news.campaignID, h.news.casts = c.session.CampaignID, append(h.news.casts, r)
		h.touch()
	}
}

// effectsTold notes rows of character_effects a write put, changed or took away, next to the query that did it.
func (h *hints) effectsTold(rows ...playdb.CharacterEffect) {
	if h != nil && len(rows) > 0 {
		h.news.campaignID, h.news.effects = rows[0].CampaignID, append(h.news.effects, rows...)
		h.touch()
	}
}

// diceTold notes Inspiration dice held outside a combat that game time counted down or ended.
func (c *combatTx) diceTold(changed int) {
	if h := c.news(); h != nil && changed > 0 {
		h.news.campaignID, h.news.dice = c.session.CampaignID, true
		h.touch()
	}
}

// tellCastNews tells the hint to the master and to the players who may read one of what changed. When that cannot be worked
// out, the master alone hears it.
func (s *Service) tellCastNews(ctx context.Context, say sayFn, n castNews) {
	if n.campaignID == "" {
		return
	}
	to, err := s.castHearers(ctx, nil, n)
	if err != nil {
		s.logger.ErrorContext(ctx, "play: cannot work out who hears of the casts", "error", err)
		to = viewers{}
	}
	sayTo(say, n.campaignID, true, to.audiences(), castsChangedMessage)
}

// castHearers are the players who may read one of the casts or effects of n; everyone, for a die.
func (s *Service) castHearers(ctx context.Context, tx pgx.Tx, n castNews) (viewers, error) {
	if n.dice {
		return allViewers(), nil
	}
	hidden, inScene := map[string]bool{}, allViewers()
	q := s.queriesIn(tx)
	session, err := q.GetOpenGameSession(ctx, n.campaignID)
	switch {
	case errors.Is(err, pgx.ErrNoRows): // no stage and no scene keep anything from anyone
	case err != nil:
		return viewers{}, err
	default:
		if hidden, err = hiddenNPCsOf(ctx, q, session.ID); err != nil {
			return viewers{}, err
		}
		if partialScene(session) {
			if inScene, err = scenePlayersOf(ctx, q, session.ID); err != nil {
				return viewers{}, err
			}
		}
	}
	chars, err := s.charactersOfNews(ctx, tx, n)
	if err != nil {
		return viewers{}, err
	}
	out := viewers{}
	for _, r := range n.casts {
		out = out.union(castHearersOf(r, chars, hidden, inScene))
	}
	for _, e := range n.effects {
		out = out.union(effectHearersOf(e, chars[e.CharacterID]))
	}
	return out, nil
}

// charactersOfNews reads the characters the casts and effects of n name, by ID.
func (s *Service) charactersOfNews(ctx context.Context, tx pgx.Tx, n castNews) (map[string]link.Character, error) {
	var ids []string
	for _, r := range n.casts {
		ids = append(ids, r.CasterID)
		for _, t := range castrow.OfCharacters(castTargetsOf(r)) {
			ids = append(ids, t.ID)
		}
	}
	for _, e := range n.effects {
		ids = append(ids, e.CharacterID)
	}
	out := map[string]link.Character{}
	if len(ids) == 0 {
		return out, nil
	}
	chars, err := s.roster.SessionCharacters(ctx, tx, n.campaignID, slices.Compact(slices.Sorted(slices.Values(ids))))
	for _, ch := range chars {
		out[ch.ID] = ch
	}
	return out, err
}

// castHearersOf is who hears of one cast, the master apart, as castLens.sees reads it: nobody for a secret cast or one by an
// NPC the master hid on the stage; everyone for a cast with no NPC; else its audience (with none kept, the players in the
// scene now) and the caster's own player.
func castHearersOf(r playdb.SpellCast, chars map[string]link.Character, hidden map[string]bool, inScene viewers) viewers {
	switch {
	case r.Secret || hidden[r.CasterID]:
		return viewers{}
	case !(castLens{chars: chars}).hasNPC(r):
		return allViewers()
	}
	all, users := castrow.Readers(r.Audience, inScene.all, inScene.users, chars[r.CasterID].PlayerUserID)
	return viewers{all: all, users: users}
}

// effectHearersOf is who hears of an effect on the character, the master apart: the players who may read it
// (playerReadsCharacterEffect). An NPC's is the master's alone.
func effectHearersOf(r playdb.CharacterEffect, ch link.Character) viewers {
	switch {
	case !ch.Player:
		return viewers{}
	case playerReadsCharacterEffect(r, false):
		return allViewers()
	case playerReadsCharacterEffect(r, true) && ch.PlayerUserID != "":
		return usersViewers([]string{ch.PlayerUserID})
	}
	return viewers{}
}
