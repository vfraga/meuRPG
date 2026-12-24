package leaktest

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The line of a concentration save (RN-10): the spell is named to the master and to the saver's own player,
// whatever the master chose for the name. Anybody else reads the same words for a save passed, kept or
// resisted, and no line for a failed one.

type saveOutcome struct {
	name           string
	face           int32
	keep, resisted bool
}

var (
	savePassed   = saveOutcome{name: "passed", face: 20}
	saveFailed   = saveOutcome{name: "failed", face: 1}
	saveKept     = saveOutcome{name: "kept", keep: true}
	saveResisted = saveOutcome{name: "resisted", face: 1, resisted: true}
)

// hurtAndSave has the bandit damage the subject, who concentrates on Teia, and answers the save.
func (n *nameTable) hurtAndSave(t *testing.T, subject, attacker *playv1.Combatant, by *person, o saveOutcome) {
	t.Helper()
	w := n.w
	n.bandit = subject.GetId()
	n.concentrate(t, teiaKey)
	// The hit is on the subject, whoever it is. On an NPC the roll lands at once and the save it asks holds the master too;
	// on a player's character the damage waits for the master to apply it. Either way a 20 passes the save and a 1 fails it.
	blow := w.banditsBlow(subject, attacker)
	win := windowOfKind(w.master, w, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	if win == nil {
		w.applyBlow(blow, 2*saveDCConcentration)
		win = windowOfKind(w.master, w, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	}
	if win == nil {
		t.Fatal("the damage asks no concentration save")
	}
	req := &playv1.ResolveConcentrationSaveRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), WindowId: win.GetId(), IdempotencyKey: newKey(), UseLegendaryResistance: o.resisted,
		Roll: &playv1.ResolveConcentrationSaveRequest_D20Face{D20Face: o.face},
	}
	if o.keep {
		by, req.Roll = w.master, &playv1.ResolveConcentrationSaveRequest_Keep{Keep: true}
	}
	res := must(by.combat.ResolveConcentrationSave(t.Context(), rq(req)))
	if res.GetResult().GetKept() != (o != saveFailed) {
		t.Fatalf("the save %s = %v", o.name, res.GetResult())
	}
}

// storeSpell writes the spell in place of the other wherever the save left it.
func (n *nameTable) storeSpell(t *testing.T, from, to string) {
	t.Helper()
	ctx := t.Context()
	if _, err := n.w.pool.Exec(ctx, `UPDATE combatants SET concentration_spell = $2 WHERE id = $1 AND concentration_spell IS NOT NULL`, n.bandit, to); err != nil {
		t.Fatalf("switch the concentration: %v", err)
	}
	tag, err := n.w.pool.Exec(ctx, `UPDATE session_events SET payload = jsonb_set(payload, '{reaction,spell}', to_jsonb($2::text)) WHERE payload->'reaction'->>'spell' = $1`, from, to)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("switch the saved spell: %v, %d rows", err, tag.RowsAffected())
	}
	for _, field := range []string{"conc_before", "conc_ended"} {
		if _, err := n.w.pool.Exec(ctx, `UPDATE session_events SET payload = jsonb_set(payload, ARRAY[$3], to_jsonb($2::text)) WHERE payload->>$3 = $1`, from, to, field); err != nil {
			t.Fatalf("switch %s: %v", field, err)
		}
	}
}

// saveLines are the lines of the reactions in a reader's log.
func saveLines(got []proto.Message) []string {
	var out []string
	for _, r := range got[2].(*playv1.ListCombatLogResponse).GetRounds() {
		for _, e := range r.GetEntries() {
			if e.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_REACTION_WINDOW {
				out = append(out, e.GetReactionTextPt())
			}
		}
	}
	return out
}

// compareSave reads the save with each of the two spells, with the name of the concentration shown to
// everyone and not shown. owner is the saver's own player, nil for an NPC's.
func (n *nameTable) compareSave(t *testing.T, label string, owner *person, o saveOutcome) {
	t.Helper()
	w := n.w
	for _, seen := range []bool{false, true} {
		n.choose(seen)
		web := n.reads(t)
		n.storeSpell(t, teiaKey, paralyzeKey)
		hold := n.reads(t)
		n.storeSpell(t, paralyzeKey, teiaKey)
		for p, who := range map[*person]string{w.master: "the master", w.ana: "Ana", w.caio: "Caio"} {
			step := o.name + ", shown " + map[bool]string{true: "yes", false: "no"}[seen] + ": " + who
			if p == w.master || p == owner {
				wantNamedSave(t, step, web[p], teiaPt)
				wantNamedSave(t, step, hold[p], paralyzePt)
				continue
			}
			wantUnnamedSave(t, step, web[p], label, o)
			if seen { // the rest of the answers names the spell to whom it is shown
				sameAnswers(t, step, who, web[p][2:3], hold[p][2:3])
			} else {
				sameAnswers(t, step, who, web[p], hold[p])
			}
		}
		if !seen {
			sameAnswers(t, o.name, "the table screen", web[nil], hold[nil])
		}
	}
}

func wantNamedSave(t *testing.T, step string, got []proto.Message, spell string) {
	t.Helper()
	if lines := saveLines(got); len(lines) != 1 || !strings.Contains(lines[0], " em "+spell) {
		t.Errorf("%s reads the lines %q, want one naming %q", step, lines, spell)
	}
}

func wantUnnamedSave(t *testing.T, step string, got []proto.Message, label string, o saveOutcome) {
	t.Helper()
	want := []string{label + " manteve a concentração."}
	if o == saveFailed {
		want = nil
	}
	if lines := saveLines(got); strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s reads the lines %q, want %q", step, lines, want)
	}
	body, err := protojson.Marshal(got[2])
	if err != nil {
		t.Fatalf("marshal the log: %v", err)
	}
	for _, word := range []string{teiaPt, teiaKey, paralyzePt, paralyzeKey} {
		if contains(body, word) {
			t.Errorf("%s reads %q in the log: %s", step, word, body)
		}
	}
}

func TestRN10_TheLineOfAnEnemysConcentrationSaveNamesNoSpellToAPlayer(t *testing.T) {
	for _, o := range []saveOutcome{savePassed, saveKept, saveResisted, saveFailed} {
		t.Run(o.name, func(t *testing.T) {
			n := newNameTable(t)
			w := n.w
			w.withoutFog()
			attacker := w.combatant(w.bandit)
			e, enemy := w.addMonsterWithATotalOfItsOwn("monster:vampire-vampire", "Vampiro", false)
			w.placeForced(w.master, e.GetId(), placement{enemy.GetId(), 13, 13})
			w.passTurnsTo(attacker.GetId())
			n.own[w.master] = enemy.GetId()
			n.hurtAndSave(t, enemy, attacker, w.master, o)
			n.compareSave(t, enemy.GetLabel(), nil, o)
		})
	}
}

func TestRN10_TheLineOfAnAllysConcentrationSaveNamesItsSpellToItsOwnPlayerAlone(t *testing.T) {
	for _, o := range []saveOutcome{savePassed, saveKept, saveFailed} {
		t.Run(o.name, func(t *testing.T) {
			n := newNameTable(t)
			w := n.w
			w.withoutFog()
			toren, attacker := w.banditsTurn()
			n.own[w.master] = toren.GetId()
			n.hurtAndSave(t, toren, attacker, w.caio, o)
			n.compareSave(t, toren.GetLabel(), w.caio, o)
		})
	}
}
