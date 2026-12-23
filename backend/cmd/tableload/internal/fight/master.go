package fight

import (
	"context"
	"slices"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// settleRounds bounds the passes over what waits: a damage may open a window,
// and its answer may leave a damage.
const settleRounds = 3

func request[T any](m *T) *connect.Request[T] { return connect.NewRequest(m) }

func (f *fight) read(ctx context.Context) {
	res, err := send(ctx, f, "GetEncounter", f.master().GetEncounter, &playv1.GetEncounterRequest{CampaignId: f.t.CampaignID})
	if err == nil {
		f.enc = res.GetEncounter()
	}
}

// settle answers the windows that wait and rolls and applies the damage that
// does, of each of the attackers.
func (f *fight) settle(ctx context.Context, attackers ...*playv1.Combatant) {
	for range settleRounds {
		f.read(ctx)
		answered := f.answerWindows(ctx)
		damaged := false
		for _, c := range attackers {
			damaged = (c != nil && f.damage(ctx, c)) || damaged
		}
		if !answered && !damaged {
			return
		}
	}
}

// settleAll settles everything that waits for any combatant: the questions of
// held rolls, the offers (declined), the windows and the damage.
func (f *fight) settleAll(ctx context.Context) {
	f.answerHeld(ctx)
	f.opportunities(ctx, false)
	f.settle(ctx, f.enc.GetCombatants()...)
}

func (f *fight) answerWindows(ctx context.Context) bool {
	answered := false
	for _, w := range f.enc.GetReactionWindows() {
		if w.GetStatus() != playv1.ReactionWindowStatus_REACTION_WINDOW_STATUS_OPEN {
			continue
		}
		answered = true
		reactor := f.t.Master
		if c := f.combatant(w.GetReactorId()); c != nil {
			reactor = f.person(c)
		}
		if w.GetConcentrationSave() != nil {
			res, err := send(ctx, f, "ResolveConcentrationSave", f.clients[reactor].ResolveConcentrationSave, &playv1.ResolveConcentrationSaveRequest{
				CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), WindowId: w.GetId(), IdempotencyKey: uuid.NewString(),
				Roll: &playv1.ResolveConcentrationSaveRequest_RollInApp{RollInApp: true},
			})
			if err == nil {
				f.held(ctx, res.GetHeldRollOffer())
			}
			continue
		}
		_, _ = send(ctx, f, "AnswerReaction", f.clients[reactor].AnswerReaction, &playv1.AnswerReactionRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), WindowId: w.GetId(), IdempotencyKey: uuid.NewString(),
			Answer: playv1.ReactionChoice_REACTION_CHOICE_PASS,
		}) // counted by send
	}
	if answered {
		return true // the prompts are read again: a window's answer settles them
	}
	for _, p := range f.enc.GetReactionPrompts() {
		client := f.master()
		if c := f.combatant(p.GetTargetId()); c != nil {
			client = f.clients[f.person(c)]
		}
		_, err := send(ctx, f, "DeclineReaction", client.DeclineReaction, &playv1.DeclineReactionRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), PendingDamageId: p.GetPendingDamageId(), IdempotencyKey: uuid.NewString(),
		})
		answered = answered || err == nil
	}
	return answered
}

// rollDamage rolls a damage as the attacker's player. A player who no longer
// sees the target is refused not_found, and the master rolls it then.
func (f *fight) rollDamage(ctx context.Context, attacker *playv1.Combatant, id string) (*playv1.RollDamageResponse, error) {
	roll := func() *playv1.RollDamageRequest {
		return &playv1.RollDamageRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), PendingDamageId: id, IdempotencyKey: uuid.NewString(),
			Roll: &playv1.RollDamageRequest_RollInApp{RollInApp: true},
		}
	}
	if player := f.person(attacker); player != f.t.Master {
		res, err := sendExpecting(ctx, f, connect.CodeNotFound, "RollDamage", f.clients[player].RollDamage, roll())
		if connect.CodeOf(err) != connect.CodeNotFound {
			return res, err
		}
	}
	return send(ctx, f, "RollDamage", f.master().RollDamage, roll())
}

// damage rolls the damage the attacker's hits left waiting, as its player, and
// applies it, as the master. It says whether it did anything.
func (f *fight) damage(ctx context.Context, attacker *playv1.Combatant) bool {
	res, err := send(ctx, f, "GetTurnOptions", f.master().GetTurnOptions, &playv1.GetTurnOptionsRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: attacker.GetId(),
	})
	if err != nil {
		return false
	}
	did := false
	for _, d := range res.GetPendingDamages() {
		if d.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
			rolled, err := f.rollDamage(ctx, attacker, d.GetId())
			if err != nil {
				continue
			}
			d, did = rolled.GetPendingDamage(), true
		}
		if d.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED {
			_, err := send(ctx, f, "ApplyPendingDamage", f.master().ApplyPendingDamage, &playv1.ApplyPendingDamageRequest{
				CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), PendingDamageId: d.GetId(), IdempotencyKey: uuid.NewString(),
			})
			did = did || err == nil
		}
	}
	return did
}

// opportunities answers each opportunity offer the last move made: declined,
// and now and then taken. What a taken one leaves is settled at once, before
// anything else happens: the mover's turn waits for it.
func (f *fight) opportunities(ctx context.Context, take bool) {
	answered := map[string]bool{}
	for {
		// Read again: one answer may end another offer.
		f.read(ctx)
		offers := f.enc.GetOpportunityOffers()
		i := slices.IndexFunc(offers, func(o *playv1.OpportunityOffer) bool { return !answered[o.GetId()] })
		if i < 0 {
			return
		}
		answered[offers[i].GetId()] = true
		f.answerOffer(ctx, offers[i], take)
	}
}

