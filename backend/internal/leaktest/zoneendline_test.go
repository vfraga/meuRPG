package leaktest

import (
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The line of an area's end is judged by its owner (RN-10): with the owner hidden, the players read what they read of an area
// that ended with its owner already hidden, and the master's line is marked hidden. Taking the owner out of the combat changes
// no line (#1909): each reader's are the ones of right before the removal, and an end written while the owner was hidden stays
// out of the players' log and off the table screen.

// areaOwner is an NPC wizard with the two concentration areas of the rows, its turns in a fixed order.
var areaOwner = &hiddenCaster{level: 5, spells: []string{"spell:fog-cloud", "spell:web"}, fixedOrder: true}

// The areas stand south of every combatant, so none hides the owner from a player.
const endLineCol, endLineRow = 9, 13

// areaEnd is one way an area ends: prepare leaves the table one call from the end, and end makes that call.
type areaEnd struct {
	name    string
	prepare func(z *zoneTable, zoneID string)
	end     func(z *zoneTable, zoneID string)
}

var areaEnds = []areaEnd{
	{"the concentration", func(*zoneTable, string) {}, func(z *zoneTable, _ string) {
		must(z.master.combat.SetCombatantConditions(z.t.Context(), rq(&playv1.SetCombatantConditionsRequest{
			CampaignId: z.campaign, EncounterId: z.enc.GetId(), CombatantId: z.casterC, EndConcentration: true, IdempotencyKey: newKey(),
		})))
	}},
	{"another spell", func(z *zoneTable, _ string) {
		z.untilTurn(z.foeC)
		z.untilTurn(z.casterC)
	}, func(z *zoneTable, _ string) {
		z.cast(z.master, z.casterC, "spell:web", 2, endLineCol, endLineRow)
	}},
	{"the time", func(z *zoneTable, zoneID string) {
		if _, err := z.pool.Exec(z.t.Context(), `UPDATE spell_zones SET ends_round = 2 WHERE id = $1`, zoneID); err != nil {
			z.t.Fatalf("set the area's last round: %v", err)
		}
		z.untilTurn(z.warlockC)
	}, func(z *zoneTable, _ string) { z.untilTurn(z.casterC) }},
	{"the master", func(*zoneTable, string) {}, func(z *zoneTable, zoneID string) { z.endArea(z.enc.GetId(), zoneID) }},
}

func TestRN10_TheLineOfAnAreasEndIsJudgedByItsOwner(t *testing.T) {
	for _, e := range areaEnds {
		t.Run(e.name, func(t *testing.T) {
			wantAreaReads(t, "the owner hidden", areaEndReads(t, e, false), areaEndReads(t, e, true))
		})
	}
}

func wantAreaReads(t *testing.T, row string, got, want map[string]string) {
	t.Helper()
	for reader, w := range want {
		if got[reader] != w {
			t.Errorf("%s: %s reads\n%s\nwant\n%s", row, reader, got[reader], w)
		}
	}
}

// areaEndReads ends the owner's cloud, with the owner hidden before the end or after it, and answers what the players
// read with the owner hidden. Then the master shows the owner again and takes it out, which changes no reader's lines.
func areaEndReads(t *testing.T, e areaEnd, hiddenFirst bool) (hidden map[string]string) {
	t.Helper()
	z := newZoneTableOf(t, areaOwner)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%v", r)
		}
	}()
	z.setHidden(z.casterC, false)
	z.untilTurn(z.casterC)
	zoneID := z.cast(z.master, z.casterC, "spell:fog-cloud", 1, endLineCol, endLineRow).GetEncounter().GetZones()[0].GetId()
	e.prepare(z, zoneID)
	since := map[*person]int64{}
	for _, p := range []*person{z.ana, z.caio} {
		since[p] = z.combatLog(p, 0).GetLastSeq()
	}
	untold := z.linesOfEach(false)
	needles := []string{z.casterName, z.caster.GetId(), z.casterC, zoneID}
	if hiddenFirst {
		z.setHidden(z.casterC, true)
		e.end(z, zoneID)
	} else {
		e.end(z, zoneID)
		z.wantEndLineNamed()
		z.setHidden(z.casterC, true)
	}
	z.wantEndLineMarkedHidden("hidden")
	hidden = z.areaReads(since, needles)
	z.setHidden(z.casterC, false)
	before := z.linesOfEach(false)
	if hiddenFirst { // the private half: what was written while the owner was hidden is told to nobody after it
		for _, who := range []string{z.ana.name, z.caio.name, screenReader} {
			wantSameLines(t, who+", once the owner is shown,", untold[who], before[who])
		}
	} else {
		z.wantEndLineNamed()
	}
	must(z.master.combat.RemoveCombatant(t.Context(), rq(&playv1.RemoveCombatantRequest{
		CampaignId: z.campaign, EncounterId: z.enc.GetId(), CombatantId: z.casterC, IdempotencyKey: newKey(),
	})))
	for who, after := range z.linesOfEach(true) {
		wantSameLines(t, who, before[who], after)
	}
	return hidden
}

