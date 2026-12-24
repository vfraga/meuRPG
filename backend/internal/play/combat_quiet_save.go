package play

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/seat"
	"github.com/PuraFome/meuRPG/backend/internal/play/shaping"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// A quiet save is the failed save of a creature with Legendary Resistance and a use left that the caster's player does
// not see at the cast. Nothing of the cast lands on it and one window of the master's opens, which holds nothing. It keeps
// the spell and the saves as rolled, and the master's answer lands them: no d20 is rolled again.

// quietLanding is what a quiet window keeps to land its saves: ids and numbers only.
type quietLanding struct {
	CastID string `json:"cast_id"`
	// Col and Row are the caster's square at the cast, which a forced move pushes away from.
	Col *int32 `json:"col,omitempty"`
	Row *int32 `json:"row,omitempty"`
	// Size and SpaceOff are of the space the caster stood in at the cast: its mount's for a rider.
	Size     string `json:"size,omitempty"`
	SpaceOff *int64 `json:"space_off,omitempty"`
	// Spell is the spell as it was cast, without its name.
	Spell   link.Spell `json:"spell"`
	Level   int        `json:"level"`
	Ability string     `json:"ability,omitempty"`
	// Hits are the targets that wait, with their saves as rolled, and CoverUsers the players their cover is counted over.
	Hits       []castHit `json:"hits"`
	CoverUsers []string  `json:"cover_users,omitempty"`
	// Reveal says the table's rule reveals a hidden creature the area hit, when the window is answered.
	Reveal bool `json:"reveal,omitempty"`
	// Round and Turn are the cast's round and whose turn it was: the clock of what lands runs from them.
	Round int32  `json:"round"`
	Turn  string `json:"turn,omitempty"`
}

// standsIn keeps the space the caster stands in now.
func (l *quietLanding) standsIn(cs []playdb.Combatant, caster playdb.Combatant) {
	l.Col, l.Row, l.Size, l.SpaceOff = caster.GridCol, caster.GridRow, caster.Size, caster.SpaceOff
	if m := ridingOn(cs, caster); m != nil {
		l.Size, l.SpaceOff = m.Size, m.SpaceOff
	}
}

// stood is a stand-in for the caster in the space it had at the cast, wherever it is and whatever it rides now; nil for a
// cast with no square.
func (l *quietLanding) stood(now playdb.Combatant) *playdb.Combatant {
	if l.Col == nil {
		return nil
	}
	return &playdb.Combatant{ID: now.ID, Size: cmp.Or(l.Size, now.Size), GridCol: l.Col, GridRow: l.Row, SpaceOff: l.SpaceOff}
}

// landedTargets are the targets the cast has a hit for.
func (f *castFlow) landedTargets() []playdb.Combatant {
	return slices.DeleteFunc(slices.Clone(f.targs), func(t playdb.Combatant) bool {
		return slices.ContainsFunc(f.quietHits, func(h castHit) bool { return h.Target == t.ID })
	})
}

// quietHidden are the hidden creatures whose save waits.
func (f *castFlow) quietHidden() []string {
	var out []string
	for _, h := range f.quietHits {
		if h.HiddenAtCast {
			out = append(out, h.Target)
		}
	}
	return out
}