func (f *fight) answerOffer(ctx context.Context, o *playv1.OpportunityOffer, take bool) {
	reactor := f.combatant(o.GetReactorId())
	client := f.master()
	if reactor != nil {
		client = f.clients[f.person(reactor)]
	}
	if take && len(o.GetAttacks()) > 0 {
		res, err := send(ctx, f, "RollAttack", client.RollAttack, &playv1.RollAttackRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), AttackerId: o.GetReactorId(), AttackKey: o.GetAttacks()[0].GetKey(),
			TargetId: o.GetMoverId(), OpportunityOfferId: o.GetId(), IdempotencyKey: uuid.NewString(),
			Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true},
		})
		if err == nil {
			if f.held(ctx, res.GetHeldRollOffer()) {
				f.stats.Attacks++
			}
			f.settle(ctx, reactor)
			return
		}
	}
	_, _ = send(ctx, f, "DeclineOpportunity", client.DeclineOpportunity, &playv1.DeclineOpportunityRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), OpportunityOfferId: o.GetId(), IdempotencyKey: uuid.NewString(),
	}) // counted by send
}

// deathSave rolls the save that is due at the start of a fallen character's
// turn, which nobody can end before it.
func (f *fight) deathSave(ctx context.Context, actor *playv1.Combatant) {
	res, err := send(ctx, f, "RollDeathSave", f.clients[f.person(actor)].RollDeathSave, &playv1.RollDeathSaveRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: actor.GetId(), IdempotencyKey: uuid.NewString(),
		Roll: &playv1.RollDeathSaveRequest_RollInApp{RollInApp: true},
	})
	if err == nil {
		f.held(ctx, res.GetHeldRollOffer())
	}
	f.read(ctx)
}

// hurt says whether the combatant lost half their hit points or fell.
func hurt(c *playv1.Combatant) bool {
	most := c.GetHitPointsMax()
	return most > 0 && (c.GetHitPointsCurrent() <= most/2 || c.GetDefeated())
}

// restore brings back whoever lost half their hit points, so that nobody
// leaves the fight before its end.
func (f *fight) restore(ctx context.Context) {
	f.read(ctx)
	var vitals map[string]int32
	for _, c := range f.enc.GetCombatants() {
		if !hurt(c) {
			continue
		}
		most := c.GetHitPointsMax()
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
			if vitals == nil {
				vitals = f.revisions(ctx)
			}
			f.restoreCharacter(ctx, c, vitals[c.GetCharacterId()])
			continue
		}
		_, err := send(ctx, f, "AdjustCombatantHitPoints", f.master().AdjustCombatantHitPoints, &playv1.AdjustCombatantHitPointsRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: c.GetId(), IdempotencyKey: uuid.NewString(),
			Change: &playv1.AdjustCombatantHitPointsRequest_HitPoints{HitPoints: most},
		})
		if err == nil {
			f.stats.HealedHP += int(most - c.GetHitPointsCurrent())
		}
	}
}

// revisions reads the revision of each character's vitals, which a change to
// them has to name.
func (f *fight) revisions(ctx context.Context) map[string]int32 {
	out := map[string]int32{}
	res, err := send(ctx, f, "GetLiveSession", f.t.Master.Play().GetLiveSession, &playv1.GetLiveSessionRequest{CampaignId: f.t.CampaignID})
	if err == nil {
		for _, v := range res.GetVitals() {
			out[v.GetCharacterId()] = v.GetRevision()
		}
	}
	return out
}

func (f *fight) restoreCharacter(ctx context.Context, c *playv1.Combatant, revision int32) {
	most := c.GetHitPointsMax()
	_, err := send(ctx, f, "AdjustCharacterVitals", f.t.Master.Play().AdjustCharacterVitals, &playv1.AdjustCharacterVitalsRequest{
		CampaignId: f.t.CampaignID, CharacterId: c.GetCharacterId(), HitPointsCurrent: &most,
		ExpectedRevision: &revision, IdempotencyKey: uuid.NewString(),
	})
	if err == nil {
		f.stats.HealedHP += int(most - c.GetHitPointsCurrent())
	}
}

// endTurn ends the turn as its player would; if refused, the master ends it
// and drops the damage that waits. If that is refused too, everything that
// waits is settled and the master tries once more. When that fails the fight
// cannot go on.
func (f *fight) endTurn(ctx context.Context, actor *playv1.Combatant) error {
	f.read(ctx)
	if c := f.combatant(actor.GetId()); c.GetDeathSaveDue() {
		f.deathSave(ctx, c)
	}
	q := &playv1.EndTurnRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), ExpectedCombatantId: f.enc.GetCurrentCombatantId(),
		ExpectedRound: f.enc.GetRound(), IdempotencyKey: uuid.NewString(),
	}
	client := f.master()
	if actor != nil {
		client = f.clients[f.person(actor)]
	}
	res, err := send(ctx, f, "EndTurn", client.EndTurn, q)
	if err != nil {
		q.IdempotencyKey, q.DiscardPendingDamage = uuid.NewString(), true
		res, err = send(ctx, f, "EndTurn (master)", f.master().EndTurn, q)
	}
	if err != nil {
		f.settleAll(ctx)
		q.IdempotencyKey = uuid.NewString()
		res, err = send(ctx, f, "EndTurn (settled)", f.master().EndTurn, q)
	}
	if err != nil {
		return err
	}
	f.stats.Turns++
	f.stats.Rounds = max(f.stats.Rounds, int(res.GetEncounter().GetRound()))
	return nil
}
