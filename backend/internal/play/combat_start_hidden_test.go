package play

import (
	"encoding/json"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// kind is one group of a start: its creature, how many and, when the master said it for the
// kind, whether it starts hidden.
func kind(creature string, count int, hidden *bool) *playv1.MonsterGroup {
	return &playv1.MonsterGroup{CreatureKey: creature, Count: n32(count), Hidden: hidden}
}

// startKinds starts a combat without a map with these monsters, forAll being the request's one
// switch for the kinds that say nothing.
func (m *mirathel) startKinds(t *testing.T, forAll *bool, monsters ...*playv1.MonsterGroup) *playv1.Encounter {
	t.Helper()
	res, err := m.master.combat.StartEncounter(t.Context(), connect.NewRequest(&playv1.StartEncounterRequest{
		CampaignId: m.campaignID, IdempotencyKey: newKey(), Name: "Emboscada",
		Mode: playv1.EncounterMode_ENCOUNTER_MODE_THEATRE, Monsters: monsters, MonstersHidden: forAll,
	}))
	if err != nil {
		t.Fatalf("StartEncounter() error = %v", err)
	}
	return res.Msg.GetEncounter()
}

// TestMR043_EachKindStartsHiddenOrShownAsTheMasterSaid: a kind's own switch wins, and a kind
// without one takes the request's (unset: hidden).
func TestMR043_EachKindStartsHiddenOrShownAsTheMasterSaid(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		forAll             *bool
		goblins, bugbear   *bool
		goblinsWant, bwant bool
	}{
		"one says shown, the other nothing":  {goblins: new(false), bwant: true},
		"one says hidden, the other shown":   {forAll: new(false), bugbear: new(true), bwant: true},
		"both say, against the request":      {forAll: new(true), goblins: new(false), bugbear: new(false)},
		"one says shown, the request hidden": {forAll: new(true), bugbear: new(false), goblinsWant: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := newMirathel(t)
			e := m.startKinds(t, tc.forAll, kind(goblin, 2, tc.goblins), kind(bugbear, 1, tc.bugbear))
			for label, want := range map[string]bool{"Goblin 1": tc.goblinsWant, "Goblin 2": tc.goblinsWant, "Bugbear": tc.bwant} {
				if got := byLabel(t, e, label).GetHidden(); got != want {
					t.Errorf("%s: hidden = %v, want %v", label, got, want)
				}
			}
		})
	}
}

// TestMR043_TheKeptEncounterDoesNotChangeWhenKindsStartDifferently: the switches of the kinds
// are the start's alone: the point keeps neither them nor the numbers the master changed.
func TestMR043_TheKeptEncounterDoesNotChangeWhenKindsStartDifferently(t *testing.T) {
	t.Parallel()
	m := newMirathel(t)
	bridge := m.point(t, "Emboscada na ponte")
	m.save(t, bridge, &playv1.BattleEncounter{Monsters: []*playv1.MonsterGroup{
		kind(goblin, 6, new(false)), kind(bugbear, 1, nil),
	}})
	before := m.read(t, bridge).GetEncounter()
	for _, g := range before.GetMonsters() {
		if g.Hidden != nil {
			t.Errorf("the kept %s has a hidden of its own, want none", g.GetCreatureKey())
		}
	}
	e := m.startKinds(t, nil, kind(goblin, 4, new(false)))
	if len(e.GetCombatants()) != 8 {
		t.Errorf("the combat has %d combatants, want the party and 4 goblins", len(e.GetCombatants()))
	}
	if after := m.read(t, bridge).GetEncounter(); !proto.Equal(before, after) {
		t.Errorf("the kept encounter changed: %v, was %v", after, before)
	}
}

// protojson puts its spaces at random, so two messages are compared after a second pass.
var plainJSON = func(t *testing.T, msg proto.Message) string {
	t.Helper()
	raw, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var v any
	if err = json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if raw, err = json.Marshal(v); err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	return idsAndTimes.ReplaceAllString(string(raw), "x")
}

// TestMR043_APlayerReadsNothingOfAKindStartedHidden: with a hidden kind before a shown one of the same name, amid the
// order, what each player reads of the fight and of its log is what they read without the hidden kind at all.
func TestMR043_APlayerReadsNothingOfAKindStartedHidden(t *testing.T) {
	t.Parallel()
	named := func(g *playv1.MonsterGroup) *playv1.MonsterGroup {
		g.Name = "Capanga"
		return g
	}
	read := func(monsters ...*playv1.MonsterGroup) []string {
		m := newMirathel(t)
		m.h.roller.queue(18, 17, 10) // the two goblins, then the bugbear, amid the party
		e := m.startKinds(t, new(false), monsters...)
		for label, face := range map[string]int32{"Toren": 12, "Pensantus": 11, "Brisa": 9, "Sálvia": 7} {
			m.submitFaceKeepingTheD20(t, e, label, face)
		}
		m.begin(t, e)
		var out []string
		for _, u := range []*user{m.caio, m.dani} {
			seen := m.get(t, u)
			out = append(out, plainJSON(t, seen), plainJSON(t, m.log(t, u, seen)))
		}
		return out
	}
	want := read(named(kind(goblin, 2, nil)))
	got := read(named(kind(bugbear, 1, new(true))), named(kind(goblin, 2, nil)))
	for i, what := range []string{"Caio's fight", "Caio's log", "Dani's fight", "Dani's log"} {
		if got[i] != want[i] {
			t.Errorf("%s with a hidden kind =\n%s\nwant\n%s", what, got[i], want[i])
		}
	}
}
