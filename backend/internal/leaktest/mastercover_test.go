package leaktest

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// TOTAL_COVER in rules_passed follows what its reader knows of the cover (RN-10): the master acts for Ana's character past a
// wall between it and Caio's Toren. In the dark Ana knows no wall, in bright light she does.

const totalCover = "MASTER_RULE_TOTAL_COVER"

// coverWorld is a session on a fog map with a wall on column 3, with Ana, Caio and a third player.
func coverWorld(t *testing.T, light mapsv1.LightLevel) (*world, *person) {
	t.Helper()
	w := &world{stack: newStack(t), secrets: newSecrets(), pts: map[string]*mapsv1.MapPoint{}, puzzles: map[string]*playv1.Puzzle{}, notes: map[string]string{}}
	ctx := t.Context()
	w.buildPeople()
	m := w.master
	other := w.newPerson("Duda")
	w.join(false, other)
	w.imgMap = w.image("cover-map-image", 240, 160)
	w.fogMap = must(m.maps.CreateMap(ctx, rq(&mapsv1.CreateMapRequest{CampaignId: w.campaign, Name: w.secrets.public("cover-map-name"), ImageId: w.imgMap}))).GetMap().GetId()
	must(m.maps.SetMapRevealed(ctx, rq(&mapsv1.SetMapRevealedRequest{CampaignId: w.campaign, MapId: w.fogMap, Revealed: true})))
	must(m.maps.SetMapGrid(ctx, rq(&mapsv1.SetMapGridRequest{CampaignId: w.campaign, MapId: w.fogMap, Columns: 24})))
	wall := make([][2]int32, 0, 16)
	for row := range int32(16) {
		wall = append(wall, [2]int32{3, row})
	}
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, wall)
	must(m.maps.SetMapFog(ctx, rq(&mapsv1.SetMapFogRequest{CampaignId: w.campaign, MapId: w.fogMap, FogEnabled: new(true), GroupVision: new(false), BaseLight: light.Enum()})))
	w.session = must(m.play.StartGameSession(ctx, rq(&playv1.StartGameSessionRequest{CampaignId: w.campaign}))).GetGameSession().GetId()
	must(m.play.SetCurrentMap(ctx, rq(&playv1.SetCurrentMapRequest{CampaignId: w.campaign, MapId: w.fogMap})))
	w.toren = w.pc(w.caio, "Toren", "race:human")
	return w, other
}

func (w *world) anasCaster(class string, level int32, cantrips []string, spells ...string) *charactersv1.Character {
	levels := &charactersv1.ClassLevel{ClassKey: class, Level: level}
	if class == "class:cleric" {
		levels.Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:life"}
	}
	return must(w.ana.characters.CreateCharacter(w.t.Context(), rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 16, Charisma: 8},
			RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{levels},
			KnownSpellKeys: spells, PreparedSpellKeys: spells, CantripKeys: cantrips,
		}}},
	}))).GetCharacter()
}

// readsCover checks who reads the rules of the reply: the master and Ana (TOTAL_COVER only when she knows the wall), and nobody else.
func (w *world) readsCover(t *testing.T, other *person, proc string, req proto.Message, lines int, anaKnows bool) {
	t.Helper()
	wants := map[*person]int{w.master: lines, w.ana: 0, w.caio: 0, other: 0}
	if anaKnows {
		wants[w.ana] = lines
	}
	for p, want := range wants {
		r := p.call(proc, req)
		if !r.ok() {
			t.Fatalf("%s: status %d %s", p.name, r.status, r.body)
		}
		if got := bytes.Count(r.body, []byte(totalCover)); got != want {
			t.Errorf("%s: %s is read %d times, want %d: %s", p.name, totalCover, got, want, shorten(r.body))
		}
		if (p == w.caio || p == other) && carriesRules(r.body) {
			t.Errorf("%s: reads the rules: %s", p.name, shorten(r.body))
		}
		if p != w.master {
			for _, f := range w.inspect(p, r, nil) {
				t.Errorf("%s: %s", p.name, f)
			}
		}
	}
}

