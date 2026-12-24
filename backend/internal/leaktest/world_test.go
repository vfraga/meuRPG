package leaktest

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	notesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/notes/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	progressionv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/progression/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// newWorld builds the fixture: the master's campaign with one of every kind of
// hidden thing. It is long on purpose, and each step says what it hides and from
// whom. A step that fails stops the test with the line of the call.
func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{stack: newStack(t), secrets: newSecrets(), pts: map[string]*mapsv1.MapPoint{}, puzzles: map[string]*playv1.Puzzle{}, notes: map[string]string{}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("building the fixture: %v", r)
		}
	}()
	w.buildPeople()
	w.buildReview()
	w.buildCharacters()
	w.buildGallery()
	w.buildFogMap()
	w.buildOtherMaps()
	w.buildTraps()
	w.buildSession()
	w.buildConversation()
	w.buildFreeRolls()
	w.buildCasting()
	w.buildCombat()
	w.buildPuzzles()
	w.buildNotesAndProgress()
	w.buildTableContent()
	w.buildGenerated()
	w.buildStreamTargets()
	return w
}

// buildPeople makes the master, two players, a pending member and a stranger.
func (w *world) buildPeople() {
	w.master, w.ana, w.caio = w.newPerson("Mestre"), w.newPerson("Ana"), w.newPerson("Caio")
	w.pending, w.stranger = w.newPerson("Bia"), w.newPerson("Eva")
	camp := must(w.master.campaigns.CreateCampaign(w.t.Context(), rq(&campaignsv1.CreateCampaignRequest{Name: "Mirathel", XpMode: campaignsv1.XpMode_XP_MODE_MILESTONES}))).GetCampaign()
	w.campaign = camp.GetId()
	w.join(false, w.ana, w.caio)
	w.join(true, w.pending)
	// A pending member may create the one character that waits for the master's approval.
	w.pendingHero = w.pc(w.pending, "Bia, a recém-chegada", "race:human")
}

// buildReview has the master send the pending character back with a reason: the master's and
// Bia's to read, nobody else's (RN-10).
func (w *world) buildReview() {
	w.reviewReason = w.secrets.marker("review-reason", w.pending)
	must(w.master.characters.RequestCharacterChanges(w.t.Context(), rq(&charactersv1.RequestCharacterChangesRequest{
		CampaignId: w.campaign, CharacterId: w.pendingHero.GetId(), Reason: w.reviewReason, IdempotencyKey: newKey(),
	})))
}

// buildCharacters makes the players' characters and the NPCs, with the secret
// numbers on the NPC's sheet and the master's notes on the characters.
func (w *world) buildCharacters() {
	ctx := w.t.Context()
	w.pens = w.pc(w.ana, "Pensantus", "race:gnome")
	w.toren = w.pc(w.caio, "Toren", "race:human")
	// A reserved character (MR-049): the master made it for a player to claim. No player reads
	// it, in any list, party view, combat order, map token, summary or image, until it is claimed.
	w.reserved = must(w.master.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: w.secrets.marker("reserved-name"),
		Sheet: w.fullSheet("class:wizard", "race:human", 1), ForPlayer: true,
		Story: &charactersv1.CharacterStory{Backstory: w.secrets.marker("reserved-backstory")},
	}))).GetCharacter()
	w.secrets.id("reserved", w.reserved.GetId())
	w.claimToken = must(w.master.characters.CreateClaimLink(ctx, rq(&charactersv1.CreateClaimLinkRequest{CampaignId: w.campaign, CharacterId: w.reserved.GetId()}))).GetToken()
	w.secrets.add(&canary{needle: w.claimToken, kind: "claim-token"})
	// The master's private notes about a character (Ana's and the NPC's).
	for _, id := range []string{w.pens.GetId(), w.toren.GetId()} {
		must(w.master.characters.UpdateMasterNotes(ctx, rq(&charactersv1.UpdateMasterNotesRequest{CampaignId: w.campaign, CharacterId: id, Notes: w.secrets.marker("master-notes")})))
	}

	w.secrets.number("npc-hit-points", bossHP)
	w.secrets.number("npc-armor-class", bossAC, "armor_class")
	w.secrets.number("npc-xp", bossXP)
	var name string
	w.boss, name = w.npc("boss", &charactersv1.BasicSheet{
		HitPointsMax: bossHP, ArmorClass: bossAC, SpeedFt: 30, XpValue: bossXP, ChallengeRating: "3",
		Attacks: []*charactersv1.BasicAttack{{Name: w.secrets.marker("boss-attack-name"), AttackBonus: 6, DamageDiceCount: 2, DamageDiceSides: 8, DamageBonus: 3, DamageType: charactersv1.DamageType_DAMAGE_TYPE_SLASHING}},
	})
	_ = name
	w.secrets.id("boss", w.boss.GetId())
	must(w.master.characters.UpdateMasterNotes(ctx, rq(&charactersv1.UpdateMasterNotesRequest{CampaignId: w.campaign, CharacterId: w.boss.GetId(), Notes: w.secrets.marker("master-notes")})))

	// An NPC in plain sight of Ana's character: its name is hers to read, its numbers are not.
	w.secrets.number("npc-hit-points", 4324)
	w.seenNPC, _ = w.npc("seen-npc", &charactersv1.BasicSheet{HitPointsMax: 4324, ArmorClass: bossAC, SpeedFt: 30, XpValue: bossXP})
	w.allow("seen-npc-name", w.ana)
	w.allow("seen-npc-description")
	w.secrets.id("seen-npc", w.seenNPC.GetId()) // during a combat the NPC tokens are left out of the map reads: the id is the master's

	w.hiddenNPC, _ = w.npc("hidden-npc", &charactersv1.BasicSheet{HitPointsMax: 4322, ArmorClass: 12, SpeedFt: 30})
	w.secrets.number("npc-hit-points", 4322)
	w.secrets.id("hidden-npc", w.hiddenNPC.GetId())

	// An NPC made from a bestiary creature: its creature key and numbers are the master's.
	w.bandit = must(w.master.characters.CreateNpcFromCreature(ctx, rq(&charactersv1.CreateNpcFromCreatureRequest{
		CampaignId: w.campaign, CreatureKey: "monster:bandit", Name: w.secrets.marker("bandit-name"), Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, IdempotencyKey: newKey(),
	}))).GetCharacter()
	w.secrets.id("bandit", w.bandit.GetId())
	w.secrets.add(&canary{needle: "monster:bandit", kind: "monster-key"})
}

// buildGallery uploads the pictures: each is named with a marker, which is the
// master's alone.
func (w *world) buildGallery() {
	w.imgMap = w.image("map-image", 240, 160)
	w.imgUnshown = w.image("unshown-image", 80, 60)
	// What the master shows is the players': the name goes with it.
	w.imgShown = w.image("shown-image", 90, 60, w.ana, w.caio)
	w.imgLeft = w.image("left-image", 100, 60, w.ana, w.caio)
	w.imgStage = w.image("stage-portrait", 60, 60) // its gallery name is the master's; players fetch the picture only
	w.imgHiddenStage = w.image("hidden-stage-portrait", 60, 60)
	w.imgPortrait = w.image("portrait-image", 60, 60)
	// The pictures the master attached to the scenes (MR-015): nobody was shown them.
	w.imgSceneA = w.image("scene-image-a", 70, 50)
	w.imgSceneB = w.image("scene-image-b", 70, 50)
	for _, id := range []string{w.imgMap, w.imgUnshown, w.imgPortrait, w.imgHiddenStage, w.imgSceneA, w.imgSceneB} {
		w.secrets.id("gallery-image", id)
	}
}

