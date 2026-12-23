package fight

import (
	"context"
	"math"

	"github.com/google/uuid"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/script"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The spells the party casts: at one creature, a foe or, for a heal, a friend.
var spells = map[string]bool{ // true: a heal
	"spell:fire-bolt": false, "spell:ray-of-frost": false, "spell:sacred-flame": false,
	"spell:magic-missile": false, "spell:scorching-ray": false, "spell:guiding-bolt": false,
	"spell:cure-wounds": true, "spell:healing-word": true,
}

// turn plays the current combatant's turn and ends it. It starts from the
// master's own read: what a player's answer holds hides who is on turn.
func (f *fight) turn(ctx context.Context, s script.Turn) error {
	f.reroll = s.Reroll
	f.read(ctx)
	actor := f.combatant(f.enc.GetCurrentCombatantId())
	wait(ctx, s.Think)
	if actor != nil {
		f.act(ctx, actor, s)
	}
	f.settle(ctx, actor)
	f.restore(ctx)
	wait(ctx, s.Act)
	if ctx.Err() == nil {
		return f.endTurn(ctx, actor)
	}
	return nil // interrupted: the turn is left as it is
}

// act is what the combatant on turn does before the turn's end.
func (f *fight) act(ctx context.Context, actor *playv1.Combatant, s script.Turn) {
	if s.OutOfTurn {
		f.outOfTurn(ctx, actor)
	}
	if actor.GetDeathSaveDue() {
		f.deathSave(ctx, actor)
		return
	}
	f.play(ctx, actor, s)
}

// outOfTurn is a player who tries to end somebody else's turn, and is refused.
func (f *fight) outOfTurn(ctx context.Context, actor *playv1.Combatant) {
	for _, p := range f.t.Players {
		if p == f.person(actor) {
			continue
		}
		_, err := f.clients[p].EndTurn(ctx, request(&playv1.EndTurnRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), ExpectedCombatantId: actor.GetId(), IdempotencyKey: uuid.NewString(),
		}))
		if err != nil {
			f.stats.OutOfTurn++
		}
		return
	}
}

// play reads the actor's options, moves it and acts: it attacks or casts, and
// runs towards a foe it cannot reach.
func (f *fight) play(ctx context.Context, actor *playv1.Combatant, s script.Turn) {
	client := f.clients[f.person(actor)]
	options := &playv1.GetTurnOptionsRequest{CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: actor.GetId()}
	if _, err := send(ctx, f, "GetTurnOptions", client.GetTurnOptions, options); err != nil {
		return
	}
	f.move(ctx, actor, s)
	if f.fallen(actor) { // to an opportunity attack
		return
	}
	wait(ctx, s.Move)
	// The options again, from where the actor stands now.
	res, err := send(ctx, f, "GetTurnOptions", client.GetTurnOptions, options)
	if err != nil {
		return
	}
	if s.Cast && f.cast(ctx, actor, res, s) {
		return
	}
	if f.attack(ctx, actor, res, s) || f.cast(ctx, actor, res, s) {
		return
	}
	f.approach(ctx, actor, s)
}

// fallen says whether the combatant can no longer act, as the master last read
// it.
func (f *fight) fallen(actor *playv1.Combatant) bool {
	c := f.combatant(actor.GetId())
	return c.GetDefeated() || (c.GetHitPointsMax() > 0 && c.GetHitPointsCurrent() == 0)
}

// approach is a turn with nobody in reach: a dash towards the closest foe, or a
// dodge when it stands next to one.
func (f *fight) approach(ctx context.Context, actor *playv1.Combatant, s script.Turn) {
	here := f.combatant(actor.GetId())
	key, count := "standard:dash", &f.stats.Dashes
	if f.distance(actor, here.GetCol(), here.GetRow()) <= 1 {
		key, count = "standard:dodge", &f.stats.Dodges
	}
	_, err := send(ctx, f, "TakeAction", f.clients[f.person(actor)].TakeAction, &playv1.TakeActionRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: actor.GetId(), ActionKey: key, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		return
	}
	*count++
	if key == "standard:dash" {
		f.move(ctx, actor, s)
	}
}

// foe says whether the two fight on different sides.
func (f *fight) foe(a, b *playv1.Combatant) bool {
	player := playv1.CombatantKind_COMBATANT_KIND_PLAYER
	return (a.GetKind() == player) != (b.GetKind() == player)
}

// distance is how far a square is from the closest foe, in squares.
func (f *fight) distance(actor *playv1.Combatant, col, row int32) int32 {
	best := int32(math.MaxInt32)
	for _, other := range f.enc.GetCombatants() {
		if other.GetPlaced() && !other.GetDefeated() && f.foe(actor, other) {
			best = min(best, max(col-other.GetCol(), other.GetCol()-col, row-other.GetRow(), other.GetRow()-row))
		}
	}
	return best
}