func TestTheTotalCoverOfACombatLineFollowsWhatTheReaderKnows(t *testing.T) {
	for name, tc := range map[string]struct {
		light mapsv1.LightLevel
		knows bool
	}{
		"a wall she does not know": {mapsv1.LightLevel_LIGHT_LEVEL_DARK, false},
		"a wall she knows":         {mapsv1.LightLevel_LIGHT_LEVEL_BRIGHT, true},
	} {
		t.Run(name, func(t *testing.T) {
			w, other := coverWorld(t, tc.light)
			ctx, m := t.Context(), w.master
			w.pens = w.anasCaster("class:wizard", 5, []string{"spell:fire-bolt"}, "spell:hold-person")
			e, ids := w.pensFight("cover")

			cast := &playv1.CastSpellRequest{
				CampaignId: w.campaign, EncounterId: e.GetId(), CasterId: ids[w.pens.GetId()], SpellKey: "spell:hold-person", Slot: &playv1.SpellSlot{Level: 2},
				Targets: []*playv1.SpellTarget{{CombatantId: ids[w.toren.GetId()]}}, IdempotencyKey: newKey(),
			}
			if _, err := m.combat.CastSpell(ctx, rq(cast)); err == nil {
				t.Fatal("the master's cast was not warned: the rest proves nothing")
			}
			cast.ConfirmedRules = []playv1.MasterRule{playv1.MasterRule_MASTER_RULE_SPELL_RANGE, playv1.MasterRule_MASTER_RULE_TOTAL_COVER}
			must(m.combat.CastSpell(ctx, rq(cast)))
			// The same through an attack line: the action is spent, so that rule stays readable beside the cover.
			must(m.combat.RollAttack(ctx, rq(&playv1.RollAttackRequest{
				CampaignId: w.campaign, EncounterId: e.GetId(), AttackerId: ids[w.pens.GetId()], AttackKey: "spell:fire-bolt", TargetId: ids[w.toren.GetId()],
				IdempotencyKey: newKey(), Roll: &playv1.RollAttackRequest_D20Face{D20Face: 2},
				ConfirmedRules: []playv1.MasterRule{playv1.MasterRule_MASTER_RULE_ACTION_USED, playv1.MasterRule_MASTER_RULE_TOTAL_COVER},
			})))
			w.encounter = must(m.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
			w.breaker = w.ana

			log := &playv1.ListCombatLogRequest{CampaignId: w.campaign, EncounterId: e.GetId()}
			w.readsCover(t, other, playv1connect.CombatServiceListCombatLogProcedure, log, 2, tc.knows)
			r := w.ana.call(playv1connect.CombatServiceListCombatLogProcedure, log)
			for _, rule := range []string{"MASTER_RULE_SPELL_RANGE", "MASTER_RULE_ACTION_USED"} {
				if !bytes.Contains(r.body, []byte(rule)) {
					t.Errorf("Ana: the line lost %s: %s", rule, shorten(r.body))
				}
			}
			w.screenHasNoRules(t)
		})
	}
}

func TestTheTotalCoverOfACastOutsideACombatFollowsWhatTheCastersPlayerKnows(t *testing.T) {
	for name, tc := range map[string]struct {
		light mapsv1.LightLevel
		knows bool
	}{
		"a wall she does not know": {mapsv1.LightLevel_LIGHT_LEVEL_DARK, false},
		"a wall she knows":         {mapsv1.LightLevel_LIGHT_LEVEL_BRIGHT, true},
	} {
		t.Run(name, func(t *testing.T) {
			w, other := coverWorld(t, tc.light)
			ctx, m := t.Context(), w.master
			cleric := w.anasCaster("class:cleric", 3, nil, "spell:healing-word")
			w.place(w.fogMap, cleric.GetId(), 1, 5)
			w.place(w.fogMap, w.toren.GetId(), 6, 5)
			cast := &playv1.CastSpellOutsideCombatRequest{
				CampaignId: w.campaign, CasterCharacterId: cleric.GetId(), SpellKey: "spell:healing-word", Slot: &playv1.SpellSlot{Level: 1},
				TargetIds: []string{w.toren.GetId()}, IdempotencyKey: newKey(), Roll: &playv1.CastSpellOutsideCombatRequest_RollInApp{RollInApp: true},
			}
			if _, err := m.casting.CastSpellOutsideCombat(ctx, rq(cast)); err == nil {
				t.Fatal("the master's cast through the wall was not warned: the rest proves nothing")
			}
			cast.ConfirmedRules = []playv1.MasterRule{playv1.MasterRule_MASTER_RULE_TOTAL_COVER}
			must(m.casting.CastSpellOutsideCombat(ctx, rq(cast)))
			w.readsCover(t, other, playv1connect.CastingServiceListSpellCastsProcedure, &playv1.ListSpellCastsRequest{CampaignId: w.campaign}, 1, tc.knows)
		})
	}
}
