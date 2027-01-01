package play

import (
	"errors"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master's undo of what ended a concentration brings back the area the spell kept on the map,
// and the action before it can be undone next (RN-22, RN-37). These need the database.

const shamanLabel = "Xamã"

// zoneBack is the druid's cave: Toren is a druid 3 and barbarian 1 who prepared Moonbeam and
// Barkskin, and the Xamã is a druid NPC with Moonbeam who acts first.
type zoneBack struct {
	*cave
	e *playv1.Encounter
}

func newZoneBack(t *testing.T) *zoneBack {
	t.Helper()
	c, shaman := newZoneBackCave(t)
	z := &zoneBack{cave: c}
	z.begin(t, shaman)
	return z
}

func newZoneBackCave(t *testing.T) (*cave, *charactersv1.Character) {
	t.Helper()
	var shaman *charactersv1.Character
	c := newCaveOf(t, 5, []string{thunderwave}, func(a *armed) *charactersv1.Character {
		shaman = a.master.fullCasterNPC(t, a.campaignID, shamanLabel, []string{moonbeamKey})
		return a.caio.druidBarbarian(t, a.campaignID, []string{moonbeamKey, barkskinKey, fogCloudKey})
	})
	return c, shaman
}

func (z *zoneBack) begin(t *testing.T, shaman *charactersv1.Character) {
	t.Helper()
	c := z.cave
	z.e = c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: c.ogre.GetId()}, {CharacterId: c.goblins.GetId()}, {CharacterId: shaman.GetId()}},
		npcRolls: []int{2, 2, 20},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5},
		reveal:   []string{"Ogro", "Goblin", shamanLabel},
		at:       map[string][2]int32{"Toren": {5, 7}, "Pensantus": {12, 7}, "Brisa": {3, 7}, "Ogro": {7, 7}, "Goblin": {20, 7}, shamanLabel: {9, 7}},
	})
}

func (u *user) createSheet(t *testing.T, campaignID, name string, kind charactersv1.CharacterKind, sheet *charactersv1.FullSheet) *charactersv1.Character {
	t.Helper()
	res, err := u.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: campaignID, Kind: kind, Name: name,
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: sheet}},
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(%s) error = %v", name, err)
	}
	return res.Msg.GetCharacter()
}

func (u *user) fullCasterNPC(t *testing.T, campaignID, name string, prepared []string) *charactersv1.Character {
	t.Helper()
	return u.createSheet(t, campaignID, name, charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, &charactersv1.FullSheet{
		BaseScores: abilities(10, 12, 12, 16, 10), RaceKey: "race:human", Classes: []*charactersv1.ClassLevel{classLevel("class:druid", 3, "")},
		PreparedSpellKeys: prepared,
	})
}

func (u *user) druidBarbarian(t *testing.T, campaignID string, prepared []string) *charactersv1.Character {
	t.Helper()
	return u.createSheet(t, campaignID, "Toren", charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, &charactersv1.FullSheet{
		BaseScores: abilities(14, 12, 14, 16, 10), RaceKey: "race:human",
		Classes:           []*charactersv1.ClassLevel{classLevel("class:druid", 3, ""), classLevel("class:barbarian", 1, "")},
		PreparedSpellKeys: prepared,
	})
}

// castBeam has the caster, on turn, lay Moonbeam at the square.
func (z *zoneBack) castBeam(t *testing.T, u *user, caster string, col, row int32) {
	t.Helper()
	z.e = z.passTo(t, z.e, caster)
	z.mustCastArea(t, u, caster, moonbeamKey, slotOfLevel(2), at(col, row), nil)
}

// zonesSeen are the areas the master and two players read.
func (z *zoneBack) zonesSeen(t *testing.T) [][]*playv1.SpellZone {
	t.Helper()
	var out [][]*playv1.SpellZone
	for _, u := range []*user{z.master, z.caio, z.ana} {
		out = append(out, z.get(t, u).GetZones())
	}
	return out
}

func sameZones(a, b [][]*playv1.SpellZone) bool {
	return slices.EqualFunc(a, b, func(x, y []*playv1.SpellZone) bool {
		return slices.EqualFunc(x, y, func(m, n *playv1.SpellZone) bool { return proto.Equal(m, n) })
	})
}