// openQuiet opens the master's window for the saves of the cast that wait quietly.
func (f *castFlow) openQuiet(ctx context.Context) error {
	if len(f.quietHits) == 0 {
		return nil
	}
	reveal, _ := shaping.RevealDecision(f.c.rules.HiddenAreaHits, f.req.RevealHidden) // a player's request carries no choice
	// Who reads each target is counted over the cast's own list of players.
	kept := actionEvent{Hits: slices.Clone(f.quietHits), CoverUsers: f.out.made.CoverUsers}
	packCoverSeen(&kept)
	for i := range kept.Hits {
		h := &kept.Hits[i]
		if t, ok := combatantByID(f.cs, h.Target); ok && f.c.sight != nil && t.Kind == kindNPC {
			f.c.markNPC(&kept, &h.fogSeen, f.cs, t, h.HiddenAtCast, nil)
		}
	}
	f.out.made.CoverUsers = kept.CoverUsers
	land := &quietLanding{
		CastID: f.out.made.CastID,
		Spell:  f.sp, Level: f.slotLevel, Ability: f.abilityKey, Hits: kept.Hits, CoverUsers: kept.CoverUsers, Reveal: reveal,
		Round: f.c.enc.Round, Turn: conv.OrZero(f.c.enc.CurrentCombatantID),
	}
	land.Spell.Name = ""
	land.standsIn(f.cs, f.caster)
	trigger := windowTrigger{Actor: f.caster.ID, Key: f.call.spellKey, Spell: f.call.spellKey, Level: clamp32(f.slotLevel, 0, 9), Roll: "cast", Quiet: true, Landing: land}
	for _, h := range f.quietHits {
		trigger.Held = append(trigger.Held, h.Target)
		trigger.Resist = append(trigger.Resist, resistOffer{Who: h.Target, D20: h.Save.D20, Total: h.Save.Total, DC: h.Save.DC, countedRoll: h.Save.countedRoll})
	}
	_, err := f.s.openWindows(ctx, f.c, newGroup(), nil, []windowSpec{{kind: reaction.LegendaryResistance, trigger: trigger}})
	return err
}

// askedByDamage says the window is a saving throw a damage that just landed asks.
func askedByDamage(sp *windowSpec) bool {
	return sp.kind == reaction.Concentration || sp.kind == reaction.EffectSave && sp.trigger.OnDamage
}

// markUnseen makes a window on a creature the roller's player does not see one that holds nothing (holds): any window of the
// master's late answer and, outside it, the save a damage asks of a creature no player has, told by who dealt that damage.
func (s *Service) markUnseen(ctx context.Context, c *combatTx, sp *windowSpec) error {
	by := c.roller
	if !c.lateAnswer {
		if !askedByDamage(sp) {
			return nil
		}
		by = c.dealer
	}
	if sp.reactor == nil {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	roller, _ := combatantByID(cs, by)
	who, ok := combatantByID(cs, sp.reactor.ID)
	if !ok || roller.UserID == nil || sp.trigger.Quiet || (!c.lateAnswer && who.UserID != nil) {
		return nil
	}
	sp.trigger.Quiet, err = c.unseenBy(ctx, *roller.UserID, who, cs)
	return err
}

// holdFrom makes an open window that holds nothing hold from now on when the present cause would open one that holds, as markUnseen
// says of a new window of this change; it is told as a window that opened. A window that holds stays so.
func (s *Service) holdFrom(ctx context.Context, c *combatTx, w *playdb.ReactionWindow, reactor playdb.Combatant) error {
	if holds(*w) {
		return nil
	}
	sp := windowSpec{reactor: &reactor}
	if err := s.markUnseen(ctx, c, &sp); err != nil || sp.trigger.Quiet {
		return err
	}
	t := windowTriggerOf(*w)
	t.Quiet = false
	if err := putTrigger(ctx, c.q, w, t); err != nil {
		return err
	}
	c.reactionNotes = append(c.reactionNotes, reactionNote{opened: true, window: *w})
	c.madeHold = append(c.madeHold, w.ID)
	return nil
}

// quietAgain puts back the mark of the windows the undone change had made hold (holdFrom).
func quietAgain(ctx context.Context, c *combatTx, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	open, err := openWindowsOf(ctx, c)
	if err != nil {
		return err
	}
	for i := range open {
		if t := windowTriggerOf(open[i]); slices.Contains(ids, open[i].ID) {
			t.Quiet = true
			if err := putTrigger(ctx, c.q, &open[i], t); err != nil {
				return err
			}
		}
	}
	return nil
}

// unseenBy says the player does not see the creature: it is what makes a window on it quiet. On a map with fog the sight
// is read again inside the transaction, from the squares as the change leaves them.
func (c *combatTx) unseenBy(ctx context.Context, userID string, who playdb.Combatant, cs []playdb.Combatant) (bool, error) {
	if who.Hidden || c.sight == nil {
		return who.Hidden, nil
	}
	now, err := c.svc.fog.CombatSight(ctx, c.tx, c.session.CampaignID, conv.OrZero(c.enc.MapID))
	if err != nil || now == nil {
		return false, err
	}
	return (&fogSight{sight: now}).unseenFor(userID, cs)[who.ID], nil
}

// openedNow says the change itself opened the window.
func (c *combatTx) openedNow(id string) bool {
	return slices.ContainsFunc(c.reactionNotes, func(n reactionNote) bool { return n.opened && n.window.ID == id })
}

// hushAnswer marks the answer of a window: of one that holds nothing, its events are the master's alone.
func (c *combatTx) hushAnswer(t windowTrigger, ev *actionEvent) {
	c.unheard = t.Quiet
	ev.Secret = ev.Secret || t.Quiet
}

// hushWindowAnswer is hushAnswer and its hints for an answer of AnswerReaction. A kept save's answer lands a cast and
// says by itself who hears it (quietPublisher).
func (s *Service) hushWindowAnswer(c *combatTx, w playdb.ReactionWindow, got *answered) {
	t := windowTriggerOf(w)
	if !t.Quiet || reaction.Kind(w.Kind) == reaction.LegendaryResistance {
		return
	}
	c.hushAnswer(t, &got.ev)
	campaignID, reactor, vitals := c.session.CampaignID, conv.OrZero(w.ReactorID), got.vitals
	got.publish = func(ctx context.Context, d *encounterData) {
		s.publishSaveAnswered(ctx, campaignID, d, true, []string{reactor})
		s.publishLogChanged(ctx, campaignID, d.enc.ID, false)
		for _, v := range vitals {
			s.publishVitals(ctx, campaignID, v)
		}
	}
}

// publishSaveAnswered tells the streams of an answered save. Of a window that holds nothing, only the master hears, and who
// sees a creature it changed.
func (s *Service) publishSaveAnswered(ctx context.Context, campaignID string, d *encounterData, quiet bool, changed []string) {
	switch {
	case !quiet:
		s.publishEncounterChanged(ctx, campaignID, d.enc)
	case len(changed) == 0:
		s.publishEncounterChangedToMaster(ctx, campaignID, d.enc)
	default:
		s.publishEncounterChangedFor(ctx, campaignID, d, changed...)
	}
}

// fallSecret says the line of a rider's fall or landing is the master's alone: with a hidden one of the pair, or by a
// quiet answer for a rider the master plays.
func (c *combatTx) fallSecret(rider, mount playdb.Combatant) bool {
	return rider.Hidden || mount.Hidden || c.unheard && rider.Kind == kindNPC
}

// heldBy are the creature and those its concentration has an effect on.
func heldBy(ctx context.Context, c *combatTx, caster string) ([]string, error) {
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the effects: %w", err)
	}
	ids := []string{caster}
	for _, st := range rows {
		if st.Concentration && conv.OrZero(st.SourceID) == caster {
			ids = append(ids, st.CombatantID)
		}
	}
	return ids, nil
}

