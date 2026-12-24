package leaktest

import (
	"bytes"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A player's character comes into a running fight whose order holds a creature the master keeps hidden (#1625, RN-10).
// What the newcomer, another player and the table screen read, before and after the roll (the order and its places, the
// refusals, the log and the hints of the streams), is the same with that creature and without it. The master reads all.

// The log's last_seq numbers the session's events: the world with the hidden creature has one event more before the join.
// That a hidden write leaves a player's number where it was is TestAPlayersSinceSeqAnswerIgnoresWhatTheyCannotSee.
var countersRE = regexp.MustCompile(`"([a-zA-Z]*[Rr]evision|lastSeq)":("[0-9]+"|[0-9]+),?`)

// plain is a message as one text that two worlds built the same way read alike: ids, times and counters aside.
func plain(t *testing.T, m proto.Message) string {
	t.Helper()
	raw, err := protojson.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var b bytes.Buffer
	if err := json.Compact(&b, raw); err != nil {
		t.Fatalf("Compact() error = %v", err)
	}
	return countersRE.ReplaceAllString(b.String(), "")
}

// lateJoinWorld is the rolls table with Duda, whose character Brisa is not in the fight.
type lateJoinWorld struct {
	*rollsTable
	duda  *person
	brisa string // the character's id
}

func newLateJoinWorld(t *testing.T, hidden bool) *lateJoinWorld {
	t.Helper()
	w := &lateJoinWorld{rollsTable: newRollsTable(t)}
	w.duda = w.newPerson("Duda")
	w.join(false, w.duda)
	w.brisa = w.pc(w.duda, "Brisa", "race:human").GetId()
	if hidden {
		yes := true
		w.scriptD20(15) // the goblin's total is the newcomer's: the hidden one shares its group
		must(w.master.combat.AddMonsters(t.Context(), rq(&playv1.AddMonstersRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), CreatureKey: "monster:goblin", Count: 1,
			Name: w.secrets.marker("hid-Tarde"), Hidden: &yes,
		})))
	}
	return w
}

// comeIn adds Brisa to the running fight and returns her combatant's id.
func (w *lateJoinWorld) comeIn(t *testing.T) string {
	t.Helper()
	res, err := w.master.combat.AddCombatants(t.Context(), rq(&playv1.AddCombatantsRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(),
		Participants: []*playv1.Participant{{CharacterId: w.brisa}},
	}))
	if err != nil {
		t.Fatalf("AddCombatants(a player's character, running fight) error = %v", err)
	}
	return w.world.combatantOf(res.Msg.GetEncounter(), w.brisa).GetId()
}

// readAll is what p reads of the fight: the combat and the log.
func (w *lateJoinWorld) readAll(t *testing.T, p *person) string {
	t.Helper()
	return plain(t, w.encounterOf(p)) + "\n" + plain(t, w.logOf(p))
}

func (w *lateJoinWorld) roll(p *person, id string) error {
	_, err := p.combat.SubmitInitiative(w.t.Context(), rq(&playv1.SubmitInitiativeRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: id, IdempotencyKey: newKey(),
		Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: 15},
	}))
	return err
}

// reads is what the newcomer, another player and the table screen read at one moment, by name.
func (w *lateJoinWorld) reads(t *testing.T, when, id string, out map[string]string) {
	t.Helper()
	out[when+": Duda"] = w.readAll(t, w.duda)
	out[when+": Ana"] = w.readAll(t, w.ana)
	out[when+": Duda's options"] = plain(t, must(w.duda.combat.GetTurnOptions(t.Context(), rq(&playv1.GetTurnOptionsRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: id,
	}))))
	out[when+": the table screen"] = plain(t, must(w.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))))
	_, err := w.duda.combat.EndTurn(t.Context(), rq(&playv1.EndTurnRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: id}))
	out[when+": Duda ends a turn"] = lateRefusal(err)
	out[when+": Ana rolls for Brisa"] = lateRefusal(w.roll(w.ana, id))
}

func lateRefusal(err error) string {
	if err == nil {
		return "accepted"
	}
	return err.Error()
}

// wantAsAPartyMember: Ana reads of the newcomer's initiative what she reads of Toren's, another of the party.
func (w *lateJoinWorld) wantAsAPartyMember(t *testing.T, id string) {
	t.Helper()
	var mine, theirs *playv1.Combatant
	for _, c := range w.encounterOf(w.ana).GetCombatants() {
		switch c.GetId() {
		case id:
			mine = c
		case w.ids[labelToren]:
			theirs = c
		}
	}
	if mine == nil || theirs == nil {
		t.Fatal("Ana reads no Brisa or no Toren")
	}
	got := []bool{mine.Initiative != nil, mine.InitiativeFace != nil, mine.InitiativeBonus != nil}
	want := []bool{theirs.Initiative != nil, theirs.InitiativeFace != nil, theirs.InitiativeBonus != nil}
	if !slices.Equal(got, want) {
		t.Errorf("Ana reads Brisa's total, d20, bonus as %v; Toren's as %v", got, want)
	}
}

