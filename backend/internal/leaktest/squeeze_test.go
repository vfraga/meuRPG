package leaktest

import (
	"slices"
	"strings"
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// large makes the combatant Large on the square, so that walls painted beside it squeeze it.
func (w *world) large(t *testing.T, id string, col, row int32) {
	t.Helper()
	if _, err := w.pool.Exec(t.Context(), `UPDATE combatants SET size = 'large', grid_col = $2, grid_row = $3 WHERE id = $1`, id, col, row); err != nil {
		t.Fatalf("make the combatant Large: %v", err)
	}
}

// squeeze paints a wall under the last corner of the Large creature on each square, and then changes the combat, which is
// when the spaces are worked out. The three squares left keep the row of the corridor open to who looks along it.
func (w *world) squeeze(t *testing.T, squares ...[2]int32) {
	t.Helper()
	var walls [][2]int32
	for _, sq := range squares {
		walls = append(walls, [2]int32{sq[0] + 1, sq[1] + 1})
	}
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, walls)
	w.placeForced(w.master, w.encounter.GetId(), placement{w.combatant(w.toren).GetId(), 11, 13})
}

// listedRead is what p reads of the combatant, and whether it is listed at all.
func (w *world) listedRead(t *testing.T, p *person, id string) (string, bool) {
	t.Helper()
	res := must(p.combat.GetEncounter(t.Context(), rq(&playv1.GetEncounterRequest{CampaignId: w.campaign})))
	for _, c := range res.GetEncounter().GetCombatants() {
		if c.GetId() == id {
			return jsonOf(c), true
		}
	}
	return "", false
}

// squeezeRead is listedRead of a combatant p must read: a missing one would pass any "reads nothing" check.
func (w *world) squeezeRead(t *testing.T, p *person, id string) string {
	t.Helper()
	got, ok := w.listedRead(t, p, id)
	if !ok {
		t.Fatalf("%s does not read the combatant %s at all", p.name, id)
	}
	return got
}

var squeezeWords = []string{`"squeezed"`, "squeezedSquares", "SQUEEZED", "Espremido"}

// tellsSqueeze fails when the card p reads of a squeezing creature lacks any part of it.
func tellsSqueeze(t *testing.T, p *person, card string) {
	t.Helper()
	for _, needle := range []string{`"squeezed"`, "squeezedSquares", "Espremido"} {
		if !strings.Contains(card, needle) {
			t.Errorf("%s reads no %q of a squeezing creature it sees: %s", p.name, needle, card)
		}
	}
}

// Who sees a squeezing creature reads it; who does not see it reads nothing of it.
func TestSqueezeIsToldToWhoSeesTheCreature(t *testing.T) {
	w := newWorld(t)
	seen, hidden, own := w.combatant(w.seenNPC), w.combatant(w.hiddenNPC), w.combatant(w.pens)
	w.large(t, seen.GetId(), 9, 7)
	w.large(t, hidden.GetId(), 14, 7)
	w.large(t, own.GetId(), 5, 7)
	w.squeeze(t, [2]int32{9, 7}, [2]int32{14, 7}, [2]int32{5, 7})
	for _, p := range []*person{w.master, w.ana, w.caio} {
		sees := []string{seen.GetId(), own.GetId()}
		if p == w.caio { // his character stands in the south room, out of sight of the goblin
			sees = sees[1:]
		}
		for _, id := range sees {
			tellsSqueeze(t, p, w.squeezeRead(t, p, id))
		}
	}
	if got := w.squeezeRead(t, w.master, hidden.GetId()); !strings.Contains(got, "Espremido") {
		t.Fatalf("the positive control failed: the master reads no Espremido of the hidden creature: %s", got)
	}
	for _, p := range []*person{w.ana, w.caio} {
		if got, ok := w.listedRead(t, p, hidden.GetId()); ok {
			t.Errorf("%s reads the hidden creature: %s", p.name, got)
		}
	}
	w.checkScreenOfSqueeze(t, hidden)
}