// linesOfEach are the lines of the players, the master and the table screen; with left, the one that says the owner left is
// taken out, which the table screen does not have.
func (z *zoneTable) linesOfEach(left bool) map[string]string {
	z.t.Helper()
	out := map[string]string{screenReader: strings.Join(z.tableScreen().GetStage().GetCombat().GetLog(), "\n")}
	for _, p := range []*person{z.ana, z.caio, z.master} {
		log := z.combatLog(p, 0)
		if left {
			takeOutLeft(z.t, p.name, log, z.casterName, p == z.master)
		}
		out[p.name] = linesOf(z.t, log)
	}
	return out
}

func (z *zoneTable) setHidden(combatantID string, hidden bool) {
	must(z.master.combat.SetCombatantHidden(z.t.Context(), rq(&playv1.SetCombatantHiddenRequest{
		CampaignId: z.campaign, EncounterId: z.enc.GetId(), CombatantId: combatantID, IdempotencyKey: newKey(), Hidden: hidden,
	})))
}

func (z *zoneTable) combatLog(p *person, sinceSeq int64) *playv1.ListCombatLogResponse {
	return must(p.combat.ListCombatLog(z.t.Context(), rq(&playv1.ListCombatLogRequest{CampaignId: z.campaign, EncounterId: z.enc.GetId(), SinceSeq: sinceSeq})))
}

// effectLines are the lines of an effect or of an area in the person's log.
func (z *zoneTable) effectLines(p *person) []*playv1.CombatLogEntry {
	var out []*playv1.CombatLogEntry
	for _, r := range z.combatLog(p, 0).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_EFFECT {
				out = append(out, en)
			}
		}
	}
	return out
}

// wantEndLineNamed is the positive control: each player reads the end's line with the owner's name.
func (z *zoneTable) wantEndLineNamed() {
	z.t.Helper()
	for _, p := range []*person{z.ana, z.caio} {
		if got := z.effectLines(p); len(got) != 1 || got[0].GetActorLabel() == "" || !strings.Contains(jsonOf(got[0]), z.casterName) {
			z.t.Fatalf("%s reads the lines %v, want the end's line with the owner's name", p.name, got)
		}
	}
}

func (z *zoneTable) wantEndLineMarkedHidden(row string) {
	z.t.Helper()
	if got := z.effectLines(z.master); len(got) != 1 || !got[0].GetHidden() {
		z.t.Errorf("with the owner %s, the master reads the lines %v, want one marked hidden", row, got)
	}
}

const screenReader = "the table screen"

// areaReads are the whole log, the log since the number read before the end, and the table screen, with the ids, the
// times and the counters set aside. None of them holds a needle.
func (z *zoneTable) areaReads(since map[*person]int64, needles []string) map[string]string {
	z.t.Helper()
	out := map[string]string{screenReader: z.areaRead(screenReader, jsonOf(z.tableScreen()), needles)}
	for _, p := range []*person{z.ana, z.caio} {
		for what, seq := range map[string]int64{"'s log": 0, "'s log since": since[p]} {
			out[p.name+what] = z.areaRead(p.name+what, jsonOf(z.combatLog(p, seq)), needles)
		}
	}
	return out
}

func (z *zoneTable) tableScreen() *playv1.GetTableScreenResponse {
	return must(z.master.screen.GetTableScreen(z.t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: z.campaign})))
}

func (z *zoneTable) areaRead(reader, text string, needles []string) string {
	z.t.Helper()
	symbols := strings.NewReplacer(z.wizardC, "<wizard>", z.warlockC, "<warlock>", z.foeC, "<foe>", z.casterC, "<owner>")
	requireClean(z.t, reader, "after the end of the area", text, needles)
	return normalizeRead(screenRevision.ReplaceAllString(effCounters.ReplaceAllString(symbols.Replace(text), ""), ""))
}