// buildFogMap makes the map of the session: a cave with the fog on, in which Ana's
// character sees the west and Caio's the south room, and the guard room is seen
// by nobody. It is the map players read: the revealed things on it that nobody's
// character sees must not reach them either.
func (w *world) buildFogMap() {
	ctx := w.t.Context()
	m := w.master
	w.fogMap = must(m.maps.CreateMap(ctx, rq(&mapsv1.CreateMapRequest{CampaignId: w.campaign, Name: w.secrets.public("fog-map-name"), ImageId: w.imgMap}))).GetMap().GetId()
	must(m.maps.SetMapRevealed(ctx, rq(&mapsv1.SetMapRevealedRequest{CampaignId: w.campaign, MapId: w.fogMap, Revealed: true})))
	must(m.maps.SetMapGrid(ctx, rq(&mapsv1.SetMapGridRequest{CampaignId: w.campaign, MapId: w.fogMap, Columns: caveColumns})))

	var walls, rubble, crates [][2]int32
	for row, line := range caveWalls {
		for col, ch := range line {
			switch ch {
			case '#':
				walls = append(walls, [2]int32{int32(col), int32(row)}) //nolint:gosec // G115: a cave of 24 x 16
			case ':':
				rubble = append(rubble, [2]int32{int32(col), int32(row)}) //nolint:gosec // G115: a cave of 24 x 16
			case 'h':
				crates = append(crates, [2]int32{int32(col), int32(row)}) //nolint:gosec // G115: a cave of 24 x 16
			}
		}
	}
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, walls)
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_DIFFICULT_TERRAIN, 1, rubble)
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_COVER, 1, crates)
	// The master's painted light is never a player's.
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_LIGHT, 3, [][2]int32{{17, 3}, {18, 3}, {17, 4}, {18, 4}})
	must(m.maps.SetMapFog(ctx, rq(&mapsv1.SetMapFogRequest{CampaignId: w.campaign, MapId: w.fogMap, FogEnabled: new(true), BaseLight: mapsv1.LightLevel_LIGHT_LEVEL_DIM.Enum()})))

	// What Ana's character sees (the west), the master made public.
	w.pts["entrance"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_SCENE, w.secrets.marker("entrance-name", w.ana), w.secrets.marker("entrance-description", w.ana), 2, 7, nil)
	w.reveal(w.pts["entrance"])
	w.pts["west-treasure"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TREASURE, w.secrets.marker("treasure-revealed-name", w.ana), w.secrets.marker("treasure-revealed-description"), 2, 9, func(r *mapsv1.CreateMapPointRequest) {
		r.TreasureValuePo = new(w.value(treasurePO))
	})
	w.reveal(w.pts["west-treasure"])

	// What only Caio's character sees (the south room): the same, for him.
	w.pts["south-treasure"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TREASURE, w.secrets.marker("south-treasure-name", w.caio), w.secrets.marker("south-treasure-description"), 10, 12, func(r *mapsv1.CreateMapPointRequest) {
		r.TreasureValuePo = new(w.value(treasurePO))
	})
	w.reveal(w.pts["south-treasure"])

	// Revealed, but in the guard room, which no character sees: the fog keeps them.
	w.pts["guardhouse"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_SCENE, w.secrets.marker("fog-point-name"), w.secrets.marker("fog-point-description"), 19, 3, nil)
	w.reveal(w.pts["guardhouse"])
	w.pts["fog-treasure"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TREASURE, w.secrets.marker("fog-treasure-name"), w.secrets.marker("fog-treasure-description"), 20, 4, func(r *mapsv1.CreateMapPointRequest) {
		r.TreasureValuePo = new(w.value(treasurePO))
	})
	w.reveal(w.pts["fog-treasure"])

	// Characters' tokens: Ana's gnome sees the west (and along the corridor), Caio's
	// human the south room; a goblin in plain sight, the boss in the guard room (revealed
	// by the master, seen by nobody) and a goblin the master hid.
	w.place(w.fogMap, w.pens.GetId(), 5, 8)
	w.place(w.fogMap, w.toren.GetId(), 10, 13)
	w.place(w.fogMap, w.boss.GetId(), 21, 3)
	w.showToken(w.fogMap, w.boss.GetId())
	w.place(w.fogMap, w.hiddenNPC.GetId(), 20, 8)
	w.place(w.fogMap, w.bandit.GetId(), 22, 2)
	w.place(w.fogMap, w.seenNPC.GetId(), 6, 7) // a goblin in Ana's sight (not Caio's), left visible
	w.showToken(w.fogMap, w.seenNPC.GetId())
}

func (w *world) showToken(mapID, characterID string) {
	must(w.master.maps.SetMapTokenHidden(w.t.Context(), rq(&mapsv1.SetMapTokenHiddenRequest{CampaignId: w.campaign, MapId: mapID, CharacterId: characterID, Hidden: false})))
}

// value registers a secret number and returns it as int32 for a request.
func (w *world) value(n int64) int32 {
	w.secrets.number("treasure-value-po", n)
	return int32(n) //nolint:gosec // G115: a small constant
}

// buildOtherMaps makes the maps a player never reads: a hidden map with points,
// and one that leads to it through a revealed submap point.
func (w *world) buildOtherMaps() {
	ctx := w.t.Context()
	m := w.master
	img := w.image("hidden-map-image", 120, 80)
	w.imgHiddenMap = img
	w.secrets.id("gallery-image", img)
	w.hiddenMap = must(m.maps.CreateMap(ctx, rq(&mapsv1.CreateMapRequest{CampaignId: w.campaign, Name: w.secrets.marker("hidden-map-name"), ImageId: img}))).GetMap().GetId()
	w.secrets.id("hidden-map", w.hiddenMap)
	w.pts["hidden-map-point"] = w.point(w.hiddenMap, mapsv1.MapPointKind_MAP_POINT_KIND_SCENE, w.secrets.marker("hidden-map-point-name"), w.secrets.marker("hidden-map-point-description"), 4, 4, nil)
	// A revealed submap point of the cave that leads to the hidden map.
	w.pts["submap"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_SUBMAP, w.secrets.marker("submap-name", w.ana), w.secrets.marker("submap-description", w.ana), 4, 7, func(r *mapsv1.CreateMapPointRequest) { r.TargetMapId = w.hiddenMap })
	w.reveal(w.pts["submap"])
}

func newKey() string { return uuid.New().String() }

var (
	_ = grid.Square{}
	_ = rulesv1.TrapTrigger_TRAP_TRIGGER_ENTER
)

// buildTraps makes the traps: one nobody knows, one only Ana's character knows, one
// the master revealed to everyone (a point of the fog map, so only who sees its squares
// gets it). Whatever a player knows of a trap, the DCs and the effect are the master's.
func (w *world) buildTraps() {
	ctx := w.t.Context()
	w.secrets.number("trap-notice-dc", trapNotice, "dc")
	w.secrets.number("trap-find-dc", trapFind, "dc")
	w.secrets.number("trap-save-dc", trapSave, "dc")
	spec := w.trapSpec
	trap := func(role, name, desc string, col, row int, readers ...*person) {
		w.pts[role] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, w.secrets.marker(name, readers...), w.secrets.marker(desc, readers...), col, row, func(r *mapsv1.CreateMapPointRequest) { r.Trap = spec() })
		w.secrets.id("trap", w.pts[role].GetId(), readers...)
	}
	trap("trap-hidden", "trap-hidden-name", "trap-hidden-description", 7, 8)
	trap("trap-known-ana", "trap-ana-name", "trap-ana-description", 4, 8, w.ana)
	must(w.master.maps.RevealTrap(ctx, rq(&mapsv1.RevealTrapRequest{CampaignId: w.campaign, MapId: w.fogMap, PointId: w.pts["trap-known-ana"].GetId(), CharacterIds: []string{w.pens.GetId()}})))
	// A trap the master never revealed, in the guard room, where nobody looks.
	trap("trap-guardroom", "trap-guardroom-name", "trap-guardroom-description", 18, 6)

	// A hidden treasure and a light, which a player never receives.
	w.pts["treasure-hidden"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TREASURE, w.secrets.marker("treasure-hidden-name"), w.secrets.marker("treasure-hidden-description"), 12, 13, func(r *mapsv1.CreateMapPointRequest) {
		r.TreasureValuePo = new(w.value(treasurePO))
	})
	w.secrets.id("treasure", w.pts["treasure-hidden"].GetId())
	w.pts["light"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_LIGHT, w.secrets.marker("light-name"), w.secrets.marker("light-description"), 19, 4, func(r *mapsv1.CreateMapPointRequest) {
		r.Light = &mapsv1.LightSpec{PresetKey: "light:torch"}
	})
	w.secrets.id("light", w.pts["light"].GetId())
}

