package play

import (
	"context"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/crossing"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Who a change of a combat is told to, player by player: each effect, condition, number, area and wait it changes is asked
// who reads it, and the hint goes to the master and to those players.

// endReaders are the players who read a change: all of them, those who see one of seen, and the players of own.
type endReaders struct {
	all   bool
	seen  []playdb.Combatant
	own   []playdb.Combatant
	waits []playdb.ReactionWindow // the waits that opened or closed
	ended bool                    // a concentration ended in the change
}

func (r *endReaders) add(o endReaders) {
	r.all, r.ended = r.all || o.all, r.ended || o.ended
	r.seen, r.own = append(r.seen, o.seen...), append(r.own, o.own...)
	r.waits = append(r.waits, o.waits...)
}

// some says a player or a combatant is named to be told of the change.
func (r endReaders) some() bool { return r.all || len(r.seen)+len(r.own)+len(r.waits) > 0 }

// tell adds the players of users.
func (r *endReaders) tell(users []string) {
	for _, u := range users {
		r.own = append(r.own, playdb.Combatant{UserID: &u})
	}
}

// see adds those who see the combatants.
func (r *endReaders) see(ids ...string) {
	for _, id := range ids {
		r.seen = append(r.seen, playdb.Combatant{ID: id})
	}
}

// users are the players of r, or all of them: who sees a combatant is everyone for a player's character or creature and on
// a map with no fog, the players who see its square for an NPC of a fog map, and no one for a hidden one. cs are the
// combatants as they are now; f is nil with no fog.
func (r endReaders) users(cs []playdb.Combatant, f *fogSight) (all bool, users []string) {
	if r.all {
		return true, nil
	}
	seen := slices.Clip(r.seen)
	for _, w := range r.waits { // who reads a wait is who is told that it opened or closed
		reactor, ok := combatantByID(cs, conv.OrZero(w.ReactorID))
		if !ok || waitToldToAll(w, &reactor) {
			return true, nil
		}
		seen = append(seen, reactor)
	}
	for _, c := range seen {
		if now, ok := combatantByID(cs, c.ID); ok && c.EncounterID == "" { // named by its id alone
			c = now
		}
		switch {
		case c.Hidden:
		case c.Kind != kindNPC || f == nil:
			return true, nil
		default:
			users = append(users, slices.DeleteFunc(slices.Clone(f.sight.Users()), func(u string) bool { return !f.seesNPC(u, cs, c) })...)
		}
	}
	for _, c := range r.own {
		if c.UserID != nil {
			users = append(users, *c.UserID)
		}
	}
	slices.Sort(users)
	return false, slices.Compact(users)
}

// publishReaders tells the combat changed to the master and, once each, to the players of r.
func (s *Service) publishReaders(ctx context.Context, campaignID string, d *encounterData, r endReaders) {
	s.tellReaders(ctx, s.sayOf(ctx), campaignID, d.enc, d.cs, r)
}

// tellReaders is publishReaders through say.
func (s *Service) tellReaders(ctx context.Context, say sayFn, campaignID string, enc playdb.Encounter, cs []playdb.Combatant, r endReaders) {
	f, err := s.fogSightOf(ctx, campaignID, enc)
	if err != nil {
		s.logger.ErrorContext(ctx, "play: cannot work out what the players see in a combat", "error", err)
		r.all = r.some() // the hint only says "read it again"
	}
	all, users := r.users(cs, f)
	if all {
		s.tellEncounterChanged(ctx, say, campaignID, enc)
		return
	}
	msg := encounterChangedMessage(enc)
	say(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: msg})
	if blind := s.playersHintOf(ctx, campaignID, enc); blind != nil {
		msg = blind
	}
	for _, u := range users {
		say(campaignID, live.Event{Audience: live.Audience{UserID: u}, Message: msg})
	}
}

// releasedNow is c.released with what else the change did: a creature that fell, a wait that opened or closed.
func (c *combatTx) releasedNow() endReaders {
	r := c.released
	r.see(c.fell...)
	r.waits = append(slices.Clip(r.waits), c.changedWaits()...)
	return r
}

// changedWaits are the windows that hold the combat which the change opened or closed; one it opened and closed again held
// nobody.
func (c *combatTx) changedWaits() (out []playdb.ReactionWindow) {
	for _, n := range c.reactionNotes {
		other := slices.ContainsFunc(c.reactionNotes, func(o reactionNote) bool { return o.opened != n.opened && o.window.ID == n.window.ID })
		if holds(n.window) && !other {
			out = append(out, n.window)
		}
	}
	return out
}

