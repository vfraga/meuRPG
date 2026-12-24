package leaktest

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Who reads Slow, Fear, Ray of Enfeeblement and Blindness (RN-10, RN-22, #967): of a creature a player sees, the other
// players and the caster's read the label alone; of a hidden creature, or an effect the master hid or gave to the owner
// alone, nothing; the table screen shows no effect of anybody.

type holdRow struct{ spell, label, condition string }

var holdRows = []holdRow{
	{spell: "spell:slow", label: "Lento"},
	{spell: "spell:fear", label: "Amedrontado", condition: "condition:frightened"},
	{spell: "spell:ray-of-enfeeblement", label: "Enfraquecido"},
	{spell: "spell:blindness-deafness", label: "Cego", condition: "condition:blinded"},
}

type holdReader struct {
	name string
	p    *person
}

// holdRowsTable is the fight with Pensantus a caster next to the bandit, Toren who sees it, and the hidden wizard.
func holdRowsTable(t *testing.T) (*rollsTable, []holdReader) {
	t.Helper()
	rt := newRollsTableWith(t, holderSheet)
	rt.encounter = rt.encounterOf(rt.master)
	rt.addWizard(t)
	return rt, []holdReader{{"another player", rt.caio}, {"the caster's player", rt.ana}}
}

// putRow has the row's spell land on the target and returns its effect's id: Blindness is cast (its pick is the cast's),
// the others are put by the master with the caster named.
func (rt *rollsTable) putRow(t *testing.T, row holdRow, caster, target string) string {
	t.Helper()
	if row.condition == "condition:blinded" {
		rt.blind(t, caster, row.condition, target)
	} else {
		must(rt.master.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
			CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: row.spell,
			TargetIds: []string{rt.ids[target]}, CasterId: rt.ids[caster], Concentration: new(false),
		})))
	}
	for _, f := range rt.combatantOf(rt.master, target).GetEffects() {
		if f.GetSourceKey() == row.spell {
			return f.GetId()
		}
	}
	t.Fatalf("the master reads no %s on %s", row.spell, target)
	return ""
}

func (rt *rollsTable) screenText(t *testing.T) string {
	t.Helper()
	return rt.asText(t, must(rt.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: rt.campaign}))))
}

// wantNoEffectOnScreen wants nothing of the row on the table screen, which shows no effect of anybody.
func (rt *rollsTable) wantNoEffectOnScreen(t *testing.T, row holdRow) {
	t.Helper()
	text := rt.screenText(t)
	for _, needle := range []string{row.label, row.spell, row.condition} {
		if needle != "" && strings.Contains(text, needle) {
			t.Errorf("the table screen reads %q", needle)
		}
	}
}

// wantLabel wants the reader to read on the creature the labels given and no card of an effect, and the condition only
// with its label.
func (rt *rollsTable) wantLabel(t *testing.T, r holdReader, row holdRow, target string, labels ...string) {
	t.Helper()
	c := rt.combatantOf(r.p, target)
	var got []string
	for _, l := range c.GetEffectLabels() {
		got = append(got, l.GetTextPt())
	}
	if !slices.Equal(got, labels) || len(c.GetEffects()) != 0 {
		t.Errorf("%s reads on %s the labels %q and %d cards, want %q and none", r.name, target, got, len(c.GetEffects()), labels)
	}
	if len(labels) == 0 && row.condition != "" && slices.Contains(c.GetConditions(), row.condition) {
		t.Errorf("%s reads %q on %s", r.name, row.condition, target)
	}
}

