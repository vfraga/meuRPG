package leaktest

import (
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Mending on a creature of the caster's: its name, hit points, dice and what it recovered are the owner's and the
// master's. Another player and the table screen read nothing of them (RN-10, RN-20).

const (
	mendedHPMax  = 5353
	mendedDamage = 4000
	mendedRoll   = 777
)

type mendingWorld struct {
	*world
	creatureID, name string
}

func newMendingWorld(t *testing.T) *mendingWorld {
	t.Helper()
	w := &world{stack: newStack(t), secrets: newSecrets(), pts: map[string]*mapsv1.MapPoint{}, puzzles: map[string]*playv1.Puzzle{}, notes: map[string]string{}}
	w.buildPeople()
	ctx := t.Context()
	m := w.master
	w.session = must(m.play.StartGameSession(ctx, rq(&playv1.StartGameSessionRequest{CampaignId: w.campaign}))).GetGameSession().GetId()
	entry := must(m.table.CreateTableEntry(ctx, rq(&rulesv1.CreateTableEntryRequest{
		CampaignId: w.campaign, Body: &rulesv1.CreateTableEntryRequest_TableCreature{TableCreature: &rulesv1.TableCreature{
			NamePt: "Autômato", BaseKey: "monster:animated-armor", HitPoints: mendedHPMax, MendingDice: "11d100",
		}},
	}))).GetEntry()
	sheet := w.fullSheet("class:wizard", "race:gnome", 1)
	sheet.GetFull().CantripKeys = []string{"spell:mending"}
	w.pens = must(w.ana.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus", Sheet: sheet,
	}))).GetCharacter()
	w.toren = w.pc(w.caio, "Toren", "race:human")
	out := &mendingWorld{world: w, name: w.secrets.marker("mended-name", w.ana)}
	out.creatureID = must(m.characters.GiveCreature(ctx, rq(&charactersv1.GiveCreatureRequest{
		CampaignId: w.campaign, CharacterId: w.pens.GetId(), MonsterKey: entry.GetKey(), Name: out.name,
	}))).GetCreature().GetId()
	must(m.characters.AdjustCreatureHitPoints(ctx, rq(&charactersv1.AdjustCreatureHitPointsRequest{
		CampaignId: w.campaign, CreatureId: out.creatureID, Change: &charactersv1.AdjustCreatureHitPointsRequest_Damage{Damage: mendedDamage},
	})))
	must(m.campaigns.SetCampaignDiceMode(ctx, rq(&campaignsv1.SetCampaignDiceModeRequest{CampaignId: w.campaign, Mode: campaignsv1.DiceMode_DICE_MODE_PHYSICAL})))
	w.secrets.id("mended-id", out.creatureID, w.ana)
	w.secrets.add(&canary{needle: "11d100", kind: "mended-dice", readers: names([]*person{w.ana})})
	for kind, n := range map[string]int64{"mended-hp-max": mendedHPMax, "mended-hp-before": mendedHPMax - mendedDamage, "mended-hp-after": mendedHPMax - mendedDamage + mendedRoll, "mended-roll": mendedRoll} {
		w.secrets.add(&canary{needle: kind, kind: kind, numeric: true, value: n, fields: []string{"hit_points", "amount", "roll_total"}, readers: names([]*person{w.ana})})
	}
	w.secrets.add(&canary{needle: "mended-dice-count", kind: "mended-dice-count", numeric: true, value: 11, fields: []string{"dice_count"}, readers: names([]*person{w.ana})})
	return out
}

func (w *mendingWorld) cast() string {
	w.t.Helper()
	return must(w.ana.casting.CastSpellOutsideCombat(w.t.Context(), rq(&playv1.CastSpellOutsideCombatRequest{
		CampaignId: w.campaign, CasterCharacterId: w.pens.GetId(), SpellKey: "spell:mending", IdempotencyKey: newKey(), TargetCreatureIds: []string{w.creatureID},
	}))).GetCast().GetId()
}

func (w *mendingWorld) finish(castID string) {
	w.t.Helper()
	must(w.master.casting.ConfirmCastTimePassed(w.t.Context(), rq(&playv1.ConfirmCastTimePassedRequest{
		CampaignId: w.campaign, CastId: castID, IdempotencyKey: newKey(), Roll: &playv1.ConfirmCastTimePassedRequest_TypedSum{TypedSum: mendedRoll},
	})))
}

// target is what the cast did to the creature, as p reads it.
func (w *mendingWorld) target(p *person, castID string) *playv1.OutsideCastTarget {
	w.t.Helper()
	for _, x := range w.castsOf(p)[castID].GetTargets() {
		if x.GetName() == w.name {
			return x
		}
	}
	w.t.Fatalf("%s reads no creature in the cast", p.name)
	return nil
}

// bareCast is Mending with no creature, finished when finished says so.
func (w *mendingWorld) bareCast(finished bool) string {
	w.t.Helper()
	id := must(w.ana.casting.CastSpellOutsideCombat(w.t.Context(), rq(&playv1.CastSpellOutsideCombatRequest{
		CampaignId: w.campaign, CasterCharacterId: w.pens.GetId(), SpellKey: "spell:mending", IdempotencyKey: newKey(),
	}))).GetCast().GetId()
	if finished {
		must(w.master.casting.ConfirmCastTimePassed(w.t.Context(), rq(&playv1.ConfirmCastTimePassedRequest{
			CampaignId: w.campaign, CastId: id, IdempotencyKey: newKey(),
		})))
	}
	return id
}

