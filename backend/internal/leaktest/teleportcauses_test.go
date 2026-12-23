package leaktest

import (
	"fmt"
	"strings"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The causes of a failed teleport against one another (RN-10): a creature the players do not see on the square, and a
// wall put there after the cast was made. A creature that has Counterspell stands beside the caster, so each cast waits
// and is judged when it takes place, on a map without fog.

// causeTable is one of the two tables: what differs is where the hidden creature stands and whether a wall is painted.
type causeTable struct {
	*teleportWorld
	caster     string
	wall       bool
	read       map[string]*strings.Builder // Ana, Caio, screen
	masterText strings.Builder
}

const causeCol, causeRow = 9, 7

func newCauseTable(t *testing.T, wall bool) *causeTable {
	t.Helper()
	q := &quietSaveTable{w: quietSaveWorld(t)}
	w, ctx := q.w, t.Context()
	m := w.master
	spells := []string{teleportSpell}
	wizard := must(w.ana.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8},
			RaceKey:    "race:gnome", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 3}},
			KnownSpellKeys: spells, PreparedSpellKeys: spells,
		}}},
	}))).GetCharacter()
	toren := w.pc(w.caio, "Toren", "race:human")
	creature, _ := w.npc("cause-creature", &charactersv1.BasicSheet{HitPointsMax: 40, ArmorClass: 12, SpeedFt: 30})
	shown, hidden := false, true
	q.encounter = must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: w.secrets.public("cause-encounter"),
		Participants: []*playv1.Participant{{CharacterId: wizard.GetId()}, {CharacterId: toren.GetId()}, {CharacterId: creature.GetId(), Hidden: &hidden}},
	}))).GetEncounter().GetId()
	must(m.combat.AddMonsters(ctx, rq(&playv1.AddMonstersRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, CreatureKey: "monster:mage", Count: 1, Name: "Mago", Hidden: &shown, IdempotencyKey: newKey(),
	})))
	for _, c := range q.read().GetCombatants() {
		col, row := int32(12), int32(8) // the mage
		switch c.GetCharacterId() {
		case wizard.GetId():
			q.caster, col = c.GetId(), 9
		case toren.GetId():
			col, row = 2, 9
		case creature.GetId():
			col, row = causeCol, causeRow
			if wall {
				col, row = 15, 12
			}
		}
		q.enter(t, c, col, row)
	}
	w.pinNPCInitiatives(q.encounter)
	q.begin(t)
	w.encounter = q.read()
	w.chooseScreen(t, must(m.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))).GetChoiceRevision(), false, playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT)
	ct := &causeTable{teleportWorld: &teleportWorld{world: w}, caster: q.caster, wall: wall, read: map[string]*strings.Builder{"Ana": {}, "Caio": {}, "screen": {}}}
	for _, p := range []*person{w.master, w.ana, w.caio} {
		ct.streams = append(ct.streams, w.watchStream(p))
	}
	return ct
}

// setWall paints or takes away the wall on the square, on the table that has it.
func (ct *causeTable) setWall(value int32) {
	if ct.wall {
		ct.paint(ct.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, value, [][2]int32{{causeCol, causeRow}})
	}
}

// judged has the master pass the Counterspell of the cast that waits, with the wall there on the table that has it, and
// keeps what the stream told each player.
func (ct *causeTable) judged(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	window := ""
	for _, rw := range must(ct.master.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: ct.campaign}))).GetEncounter().GetReactionWindows() {
		if rw.GetKind() == playv1.ReactionKind_REACTION_KIND_COUNTERSPELL {
			window = rw.GetId()
		}
	}
	if window == "" {
		t.Fatal("the cast does not wait for a Counterspell")
	}
	ct.setWall(1)
	from := ct.mark()
	must(ct.master.combat.AnswerReaction(ctx, rq(&playv1.AnswerReactionRequest{
		CampaignId: ct.campaign, EncounterId: ct.encounter.GetId(), WindowId: window, Answer: playv1.ReactionChoice_REACTION_CHOICE_PASS, IdempotencyKey: newKey(),
	})))
	ct.keep(from)
	ct.setWall(0)
}

// mark settles the streams and says how much each has heard.
func (ct *causeTable) mark() [3]int {
	ct.settle(ct.streams...)
	return [3]int{ct.streams[0].count(), ct.streams[1].count(), ct.streams[2].count()}
}