// wantFirstTurnOfItsOwn: the master and the newcomer's player read when its first turn is; another player and the
// table screen do not.
func (w *lateJoinWorld) wantFirstTurnOfItsOwn(t *testing.T, id string) {
	t.Helper()
	for name, tc := range map[string]struct {
		who  *person
		read bool
	}{"the master": {w.master, true}, "Duda": {w.duda, true}, "Ana": {w.ana, false}} {
		for _, c := range w.encounterOf(tc.who).GetCombatants() {
			if c.GetId() == id && (c.GetFirstTurn() != playv1.FirstTurn_FIRST_TURN_UNSPECIFIED) != tc.read {
				t.Errorf("%s reads first_turn = %v, want it set: %v", name, c.GetFirstTurn(), tc.read)
			}
		}
	}
	screen := plain(t, must(w.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))))
	if strings.Contains(screen, "firstTurn") {
		t.Errorf("the table screen reads first_turn: %s", screen)
	}
}

// wantTheScreenToWait: the table screen says of the newcomer alone that she has no initiative yet, until she has one.
func (w *lateJoinWorld) wantTheScreenToWait(t *testing.T, want ...string) {
	t.Helper()
	var got []string
	screen := must(w.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign})))
	for _, c := range screen.GetStage().GetCombat().GetOrder() {
		if c.GetAwaitsInitiative() {
			got = append(got, c.GetName())
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("the table screen waits for the initiative of %v, want %v", got, want)
	}
}

// heardDuring is the kinds of event each player's stream heard during the script, each once.
func (w *lateJoinWorld) heardDuring(t *testing.T, act func()) map[string]string {
	t.Helper()
	w.hints.Settle(t)
	watchers := map[string]*streamWatcher{"Duda": w.watchStream(w.duda), "Ana": w.watchStream(w.ana)}
	act()
	must(w.master.play.EndGameSession(t.Context(), rq(&playv1.EndGameSessionRequest{CampaignId: w.campaign, GameSessionId: w.session})))
	out := map[string]string{}
	for name, sw := range watchers {
		select {
		case <-sw.done:
		case <-time.After(30 * time.Second):
			t.Fatalf("%s's stream did not end", name)
		}
		var kinds []string
		for _, ev := range sw.events {
			if c := eventCase(ev); c != "heartbeat" && c != "ready" {
				kinds = append(kinds, c)
			}
		}
		slices.Sort(kinds)
		out[name+" heard"] = strings.Join(slices.Compact(kinds), ",")
	}
	return out
}

// lateJoinScript runs the join and the roll and returns every text the players and the screen read, ids and times
// replaced.
func lateJoinScript(t *testing.T, hidden bool) map[string]string {
	t.Helper()
	w := newLateJoinWorld(t, hidden)
	out := map[string]string{}
	heard := w.heardDuring(t, func() {
		id := w.comeIn(t)
		w.reads(t, "before the roll", id, out)
		w.wantTheScreenToWait(t, "Brisa")
		if err := w.roll(w.duda, id); err != nil {
			t.Fatalf("Duda's SubmitInitiative() error = %v", err)
		}
		w.reads(t, "after the roll", id, out)
		w.wantTheScreenToWait(t)
		out["a second roll"] = lateRefusal(w.roll(w.duda, id))
		w.wantAsAPartyMember(t, id)
		w.wantFirstTurnOfItsOwn(t, id)
		master := plain(t, w.encounterOf(w.master))
		if !strings.Contains(master, `"initiativeFace":15`) || strings.Contains(master, "hid-Tarde") != hidden {
			t.Errorf("the master reads %s; want the newcomer's d20 and the hidden creature (%v)", master, hidden)
		}
	})
	for name, text := range heard {
		out[name] = text
	}
	for name, text := range out {
		out[name] = normalized(text)
	}
	return out
}

func TestAHiddenCreatureInTheOrderChangesNothingOfALateJoin(t *testing.T) {
	with, without := lateJoinScript(t, true), lateJoinScript(t, false)
	if len(with) != len(without) {
		t.Fatalf("the two worlds read %d and %d texts", len(with), len(without))
	}
	for name, text := range with {
		if text != without[name] {
			t.Errorf("%s: with the hidden creature\n%s\nwithout it\n%s", name, text, without[name])
		}
	}
}

// An NPC everybody sees reads the same with an initiative and without one: to the players and to the table screen the
// order never says that a master's creature has not rolled. The shrub is the last of the order, so its place is the same.
func TestAnNPCWithoutInitiativeReadsAsOneWithIt(t *testing.T) {
	rt := newRollsTableFog(t, false, nil)
	readers := map[string]func() string{
		"Ana":  func() string { return plain(t, rt.encounterOf(rt.ana)) + plain(t, rt.logOf(rt.ana)) },
		"Caio": func() string { return plain(t, rt.encounterOf(rt.caio)) + plain(t, rt.logOf(rt.caio)) },
		"the table screen": func() string {
			return plain(t, must(rt.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: rt.campaign}))))
		},
		"the master": func() string { return plain(t, rt.encounterOf(rt.master)) },
	}
	with := map[string]string{}
	for name, read := range readers {
		with[name] = read()
		if !strings.Contains(with[name], "vis-Arbusto") {
			t.Fatalf("%s does not read the shrub: the row checks nothing\n%s", name, with[name])
		}
	}
	if _, err := rt.pool.Exec(t.Context(), `UPDATE combatants SET initiative = NULL, initiative_face = NULL WHERE id = $1`, rt.ids["Arbusto"]); err != nil {
		t.Fatalf("clear the shrub's initiative: %v", err)
	}
	for name, read := range readers {
		if without := read(); (without == with[name]) == (name == "the master") {
			t.Errorf("%s: with the shrub's initiative\n%s\nwithout it\n%s", name, with[name], without)
		}
	}
}
