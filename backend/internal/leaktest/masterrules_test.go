package leaktest

import (
	"bytes"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The rules the master went past in an action (#1257, CombatLogEntry.rules_passed) are the master's and the player's of the
// combatant that broke them. Here the master acts for Ana's wizard and casts Hold Person at Caio's Toren, 95 ft away: Caio,
// who is only the target, a third player and the table screen read the line, if at all, without the rules.

// passedWords is what a reply holds when it carries the rules, as protojson writes the field and its values.
var passedWords = [][]byte{[]byte("rulesPassed"), []byte("MASTER_RULE")}

func carriesRules(body []byte) bool {
	for _, word := range passedWords {
		if bytes.Contains(body, word) {
			return true
		}
	}
	return false
}

// screenHasNoRules checks that the table screen has the combat's lines and none of their rules.
func (w *world) screenHasNoRules(t *testing.T) {
	t.Helper()
	screen := must(w.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign})))
	body := []byte(jsonOf(screen))
	if len(screen.GetStage().GetCombat().GetLog()) == 0 || carriesRules(body) {
		t.Errorf("the table screen has no combat line or carries the rules: %s", shorten(body))
	}
}

// pensFight starts a combat of Pensantus, 95 ft from Toren, with an NPC beside him, and passes to Pensantus's turn. The ids of the
// combatants are by character.
func (w *world) pensFight(name string) (e *playv1.Encounter, ids map[string]string) {
	ctx, m := w.t.Context(), w.master
	npc, _ := w.npc(name+"-npc", &charactersv1.BasicSheet{HitPointsMax: 40, ArmorClass: 12, SpeedFt: 30})

	e = must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: w.secrets.public(name + "-encounter"),
		Participants: []*playv1.Participant{{CharacterId: npc.GetId()}},
	}))).GetEncounter()
	ids = map[string]string{}
	squares := map[string][2]int32{w.pens.GetId(): {1, 5}, w.toren.GetId(): {20, 5}, npc.GetId(): {1, 8}}
	for _, c := range e.GetCombatants() {
		ids[c.GetCharacterId()] = c.GetId()
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
			must(m.combat.SubmitInitiative(ctx, rq(&playv1.SubmitInitiativeRequest{
				CampaignId: w.campaign, EncounterId: e.GetId(), CombatantId: c.GetId(), IdempotencyKey: newKey(),
				Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: 12},
			})))
		}
		sq := squares[c.GetCharacterId()]
		must(m.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{CampaignId: w.campaign, EncounterId: e.GetId(), CombatantId: c.GetId(), IdempotencyKey: newKey(), Col: sq[0], Row: sq[1]})))
	}
	must(m.combat.BeginCombat(ctx, rq(&playv1.BeginCombatRequest{CampaignId: w.campaign, EncounterId: e.GetId(), IdempotencyKey: newKey()})))
	for range 20 { // until Pensantus's turn
		cur := must(m.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
		if cur.GetCurrentCombatantId() == ids[w.pens.GetId()] {
			break
		}
		must(m.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{CampaignId: w.campaign, EncounterId: e.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
	}
	return e, ids
}

func TestTheRulesTheMasterWentPastAreTheMastersAndTheBreakersPlayers(t *testing.T) {
	w := &world{stack: newStack(t), secrets: newSecrets(), pts: map[string]*mapsv1.MapPoint{}, puzzles: map[string]*playv1.Puzzle{}, notes: map[string]string{}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("building the fixture: %v", r)
		}
	}()
	ctx := t.Context()
	w.buildPeople()
	m := w.master
	other := w.newPerson("Duda")
	w.join(false, other)
	w.imgMap = w.image("rules-map-image", 240, 160)
	w.fogMap = must(m.maps.CreateMap(ctx, rq(&mapsv1.CreateMapRequest{CampaignId: w.campaign, Name: w.secrets.public("rules-map-name"), ImageId: w.imgMap}))).GetMap().GetId()
	must(m.maps.SetMapRevealed(ctx, rq(&mapsv1.SetMapRevealedRequest{CampaignId: w.campaign, MapId: w.fogMap, Revealed: true})))
	must(m.maps.SetMapGrid(ctx, rq(&mapsv1.SetMapGridRequest{CampaignId: w.campaign, MapId: w.fogMap, Columns: 24})))
	w.session = must(m.play.StartGameSession(ctx, rq(&playv1.StartGameSessionRequest{CampaignId: w.campaign}))).GetGameSession().GetId()
	must(m.play.SetCurrentMap(ctx, rq(&playv1.SetCurrentMapRequest{CampaignId: w.campaign, MapId: w.fogMap})))

	spells := []string{"spell:hold-person"}
	w.pens = must(w.ana.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8},
			RaceKey:    "race:gnome", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 5}},
			KnownSpellKeys: spells, PreparedSpellKeys: spells,
		}}},
	}))).GetCharacter()
	w.toren = w.pc(w.caio, "Toren", "race:human")
	e, ids := w.pensFight("rules")

	w.breaker = w.ana
	cast := &playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: e.GetId(), CasterId: ids[w.pens.GetId()], SpellKey: "spell:hold-person", Slot: &playv1.SpellSlot{Level: 2},
		Targets: []*playv1.SpellTarget{{CombatantId: ids[w.toren.GetId()]}}, IdempotencyKey: newKey(),
	}
	if _, err := m.combat.CastSpell(ctx, rq(cast)); err == nil {
		t.Fatal("the master's cast at 95 ft was not warned: the rest proves nothing")
	}
	cast.ConfirmedRules = []playv1.MasterRule{playv1.MasterRule_MASTER_RULE_SPELL_RANGE}
	must(m.combat.CastSpell(ctx, rq(cast)))
	w.encounter = must(m.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()

	log := &playv1.ListCombatLogRequest{CampaignId: w.campaign, EncounterId: e.GetId()}
	for p, want := range map[*person]bool{m: true, w.ana: true, w.caio: false, other: false} {
		r := p.call(playv1connect.CombatServiceListCombatLogProcedure, log)
		if !r.ok() {
			t.Fatalf("%s: the log: status %d %s", p.name, r.status, r.body)
		}
		if got := carriesRules(r.body); got != want {
			t.Errorf("%s: the log carries the rules = %v, want %v: %s", p.name, got, want, shorten(r.body))
		}
		if !bytes.Contains(r.body, []byte("spell:hold-person")) {
			t.Errorf("%s: the log has no cast line, so it proves nothing about the rules: %s", p.name, shorten(r.body))
		}
		if p == m {
			continue
		}
		for _, f := range w.inspect(p, r, nil) {
			t.Errorf("%s: %s", p.name, f)
		}
	}
	w.screenHasNoRules(t)
}

