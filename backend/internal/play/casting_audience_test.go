package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The audience a cast made outside a combat keeps (RN-10, MR-015).

// npcMage is an NPC wizard with a spell to cast at once and a ritual.
func (a *armed) npcMage(t *testing.T) *charactersv1.Character {
	t.Helper()
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 10}, RaceKey: "race:human",
		Classes: []*charactersv1.ClassLevel{classLevel("class:wizard", 5, "")}, KnownSpellKeys: []string{alarmKey, magicMissileSpell}, PreparedSpellKeys: []string{magicMissileSpell},
	}}}
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Orla", Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(NPC) error = %v", err)
	}
	return res.Msg.GetCharacter()
}

// keptOf is the audience the cast's row keeps: nil for none kept.
func (a *armed) keptOf(t *testing.T, castID string) []string {
	t.Helper()
	var got []string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT audience::text[] FROM spell_casts WHERE id = $1`, castID).Scan(&got); err != nil {
		t.Fatalf("read the audience of the cast: %v", err)
	}
	return got
}

// wantKept checks the accounts the cast keeps, in any order; no users means an empty list, which is not none kept.
func (a *armed) wantKept(t *testing.T, what, castID string, us ...*user) {
	t.Helper()
	got, want := a.keptOf(t, castID), userIDs(us...)
	slices.Sort(want)
	if got == nil || !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Errorf("%s keeps %v (none kept: %t), want %v", what, got, got == nil, want)
	}
}

// wantReaders checks who of the players reads each cast.
func (a *armed) wantReaders(t *testing.T, when, castID string, in, out []*user) {
	t.Helper()
	for _, u := range in {
		if a.castByID(t, u, castID) == nil {
			t.Errorf("%s: a player of the audience does not read the cast", when)
		}
	}
	for _, u := range out {
		if c := a.castByID(t, u, castID); c != nil {
			t.Errorf("%s: a player out of the audience reads %v", when, c)
		}
	}
}

func (a *armed) closeScene(t *testing.T) {
	t.Helper()
	if _, err := a.master.play.CloseScene(t.Context(), connect.NewRequest(&playv1.CloseSceneRequest{CampaignId: a.campaignID})); err != nil {
		t.Fatalf("CloseScene() error = %v", err)
	}
}

// A cast with an NPC in it is read by the players of the scene when it was made and, after a long casting, the ones in it
// when it finished; with none kept, by the scene open now.
func TestRN10_ACastOutsideCombatKeepsTheAudienceOfItsScene(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	point, _ := a.h.newScene(a.mapID, "A torre", true, 3, sceneSpec{"skill:history", nil})
	mage := a.npcMage(t)
	missile := func() string {
		return a.mustCastOut(t, a.master, mage, magicMissileSpell, slotOfLevel(1), false, []*charactersv1.Character{a.toren}).GetCast().GetId()
	}
	ritual := func() string {
		return a.mustCastOut(t, a.master, mage, alarmKey, nil, true, nil).GetCast().GetId()
	}
	finish := func(id string) {
		if _, err := a.finish(t, a.master, id); err != nil {
			t.Fatalf("finish the casting: %v", err)
		}
	}

	a.openFor(t, point, a.ana)
	a.onStage(t, mage)
	atOnce, long := missile(), ritual()
	a.wantKept(t, "a cast that takes effect at once", atOnce, a.ana)
	a.wantKept(t, "a casting that takes time", long, a.ana)
	a.wantReaders(t, "at the start", long, []*user{a.ana}, []*user{a.bia, a.caio})

	a.mustSetAudience(t, a.bia)
	finish(long)
	a.wantKept(t, "a finished long casting", long, a.ana, a.bia)
	a.wantReaders(t, "finished", long, []*user{a.ana, a.bia}, []*user{a.caio})
	a.wantReaders(t, "a player who came in later", atOnce, []*user{a.ana}, []*user{a.bia, a.caio})

	a.closeScene(t)
	a.wantReaders(t, "scene closed", atOnce, []*user{a.ana}, []*user{a.bia, a.caio})
	a.wantReaders(t, "scene closed", long, []*user{a.ana, a.bia}, []*user{a.caio})

	// None kept: made with no scene open, and finished with one open to some.
	a.onStage(t, mage) // closing the scene emptied the stage
	open, started := missile(), ritual()
	a.openFor(t, point, a.ana)
	a.onStage(t, mage)
	finish(started)
	for _, id := range []string{open, started} {
		if got := a.keptOf(t, id); got != nil {
			t.Errorf("a cast made with no scene open keeps %v, want none", got)
		}
		a.wantReaders(t, "none kept, scene open to some", id, []*user{a.ana}, []*user{a.bia})
	}
}

// A long casting that finishes with no scene open keeps the audience it started with, and so does its hint, also once a
// scene opens to others. With the point of the open scene deleted no scene is open, and a cast made then keeps none.
func TestRN10_ACastingFinishedAfterItsSceneClosedKeepsItsAudience(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	point, _ := a.h.newScene(a.mapID, "A torre", true, 3, sceneSpec{"skill:history", nil})
	mage := a.npcMage(t)
	a.openFor(t, point, a.ana)
	a.onStage(t, mage)
	long := a.mustCastOut(t, a.master, mage, alarmKey, nil, true, nil).GetCast().GetId()
	a.closeScene(t)

	ws := []*watcher{a.ana.watch(t, a.campaignID), a.bia.watch(t, a.campaignID), a.caio.watch(t, a.campaignID)}
	for _, w := range ws {
		w.ready(t)
	}
	onlyAna := func(when string, road func() error) {
		t.Helper()
		if err := road(); err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		a.master.markCurrentMap(t, a.campaignID, a.mapID, ws...)
		for i, name := range []string{"Ana", "Bia", "Caio"} {
			got := slices.ContainsFunc(ws[i].beforeMarker(t), func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetSpellCastsChanged() != nil })
			if got != (i == 0) {
				t.Errorf("%s: %s hears of the casts: %t, want %t", when, name, got, i == 0)
			}
		}
		a.wantKept(t, when, long, a.ana)
		a.wantReaders(t, when, long, []*user{a.ana}, []*user{a.bia, a.caio})
	}
	onlyAna("finished with the scene closed", func() error {
		_, err := a.finish(t, a.master, long)
		return err
	})
	a.openFor(t, point, a.bia)
	onlyAna("ended with the scene open to another player", func() error {
		_, err := a.master.casting.EndActiveSpell(t.Context(), connect.NewRequest(&playv1.EndActiveSpellRequest{CampaignId: a.campaignID, CastId: long, IdempotencyKey: newKey()}))
		return err
	})

	if _, err := a.h.pool.Exec(t.Context(), `DELETE FROM map_points WHERE id = $1`, point); err != nil {
		t.Fatalf("delete the point of the open scene: %v", err)
	}
	a.onStage(t, mage)
	after := a.mustCastOut(t, a.master, mage, magicMissileSpell, slotOfLevel(1), false, []*charactersv1.Character{a.toren}).GetCast().GetId()
	if got := a.keptOf(t, after); got != nil {
		t.Errorf("a cast made after the point of the scene was deleted keeps %v, want none", got)
	}
	a.wantReaders(t, "no scene open", after, []*user{a.ana, a.bia, a.caio}, nil)
}

// Erasing an account takes its ID out of the audiences of the casts (docs/privacy.md). A list that loses its last ID
// stays, empty, and a cast with none kept stays so.
func TestErasingAnAccountScrubsItsIDFromTheAudiencesOfTheCasts(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	dani := a.h.newUser("Dani")
	a.h.join(a.master, a.campaignID, dani)
	point, _ := a.h.newScene(a.mapID, "A torre", true, 3, sceneSpec{"skill:history", nil})
	cast := func() string {
		return a.mustCastOut(t, a.ana, a.pens, magicMissileSpell, slotOfLevel(1), false, []*charactersv1.Character{a.toren}).GetCast().GetId()
	}
	a.openFor(t, point, a.ana, dani)
	two := cast()
	a.mustSetAudience(t, dani)
	alone := cast()
	a.closeScene(t)
	none := cast()

	if _, err := a.h.pool.Exec(t.Context(), `DELETE FROM users WHERE id = $1`, dani.id); err != nil {
		t.Fatalf("erase the account: %v", err)
	}
	a.wantKept(t, "a list with another player", two, a.ana)
	a.wantKept(t, "a list with the erased account alone", alone)
	if got := a.keptOf(t, none); got != nil {
		t.Errorf("a cast with none kept keeps %v after the erasure, want none", got)
	}
}