// whoWasHeld runs the change and, when it changed whom a concentration of one of the creatures has an effect on (ended it, or
// an undo brought it back), returns those creatures and the ones they hold, before and after. One that had left the combat is left
// out: it says nothing of who is hidden (allHidden).
func whoWasHeld(ctx context.Context, c *combatTx, creatures []string, change func() error) ([]string, error) {
	each := func() ([]string, error) {
		var out []string
		for _, id := range creatures {
			ids, err := heldBy(ctx, c, id)
			if err != nil {
				return nil, err
			}
			out = append(out, ids...)
		}
		slices.Sort(out)
		return out, nil
	}
	before, err := each()
	if err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	if err := change(); err != nil {
		return nil, err
	}
	after, err := each()
	if err != nil || slices.Equal(before, after) {
		return nil, err
	}
	return slices.DeleteFunc(append(before, after...), func(id string) bool { _, ok := combatantByID(cs, id); return !ok }), nil
}

// hitIDs are the creatures the hits are on.
func hitIDs(hits []castHit) []string {
	ids := make([]string, len(hits))
	for i, h := range hits {
		ids[i] = h.Target
	}
	return ids
}

// landQuietSaves lands the kept saves on the creatures still in the combat, the chosen ones as successes, into the answer's event.
func (s *Service) landQuietSaves(ctx context.Context, c *combatTx, m authz.Membership, t windowTrigger, chosen []string, got *answered) error {
	land := t.Landing
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	caster, ok := combatantByID(cs, t.Actor)
	if !ok {
		return errNotYourTurnToAnswer()
	}
	if land.Col != nil {
		caster.GridCol, caster.GridRow = land.Col, land.Row
	}
	terrain, err := s.terrainOf(ctx, c.tx, m.CampaignID, c.enc)
	if err != nil {
		return err
	}
	if c.hpBefore, _, err = s.hpSnapshot(ctx, c); err != nil { // what the answer leaves is checked by its undo
		return err
	}
	f := &castFlow{
		s: s, c: c, m: m, req: &playv1.CastSpellRequest{}, call: castCall{spellKey: t.Key}, out: &castOut{},
		v: c.viewer(m, cs), cs: cs, caster: caster, stood: land.stood(caster), sp: land.Spell, slotLevel: land.Level, abilityKey: land.Ability, terrain: terrain,
	}
	c.castID, c.roller, c.lateAnswer = land.CastID, t.Actor, true
	f.out.made = actionEvent{Round: c.enc.Round, Secret: true, Actor: t.Actor, Key: t.Key, CastID: land.CastID, CoverUsers: land.CoverUsers, Reaction: got.ev.Reaction}
	var revealed []string
	var rolls []actionEvent
	var vitals []*playv1.CharacterVitals
	held, err := whoWasHeld(ctx, c, hitIDs(land.Hits), func() (err error) {
		if revealed, err = f.landQuiet(ctx, land, chosen); err != nil {
			return err
		}
		rolls, vitals, err = s.rollQuiet(ctx, c, m, t.Actor, land.CastID, f.targs)
		return err
	})
	if err != nil {
		return err
	}
	f.out.made.Rolls = rolls
	// The answer's event is secret when every hit is on a creature that was hidden at the cast.
	f.out.made.Secret = !slices.ContainsFunc(f.out.made.Hits, func(h castHit) bool { return !h.HiddenAtCast })
	got.ev, got.kind = f.out.made, eventLegendarySaveAnswered
	c.pushed = append(c.pushed, pushesOf(got.ev.Hits)...)
	got.publish = s.quietPublisher(m.CampaignID, got.ev, held, revealed, vitals)
	return nil
}