// The same for a cast outside a combat (OutsideCast.rules_passed), where the breaker is the caster: the master casts Cure
// Wounds for Ana's cleric at Caio's Toren, far away on the session's map.
func TestTheRulesOfACastOutsideACombatAreTheMastersAndTheCastersPlayers(t *testing.T) {
	w := &world{stack: newStack(t), secrets: newSecrets(), pts: map[string]*mapsv1.MapPoint{}, puzzles: map[string]*playv1.Puzzle{}, notes: map[string]string{}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("building the fixture: %v", r)
		}
	}()
	ctx := t.Context()
	w.buildPeople()
	m := w.master
	other := w.newPerson("Duda")
	w.join(false, other)
	w.imgMap = w.image("rules-map-image", 240, 160)
	w.fogMap = must(m.maps.CreateMap(ctx, rq(&mapsv1.CreateMapRequest{CampaignId: w.campaign, Name: w.secrets.public("rules-map-name"), ImageId: w.imgMap}))).GetMap().GetId()
	must(m.maps.SetMapRevealed(ctx, rq(&mapsv1.SetMapRevealedRequest{CampaignId: w.campaign, MapId: w.fogMap, Revealed: true})))
	must(m.maps.SetMapGrid(ctx, rq(&mapsv1.SetMapGridRequest{CampaignId: w.campaign, MapId: w.fogMap, Columns: 24})))
	w.session = must(m.play.StartGameSession(ctx, rq(&playv1.StartGameSessionRequest{CampaignId: w.campaign}))).GetGameSession().GetId()
	must(m.play.SetCurrentMap(ctx, rq(&playv1.SetCurrentMapRequest{CampaignId: w.campaign, MapId: w.fogMap})))

	cleric := must(w.ana.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Brisa",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 10, Wisdom: 16, Charisma: 8},
			RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:cleric", Level: 3, Subclass: &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:life"}}},
			PreparedSpellKeys: []string{"spell:cure-wounds"},
		}}},
	}))).GetCharacter()
	w.toren = w.pc(w.caio, "Toren", "race:human")
	w.place(w.fogMap, cleric.GetId(), 1, 5)
	w.place(w.fogMap, w.toren.GetId(), 10, 5)

	cast := &playv1.CastSpellOutsideCombatRequest{
		CampaignId: w.campaign, CasterCharacterId: cleric.GetId(), SpellKey: "spell:cure-wounds", Slot: &playv1.SpellSlot{Level: 1},
		TargetIds: []string{w.toren.GetId()}, IdempotencyKey: newKey(), Roll: &playv1.CastSpellOutsideCombatRequest_RollInApp{RollInApp: true},
	}
	if _, err := m.casting.CastSpellOutsideCombat(ctx, rq(cast)); err == nil {
		t.Fatal("the master's cast past the reach was not warned: the rest proves nothing")
	}
	cast.ConfirmedRules = []playv1.MasterRule{playv1.MasterRule_MASTER_RULE_SPELL_RANGE}
	must(m.casting.CastSpellOutsideCombat(ctx, rq(cast)))

	list := &playv1.ListSpellCastsRequest{CampaignId: w.campaign}
	for p, want := range map[*person]bool{m: true, w.ana: true, w.caio: false, other: false} {
		r := p.call(playv1connect.CastingServiceListSpellCastsProcedure, list)
		if !r.ok() {
			t.Fatalf("%s: the casts: status %d %s", p.name, r.status, r.body)
		}
		if got := carriesRules(r.body); got != want {
			t.Errorf("%s: the casts carry the rules = %v, want %v: %s", p.name, got, want, shorten(r.body))
		}
		if !bytes.Contains(r.body, []byte("spell:cure-wounds")) {
			t.Errorf("%s: the list has no cast, so it proves nothing about the rules: %s", p.name, shorten(r.body))
		}
		if p == m {
			continue
		}
		for _, f := range w.inspect(p, r, nil) {
			t.Errorf("%s: %s", p.name, f)
		}
	}
}