// buildSession opens the session and puts things in front of the players: the
// current map, a shown image, a left image, an open scene with a stage, and the
// scenes the master prepared and never opened.
func (w *world) buildSession() {
	ctx := w.t.Context()
	m := w.master
	w.session = must(m.play.StartGameSession(ctx, rq(&playv1.StartGameSessionRequest{CampaignId: w.campaign}))).GetGameSession().GetId()
	must(m.play.SetCurrentMap(ctx, rq(&playv1.SetCurrentMapRequest{CampaignId: w.campaign, MapId: w.fogMap})))

	// Left with the players, then another shown.
	must(m.play.SetShownImage(ctx, rq(&playv1.SetShownImageRequest{CampaignId: w.campaign, ImageId: w.imgLeft, Keep: true})))
	must(m.play.SetShownImage(ctx, rq(&playv1.SetShownImageRequest{CampaignId: w.campaign, ImageId: w.imgShown})))

	// The scene the master opens: it is a hidden point, and what the master opened is
	// what the players read (name, description, the checks), but not the hooks, the
	// DCs nor the clues that were not revealed to them.
	w.secrets.number("scene-dc", sceneDC, "dc")
	s1 := w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_SCENE, w.secrets.public("scene-open-name"), w.secrets.public("scene-open-description"), 1, 8, func(r *mapsv1.CreateMapPointRequest) {
		r.Hooks = w.secrets.marker("scene-open-hooks")
	})
	w.pts["scene-open"] = s1
	w.secrets.id("scene-open-point", s1.GetId(), w.ana, w.caio) // the open scene names its point
	w.addAction(s1, "skill:perception", w.secrets.public("scene-open-action"), sceneDC, 5)
	clueAna := w.addClue(s1, w.secrets.marker("clue-ana", w.ana))
	w.clueUnrevealed = w.addClue(s1, w.secrets.marker("clue-unrevealed"))
	must(m.maps.RevealSceneClue(ctx, rq(&mapsv1.RevealSceneClueRequest{CampaignId: w.campaign, ClueId: clueAna, CharacterIds: []string{w.pens.GetId()}})))
	must(m.play.OpenScene(ctx, rq(&playv1.OpenSceneRequest{CampaignId: w.campaign, PointId: s1.GetId()})))
	// The stage: a merchant in, an NPC with a portrait out.
	w.merchant, _ = w.npc("merchant", &charactersv1.BasicSheet{HitPointsMax: 9, ArmorClass: 11, SpeedFt: 30, PortraitImageId: w.imgStage})
	// A stage NPC is public; its marker name was registered as secret by npc(), so allow it.
	w.allow("merchant-name", w.ana, w.caio)
	w.allow("merchant-description")
	w.offstage, _ = w.npc("offstage", &charactersv1.BasicSheet{HitPointsMax: 9, ArmorClass: 11, SpeedFt: 30, PortraitImageId: w.imgPortrait})
	w.secrets.id("offstage-npc", w.offstage.GetId())
	must(m.play.PutOnStage(ctx, rq(&playv1.PutOnStageRequest{CampaignId: w.campaign, CharacterId: w.merchant.GetId()})))
	// The master also put an NPC on the stage hidden from the players, and hid one action of the open scene: the
	// players read neither (MR-031, MR-015, RN-10). Their names, ids, portrait and DC are the master's alone.
	w.hiddenStageNPC, _ = w.npc("hidden-stage", &charactersv1.BasicSheet{HitPointsMax: 9, ArmorClass: 11, SpeedFt: 30, PortraitImageId: w.imgHiddenStage})
	w.secrets.id("hidden-stage-npc", w.hiddenStageNPC.GetId())
	must(m.play.PutOnStage(ctx, rq(&playv1.PutOnStageRequest{CampaignId: w.campaign, CharacterId: w.hiddenStageNPC.GetId(), Hidden: true})))
	w.secrets.number("scene-hidden-dc", hiddenActDC, "dc")
	w.hiddenAction = w.addHiddenAction(s1, "skill:stealth", w.secrets.marker("scene-hidden-action"), hiddenActDC, 3)
	w.secrets.id("scene-hidden-action", w.hiddenAction)

	w.buildHealing()

	// A scene prepared and never opened: everything on it is the master's.
	s2 := w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_SCENE, w.secrets.marker("scene-closed-name"), w.secrets.marker("scene-closed-description"), 6, 8, func(r *mapsv1.CreateMapPointRequest) {
		r.Hooks = w.secrets.marker("scene-closed-hooks")
	})
	w.pts["scene-closed"] = s2
	w.secrets.id("scene-closed-point", s2.GetId())
	w.addAction(s2, "skill:insight", w.secrets.marker("scene-closed-action"), sceneDC, 1)
	w.addClue(s2, w.secrets.marker("clue-closed"))
	// Both scenes hold pictures, the open one and the one never opened: the list is the master's.
	w.setSceneImages(s1, w.imgSceneA, w.imgSceneB)
	w.setSceneImages(s2, w.imgSceneB, w.imgSceneA)
}

func (w *world) setSceneImages(p *mapsv1.MapPoint, ids ...string) {
	must(w.master.maps.SetSceneImages(w.t.Context(), rq(&mapsv1.SetSceneImagesRequest{CampaignId: w.campaign, MapId: p.GetMapId(), PointId: p.GetId(), ImageIds: ids})))
}

func (w *world) addAction(p *mapsv1.MapPoint, key, name string, dc, attempts int32) {
	must(w.master.maps.AddSceneAction(w.t.Context(), rq(&mapsv1.AddSceneActionRequest{CampaignId: w.campaign, MapId: p.GetMapId(), PointId: p.GetId(), Key: key, Name: name, Dc: dc, MaxAttempts: new(attempts)})))
}

// addHiddenAction adds an action to a scene point that the players do not see, and returns its id.
func (w *world) addHiddenAction(p *mapsv1.MapPoint, key, name string, dc, attempts int32) string {
	res := must(w.master.maps.AddSceneAction(w.t.Context(), rq(&mapsv1.AddSceneActionRequest{
		CampaignId: w.campaign, MapId: p.GetMapId(), PointId: p.GetId(), Key: key, Name: name, Dc: dc, MaxAttempts: new(attempts), Hidden: true,
	})))
	return res.GetAction().GetId()
}

func (w *world) addClue(p *mapsv1.MapPoint, text string) string {
	c := must(w.master.maps.AddSceneClue(w.t.Context(), rq(&mapsv1.AddSceneClueRequest{CampaignId: w.campaign, MapId: p.GetMapId(), PointId: p.GetId(), Text: text})))
	id := c.GetClue().GetId()
	w.secrets.id("clue", id)
	return id
}

// allow makes a canary the readers' to read: used when the master shows what an
// helper registered as secret.
func (w *world) allow(kind string, readers ...*person) {
	for _, c := range w.secrets.list {
		if c.kind == kind {
			c.readers = names(readers)
		}
	}
}