// timeless is the cast as p reads it, without what tells any two casts apart: its id and times.
func (w *mendingWorld) timeless(p *person, castID string) *playv1.OutsideCast {
	w.t.Helper()
	c := w.castsOf(p)[castID]
	if c == nil {
		w.t.Fatalf("%s reads no cast %s", p.name, castID)
	}
	c.Id, c.StartedAt, c.CastAt, c.EndedAt = "", nil, nil, nil
	return c
}

// wantClean fails when another player's call, or the table screen, holds any of the creature's secrets.
func (w *mendingWorld) wantClean(calls ...reply) {
	w.t.Helper()
	for _, r := range calls {
		for _, f := range w.inspect(w.caio, r, nil) {
			w.t.Errorf("%s: %s", w.caio.name, f)
		}
	}
	screen := w.master.call(playv1connect.TableScreenServiceGetTableScreenProcedure, &playv1.GetTableScreenRequest{CampaignId: w.campaign})
	if !screen.ok() {
		w.t.Fatalf("the table screen: %d %s", screen.status, screen.body)
	}
	for _, f := range w.inspect(w.tvReader(), screen, nil) {
		w.t.Errorf("the table screen: %s", f)
	}
}

func (w *mendingWorld) castList(p *person) reply {
	return p.call(playv1connect.CastingServiceListSpellCastsProcedure, &playv1.ListSpellCastsRequest{CampaignId: w.campaign})
}

func (w *mendingWorld) options(p *person, characterID string) reply {
	return p.call(playv1connect.CastingServiceGetCastOptionsProcedure, &playv1.GetCastOptionsRequest{CampaignId: w.campaign, CharacterId: characterID})
}

func TestMendingOptionsNameTheCreatureToItsOwnerAndTheMasterAlone(t *testing.T) {
	w := newMendingWorld(t)
	for _, p := range []*person{w.master, w.ana} {
		var found bool
		for _, x := range must(p.casting.GetCastOptions(t.Context(), rq(&playv1.GetCastOptionsRequest{CampaignId: w.campaign, CharacterId: w.pens.GetId()}))).GetTargets() {
			found = found || x.GetCreatureId() == w.creatureID
		}
		if !found {
			t.Errorf("%s is offered no creature", p.name)
		}
	}
	w.wantClean(w.options(w.caio, w.pens.GetId()), w.options(w.caio, w.toren.GetId()))
}

func TestAMendingBeingCastNamesTheCreatureToItsOwnerAndTheMasterAlone(t *testing.T) {
	w := newMendingWorld(t)
	id := w.cast()
	w.target(w.master, id)
	w.target(w.ana, id)
	got := w.timeless(w.caio, id)
	w.wantClean(w.castList(w.caio))
	w.finish(id) // a caster casts one spell at a time
	if want := w.timeless(w.caio, w.bareCast(false)); !proto.Equal(got, want) {
		t.Errorf("another player reads %v, want what a Mending with no creature shows: %v", got, want)
	}
}

func TestTheLogOfAMendingSaysTheHealToItsOwnerAndTheMasterAlone(t *testing.T) {
	w := newMendingWorld(t)
	id := w.cast()
	w.finish(id)
	for _, p := range []*person{w.master, w.ana} {
		if got := w.target(p, id); got.GetAmount() != mendedRoll {
			t.Errorf("%s reads %v, want %d recovered", p.name, got, mendedRoll)
		}
	}
	got := w.timeless(w.caio, id)
	w.wantClean(w.castList(w.caio))
	if want := w.timeless(w.caio, w.bareCast(true)); !proto.Equal(got, want) {
		t.Errorf("another player reads %v, want what a Mending with no creature shows: %v", got, want)
	}
}

// Passes today: a guard. The events are hints with no content.
func TestTheStreamOfAMendingCarriesNothingOfTheCreature(t *testing.T) {
	w := newMendingWorld(t)
	caio := w.watchStream(w.caio)
	w.finish(w.cast())
	must(w.master.play.EndGameSession(t.Context(), rq(&playv1.EndGameSessionRequest{CampaignId: w.campaign, GameSessionId: w.session})))
	select {
	case <-caio.done:
	case <-time.After(30 * time.Second):
		t.Fatal("the stream did not end with the session")
	}
	for _, ev := range caio.events {
		body, err := protojson.Marshal(ev)
		if err != nil {
			t.Fatalf("marshal an event: %v", err)
		}
		for _, f := range w.inspect(w.caio, reply{status: 200, body: body, msg: ev}, nil) {
			t.Errorf("event %s: %s", eventCase(ev), f)
		}
	}
}

// The line of how long a commanded creature stays is its owner's and the master's, on the character's creature too.
func TestHowLongACharactersCreatureStaysIsItsOwnersAlone(t *testing.T) {
	w, _ := commandedWorld(t)
	for _, p := range []*person{w.master, w.ana} {
		list := must(p.characters.ListCharacterCreatures(t.Context(), rq(&charactersv1.ListCharacterCreaturesRequest{CampaignId: w.campaign, CharacterId: w.pens.GetId()}))).GetCreatures()
		if len(list) != 1 || list[0].GetStaysPt() != commandedStays {
			t.Errorf("%s reads %v, want stays_pt %q", p.name, list, commandedStays)
		}
	}
	other := w.caio.call(charactersv1connect.CharacterServiceListCharacterCreaturesProcedure, &charactersv1.ListCharacterCreaturesRequest{CampaignId: w.campaign, CharacterId: w.pens.GetId()})
	for _, f := range w.inspect(w.caio, other, nil) {
		t.Errorf("%s: %s", w.caio.name, f)
	}
}