// hitMarks are the creatures the Moonbeam already hit; the API does not carry them.
func (z *zoneBack) hitMarks(t *testing.T) string {
	t.Helper()
	var marks string
	err := z.h.pool.QueryRow(t.Context(), `SELECT hit_marks::TEXT FROM spell_zones WHERE spell_key = $1`, moonbeamKey).Scan(&marks)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("read the hit marks: %v", err)
	}
	return marks
}

// wantAreaBack makes a change the master can undo, then ends the caster's concentration with end,
// undoes the end and checks the area is as it was and the change before is offered next.
func (z *zoneBack) wantAreaBack(t *testing.T, caster string, end func()) {
	t.Helper()
	if _, err := z.adjustHP(t, z.e, "Goblin", damageHP(3)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	before := lastUndoable(t, z.armed)
	spell := byLabel(t, z.get(t, z.master), caster).GetConcentrationSpell()
	zones, marks := z.zonesSeen(t), z.hitMarks(t)
	end()
	if got := zonesOf(z.get(t, z.master), moonbeamKey); len(got) != 0 {
		t.Fatalf("Moonbeam areas after the end of the concentration = %v, want none", got)
	}
	if err := z.undo(t, z.master, z.e, lastUndoable(t, z.armed)); err != nil {
		t.Fatalf("UndoLastAction() of the end error = %v", err)
	}
	if got := byLabel(t, z.get(t, z.master), caster).GetConcentrationSpell(); got != spell {
		t.Errorf("after the undo %s concentrates on %q, want %q", caster, got, spell)
	}
	if got := z.zonesSeen(t); !sameZones(got, zones) {
		t.Errorf("after the undo the areas = %v, want them back as %v", got, zones)
	}
	if got := z.hitMarks(t); got != marks {
		t.Errorf("after the undo the area's hit marks = %q, want %q", got, marks)
	}
	z.wantUndoOf(t, before)
}

// wantUndoOf requires the log to offer the undo of the event and undoes it.
func (z *zoneBack) wantUndoOf(t *testing.T, event string) {
	t.Helper()
	offered := z.log(t, z.master, z.get(t, z.master)).GetUndoableEventId()
	if offered != event {
		t.Errorf("the log offers the undo of %q, want the action before the end, %q", offered, event)
		return
	}
	if err := z.undo(t, z.master, z.e, event); err != nil {
		t.Errorf("UndoLastAction() of the action before error = %v", err)
	}
}

// wantCastUndone undoes the cast, which is then the last action, and checks the area is gone.
func (z *zoneBack) wantCastUndone(t *testing.T) {
	t.Helper()
	if t.Failed() {
		return
	}
	if err := z.undo(t, z.master, z.e, lastUndoable(t, z.armed)); err != nil {
		t.Fatalf("UndoLastAction() of the cast error = %v", err)
	}
	if got := zonesOf(z.get(t, z.master), moonbeamKey); len(got) != 0 {
		t.Errorf("Moonbeam areas after the undo of the cast = %v, want none", got)
	}
}

func (z *zoneBack) endByHand(t *testing.T, label string) func() {
	t.Helper()
	return func() {
		if _, err := z.conditions(t, z.master, z.e, label, nil, false, true); err != nil {
			t.Fatalf("SetCombatantConditions(end_concentration) error = %v", err)
		}
	}
}

func TestUndoOfTheMastersEndBringsTheAreaBack(t *testing.T) {
	t.Parallel()
	z := newZoneBack(t)
	z.castBeam(t, z.caio, "Toren", 18, 7)
	z.wantAreaBack(t, "Toren", z.endByHand(t, "Toren"))
	z.wantCastUndone(t)
}

func TestUndoOfADamageThatDropsAnNPCCasterBringsTheAreaBack(t *testing.T) {
	t.Parallel()
	z := newZoneBack(t)
	z.castBeam(t, z.master, shamanLabel, 18, 7)
	z.wantAreaBack(t, shamanLabel, func() {
		if _, err := z.adjustHP(t, z.e, shamanLabel, damageHP(200)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
		}
	})
	z.wantCastUndone(t)
}

func TestUndoOfARageBringsTheAreaBack(t *testing.T) {
	t.Parallel()
	z := newZoneBack(t)
	z.castBeam(t, z.caio, "Toren", 18, 7)
	z.wantAreaBack(t, "Toren", func() {
		if _, err := z.action(t, z.caio, z.e, "Toren", "feature:rage"); err != nil {
			t.Fatalf("TakeAction(rage) error = %v", err)
		}
	})
	z.wantCastUndone(t)
}

func TestUndoOfAnotherConcentrationSpellBringsTheAreaBack(t *testing.T) {
	t.Parallel()
	z := newZoneBack(t)
	z.castBeam(t, z.caio, "Toren", 18, 7)
	z.nextTurnOf(t, "Toren")
	z.wantAreaBack(t, "Toren", func() {
		z.mustCast(t, z.caio, z.e, "Toren", barkskinKey, slotOfLevel(2), z.at(t, "Toren"), noCastRoll)
	})
}

// The area hit the ogre and then moved: the undo brings it back where it moved to, with its mark.
func TestUndoBringsBackAMovedAreaWithItsHitMarks(t *testing.T) {
	t.Parallel()
	z := newZoneBack(t)
	z.castBeam(t, z.caio, "Toren", 7, 7)
	z.passTo(t, z.e, "Ogro")
	z.nextTurnOf(t, "Toren")
	if _, err := z.moveZone(t, z.caio, z.oneZone(t, z.master, moonbeamKey).GetId(), 18, 7); err != nil {
		t.Fatalf("MoveSpellZone() error = %v", err)
	}
	if marks := z.hitMarks(t); marks == "" || marks == "{}" {
		t.Fatalf("the area's hit marks = %q, want the ogre's", marks)
	}
	z.wantAreaBack(t, "Toren", z.endByHand(t, "Toren"))
}

// seenBy are the squares u sees now on the map, of the cave's 24 x 16.
func (f *fogCave) seenBy(t *testing.T, u *user) []bool {
	t.Helper()
	res, err := f.mapsAs(u).GetMapVision(t.Context(), connect.NewRequest(&mapsv1.GetMapVisionRequest{CampaignId: f.campaignID, MapId: f.mapID}))
	if err != nil {
		t.Fatalf("GetMapVision() error = %v", err)
	}
	var out []bool
	for n := range int(res.Msg.GetGridColumns()) * len(caveRows) {
		code := res.Msg.GetStates()[n/2] >> (4 * (n % 2)) & 0xf
		out = append(out, code >= 2 && code <= 4)
	}
	return out
}

// A cloud on a fogged map hides what is behind it again once its end is undone.
func TestUndoOfTheEndBringsBackWhatACloudHides(t *testing.T) {
	t.Parallel()
	c, shaman := newZoneBackCave(t)
	f := newFogCaveWith(t, c)
	z := &zoneBack{cave: c}
	z.begin(t, shaman)
	z.e = z.passTo(t, z.e, "Toren")
	z.mustCastArea(t, z.caio, "Toren", fogCloudKey, slotOfLevel(1), at(17, 7), nil)
	before := f.seenBy(t, z.ana)
	z.endByHand(t, "Toren")()
	if slices.Equal(f.seenBy(t, z.ana), before) {
		t.Fatal("Pensantus sees the same with and without the cloud, want the cloud to hide squares")
	}
	if err := z.undo(t, z.master, z.e, lastUndoable(t, z.armed)); err != nil {
		t.Fatalf("UndoLastAction() of the end error = %v", err)
	}
	if !slices.Equal(f.seenBy(t, z.ana), before) {
		t.Error("after the undo Pensantus does not see what she saw with the cloud up, want the same")
	}
}

// The other roads that end a concentration: a condition that incapacitates, and the save the master asks, rolled at once.
func TestUndoOfEveryOtherEndBringsTheAreaBack(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, caster string
		end          func(t *testing.T, z *zoneBack)
	}{
		{"a condition the master marks", "Toren", func(t *testing.T, z *zoneBack) {
			t.Helper()
			if _, err := z.conditions(t, z.master, z.e, "Toren", []string{"condition:paralyzed"}, true, false); err != nil {
				t.Fatalf("SetCombatantConditions(paralyzed) error = %v", err)
			}
		}},
		{"a save the master asks and rolls", shamanLabel, func(t *testing.T, z *zoneBack) {
			t.Helper()
			z.h.roller.queue(1) // the Xamã fails
			if _, err := z.askConcentration(t, z.master, z.e, shamanLabel, 30, newKey()); err != nil {
				t.Fatalf("AskConcentrationSave() error = %v", err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			z := newZoneBack(t)
			u := z.caio
			if tc.caster == shamanLabel {
				u = z.master
			}
			z.castBeam(t, u, tc.caster, 18, 7)
			z.wantAreaBack(t, tc.caster, func() { tc.end(t, z) })
		})
	}
}

// While it is ended an area is as one that never was: it answers no call and catches nobody.
func TestAnEndedAreaDoesNothing(t *testing.T) {
	t.Parallel()
	z := newZoneBack(t)
	z.castBeam(t, z.caio, "Toren", 18, 7)
	id := z.oneZone(t, z.master, moonbeamKey).GetId()
	z.endByHand(t, "Toren")()
	_, err := z.moveZone(t, z.master, id, 17, 7)
	wantCode(t, "MoveSpellZone of an ended area", err, connect.CodeNotFound)
	_, err = z.master.combat.EndSpellZone(t.Context(), connect.NewRequest(&playv1.EndSpellZoneRequest{
		CampaignId: z.campaignID, EncounterId: z.e.GetId(), ZoneId: id, IdempotencyKey: newKey(),
	}))
	wantCode(t, "EndSpellZone of an ended area", err, connect.CodeNotFound)
	lines, hp := len(z.zoneLines(t, z.master, moonbeamKey)), byLabel(t, z.get(t, z.master), "Ogro").GetHitPointsCurrent()
	z.mustMove(t, z.master, "Ogro", 18, 7)
	z.passTo(t, z.get(t, z.master), "Ogro")
	if got := len(z.zoneLines(t, z.master, moonbeamKey)); got != lines {
		t.Errorf("Moonbeam lines after the ogre entered and started its turn there = %d, want %d", got, lines)
	}
	if got := byLabel(t, z.get(t, z.master), "Ogro").GetHitPointsCurrent(); got != hp {
		t.Errorf("Ogro's hit points = %d, want %d", got, hp)
	}
}

// webOverTheGoblin is a fight in which Pensantus holds a web that holds the Goblin; it returns how many effects the web made.
func webOverTheGoblin(t *testing.T) (c *cave, e *playv1.Encounter, held int) {
	t.Helper()
	c = newCaveOf(t, 5, []string{webSpell}, func(a *armed) *charactersv1.Character {
		return a.caio.druidBarbarian(t, a.campaignID, []string{moonbeamKey})
	})
	e = c.passTo(t, c.zoneFight(t), "Pensantus")
	c.h.roller.queue(1) // the goblin fails
	c.mustCastArea(t, c.ana, "Pensantus", webSpell, slotOfLevel(2), at(20, 7), nil)
	if held = c.heldEffects(t, webSpell); held == 0 {
		t.Fatal("the web holds nobody: the test proves nothing")
	}
	return c, e, held
}

func (c *cave) wantNoWeb(t *testing.T) {
	t.Helper()
	if zs, got := zonesOf(c.get(t, c.master), webSpell), c.heldEffects(t, webSpell); len(zs) != 0 || got != 0 {
		t.Fatalf("after the end, webs = %v and effects = %d, want none", zs, got)
	}
}

// What a web did to a creature goes with the end of its area and comes back with it, once.
func TestUndoOfTheEndBringsBackAWebAndItsHoldOnce(t *testing.T) {
	t.Parallel()
	c, e, held := webOverTheGoblin(t)
	id := c.oneZone(t, c.master, webSpell).GetId()
	if _, err := c.conditions(t, c.master, e, "Pensantus", nil, false, true); err != nil {
		t.Fatalf("SetCombatantConditions(end_concentration) error = %v", err)
	}
	c.wantNoWeb(t)
	c.undoLast(t)
	if got := c.oneZone(t, c.master, webSpell).GetId(); got != id {
		t.Errorf("the web back is %q, want %q", got, id)
	}
	if got := c.heldEffects(t, webSpell); got != held {
		t.Errorf("effects of the web after the undo = %d, want %d", got, held)
	}
}

// The master ends the whole concentration from the effect on the creature: the area goes too, as one step (#2139).
func TestEndingAConcentrationByItsEffectTakesItsArea(t *testing.T) {
	t.Parallel()
	c, e, held := webOverTheGoblin(t)
	if _, err := c.rpcEnd(t, c.master, e, c.rpcEffectID(t, webSpell, "Goblin"), playv1.EffectEndScope_EFFECT_END_SCOPE_CONCENTRATION_GROUP); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
	c.wantNoWeb(t)
	c.undoLast(t)
	c.oneZone(t, c.master, webSpell)
	if got := c.heldEffects(t, webSpell); got != held {
		t.Errorf("effects of the web after the undo = %d, want %d", got, held)
	}
}