// checkScreenOfSqueeze holds the screen of the table to carry the combat and nothing of the hidden creature.
func (w *world) checkScreenOfSqueeze(t *testing.T, hidden *playv1.Combatant) {
	t.Helper()
	tv := w.tvReader()
	screen := w.readScreen(t, "squeeze", tv, nil)
	w.chooseScreen(t, screen.GetChoiceRevision(), false, playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT)
	got := protojsonText(w.readScreen(t, "squeeze, the combat", tv, nil))
	if !strings.Contains(got, w.combatant(w.pens).GetLabel()) {
		t.Fatalf("the positive control failed: the TV reads nothing of the combat: %s", got)
	}
	if strings.Contains(got, hidden.GetId()) || strings.Contains(got, hidden.GetLabel()) {
		t.Errorf("the TV reads the hidden creature: %s", got)
	}
}

// A visible rider of a hidden mount tells nothing of the mount's squeeze; after the reveal it does (the positive control).
func TestSqueezeOfAHiddenMountIsNotToldByItsRider(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	e := w.encounter
	mount, rider := w.combatant(w.hiddenNPC), w.combatant(w.seenNPC)
	w.large(t, mount.GetId(), 14, 7)
	if _, err := w.pool.Exec(ctx, `UPDATE combatants SET size = 'medium', mounted_on_id = $1, grid_col = 14, grid_row = 7 WHERE id = $2`, mount.GetId(), rider.GetId()); err != nil {
		t.Fatalf("put the rider on the mount: %v", err)
	}
	w.squeeze(t, [2]int32{14, 7})
	if got := w.squeezeRead(t, w.master, rider.GetId()); !strings.Contains(got, "Espremido") {
		t.Fatalf("the positive control failed: the master reads no Espremido of the rider: %s", got)
	}
	noSqueeze(t, w.ana, "the rider of a hidden mount", w.squeezeRead(t, w.ana, rider.GetId()))
	must(w.master.combat.SetCombatantHidden(ctx, rq(&playv1.SetCombatantHiddenRequest{CampaignId: w.campaign, EncounterId: e.GetId(), CombatantId: mount.GetId(), IdempotencyKey: newKey(), Hidden: false})))
	if got := w.squeezeRead(t, w.ana, rider.GetId()); !strings.Contains(got, "Espremido") {
		t.Errorf("Ana reads no Espremido of the rider once the mount is revealed: %s", got)
	}
}

// noSqueeze fails when what p reads says anything of a squeeze.
func noSqueeze(t *testing.T, p *person, what, got string) {
	t.Helper()
	for _, needle := range squeezeWords {
		if strings.Contains(got, needle) {
			t.Errorf("%s reads %q in %s: %s", p.name, needle, what, got)
		}
	}
}

// checkTargetsOfAnother reads the targets of Pensantus, which Ana plays: the rider is one of them, and nothing says that
// the hidden mount under it squeezes.
func (w *world) checkTargetsOfAnother(t *testing.T, rider *playv1.Combatant) {
	t.Helper()
	w.toTurnOf(w.pens.GetId())
	hers := func(p *person) string {
		return jsonOf(must(p.combat.GetTurnOptions(t.Context(), rq(&playv1.GetTurnOptionsRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: w.combatant(w.pens).GetId()}))))
	}
	if got := hers(w.master); !strings.Contains(got, "SQUEEZED_TARGET") {
		t.Fatalf("the positive control failed: the master reads no squeezed target from Pensantus: %s", got)
	}
	if got := hers(w.ana); !strings.Contains(got, rider.GetId()) {
		t.Fatalf("the positive control failed: Ana's targets have no rider: %s", got)
	} else {
		noSqueeze(t, w.ana, "her targets", got)
	}
}