// move takes the actor to one of the squares closest to a foe, by the master's
// view of the table; the call is the actor's.
func (f *fight) move(ctx context.Context, actor *playv1.Combatant, s script.Turn) {
	client := f.clients[f.person(actor)]
	res, err := send(ctx, f, "GetMoveOptions", client.GetMoveOptions, &playv1.GetMoveOptionsRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: actor.GetId(),
	})
	if err != nil || len(res.GetReachable()) == 0 {
		return
	}
	var near []*playv1.ReachableSquare
	best := int32(math.MaxInt32)
	for _, sq := range res.GetReachable() {
		switch d := f.distance(actor, sq.GetCol(), sq.GetRow()); {
		case d < best:
			best, near = d, []*playv1.ReachableSquare{sq}
		case d == best:
			near = append(near, sq)
		}
	}
	to := near[s.Square%len(near)]
	_, err = send(ctx, f, "MoveCombatant", client.MoveCombatant, &playv1.MoveCombatantRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: actor.GetId(),
		Col: to.GetCol(), Row: to.GetRow(), IdempotencyKey: uuid.NewString(),
	})
	if err == nil {
		f.opportunities(ctx, s.TakeOpportunity)
	}
}

// reachable are the targets the actor may pick: foes, or friends for a heal.
func (f *fight) reachable(actor *playv1.Combatant, targets []*playv1.TargetInReach, friends bool) []string {
	var out []string
	for _, t := range targets {
		other := f.combatant(t.GetCombatantId())
		if other != nil && !t.GetTooFar() && !t.GetUntargetable() && !other.GetDefeated() && f.foe(actor, other) != friends {
			out = append(out, other.GetId())
		}
	}
	return out
}

func (f *fight) attack(ctx context.Context, actor *playv1.Combatant, res *playv1.GetTurnOptionsResponse, s script.Turn) bool {
	enabled := map[string]bool{}
	for _, a := range res.GetOptions().GetAttacks() {
		enabled[a.GetAttack().GetKey()] = a.GetEnabled()
	}
	for _, a := range res.GetAttackTargets() {
		targets := f.reachable(actor, a.GetTargets(), false)
		if !enabled[a.GetAttackKey()] || len(targets) == 0 {
			continue
		}
		res, err := send(ctx, f, "RollAttack", f.clients[f.person(actor)].RollAttack, &playv1.RollAttackRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), AttackerId: actor.GetId(), AttackKey: a.GetAttackKey(),
			TargetId: targets[s.Target%len(targets)], IdempotencyKey: uuid.NewString(),
			Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true},
		})
		if err == nil && f.held(ctx, res.GetHeldRollOffer()) {
			f.stats.Attacks++
		}
		return err == nil
	}
	return false
}

// choice is one spell the actor may cast now, with what it may target.
type choice struct {
	request *playv1.CastSpellRequest
	targets []string
}

func (f *fight) choices(actor *playv1.Combatant, res *playv1.GetTurnOptionsResponse) []choice {
	targets := map[string]*playv1.SpellTargets{}
	for _, t := range res.GetSpellTargets() {
		targets[t.GetSpellKey()] = t
	}
	var out []choice
	for _, o := range res.GetOptions().GetSpells() {
		key := o.GetSpell().GetKey()
		heal, known := spells[key]
		if !known || !o.GetEnabled() || targets[key] == nil {
			continue
		}
		q := &playv1.CastSpellRequest{SpellKey: key}
		if slots := o.GetSlots(); len(slots) > 0 {
			q.Slot = &playv1.SpellSlot{Level: slots[0].GetLevel(), Pact: slots[0].GetPact()}
		}
		if ids := f.reachable(actor, targets[key].GetTargets(), heal); len(ids) > 0 {
			out = append(out, choice{request: q, targets: ids})
		}
	}
	return out
}

// darts is how many darts or rays a spell throws with that slot, all at one.
func darts(res *playv1.GetTurnOptionsResponse, q *playv1.CastSpellRequest) int32 {
	for _, t := range res.GetSpellTargets() {
		if t.GetSpellKey() != q.GetSpellKey() {
			continue
		}
		for _, d := range t.GetDarts() {
			if d.GetSlotLevel() == q.GetSlot().GetLevel() {
				return d.GetDarts()
			}
		}
	}
	return 0
}

func (f *fight) cast(ctx context.Context, actor *playv1.Combatant, res *playv1.GetTurnOptionsResponse, s script.Turn) bool {
	all := f.choices(actor, res)
	if len(all) == 0 {
		return false
	}
	c := all[s.Choice%len(all)]
	q := c.request
	q.CampaignId, q.EncounterId, q.CasterId, q.IdempotencyKey = f.t.CampaignID, f.enc.GetId(), actor.GetId(), uuid.NewString()
	q.Targets = []*playv1.SpellTarget{{CombatantId: c.targets[s.Target%len(c.targets)], Darts: darts(res, q)}}
	q.Roll = &playv1.CastSpellRequest_RollInApp{RollInApp: true}
	cast, err := send(ctx, f, "CastSpell", f.clients[f.person(actor)].CastSpell, q)
	if err == nil && f.held(ctx, cast.GetHeldRollOffer()) {
		f.stats.Spells++
	}
	return err == nil
}