// publishChangedWithEnd tells everyone of a change of a combatant in sight that ended no concentration, and else the readers
// of r and those who see the combatant.
func (s *Service) publishChangedWithEnd(ctx context.Context, campaignID string, d *encounterData, r endReaders, combatantID string) {
	if !r.ended && !allHidden(d.cs, []string{combatantID}) {
		s.publishEncounterChanged(ctx, campaignID, d.enc)
		return
	}
	r.see(combatantID)
	s.publishReaders(ctx, campaignID, d, r)
}

// endState is what the readers of a change are worked out from, as it stands: the combatants, the effects, the
// areas, the waits and the grapples.
type endState struct {
	cs    []playdb.Combatant
	rows  []playdb.CombatantState
	zones []*zone
	waits []playdb.ReactionWindow // the windows that hold the combat
	holds []playdb.CombatHold
	undo  bool // an unseen caster's area counts for a player only when felt (crossedReaders)
	ends  bool // a master's end or its undo (changedReaders)
	// Read at the two ends of an undo: who hides, the vitals of the players' characters by combatant, the death saves' rule.
	hiding       []playdb.CombatHiding
	vitals       map[string]*playv1.CharacterVitals
	deathsHidden bool
}

func readEndState(ctx context.Context, c *combatTx) (st endState, err error) {
	if st.cs, err = listCombatants(ctx, c); err != nil {
		return st, err
	}
	if st.rows, err = c.q.ListLastingEffects(ctx, c.enc.ID); err != nil {
		return st, err
	}
	if st.zones, err = readZonesOf(ctx, c.q, c.enc.ID); err != nil {
		return st, err
	}
	if st.holds, err = c.q.ListHolds(ctx, c.enc.ID); err != nil {
		return st, err
	}
	open, err := openWindowsOf(ctx, c)
	st.waits = holding(open)
	return st, err
}

// readUndoState is readEndState with what else the two ends of an undo compare.
func (s *Service) readUndoState(ctx context.Context, c *combatTx) (st endState, err error) {
	if st, err = readEndState(ctx, c); err != nil {
		return st, err
	}
	st.deathsHidden, st.vitals = c.rules.DeathSavesHidden, map[string]*playv1.CharacterVitals{}
	if st.hiding, err = c.q.ListHiding(ctx, c.enc.ID); err != nil {
		return st, err
	}
	for _, who := range st.cs {
		if who.Kind == kindPlayer {
			st.vitals[who.ID], err = s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, who.CharacterID)
			if err != nil && connect.CodeOf(err) != connect.CodeNotFound { // one in the reserve has none to read
				return st, err
			}
		}
	}
	return st, nil
}

// readings says what those who see a combatant read of it in the state; rows are the effect rows that came or went.
func (st endState) readings(rows []playdb.CombatantState) func(playdb.Combatant) crossing.Reading {
	v := viewerOf(authz.Membership{}) // nobody's own: what the others read
	v.hideDeath = st.deathsHidden
	return func(c playdb.Combatant) crossing.Reading {
		p := publicCombatant(c, st.rows, v, false)
		p.Conditions = othersConditions(c, rows)
		p.Col, p.Row = conv.OrZero(c.GridCol), conv.OrZero(c.GridRow)
		mountFor(p, c, st.cs, v)
		characterFormsFor(p, c, st.vitals[c.ID], false)
		p.State = stateWordFor(p.State, c, v, st.vitals[c.ID])
		return crossing.ReadingOf(p, c.Hidden)
	}
}

// diffReaders runs change and says who reads the difference it made, the combatant skip apart, and the state it left.
func (s *Service) diffReaders(ctx context.Context, c *combatTx, skip string, change func() error) (read endReaders, is endState, err error) {
	was, err := readEndState(ctx, c)
	if err != nil {
		return read, is, err
	}
	if err := change(); err != nil {
		return read, is, err
	}
	if is, err = readEndState(ctx, c); err != nil {
		return read, is, err
	}
	read, err = s.changedReaders(ctx, c, was, is, skip)
	return read, is, err
}