// keep writes down the events each player's stream was told since mark.
func (ct *causeTable) keep(from [3]int) {
	ct.settle(ct.streams...)
	for i, name := range []string{"Ana", "Caio"} {
		for _, ev := range ct.streams[i+1].since(from[i+1]) {
			if c := eventCase(ev); c != "heartbeat" {
				fmt.Fprintln(ct.read[name], "event", c)
			}
		}
	}
}

// readAll keeps what each player and the table screen read now.
func (ct *causeTable) readAll(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	e := ct.encounter.GetId()
	for _, p := range []struct {
		name string
		who  *person
	}{{"Ana", ct.ana}, {"Caio", ct.caio}} {
		b := ct.read[p.name]
		fmt.Fprintln(b, jsonOf(must(p.who.combat.ListCombatLog(ctx, rq(&playv1.ListCombatLogRequest{CampaignId: ct.campaign, EncounterId: e})))))
		fight := must(p.who.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: ct.campaign}))).GetEncounter()
		fmt.Fprintln(b, jsonOf(fight))
		for _, c := range fight.GetCombatants() {
			if c.GetMine() {
				fmt.Fprintln(b, answered(p.who.combat.GetTurnOptions(ctx, rq(&playv1.GetTurnOptionsRequest{CampaignId: ct.campaign, EncounterId: e, CombatantId: c.GetId()}))))
			}
		}
	}
	fmt.Fprintln(ct.read["screen"], jsonOf(must(ct.master.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: ct.campaign})))))
	fmt.Fprintln(&ct.masterText, jsonOf(must(ct.master.combat.ListCombatLog(ctx, rq(&playv1.ListCombatLogRequest{CampaignId: ct.campaign, EncounterId: e})))))
}

// run casts, judges and reads, then casts onto the same square again with the bonus action back.
func (ct *causeTable) run(t *testing.T) map[string]string {
	t.Helper()
	ctx := t.Context()
	req := &playv1.CastSpellRequest{
		CampaignId: ct.campaign, EncounterId: ct.encounter.GetId(), CasterId: ct.caster, SpellKey: teleportSpell,
		Slot: &playv1.SpellSlot{Level: 2}, Destination: &playv1.SpellOrigin{Col: causeCol, Row: causeRow}, IdempotencyKey: newKey(),
	}
	// The events of each call are kept too: a hint sent at the cast may depend on the cause as much as one of the answer.
	from := ct.mark()
	fmt.Fprintln(ct.read["Ana"], answered(ct.ana.combat.CastSpell(ctx, rq(req))))
	ct.keep(from)
	ct.judged(t)
	from = ct.mark()
	fmt.Fprintln(ct.read["Ana"], answered(ct.ana.combat.CastSpell(ctx, rq(req)))) // the retry
	ct.keep(from)
	ct.readAll(t)
	from = ct.mark()
	later, laterErr := ct.later(t, req)
	if later == nil {
		t.Fatalf("the later cast is refused: %s", laterErr)
	}
	fmt.Fprintln(ct.read["Ana"], jsonOf(later))
	ct.keep(from)
	ct.judged(t)
	ct.readAll(t)
	out := map[string]string{}
	for name, b := range ct.read {
		out[name] = normalizeRead(readRevision.ReplaceAllString(b.String(), `"revision":0`))
	}
	return out
}

func TestRN10_ATeleportThatFailsReadsTheSameForAHiddenCreatureAndAnUnknownWall(t *testing.T) {
	t.Parallel()
	causes := map[bool]string{false: "Havia uma criatura no espaço escolhido.", true: "Havia uma parede no espaço escolhido."}
	reads := map[bool]map[string]string{}
	for _, wall := range []bool{false, true} {
		ct := newCauseTable(t, wall)
		reads[wall] = ct.run(t)
		// The positive control: the master reads each cause.
		if !strings.Contains(ct.masterText.String(), causes[wall]) {
			t.Errorf("the master's log does not read %q", causes[wall])
		}
		for name, got := range reads[wall] {
			if strings.Contains(got, causes[wall]) || strings.Contains(got, "failedWhy") {
				t.Errorf("%s reads the cause %q", name, causes[wall])
			}
		}
		if !strings.Contains(reads[wall]["screen"], "a magia falhou") {
			t.Errorf("the table screen does not say that the spell failed: %s", reads[wall]["screen"])
		}
	}
	sameReads(t, reads[false], reads[true], "of a hidden creature and of an unknown wall")
}