// Caio's rider on a hidden mount, a wall painted under the mount and then a change of the combat: the rider's card, the
// lists of targets, the attack's line and the screen of the table tell nothing of the squeeze to a player. The rider's
// own sources read as those of any hidden source.
func TestSqueezeOfAHiddenMountReadsAsAnyHiddenSource(t *testing.T) {
	w, rider, _ := pairWorld(t, "mount")
	ctx := t.Context()
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, [][2]int32{{12, 8}})
	w.placeForced(w.master, w.encounter.GetId(), placement{w.combatant(w.pens).GetId(), 10, 7}) // beside the rider's own square, the one Caio's reach is measured from
	if got := w.squeezeRead(t, w.master, rider.GetId()); !strings.Contains(got, "Espremido") {
		t.Fatalf("the positive control failed: the master reads no Espremido of the rider: %s", got)
	}
	players := []*person{w.ana, w.caio}
	for _, p := range players {
		noSqueeze(t, p, "the rider's card", w.squeezeRead(t, p, rider.GetId()))
	}

	w.toTurnOf(w.toren.GetId())
	options := func(p *person) *playv1.GetTurnOptionsResponse {
		return must(p.combat.GetTurnOptions(ctx, rq(&playv1.GetTurnOptionsRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: rider.GetId()})))
	}
	if got := jsonOf(options(w.master)); !strings.Contains(got, "Espremido: desvantagem nos ataques") {
		t.Fatalf("the positive control failed: the master's targets have no Espremido: %s", got)
	}
	mine := options(w.caio)
	noSqueeze(t, w.caio, "the targets", jsonOf(mine))
	if got := jsonOf(mine); !strings.Contains(got, "Outra fonte: desvantagem") {
		t.Errorf("Caio reads no hidden source on his rider's targets: %s", got)
	}

	w.checkTargetsOfAnother(t, rider)
	w.toTurnOf(w.toren.GetId())

	attacked := false
	pensID := w.combatant(w.pens).GetId()
	for _, g := range mine.GetAttackTargets() {
		if attacked || !slices.ContainsFunc(g.GetTargets(), func(tg *playv1.TargetInReach) bool { return tg.GetCombatantId() == pensID }) {
			continue
		}
		w.dice.ScriptFor(t, 20, 1, 1) // two d20, for the disadvantage: a miss leaves no damage waiting
		res := must(w.caio.combat.RollAttack(ctx, rq(&playv1.RollAttackRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), AttackerId: rider.GetId(), AttackKey: g.GetAttackKey(), TargetId: pensID,
			IdempotencyKey: newKey(), Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true},
		})))
		noSqueeze(t, w.caio, "the answer of the attack", jsonOf(res))
		attacked = true
	}
	if !attacked {
		t.Fatal("the rider has no attack that reaches Pensantus")
	}
	copies := w.copies(w.encounter.GetId())
	if !strings.Contains(copies[w.caio.name], "COMBAT_LOG_KIND_ATTACK") {
		t.Fatalf("the positive control failed: Caio's log has no line of the attack: %s", copies[w.caio.name])
	}
	if !strings.Contains(copies[w.master.name], "Espremido") {
		t.Fatalf("the positive control failed: the master's copy after the attack has no Espremido: %s", copies[w.master.name])
	}
	for _, p := range players {
		noSqueeze(t, p, "the log and the encounter", copies[p.name])
	}

	tv := w.tvReader()
	screen := w.readScreen(t, "squeeze", tv, nil)
	w.chooseScreen(t, screen.GetChoiceRevision(), false, playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT)
	got := protojsonText(w.readScreen(t, "squeeze, the combat", tv, nil))
	if !strings.Contains(got, w.combatant(w.pens).GetLabel()) {
		t.Fatalf("the positive control failed: the TV reads nothing of the combat: %s", got)
	}
	noSqueeze(t, tv, "the screen", got)
}

// A creature squeezing where the fog hides it from a player is not listed to them, and so reads of nothing of it.
func TestSqueezeUnseenInTheFogIsNotTold(t *testing.T) {
	rt := newRollsTableFog(t, true, nil)
	id := rt.ids["EscondidoB"]
	must(rt.master.combat.SetCombatantHidden(t.Context(), rq(&playv1.SetCombatantHiddenRequest{CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CombatantId: id, IdempotencyKey: newKey(), Hidden: false})))
	if _, err := rt.pool.Exec(t.Context(), `UPDATE combatants SET size = 'large' WHERE id = $1`, id); err != nil {
		t.Fatalf("make the creature Large: %v", err)
	}
	rt.placeForced(rt.master, rt.encounter.GetId(), placement{id, 16, 9})
	rt.paint(rt.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, [][2]int32{{17, 9}, {17, 10}})
	rt.placeForced(rt.master, rt.encounter.GetId(), placement{rt.ids["Arbusto"], 3, 3})
	if got := rt.squeezeRead(t, rt.master, id); !strings.Contains(got, "Espremido") {
		t.Fatalf("the positive control failed: the master reads no Espremido east of the wall: %s", got)
	}
	for _, p := range []*person{rt.ana, rt.caio} {
		if got, ok := rt.listedRead(t, p, id); ok {
			t.Errorf("%s reads the creature the fog hides: %s", p.name, got)
		}
		noSqueeze(t, p, "the log", jsonOf(rt.logOf(p)))
	}
}