// changedReaders are who reads the difference between two states of a combat, the creature skip apart.
func (s *Service) changedReaders(ctx context.Context, c *combatTx, was, is endState, skip string) (endReaders, error) {
	out := endReaders{waits: crossing.Changed(was.waits, is.waits, func(w playdb.ReactionWindow) string { return w.ID })}
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return out, err
	}
	rows := crossing.Changed(was.rows, is.rows, func(st playdb.CombatantState) [2]any {
		return [2]any{st.ID, conv.OrZero(st.EndsRound)}
	})
	for _, st := range rows {
		now, ok := combatantByID(is.cs, st.CombatantID)
		who := now
		if !ok {
			who, ok = combatantByID(was.cs, st.CombatantID)
		}
		if ok && who.ID != skip {
			out.add(s.rowReaders(content, st, who, now.Conditions))
			if is.ends && !inParty(who) { // whatever the effect gives, it changes the modes of the attacks on the NPC
				out.see(who.ID)
			}
		}
	}
	out.add(creatureReaders(was, is, rows, skip))
	err = c.crossedReaders(ctx, &out, was, is, skip)
	return out, err
}

// crossedReaders adds who reads the areas a creature came into or left and the grapples that came or went. Where is.undo is
// set, the area of a caster its player does not see is read only when it does something to the creature.
func (c *combatTx) crossedReaders(ctx context.Context, out *endReaders, was, is endState, skip string) (err error) {
	board := boardOf(c.enc)
	stands := func(st endState) []crossing.Pair[*zone, playdb.Combatant] {
		return crossing.Pairs(st.zones, st.cs, func(z *zone, who playdb.Combatant) bool { return z.holds(board, st.cs, who) })
	}
	key := func(p crossing.Pair[*zone, playdb.Combatant]) [2]string { return [2]string{p.Area.row.ID, p.In.ID} }
	for _, p := range crossing.Changed(stands(was), stands(is), key) {
		owner, _ := combatantByID(is.cs, p.Area.row.OwnerID)
		unread := false
		if is.undo && p.In.UserID != nil && !crossing.Felt(p.Area.def, p.Area.members != nil, p.Area.spares(owner, p.In)) {
			if unread, err = c.unseenBy(ctx, *p.In.UserID, owner, is.cs); err != nil {
				return err
			}
		}
		if !unread && p.In.ID != skip {
			out.own = append(out.own, p.In)
		}
	}
	grip := func(h playdb.CombatHold) [2]string { return [2]string{h.GrappledID, h.GrapplerID} }
	for _, h := range crossing.Changed(was.holds, is.holds, grip) { // who sees the one held, and the holder's player
		holder, _ := combatantByID(is.cs, h.GrapplerID)
		out.see(h.GrappledID)
		out.own = append(out.own, holder)
	}
	return nil
}

// rowReaders are who reads that the effect row on who came or went; kept are the conditions who carries now.
func (s *Service) rowReaders(content *rules.Content, st playdb.CombatantState, who playdb.Combatant, kept []string) (out endReaders) {
	outwardGone := !ownersAlone(st, who) &&
		slices.ContainsFunc(withoutOwnerOnly(st.ConditionKeys), func(k string) bool { return !slices.Contains(kept, k) })
	if s.othersReadEffect(content, st) || outwardGone {
		out.seen = []playdb.Combatant{who}
	}
	if playerReadsCharacterEffect(characterEffectOfRow(st), true) || changesOwnTurn(st) {
		out.own = []playdb.Combatant{who}
	}
	return out
}

// ownersAlone says the effect is one on a player's character that the master hides or that its owner alone reads: what it does
// there is its owner's to read.
func ownersAlone(st playdb.CombatantState, who playdb.Combatant) bool {
	return who.Kind == kindPlayer && (!st.PlayerVisible || st.Audience != audienceAll)
}

// othersConditions are the conditions of the combatant that the others read, apart from those that of the rows that came
// or went only ones of ownersAlone give.
func othersConditions(c playdb.Combatant, rows []playdb.CombatantState) []string {
	given := func(key string, alone bool) bool {
		return slices.ContainsFunc(rows, func(st playdb.CombatantState) bool {
			return st.CombatantID == c.ID && ownersAlone(st, c) == alone && slices.Contains(st.ConditionKeys, key)
		})
	}
	return slices.DeleteFunc(withoutOwnerOnly(c.Conditions), func(k string) bool { return given(k, true) && !given(k, false) })
}