// buildCombat starts a combat on the fog map: the boss (revealed, in the guard room,
// seen by nobody), an NPC and a bestiary NPC the master left hidden, monsters added
// by creature key, and the master's battle point. Ana's character falls to 0 hit
// points and rolls a death save, which the table keeps to its owner and the master.
func (w *world) buildCombat() {
	ctx := w.t.Context()
	m := w.master
	// The table keeps the death saves to the owner and the master (RN-24).
	rules := must(m.campaigns.GetTableRules(ctx, rq(&campaignsv1.GetTableRulesRequest{CampaignId: w.campaign}))).GetRules()
	rules.DeathSaves = campaignsv1.DeathSaveVisibility_DEATH_SAVE_VISIBILITY_OWNER_AND_MASTER
	must(m.campaigns.SetTableRules(ctx, rq(&campaignsv1.SetTableRulesRequest{CampaignId: w.campaign, Rules: rules})))

	// The battle point the combat starts from, with its stored encounter.
	w.pts["battle"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_BATTLE, w.secrets.marker("battle-name"), w.secrets.marker("battle-description"), 21, 8, nil)
	w.secrets.id("battle-point", w.pts["battle"].GetId())
	must(m.encounters.SaveBattleEncounter(ctx, rq(&playv1.SaveBattleEncounterRequest{
		CampaignId: w.campaign, MapPointId: w.pts["battle"].GetId(),
		Encounter: &playv1.BattleEncounter{Monsters: []*playv1.MonsterGroup{{CreatureKey: "monster:ogre", Count: 1, Name: w.secrets.marker("battle-mon")}}},
	})))

	revealed := false
	e := must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: w.secrets.public("encounter-name"), MapPointId: w.pts["battle"].GetId(),
		Participants: []*playv1.Participant{
			{CharacterId: w.boss.GetId(), Hidden: &revealed},
			{CharacterId: w.seenNPC.GetId(), Hidden: &revealed},
			{CharacterId: w.hiddenNPC.GetId()},
			{CharacterId: w.bandit.GetId()},
		},
		// The request's one switch says shown, for the dragon: the goblins are hidden by their own.
		MonstersHidden: &revealed,
		Monsters: []*playv1.MonsterGroup{
			{CreatureKey: "monster:goblin", Count: 2, Name: w.secrets.marker("mon-group"), Hidden: new(true)},
			{CreatureKey: dragonKey, Count: 1, Name: w.secrets.marker("dragon-name")},
		},
	}))).GetEncounter()
	w.secrets.add(&canary{needle: "monster:goblin", kind: "monster-key"})
	w.secrets.add(&canary{needle: dragonKey, kind: "monster-key"})
	w.allow("dragon-name", w.ana) // the dragon stands in Ana's sight, as the goblin does
	// The dragon is in plain sight of Ana: she reads it, and its legendary state is still the master's.

	for _, c := range e.GetCombatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER && !c.GetMine() {
			must(m.combat.SubmitInitiative(ctx, rq(&playv1.SubmitInitiativeRequest{
				CampaignId: w.campaign, EncounterId: e.GetId(), CombatantId: c.GetId(), IdempotencyKey: newKey(),
				Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: 12},
			})))
		}
	}
	e = w.pinNPCInitiatives(e.GetId())
	e = must(m.combat.BeginCombat(ctx, rq(&playv1.BeginCombatRequest{CampaignId: w.campaign, EncounterId: e.GetId(), IdempotencyKey: newKey()}))).GetEncounter()
	w.encounter = e
	w.t.Logf("initiative order at the start of the combat: %s", initiativeOrder(e))
	for _, c := range e.GetCombatants() {
		w.secrets.id("combatant", c.GetId(), w.combatantReaders(c)...)
	}

	// A hidden NPC grapples Toren with an attack of its own, the escape DC the master says (ESCAPE_DC): the
	// DC is the master's, and a player reads neither the DC nor the id of the creature that holds them.
	w.secrets.number("escape-dc", escapeDC, "dc")
	hiddenNPC := w.combatantOf(e, w.hiddenNPC.GetId())
	for range 60 {
		cur := must(m.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
		if cur.GetCurrentCombatantId() == hiddenNPC.GetId() {
			break
		}
		must(m.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{CampaignId: w.campaign, EncounterId: e.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
	}
	must(m.contests.StartContest(ctx, rq(&playv1.StartContestRequest{
		CampaignId: w.campaign, EncounterId: e.GetId(), IdempotencyKey: newKey(), InitiatorId: hiddenNPC.GetId(), TargetId: w.combatantOf(e, w.toren.GetId()).GetId(),
		Purpose: playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, Kind: playv1.ContestKind_CONTEST_KIND_ESCAPE_DC, EscapeDc: escapeDC,
	})))
	// A group check of Stealth is open, with the master's DC; Caio has rolled his character's d20.
	w.secrets.number("group-check-dc", groupCheckDC, "dc")
	asked := must(m.contests.RequestGroupCheck(ctx, rq(&playv1.RequestGroupCheckRequest{CampaignId: w.campaign, IdempotencyKey: newKey(), SkillKey: "skill:stealth", Dc: groupCheckDC}))).GetGroupCheck()
	must(w.caio.contests.RollGroupCheck(ctx, rq(&playv1.RollGroupCheckRequest{CampaignId: w.campaign, IdempotencyKey: newKey(), GroupCheckId: asked.GetId(), Roll: appRoll()})))

	// Pensantus falls, and Ana rolls a death save on her turn: a failure.
	pens := w.combatantOf(e, w.pens.GetId())
	must(m.play.AdjustCharacterVitals(ctx, rq(&playv1.AdjustCharacterVitalsRequest{
		CampaignId: w.campaign, CharacterId: w.pens.GetId(), IdempotencyKey: newKey(), ExpectedRevision: m.revisionOf(w, w.pens.GetId()), HitPointsCurrent: proto.Int32(0),
	})))
	for range 60 {
		cur := must(m.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
		if w.combatantOf(cur, w.pens.GetId()).GetDeathSaveDue() { // her turn has come, and she is down: the save is due
			break
		}
		must(m.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{CampaignId: w.campaign, EncounterId: e.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
	}
	must(w.ana.combat.RollDeathSave(ctx, rq(&playv1.RollDeathSaveRequest{
		CampaignId: w.campaign, EncounterId: e.GetId(), CombatantId: pens.GetId(), IdempotencyKey: newKey(),
		Roll: &playv1.RollDeathSaveRequest_D20Face{D20Face: 5},
	})))
	w.encounter = must(m.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
}

// appRoll is a check rolled by the server.
func appRoll() *playv1.CheckRollInput {
	return &playv1.CheckRollInput{Roll: &playv1.CheckRollInput_RollInApp{RollInApp: true}}
}

// combatantOf finds the combatant of a character in the master's copy of a combat.
func (w *world) combatantOf(e *playv1.Encounter, characterID string) *playv1.Combatant {
	for _, c := range e.GetCombatants() {
		if c.GetCharacterId() == characterID {
			return c
		}
	}
	panic("no combatant for the character " + characterID)
}

// combatantReaders are the people who may read the id of a player's combatant: the party's.
func (w *world) combatantReaders(c *playv1.Combatant) []*person {
	if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
		return []*person{w.ana, w.caio}
	}
	if c.GetBestiaryCreatureKey() == dragonKey { // in Ana's sight
		return []*person{w.ana}
	}
	if c.GetCharacterId() == w.seenNPC.GetId() { // the goblin in Ana's sight
		return []*person{w.ana}
	}
	return nil
}

// buildPuzzles makes the puzzles: a lock the players are solving (its solution, its
// unreleased hints, the DC of a hint and what it does when solved are the master's),
// a riddle and a sequence never shown, an archived cipher, and a lock whose clue is
// split: each player reads their own part and never another's.
func (w *world) buildPuzzles() {
	ctx := w.t.Context()
	m := w.master
	w.secrets.number("hint-dc", hintDC, "dc")
	create := func(role string, req *playv1.CreatePuzzleRequest) *playv1.Puzzle {
		req.CampaignId = w.campaign
		pz := must(m.puzzles.CreatePuzzle(ctx, rq(req))).GetPuzzle()
		w.puzzles[role] = pz
		// the id of a puzzle on screen is the table's; any other is the master's
		if role == "shown" || role == "riddle-shown" || role == "split" {
			w.secrets.id("puzzle", pz.GetId(), w.ana, w.caio)
		} else {
			w.secrets.id("puzzle", pz.GetId())
		}
		return pz
	}
	lock := func(wheels int32) *playv1.PuzzleConfig {
		return &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Lock{Lock: &playv1.LockConfig{Wheels: wheels, Alphabet: playv1.PuzzleAlphabet_PUZZLE_ALPHABET_DIGITS}}}
	}
	lockSolution := &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Lock{Lock: &playv1.LockSolution{Wheels: []int32{7, 3, 5, 1}}}}
	lockStart := &playv1.PuzzleState{Kind: &playv1.PuzzleState_Lock{Lock: &playv1.LockState{Wheels: []int32{0, 0, 0, 0}}}}

	// The lock on screen. What the master told it to do is the master's: where it
	// leads (a point of the hidden map), the trap a wrong move fires, the DC of the hint.
	shown := create("shown", &playv1.CreatePuzzleRequest{
		Name: w.secrets.marker("puzzle-shown-name", w.ana, w.caio), Config: lock(4), Solution: lockSolution, Start: lockStart,
		Clue:  w.secrets.marker("puzzle-shown-clue", w.ana, w.caio),
		Hints: []string{w.secrets.marker("puzzle-hint"), w.secrets.marker("puzzle-hint"), w.secrets.marker("puzzle-hint")},
		OnSolve: &playv1.PuzzleOnSolve{
			Action: playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_POINT, Message: w.secrets.marker("puzzle-solved-message"), // read by the players once they solve it: they never do here
			Target: &playv1.PuzzleOnSolve_Point{Point: &playv1.PuzzlePointTarget{MapId: w.hiddenMap, PointId: w.pts["hidden-map-point"].GetId()}},
		},
		OnWrong: &playv1.PuzzleOnWrong{MaxMoves: 60},
	})
	must(m.puzzles.ShowPuzzle(ctx, rq(&playv1.ShowPuzzleRequest{CampaignId: w.campaign, PuzzleId: shown.GetId()})))
	must(m.puzzles.ReleaseNextPuzzleHint(ctx, rq(&playv1.ReleaseNextPuzzleHintRequest{CampaignId: w.campaign, PuzzleId: shown.GetId()})))
	// the first hint is now released: a player reads it
	w.secrets.release("puzzle-hint-1", w.ana, w.caio)

	// The riddle on screen: a hint won by a skill check (its DC is the master's), and a wrong
	// answer fires a hidden trap (which trap is the master's).
	riddle := create("riddle-shown", &playv1.CreatePuzzleRequest{
		Name:      w.secrets.marker("puzzle-rshown-name", w.ana, w.caio),
		Config:    &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Riddle{Riddle: &playv1.RiddleConfig{Text: w.secrets.marker("puzzle-rshown-text", w.ana, w.caio)}}},
		Solution:  &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Riddle{Riddle: &playv1.RiddleSolution{Answers: []string{w.secrets.marker("puzzle-rshown-answer")}}}},
		Clue:      w.secrets.marker("puzzle-rshown-clue", w.ana, w.caio),
		Hints:     []string{w.secrets.marker("puzzle-rhint")},
		HintCheck: &playv1.PuzzleHintCheck{SkillKey: "skill:investigation", Dc: hintDC},
		OnWrong:   &playv1.PuzzleOnWrong{Trap: &playv1.PuzzleTrapTarget{MapId: w.fogMap, PointId: w.pts["trap-hidden"].GetId()}, AttemptsPerPlayer: 3},
	})
	must(m.puzzles.ShowPuzzle(ctx, rq(&playv1.ShowPuzzleRequest{CampaignId: w.campaign, PuzzleId: riddle.GetId()})))

	// A riddle and a sequence the master prepared and never showed.
	create("riddle-hidden", &playv1.CreatePuzzleRequest{
		Name:     w.secrets.marker("puzzle-riddle-name"),
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Riddle{Riddle: &playv1.RiddleConfig{Text: w.secrets.marker("puzzle-riddle-text")}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Riddle{Riddle: &playv1.RiddleSolution{Answers: []string{w.secrets.marker("puzzle-riddle-answer")}}}},
		Clue:     w.secrets.marker("puzzle-riddle-clue"),
	})
	create("sequence", &playv1.CreatePuzzleRequest{
		Name:     w.secrets.marker("puzzle-sequence-name"),
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Sequence{Sequence: &playv1.SequenceConfig{Bells: 4}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Sequence{Sequence: &playv1.SequenceSolution{Steps: []int32{2, 0, 3, 1}}}},
		Clue:     w.secrets.marker("puzzle-sequence-clue"),
	})

	// A cipher, archived: the master put it away, so it is no one's.
	cipher := create("cipher", &playv1.CreatePuzzleRequest{
		Name:     w.secrets.marker("puzzle-cipher-name"),
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Cipher{Cipher: &playv1.CipherConfig{}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Cipher{Cipher: &playv1.CipherSolution{Message: "LEAKCANARY segredo da cifra", Method: &playv1.CipherSolution_Shift{Shift: 3}}}},
		Clue:     w.secrets.marker("puzzle-cipher-clue"),
	})
	w.secrets.add(&canary{needle: "LEAKCANARY segredo da cifra", kind: "puzzle-cipher-plain"})
	must(m.puzzles.ArchivePuzzle(ctx, rq(&playv1.ArchivePuzzleRequest{CampaignId: w.campaign, PuzzleId: cipher.GetId()})))

	// The split clue: Ana reads her part and Caio his, never each other's.
	split := create("split", &playv1.CreatePuzzleRequest{
		Name: w.secrets.marker("puzzle-split-name", w.ana, w.caio), Config: lock(3), Start: &playv1.PuzzleState{Kind: &playv1.PuzzleState_Lock{Lock: &playv1.LockState{Wheels: []int32{0, 0, 0}}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Lock{Lock: &playv1.LockSolution{Wheels: []int32{4, 8, 2}}}},
		Clue:     w.secrets.marker("puzzle-split-clue", w.ana, w.caio),
		Parts: []*playv1.PuzzlePart{
			{CharacterId: w.pens.GetId(), Text: w.secrets.marker("puzzle-part-ana", w.ana)},
			{CharacterId: w.toren.GetId(), Text: w.secrets.marker("puzzle-part-caio", w.caio)},
		},
	})
	must(m.puzzles.ShowPuzzle(ctx, rq(&playv1.ShowPuzzleRequest{CampaignId: w.campaign, PuzzleId: split.GetId()})))
}

// buildNotesAndProgress makes what is written for or about one player: each one's
// private notes, a creature one was given, the master's document, the milestones and the XP.
func (w *world) buildNotesAndProgress() {
	ctx := w.t.Context()
	m := w.master
	for _, p := range []*person{w.ana, w.caio} {
		n := must(p.notes.CreateNote(ctx, rq(&notesv1.CreateNoteRequest{CampaignId: w.campaign, Text: w.secrets.marker("note-"+p.name, p), ScenePointId: w.pts["scene-open"].GetId()}))).GetNote()
		w.notes[p.name] = n.GetId()
		w.secrets.id("note", n.GetId(), p)
	}
	// A creature the master gave Ana's character: its numbers are hers and the master's.
	cr := must(m.characters.GiveCreature(ctx, rq(&charactersv1.GiveCreatureRequest{CampaignId: w.campaign, CharacterId: w.pens.GetId(), MonsterKey: "monster:wolf", Name: w.secrets.marker("creature-ana", w.ana)}))).GetCreature()
	w.secrets.id("creature", cr.GetId(), w.ana)
	w.creature = cr.GetId()

	must(m.document.UpdateCampaignDocument(ctx, rq(&campaignsv1.UpdateCampaignDocumentRequest{CampaignId: w.campaign, Body: "# Segredos\n\n" + w.secrets.marker("campaign-document") + "\n"})))

	// Milestones: the master plans four; one is reached, and its text is the table's.
	planned := must(m.xp.AddMilestone(ctx, rq(&progressionv1.AddMilestoneRequest{CampaignId: w.campaign, Text: w.secrets.marker("milestone-unreached")})))
	_ = planned
	reached := must(m.xp.AddMilestone(ctx, rq(&progressionv1.AddMilestoneRequest{CampaignId: w.campaign, Text: w.secrets.marker("milestone-reached", w.ana, w.caio)}))).GetMilestone()
	must(m.xp.MarkMilestoneReached(ctx, rq(&progressionv1.MarkMilestoneReachedRequest{CampaignId: w.campaign, MilestoneId: reached.GetId(), CharacterIds: []string{w.pens.GetId(), w.toren.GetId()}, IdempotencyKey: newKey()})))
	w.secrets.id("milestone", reached.GetId(), w.ana, w.caio)
	w.secrets.id("milestone", planned.GetMilestone().GetId())
	w.milestoneUnreached = planned.GetMilestone().GetId()
}

// buildTableContent writes the table's own content and switches options off. What is
// archived or off is no one's but the master's (RN-23): a player is never offered it, and
// never reads its name nor its key.
func (w *world) buildTableContent() {
	ctx := w.t.Context()
	m := w.master
	create := func(kind string, body proto.Message, readers ...*person) *rulesv1.TableEntry {
		var req *rulesv1.CreateTableEntryRequest
		switch b := body.(type) {
		case *rulesv1.TableRace:
			b.NamePt = w.secrets.marker(kind, readers...)
			req = &rulesv1.CreateTableEntryRequest{CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableRace{TableRace: b}}
		case *rulesv1.TableSpell:
			b.NamePt = w.secrets.marker(kind, readers...)
			req = &rulesv1.CreateTableEntryRequest{CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableSpell{TableSpell: b}}
		case *rulesv1.TableBackground:
			b.NamePt = w.secrets.marker(kind, readers...)
			req = &rulesv1.CreateTableEntryRequest{CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableBackground{TableBackground: b}}
		case *rulesv1.TableFeat:
			b.NamePt = w.secrets.marker(kind, readers...)
			req = &rulesv1.CreateTableEntryRequest{CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableFeat{TableFeat: b}}
		case *rulesv1.TableCreature:
			b.NamePt = w.secrets.marker(kind, readers...)
			req = &rulesv1.CreateTableEntryRequest{CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableCreature{TableCreature: b}}
		case *rulesv1.TableSubclass:
			b.NamePt = w.secrets.marker(kind, readers...)
			req = &rulesv1.CreateTableEntryRequest{CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableSubclass{TableSubclass: b}}
		case *rulesv1.TableOption:
			b.NamePt = w.secrets.marker(kind, readers...)
			req = &rulesv1.CreateTableEntryRequest{CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableOption{TableOption: b}}
		}
		e := must(m.table.CreateTableEntry(ctx, rq(req))).GetEntry()
		w.secrets.id(kind+"-key", e.GetKey(), readers...)
		return e
	}
	race := func() *rulesv1.TableRace {
		return &rulesv1.TableRace{Size: "Medium", SpeedFt: 25, AbilityBonuses: &rulesv1.AbilityScores{Constitution: 1}, ChoiceBonuses: []int32{2, 1}, DarkvisionFt: 60, Languages: []string{"language:common"}, LanguageChoices: 1}
	}
	spell := func(readers ...*person) *rulesv1.TableSpell {
		return &rulesv1.TableSpell{
			Level: 1, SchoolKey: "school:evocation",
			CastingTime: &rulesv1.TableSpellCastingTime{Unit: rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_ACTION, Amount: 1},
			Range:       &rulesv1.TableSpellRange{Kind: rulesv1.SpellRangeKind_SPELL_RANGE_KIND_RANGED, DistanceFt: 60},
			Duration:    &rulesv1.TableSpellDuration{Kind: rulesv1.SpellDurationKind_SPELL_DURATION_KIND_INSTANTANEOUS},
			Components:  &rulesv1.TableSpellComponents{Verbal: true, Somatic: true},
			ClassKeys:   []string{"class:wizard"}, DescPt: []string{w.secrets.marker("spell-text", readers...)},
			Target: &rulesv1.TableSpellTarget{Kind: rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_CREATURE},
			Attack: "ranged",
			Damage: []*rulesv1.TableSpellDamage{{DamageTypeKey: "damage-type:force", Dice: "3d6"}},
		}
	}
	feat := func(readers ...*person) *rulesv1.TableFeat {
		return &rulesv1.TableFeat{
			DescPt:  []string{w.secrets.marker("feat-text", readers...)},
			Effects: []*rulesv1.TableEffect{{Type: "note", TextPt: w.secrets.marker("feat-effect", readers...)}},
		}
	}
	// A table creature is a giant crab of the SRD with other numbers and one trait; the name of the trait and its
	// text are markers too.
	creature := func(hp, ac int32, readers ...*person) *rulesv1.TableCreature {
		return w.ownNumbers(&rulesv1.TableCreature{
			BaseKey: "monster:giant-crab", HitPoints: hp, ArmorClass: ac, DamageBonus: 2,
			Traits: []*rulesv1.TableCreatureTrait{{NamePt: w.secrets.marker("creature-trait-name", readers...), TextPt: w.secrets.marker("creature-trait-text", readers...)}},
		}, readers...)
	}
	// the table plays with feats, so the level-up offers them to the players who may read them
	rules := must(m.campaigns.GetTableRules(ctx, rq(&campaignsv1.GetTableRulesRequest{CampaignId: w.campaign}))).GetRules()
	rules.FeatsAllowed = true
	must(m.campaigns.SetTableRules(ctx, rq(&campaignsv1.SetTableRulesRequest{CampaignId: w.campaign, Rules: rules})))
	// one live entry, which the players read, so the reads are not vacuous
	create("race-live", race(), w.ana, w.caio, w.pending)
	create("feat-live", feat(w.ana, w.caio), w.ana, w.caio)
	create("spell-live", spell(w.ana, w.caio, w.pending), w.ana, w.caio, w.pending)
	archivedRace := create("race-archived", race())
	must(m.table.ArchiveTableEntry(ctx, rq(&rulesv1.ArchiveTableEntryRequest{CampaignId: w.campaign, Key: archivedRace.GetKey()})))
	archivedSpell := create("spell-archived", spell())
	must(m.table.ArchiveTableEntry(ctx, rq(&rulesv1.ArchiveTableEntryRequest{CampaignId: w.campaign, Key: archivedSpell.GetKey()})))
	archivedFeat := create("feat-archived", feat())
	must(m.table.ArchiveTableEntry(ctx, rq(&rulesv1.ArchiveTableEntryRequest{CampaignId: w.campaign, Key: archivedFeat.GetKey()})))
	offFeat := create("feat-off", feat())
	// An option offered by a feature of an archived subclass. It proves the option is hidden with its offering feature: no player reads
	// the option, the feature's key or the feature's name. It does not prove the blanking of `offered_by` in a copy a player reads
	// through a sheet that holds the option; that case needs a sheet holding the option without its subclass, which no world sheet can
	// have, so the characters package tests it through the listing (TestASheetHeldOptionNamesNoHiddenOfferingFeature).
	w.unofferedLabel = w.secrets.marker("subclass-feature-option-name")
	archivedSubclass := create("subclass-archived", &rulesv1.TableSubclass{
		ClassKey: "class:fighter",
		Levels: []*rulesv1.TableSubclassLevel{{Level: 3, Features: []*rulesv1.TableFeature{{
			NamePt: w.secrets.marker("subclass-feature-name"), Effects: []*rulesv1.TableEffect{{Type: "choice", Choice: "feature", Count: 1}},
			Options: []*rulesv1.TableFeature{{NamePt: w.unofferedLabel}},
		}}}},
	})
	offeredBy := archivedSubclass.GetTableSubclass().GetLevels()[0].GetFeatures()[0].GetKey()
	w.secrets.id("subclass-feature", offeredBy)
	w.unofferedKey = archivedSubclass.GetTableSubclass().GetLevels()[0].GetFeatures()[0].GetOptions()[0].GetKey()
	create("option-offered-by-archived", &rulesv1.TableOption{Set: "table_feature", OfferedBy: offeredBy, DescPt: []string{w.secrets.marker("option-text")}})
	must(m.table.ArchiveTableEntry(ctx, rq(&rulesv1.ArchiveTableEntryRequest{CampaignId: w.campaign, Key: archivedSubclass.GetKey()})))
	offRace := create("race-off", race())
	// Creatures. A table creature is the master's alone, whatever its state (RN-23), except to the
	// player whose character holds one: that player reads the creature (its name, key, stat block with the trait,
	// hit points and armor class). Ana's character holds the live one and the archived one, Caio's the one switched
	// off. Their hit points and armor class are numbers no other answer has.
	liveCreature := create("creature-live", creature(liveCreatureHP, liveCreatureAC, w.ana), w.ana)
	archivedCreature := create("creature-archived", creature(archivedCreatureHP, archivedCreatureAC, w.ana), w.ana)
	offCreature := create("creature-off", creature(offCreatureHP, offCreatureAC, w.caio), w.caio)
	// A creature whose numbers are formulas of its owner: the formulas give 4747 and 37 whoever the owner is, and
	// the numbers are worked out when it is given. They are Ana's and the master's, like the static ones.
	formulaCreature := create("creature-formula", w.ownNumbers(&rulesv1.TableCreature{
		BaseKey: "monster:giant-crab", HitPointsFormula: "1000 * 4 + 747", ArmorClassFormula: "20 + 17",
		Traits: []*rulesv1.TableCreatureTrait{{NamePt: w.secrets.marker("creature-formula-trait-name", w.ana), TextPt: w.secrets.marker("creature-formula-trait-text", w.ana)}},
	}, w.ana), w.ana)
	w.giveTableCreature(w.pens, formulaCreature.GetKey())
	w.secrets.number("formula-creature-hp", formulaCreatureHP)
	w.secrets.number("formula-creature-ac", formulaCreatureAC, "armor_class")
	w.secrets.allowNeedle(strconv.Itoa(formulaCreatureHP), w.ana)
	w.secrets.allowNeedle(strconv.Itoa(formulaCreatureAC), w.ana)
	w.giveTableCreature(w.pens, liveCreature.GetKey())
	w.giveTableCreature(w.pens, archivedCreature.GetKey())
	w.giveTableCreature(w.toren, offCreature.GetKey())
	must(m.table.ArchiveTableEntry(ctx, rq(&rulesv1.ArchiveTableEntryRequest{CampaignId: w.campaign, Key: archivedCreature.GetKey()})))
	w.secrets.number("live-creature-hp", liveCreatureHP)
	w.secrets.number("live-creature-ac", liveCreatureAC, "armor_class")
	w.secrets.allowNeedle(strconv.Itoa(liveCreatureHP), w.ana)
	w.secrets.allowNeedle(strconv.Itoa(liveCreatureAC), w.ana)
	w.secrets.number("archived-creature-hp", archivedCreatureHP)
	w.secrets.number("archived-creature-ac", archivedCreatureAC, "armor_class")
	w.secrets.allowNeedle(strconv.Itoa(archivedCreatureHP), w.ana)
	w.secrets.allowNeedle(strconv.Itoa(archivedCreatureAC), w.ana)
	w.secrets.number("off-creature-hp", offCreatureHP)
	w.secrets.number("off-creature-ac", offCreatureAC, "armor_class")
	w.secrets.allowNeedle(strconv.Itoa(offCreatureHP), w.caio)
	w.secrets.allowNeedle(strconv.Itoa(offCreatureAC), w.caio)
	// A spell the rules refuse after it was stored (a level above 9): it is left out of the content,
	// and only the master reads that in left_out. The players still list the stored entry, as the table's.
	leftOut := create("spell-left-out", spell(w.ana, w.caio), w.ana, w.caio)
	// A second one, which the master retired ("Remover"): it is left out too, and nobody reads its name but the master,
	// not as an entry and not in left_out, where it no longer is.
	retiredLeftOut := create("spell-left-out-retired", spell())
	must(m.table.ArchiveTableEntry(ctx, rq(&rulesv1.ArchiveTableEntryRequest{CampaignId: w.campaign, Key: retiredLeftOut.GetKey()})))
	w.leftOutKey, w.retiredLeftOutKey, w.retiredLeftOutName = leftOut.GetKey(), retiredLeftOut.GetKey(), retiredLeftOut.GetNamePt()
	for _, key := range []string{leftOut.GetKey(), retiredLeftOut.GetKey()} {
		if _, err := w.pool.Exec(ctx, `UPDATE campaign_content SET data = jsonb_set(data, '{level}', '12') WHERE campaign_id = $1 AND content_key = $2`, w.campaign, key); err != nil {
			w.t.Fatalf("refuse the stored spell: %v", err)
		}
	}
	if _, err := w.pool.Exec(ctx, `UPDATE campaign_content_state SET revision = revision + 1 WHERE campaign_id = $1`, w.campaign); err != nil {
		w.t.Fatalf("bump the content revision: %v", err)
	}
	// and an option of the SRD, switched off in "Opções para os jogadores"
	must(m.table.SetOptionSwitches(ctx, rq(&rulesv1.SetOptionSwitchesRequest{CampaignId: w.campaign, Switches: []*rulesv1.OptionSwitch{
		{Key: offRace.GetKey(), Off: true}, {Key: offFeat.GetKey(), Off: true}, {Key: offCreature.GetKey(), Off: true}, {Key: "race:tiefling", Off: true},
	}})))
	w.secrets.add(&canary{needle: "race:tiefling", kind: "srd-race-off-key"})
}

// ownNumbers gives the creature its own numbers, each that can be told apart as a marker: the text action's name and
// text, a Charisma, the five speeds and the Mending dice. Only the readers of the creature may read them. The size has
// none: it is an enum, whose values every creature shares.
func (w *world) ownNumbers(c *rulesv1.TableCreature, readers ...*person) *rulesv1.TableCreature {
	w.secrets.count["creature-own-numbers"]++
	n := w.secrets.count["creature-own-numbers"]
	offset := int32(0)
	for range n {
		offset++
	}
	// A score goes to 30 alone, so its marker is searched only in the fields that carry one.
	charisma := 30 - offset
	c.AbilityScores = &rulesv1.AbilityScores{Strength: 17, Charisma: charisma}
	w.secrets.add(&canary{needle: strconv.Itoa(int(charisma)), kind: "creature-charisma", numeric: true, value: int64(charisma), fields: []string{"charisma", "score"}, readers: names(readers)})
	speed := func(kind string, base int32) *int32 {
		ft := base + offset
		w.secrets.number("creature-"+kind, int64(ft), kind)
		w.secrets.allowNeedle(strconv.Itoa(int(ft)), readers...)
		return &ft
	}
	c.Speeds = &rulesv1.TableCreatureSpeeds{
		WalkFt: speed("speed_walk", 510), SwimFt: speed("speed_swim", 520), ClimbFt: speed("speed_climb", 530),
		BurrowFt: speed("speed_burrow", 540), FlyFt: speed("speed_fly", 570),
	}
	c.Size = rulesv1.CreatureSize_CREATURE_SIZE_LARGE
	c.TextActions = []*rulesv1.TableCreatureTextAction{{NamePt: w.secrets.marker("creature-action-name", readers...), TextPt: w.secrets.marker("creature-action-text", readers...)}}
	c.MendingDice = strconv.Itoa(10+n) + "d100"
	w.secrets.add(&canary{needle: c.MendingDice, kind: "creature-mending-dice", readers: names(readers)})
	return c
}

// The numbers of the fixture's live, archived and switched off table creatures (buildTableContent): the SRD giant crab has
// 13 hit points and armor class 15, so a player who reads one of these reads the creature of a table that is not theirs.
const (
	liveCreatureHP     = 4141
	liveCreatureAC     = 35
	archivedCreatureHP = 4242
	archivedCreatureAC = 36
	offCreatureHP      = 4343
	offCreatureAC      = 38
	// formulaCreatureHP and formulaCreatureAC are what the formulas of the fixture's formula creature give.
	formulaCreatureHP = 4747
	formulaCreatureAC = 37
)

// giveTableCreature has the master give a table creature to a character. Its owner's player reads the creature
// (its name, key, hit points and armor class) and the master does; no one else does.
func (w *world) giveTableCreature(owner *charactersv1.Character, key string) {
	w.t.Helper()
	must(w.master.characters.GiveCreature(w.t.Context(), rq(&charactersv1.GiveCreatureRequest{CampaignId: w.campaign, CharacterId: owner.GetId(), MonsterKey: key})))
}

// buildGenerated makes what the tools made and the master has not shown: an image the
// generator made, a hidden dungeon map and its rooms, a treasure placed on the map.
func (w *world) buildGenerated() {
	ctx := w.t.Context()
	m := w.master
	// A generated picture: it is in the gallery, and nobody has been shown it.
	gen := must(m.imagegen.GenerateSceneImage(ctx, rq(&mapsv1.GenerateSceneImageRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Prompt: w.secrets.marker("generated-prompt"), Name: w.secrets.marker("generated-name"),
		AspectRatio: mapsv1.ImageAspectRatio_IMAGE_ASPECT_RATIO_1_1,
	}))).GetGeneration()
	w.secrets.id("generation", gen.GetId())
	w.generation = gen.GetId()
	for range 50 { // the fake generator answers at once, but it works in the background
		g := must(m.imagegen.GetImageGeneration(ctx, rq(&mapsv1.GetImageGenerationRequest{CampaignId: w.campaign, GenerationId: gen.GetId(), WaitSeconds: 5})))
		if g.GetGeneration().GetState() == mapsv1.ImageGenerationState_IMAGE_GENERATION_STATE_DONE {
			w.secrets.id("generated-image", g.GetGeneration().GetImageId())
			w.imgGenerated = g.GetGeneration().GetImageId()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if w.imgGenerated == "" {
		panic("the generated image never came")
	}

	// A dungeon the master generated: a hidden map with a seed.
	w.secrets.number("dungeon-seed", dungeonSeed)
	seed := uint64(dungeonSeed)
	d := must(m.dungeons.CreateDungeonMap(ctx, rq(&mapsv1.CreateDungeonMapRequest{CampaignId: w.campaign, Name: w.secrets.marker("dungeon-name"), Seed: &seed}))).GetMap()
	w.dungeonMap = d.GetId()
	w.secrets.id("dungeon-map", w.dungeonMap)
	w.secrets.id("gallery-image", d.GetImage().GetId())
	w.imgDungeon = d.GetImage().GetId()

	// A treasure the generator rolled and the master placed on the cave: hidden.
	tseed := uint64(treasureSeed)
	w.secrets.number("treasure-seed", treasureSeed)
	rolled := must(m.treasure.GenerateTreasure(ctx, rq(&mapsv1.GenerateTreasureRequest{CampaignId: w.campaign, Mode: mapsv1.TreasureMode_TREASURE_MODE_HOARD, PartyLevel: proto.Int32(5), Seed: &tseed}))).GetTreasure()
	placed := must(m.treasure.PlaceTreasure(ctx, rq(&mapsv1.PlaceTreasureRequest{
		CampaignId: w.campaign, MapId: w.fogMap, Mode: mapsv1.TreasureMode_TREASURE_MODE_HOARD, PartyLevel: 5, Seed: &tseed, Column: 12, Row: 12,
		Name: new(w.secrets.marker("placed-treasure-name")), IdempotencyKey: newKey(), ContentVersion: rolled.GetContentVersion(),
	})))
	if p := placed.GetPoint(); p != nil {
		w.pts["placed-treasure"] = p
		w.secrets.id("treasure", p.GetId())
	}
}

// trapSpec is a trap with the secret DCs of the fixture: to notice, to find, and the save.
func (w *world) trapSpec() *mapsv1.TrapSpec {
	return &mapsv1.TrapSpec{
		NoticeDc: trapNotice, FindDc: trapFind, AreaSize: 1, Trigger: rulesv1.TrapTrigger_TRAP_TRIGGER_ENTER,
		Effect: &rulesv1.TrapEffect{Save: &rulesv1.TrapSaveEffect{
			Ability: rulesv1.Ability_ABILITY_DEXTERITY, Dc: trapSave, AppliesTo: rulesv1.TrapSaveApplies_TRAP_SAVE_APPLIES_CAUGHT,
			OnFail: &rulesv1.TrapOnFail{Damage: []*rulesv1.TrapDamage{{Dice: "2d6", DamageTypeKey: "damage-type:piercing"}}},
			OnPass: rulesv1.TrapPassOutcome_TRAP_PASS_OUTCOME_HALF,
		}},
	}
}

// buildStreamTargets makes the things the stream test changes (stream_test.go) while the players
// listen. They are made here so that the reads find them before and after the change.
func (w *world) buildStreamTargets() {
	ctx := w.t.Context()
	m := w.master
	// A trap in the south room, which the master will reveal to Caio's character alone.
	tx, ty := at(11, 13)
	w.pts["trap-caio"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, w.secrets.marker("trap-caio-name"), w.secrets.marker("trap-caio-description"), 11, 13, func(r *mapsv1.CreateMapPointRequest) {
		r.Trap = w.trapSpec()
	})
	_, _ = tx, ty
	w.secrets.id("trap", w.pts["trap-caio"].GetId())
	// A trap that Ana's character will notice by walking by (a notice DC of 1 is always passed).
	w.pts["trap-noticed"] = w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, w.secrets.marker("trap-noticed-name"), w.secrets.marker("trap-noticed-description"), 4, 10, func(r *mapsv1.CreateMapPointRequest) {
		r.Trap = &mapsv1.TrapSpec{NoticeDc: 1, FindDc: trapFind, AreaSize: 1, Trigger: rulesv1.TrapTrigger_TRAP_TRIGGER_ENTER, Effect: &rulesv1.TrapEffect{}}
	})
	w.secrets.id("trap", w.pts["trap-noticed"].GetId())
	// An NPC the master will put on the stage, and a bandit the combat will get.
	w.stage2, _ = w.npc("stage2", &charactersv1.BasicSheet{HitPointsMax: 9, ArmorClass: 11, SpeedFt: 30})
	w.secrets.id("stage-npc-2", w.stage2.GetId())
	// A second map the master will reveal and make current for a moment.
	img := w.image("map2-image", 60, 40)
	w.map2 = must(m.maps.CreateMap(ctx, rq(&mapsv1.CreateMapRequest{CampaignId: w.campaign, Name: w.secrets.marker("map2-name"), ImageId: img}))).GetMap().GetId()
	w.secrets.id("map2", w.map2)
	w.map2Image = img
	w.secrets.id("gallery-image", img)
	// A milestone the master will mark reached, and a creature the master will give Caio's character.
	ms := must(m.xp.AddMilestone(ctx, rq(&progressionv1.AddMilestoneRequest{CampaignId: w.campaign, Text: w.secrets.marker("milestone-stream")}))).GetMilestone()
	w.milestoneStream = ms.GetId()
	w.secrets.id("milestone", ms.GetId())
}

// pinNPCInitiatives replaces the d20 the app rolled for every NPC and creature with a fixed face, so the turn order the
// script assumes: a total that equals another combatant's makes them take one joint turn (groupRuns), in which an NPC
// that "reacts" to the other's move is acting. The dice are fixed, but the players' 12s are not the NPCs' to share.
// Each one takes the highest face that leaves its total different from everybody else's, in the order of the list.
func (w *world) pinNPCInitiatives(encounterID string) *playv1.Encounter {
	ctx := w.t.Context()
	e := must(w.master.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter() // the players' totals are in
	taken := map[int32]bool{}
	for _, c := range e.GetCombatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER && c.Initiative != nil {
			taken[c.GetInitiative()] = true
		}
	}
	for _, c := range e.GetCombatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
			continue
		}
		face := int32(20)
		for taken[face+c.GetInitiativeBonus()] {
			face--
		}
		if face < 1 {
			w.t.Fatalf("no d20 face leaves %s a total of its own: %s", c.GetLabel(), initiativeOrder(e))
		}
		taken[face+c.GetInitiativeBonus()] = true
		must(w.master.combat.SubmitInitiative(ctx, rq(&playv1.SubmitInitiativeRequest{
			CampaignId: w.campaign, EncounterId: encounterID, CombatantId: c.GetId(), IdempotencyKey: newKey(),
			Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: face},
		})))
	}
	pinned := must(w.master.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
	// The players tie by design (they all rolled 12); what must not tie is an NPC with anybody.
	byTotal := map[int32][]*playv1.Combatant{}
	for _, c := range pinned.GetCombatants() {
		byTotal[c.GetInitiative()] = append(byTotal[c.GetInitiative()], c)
	}
	for total, tied := range byTotal {
		if len(tied) > 1 && slices.ContainsFunc(tied, func(c *playv1.Combatant) bool { return c.GetKind() != playv1.CombatantKind_COMBATANT_KIND_PLAYER }) {
			w.t.Fatalf("%d combatants share the initiative total %d after the pin: %s", len(tied), total, initiativeOrder(pinned))
		}
	}
	return pinned
}