// landQuiet is what the cast does to the creatures that waited: their damage, forced move and lasting effect.
func (f *castFlow) landQuiet(ctx context.Context, land *quietLanding, chosen []string) (revealed []string, err error) {
	modes, err := f.s.spellModes(ctx, f.c, f.m, f.v, f.cs, f.caster, f.req, "")
	if err != nil {
		return nil, err
	}
	for _, hit := range land.Hits {
		target, ok := combatantByID(f.cs, hit.Target)
		if !ok || target.Defeated {
			continue // it left the combat or fell: nothing lands on it
		}
		if err := f.landQuietHit(ctx, target, hit, slices.Contains(chosen, target.ID), modes); err != nil {
			return nil, err
		}
	}
	if len(f.out.made.Hits) == 0 {
		return nil, nil
	}
	// A creature the rule reveals appears before anything here opens a window on it.
	if revealed, err = f.revealLanded(ctx, f.m, land.Reveal); err != nil {
		return nil, err
	}
	if err := f.pushFailedSaves(ctx); err != nil {
		return nil, err
	}
	if f.sp.Concentration {
		if on, err := concentratesOn(ctx, f.c, f.caster, f.call.spellKey, land.CastID); err != nil || !on {
			return revealed, err // what appeared is told whatever else lands
		}
	}
	f.c.landClock = landClockOf(f.c.enc, f.cs, land.Round, land.Turn)
	defer func() { f.c.landClock = nil }()
	return revealed, f.s.applyLastingSpell(ctx, f.c, f.cs, f.sp, f.slotLevel, f.caster, f.targs, f.abilityKey, &f.out.made)
}