func TestTheOthersReadTheLabelAloneOfAHoldOnACreatureTheySee(t *testing.T) {
	for _, row := range holdRows {
		t.Run(row.spell, func(t *testing.T) {
			rt, readers := holdRowsTable(t)
			rt.standAndTurn(t, labelPens, 3, 4)
			id := rt.putRow(t, row, labelPens, "Bandido")
			for _, r := range readers {
				rt.wantLabel(t, r, row, "Bandido", row.label)
			}
			rt.wantNoEffectOnScreen(t, row)
			for _, v := range []struct {
				visible  bool
				audience playv1.EffectAudience
			}{{false, playv1.EffectAudience_EFFECT_AUDIENCE_ALL}, {true, playv1.EffectAudience_EFFECT_AUDIENCE_OWNER}} {
				must(rt.master.lasting.SetLastingEffectVisibility(t.Context(), rq(&playv1.SetLastingEffectVisibilityRequest{
					CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), EffectId: id, PlayerVisible: v.visible, Audience: v.audience,
				})))
				for _, r := range readers {
					rt.wantLabel(t, r, row, "Bandido")
				}
				rt.wantNoEffectOnScreen(t, row)
			}
		})
	}
}

// combatRead is what a reader has of the combat and its log, without what moves by itself.
func (rt *rollsTable) combatRead(t *testing.T, p *person) any {
	t.Helper()
	var out any
	text := "[" + rt.asText(t, rt.encounterOf(p)) + "," + rt.asText(t, rt.logOf(p)) + "]"
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("read what %s reads: %v", text, err)
	}
	return stripMoving(out)
}

func stripMoving(v any) any {
	switch v := v.(type) {
	case map[string]any:
		delete(v, "revision")
		delete(v, "updatedAt")
		for k, x := range v {
			v[k] = stripMoving(x)
		}
	case []any:
		for i, x := range v {
			v[i] = stripMoving(x)
		}
	}
	return v
}

func TestAHoldOnAHiddenCreatureChangesNothingAPlayerReads(t *testing.T) {
	for _, row := range holdRows {
		t.Run(row.spell, func(t *testing.T) {
			rt, readers := holdRowsTable(t)
			rt.standAndTurn(t, labelWizard, 9, 11)
			before := make([]any, len(readers))
			for i, r := range readers {
				before[i] = rt.combatRead(t, r.p)
			}
			same := func(when string) {
				t.Helper()
				for i, r := range readers {
					if got := rt.combatRead(t, r.p); !reflect.DeepEqual(got, before[i]) {
						t.Errorf("%s reads something else %s:\n%v\nbefore:\n%v", r.name, when, got, before[i])
					}
				}
				rt.wantNoEffectOnScreen(t, row)
			}
			id := rt.putRow(t, row, labelWizard, "EscondidoB")
			same("after the effect landed")
			must(rt.master.lasting.EndLastingEffect(t.Context(), rq(&playv1.EndLastingEffectRequest{
				CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), EffectId: id,
				Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS,
			})))
			same("after it ended")
		})
	}
}

// A hidden Slow still takes 2 off the Dexterity save. A cast's save shows no source of a fixed bonus, so nothing names the
// effect to the player whose character saved; the master reads it on the creature.
func TestAHiddenSlowIsNamedNowhereToTheOneWhoSaved(t *testing.T) {
	rt, _ := holdRowsTable(t)
	rt.standAndTurn(t, labelPens, 4, 6)
	id := rt.putRow(t, holdRows[0], labelWizard, labelToren)
	must(rt.master.lasting.SetLastingEffectVisibility(t.Context(), rq(&playv1.SetLastingEffectVisibilityRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), EffectId: id, Audience: playv1.EffectAudience_EFFECT_AUDIENCE_ALL,
	})))
	rt.dice.ScriptFor(t, 20, 10)
	must(rt.master.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelPens], SpellKey: "spell:acid-splash",
		IdempotencyKey: newKey(), Targets: []*playv1.SpellTarget{{CombatantId: rt.ids[labelToren]}},
	})))
	text := rt.asText(t, rt.logOf(rt.caio)) + rt.asText(t, rt.encounterOf(rt.caio))
	if !strings.Contains(text, "SAVE_OUTCOME_") || strings.Contains(text, "Lento") || strings.Contains(text, "spell:slow") {
		t.Errorf("Toren's player reads of the save: %s", text)
	}
	if !strings.Contains(rt.asText(t, rt.encounterOf(rt.master)), "spell:slow") {
		t.Error("the master reads no Slow: the needle is unreachable")
	}
}