// initiativeOrder says the turn order of the combat as the master reads it: label, total, bonus and face of each combatant.
func initiativeOrder(e *playv1.Encounter) string {
	var out []string
	for _, c := range e.GetCombatants() {
		out = append(out, fmt.Sprintf("%s=%d(bonus %d, d20 %d)", c.GetLabel(), c.GetInitiative(), c.GetInitiativeBonus(), c.GetInitiativeFace()))
	}
	return strings.Join(out, ", ")
}

// dragonKey is the legendary creature of the combat: an SRD adult red dragon (3 legendary
// actions, Legendary Resistance 3/day).
const dragonKey = "monster:adult-red-dragon"

// placement is where a combatant is put.
type placement struct {
	id       string
	col, row int32
}

// placeForced moves the combatants to their squares, one after the other in the order given: each move is an event of the
// combat with a number of its own, so an order that changes from one world to the next (a range over a map) would change the
// numbers of the lines the moves make and the tests that compare two worlds by them.
func (w *world) placeForced(by *person, encounterID string, moves ...placement) {
	w.t.Helper()
	for _, mv := range moves {
		must(by.combat.MoveCombatant(w.t.Context(), rq(&playv1.MoveCombatantRequest{CampaignId: w.campaign, EncounterId: encounterID, CombatantId: mv.id, IdempotencyKey: newKey(), Col: mv.col, Row: mv.row, Forced: true})))
	}
}