// creatureReaders are who reads what changed on the combatants themselves: each one whose reading differs between the two
// states, as it stood in its own, and what its own player reads of it, the numbers and the hiding. rows are the effect rows
// that came or went.
func creatureReaders(was, is endState, rows []playdb.CombatantState, skip string) (out endReaders) {
	out.seen = crossing.Differing(was.cs, is.cs, func(c playdb.Combatant) string { return c.ID }, skip, was.readings(rows), is.readings(rows))
	for _, old := range was.cs {
		now, ok := combatantByID(is.cs, old.ID)
		hides := isHidden(was.hiding, old.ID) != isHidden(is.hiding, old.ID)
		if ok && old.ID != skip && (hides || ownNumbersChanged(old, now)) {
			out.own = append(out.own, now)
		}
	}
	return out
}

// turnReaders are those whose players read what a combatant has used of its turn, where it differs between the two states:
// its own, the ones in a joint turn with it and the rider of a controlled mount.
func turnReaders(e playdb.Encounter, was, is endState, skip string) (out []playdb.Combatant) {
	used := func(c playdb.Combatant) crossing.Reading {
		p := &playv1.Combatant{Id: c.ID}
		shareEconomy(p, c, grid.SurfaceFloor)
		return crossing.ReadingOf(p, c.Hidden)
	}
	for _, c := range crossing.Differing(was.cs, is.cs, func(c playdb.Combatant) string { return c.ID }, skip, used, used) {
		joint := inParty(c) && !c.ActsOnOwnerBonus && inTurn(e, c)
		for _, o := range is.cs {
			if o.ID == c.ID || joint && inTurn(e, o) || c.MountKind == mountKindControlled && conv.OrZero(o.MountedOnID) == c.ID {
				out = append(out, o)
			}
		}
	}
	return out
}

// characterEffectOfRow is what of a row in a combat says who reads it, as on a character outside one.
func characterEffectOfRow(st playdb.CombatantState) playdb.CharacterEffect {
	return playdb.CharacterEffect{PlayerVisible: st.PlayerVisible, Audience: st.Audience, SourceKey: conv.OrZero(st.SourceKey)}
}

// othersReadEffect says the players other than its own read the effect on a creature they see (playerReadsCharacterEffect).
// One whose conditions are all their owner's alone, and that has no label, gives them nothing to read.
func (s *Service) othersReadEffect(content *rules.Content, st playdb.CombatantState) bool {
	r := characterEffectOfRow(st)
	if !playerReadsCharacterEffect(r, false) {
		return false
	}
	def, ok := s.effectDef(content, r.SourceKey)
	return st.PlayerLabel != nil || ok && def.PlayerLabelPT != "" || len(st.ConditionKeys) == 0 || len(withoutOwnerOnly(st.ConditionKeys)) > 0
}

// changesOwnTurn says the effect changes what its creature's player reads of the turn and the rolls, whoever reads the
// effect itself.
func changesOwnTurn(st playdb.CombatantState) bool {
	return slices.ContainsFunc(effectModifiers(st), func(m rules.EffectModifier) bool {
		switch m.Kind {
		case rules.ModifierExtraAction, rules.ModifierRollDie, rules.ModifierRollBonus, rules.ModifierCheckBonus,
			rules.ModifierAttackAdvantage, rules.ModifierAttackDisadvantage, rules.ModifierSaveAdvantage,
			rules.ModifierSaveDisadvantage, rules.ModifierCheckAdvantage, rules.ModifierCheckDisadvantage:
			return true
		}
		return false
	})
}

// ownNumbersChanged says the numbers a creature's player reads of it are not the same: its conditions, armor class, speed,
// what it may do, and hit points.
func ownNumbersChanged(a, b playdb.Combatant) bool {
	return !slices.Equal(a.Conditions, b.Conditions) || a.EffectAcBonus != b.EffectAcBonus || a.EffectSpeedPct != b.EffectSpeedPct ||
		a.EffectSpeedAddFt != b.EffectSpeedAddFt || a.EffectNoAction != b.EffectNoAction || a.EffectNoReaction != b.EffectNoReaction ||
		a.EffectNoMove != b.EffectNoMove || conv.OrZero(a.MageArmorAc) != conv.OrZero(b.MageArmorAc) ||
		a.HpMaxBonus != b.HpMaxBonus || conv.OrZero(a.HpCurrent) != conv.OrZero(b.HpCurrent) ||
		conv.OrZero(a.HpMax) != conv.OrZero(b.HpMax) || conv.OrZero(a.HpTemp) != conv.OrZero(b.HpTemp)
}