// landQuietHit is one creature's kept save: Legendary Resistance when the master chose it, and the damage it leaves.
func (f *castFlow) landQuietHit(ctx context.Context, target playdb.Combatant, hit castHit, resist bool, modes *spellModes) error {
	save := *hit.Save
	hit.Save = &save
	if resist {
		resisted, left, err := f.s.spendResistance(ctx, f.c, target)
		if err != nil {
			return err
		}
		if resisted {
			save.Saved, save.Resisted, save.ResistedLeft = true, true, left
		}
	}
	_, creature, _, err := f.s.spellSaveScene(ctx, f.c, f.m.CampaignID, f.sp, target, modes)
	if err != nil {
		return err
	}
	if err := f.s.spellSaveDamage(ctx, f.c, f.sp, f.caster, target, creature, save.Saved, &hit); err != nil {
		return err
	}
	f.targs, f.out.made.Hits = append(f.targs, target), append(f.out.made.Hits, hit)
	return nil
}

// revealLanded reveals the hidden creatures that were hit, when the cast's rule says so, and returns them.
func (f *castFlow) revealLanded(ctx context.Context, m authz.Membership, reveal bool) ([]string, error) {
	var ids []string
	for i, h := range f.out.made.Hits {
		if reveal && h.HiddenAtCast && f.targs[i].Hidden {
			ids = append(ids, h.Target)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	lines, err := f.s.revealCombatants(ctx, f.c, m, ids)
	if err != nil {
		return nil, err
	}
	f.out.made.Revealed, f.out.made.RevealLines = ids, lines
	return ids, nil
}

// quietPublisher tells the streams of a quiet answer: the master, who sees a creature it touched, and what a reveal changes.
func (s *Service) quietPublisher(campaignID string, ev actionEvent, held, revealed []string, vitals []*playv1.CharacterVitals) func(context.Context, *encounterData) {
	ids := append(hitIDs(ev.Hits), held...)
	return func(ctx context.Context, d *encounterData) {
		s.publishEncounterChangedFor(ctx, campaignID, d, ids...)
		s.publishLogChanged(ctx, campaignID, d.enc.ID, len(revealed) > 0 || !ev.Secret)
		s.publishPushed(ctx, campaignID, d, pushesOf(ev.Hits))
		for _, vit := range vitals {
			s.publishVitals(ctx, campaignID, vit)
		}
		if anyInTurn(d, revealed) {
			s.publishTurnChanged(ctx, campaignID, d)
		}
	}
}

// rollQuiet lands on the creatures of a kept save the damage roll its cast has already made: the area has one roll for all, so
// nobody rolls again. A damage type with no roll yet (or whose roll was taken back) waits for it as the others do. It returns
// each landing as a damage roll writes it, and the vitals it touched.
func (s *Service) rollQuiet(ctx context.Context, c *combatTx, m authz.Membership, casterID, castID string, targets []playdb.Combatant) ([]actionEvent, []*playv1.CharacterVitals, error) {
	all, err := c.q.ListCastPendingDamages(ctx, playdb.ListCastPendingDamagesParams{EncounterID: c.enc.ID, CastID: &castID})
	if err != nil {
		return nil, nil, fmt.Errorf("list the cast's pending damage: %w", err)
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	sortByCombatOrder(cs, all)
	made, err := castRolls(ctx, c, castID)
	if err != nil {
		return nil, nil, err
	}
	var rolls []actionEvent
	var vitals []*playv1.CharacterVitals
	for _, p := range all {
		if p.Status != pendingAwaitingRoll || !slices.ContainsFunc(targets, func(t playdb.Combatant) bool { return t.ID == p.TargetID }) {
			continue
		}
		i := slices.IndexFunc(made, func(r actionEvent) bool { return r.DamageType == p.DamageType && r.Heal == p.Healing })
		if i < 0 {
			continue
		}
		f := &damageFlow{s: s, c: c, m: m, out: &damageOut{}, p: p}
		if err := f.landRoll(ctx, casterID, made[i]); err != nil {
			return nil, nil, err
		}
		rolls, vitals = append(rolls, f.out.made), append(vitals, f.out.vitals...)
	}
	return rolls, vitals, nil
}

// castRolls are the damage rolls made for the pending damages of the cast that no undo took back, newest first. They are read
// from the events, which stay when a creature leaves the combat and its pending damages go with it.
func castRolls(ctx context.Context, c *combatTx, castID string) ([]actionEvent, error) {
	events, err := liveEvents(ctx, c)
	if err != nil {
		return nil, err
	}
	var rolls []actionEvent
	opened := map[string]bool{}
	for _, e := range events {
		if e.kind == eventDamageRolled && (e.ev.Reaction == nil || !e.ev.Reaction.Hold) {
			rolls = append(rolls, e.ev)
		}
		if e.ev.CastID != castID {
			continue
		}
		for _, h := range e.ev.Hits {
			opened[h.Pending] = true
			for _, id := range h.More {
				opened[id] = true
			}
		}
	}
	return slices.DeleteFunc(rolls, func(r actionEvent) bool { return !opened[r.Pending] }), nil
}

// liveEvent is an event of the combat that no undo took back.
type liveEvent struct {
	kind string
	ev   actionEvent
}

// liveEvents are the combat's events that no undo took back, newest first.
func liveEvents(ctx context.Context, c *combatTx) ([]liveEvent, error) {
	events, err := c.q.ListEncounterEvents(ctx, playdb.ListEncounterEventsParams{EncounterID: &c.enc.ID, Limit: logEventLimit})
	if err != nil {
		return nil, fmt.Errorf("list the combat's events: %w", err)
	}
	var out []liveEvent
	undone := map[string]bool{}
	for _, e := range events { // newest first
		if e.Kind == eventActionUndone {
			markUndone(undone, e.Payload)
			continue
		}
		if ev, err := readEvent(e.Payload); err == nil && !undone[e.ID] {
			out = append(out, liveEvent{kind: e.Kind, ev: ev})
		}
	}
	return out, nil
}

// landRoll lands on the flow's pending damage the roll another damage of its cast was settled with: the dice and the total as
// rolled, before the save's half and the target's resistances, which are its own.
func (f *damageFlow) landRoll(ctx context.Context, casterID string, made actionEvent) error {
	var err error
	if f.cs, err = listCombatants(ctx, f.c); err != nil { // the damage before this one may have changed them
		return err
	}
	f.attacker, _ = combatantByID(f.cs, casterID)
	f.target, _ = combatantByID(f.cs, f.p.TargetID)
	if f.states, err = f.s.readStatesAt(ctx, f.c.tx, f.c.enc.ID, nil); err != nil {
		return err
	}
	f.total, f.faces, f.rolledTotal = int(made.Total), append([]int32{}, made.Faces...), made.Total // a typed sum has no faces, never NULL
	f.roll, f.counted = dice.Result{Physical: made.Physical}, made.CountedDice
	f.startEvent()
	return f.land(ctx, f.p)
}

// concentratesOn says the caster concentrates now on this cast: the spell, no other casting's effect, the latest beginning.
func concentratesOn(ctx context.Context, c *combatTx, caster playdb.Combatant, key, castID string) (bool, error) {
	if conv.OrZero(caster.ConcentrationSpell) != key {
		return false, nil
	}
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return false, fmt.Errorf("list the effects: %w", err)
	}
	if slices.ContainsFunc(rows, func(st playdb.CombatantState) bool {
		return st.Concentration && conv.OrZero(st.SourceID) == caster.ID && conv.OrZero(st.GroupID) != castID
	}) {
		return false, nil
	}
	events, err := liveEvents(ctx, c)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(events, func(e liveEvent) bool { return e.ev.Concentrate && e.ev.Actor == caster.ID })
	return i >= 0 && events[i].ev.CastID == castID, nil
}

// landClock is the combat's clock as it stood at a cast that lands later.
type landClock struct {
	enc playdb.Encounter
	cs  []playdb.Combatant
}

// landClockOf is the clock of a cast made in the round, on the turn of the combatant.
func landClockOf(enc playdb.Encounter, cs []playdb.Combatant, round int32, turn string) *landClock {
	enc.Round = round
	cs = slices.Clone(cs)
	with := seat.Followers(cs, seatOf, []string{turn}) // its commanded creatures were in the turn with it (#874)
	for i := range cs {
		cs[i].TurnState = turnIdle
		if cs[i].ID == turn {
			cs[i].TurnState = turnActing
		} else if slices.Contains(with, cs[i].ID) {
			cs[i].TurnState = turnCommanded
		}
	}
	return &landClock{enc: enc, cs: cs}
}

// timedFrom is the combat and the order an effect's end is counted on.
func (c *combatTx) timedFrom(cs []playdb.Combatant) (playdb.Encounter, []playdb.Combatant) {
	if k := c.landClock; k != nil {
		return k.enc, k.cs
	}
	return c.enc, cs
}

// stillRunning leaves out the targets on which an effect timed from an earlier cast has already run out, and their marks.
func (c *combatTx) stillRunning(cs []playdb.Combatant, d durationSpec, caster *playdb.Combatant, taken []playdb.Combatant, made *actionEvent) []playdb.Combatant {
	if c.landClock == nil {
		return taken
	}
	return slices.DeleteFunc(taken, func(t playdb.Combatant) bool {
		round, anchor, phase := endsOf(c.landClock.enc, c.landClock.cs, d, caster, t)
		if round == nil {
			return false
		}
		next := nextTurnRound(c.enc, cs, *anchor)
		running := *phase == phaseEndKey && *round == c.enc.Round &&
			slices.ContainsFunc(cs, func(o playdb.Combatant) bool { return o.ID == *anchor && o.TurnState != turnIdle })
		if *round >= next || running {
			return false
		}
		for i := range made.Hits {
			if made.Hits[i].Target == t.ID {
				made.Hits[i].Lasting = ""
			}
		}
		return true
	})
}

// castQuietBack closes the quiet window of a cast that is undone.
func (u *undoer) castQuietBack(ctx context.Context, _ playdb.Combatant, ev actionEvent) error {
	open, err := openWindowsOf(ctx, u.c)
	if err != nil {
		return err
	}
	for _, w := range open {
		if t := windowTriggerOf(w); holds(w) || t.Landing == nil || t.Landing.CastID != ev.CastID {
			continue
		}
		if _, err := u.s.closeWindow(ctx, u.c, w, windowClosed, reaction.ReasonTriggerGone, windowOutcome{}, ""); err != nil {
			return err
		}
	}
	return nil
}

// savesAnswered takes the answer to a kept save back: each roll as the undo of a damage roll takes it, then what the
// landing put on the creatures as the undo of a cast takes it, and the window waits again. A creature that left the
// combat is offered no more, and a window with none left is closed by the combat's own check.
func (u *undoer) savesAnswered(ctx context.Context, ev actionEvent) error {
	for _, roll := range slices.Backward(ev.Rolls) {
		if err := u.damageRolled(ctx, roll); err != nil {
			return err
		}
	}
	for _, back := range []func(context.Context, playdb.Combatant, actionEvent) error{u.castRevealBack, u.castHitsBack, u.resistedBack} {
		if err := back(ctx, playdb.Combatant{}, ev); err != nil {
			return err
		}
	}
	if err := u.lastingBack(ctx, ev); err != nil {
		return err
	}
	return u.s.reopenWindowOf(ctx, u.c, ev)
}

// takeBackAnswerCompanions takes back the concentrations the damage of the answer ended, and keeps the answer for who is told.
func (s *Service) takeBackAnswerCompanions(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, ev actionEvent) error {
	run.answer = &ev
	pendings := make([]string, len(ev.Rolls))
	for i, roll := range ev.Rolls {
		pendings[i] = roll.Pending
	}
	return s.takeBackEndedConcentration(ctx, c, run, recent, last, pendings...)
}

// publishAnswerUndone tells the streams what the answer told them: the master, who sees a creature it touched, and
// everybody when it had made one appear.
func (s *Service) publishAnswerUndone(ctx context.Context, campaignID string, d *encounterData, answer actionEvent, held []string) {
	ids := append(hitIDs(answer.Hits), held...)
	revealed := answer.revealedIDs()
	switch {
	case len(revealed) > 0:
		s.publishEncounterChanged(ctx, campaignID, d.enc)
	case len(ids) == 0:
		s.publishEncounterChangedToMaster(ctx, campaignID, d.enc)
	default:
		s.publishEncounterChangedFor(ctx, campaignID, d, ids...)
	}
	s.publishLogChange(ctx, campaignID, d.enc.ID, len(revealed) > 0, true)
	if !answer.Secret && len(revealed) == 0 {
		for _, u := range answer.SeenBy {
			s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{UserID: u}, Message: combatLogChangedMessage(d.enc.ID, false)})
		}
	}
	if anyInTurn(d, revealed) {
		s.publishTurnChanged(ctx, campaignID, d)
	}
}
