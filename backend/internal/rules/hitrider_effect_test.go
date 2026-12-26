package rules

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The lasting effect of a hit_rider. The names are invented. The effects are read through JSON, as the content stores them.

const (
	chill  = `"type":"hit_rider","hit_effect":{"modifiers":[{"kind":"attack_disadvantage","except_source":true}],"PlayerLabelPT":"Frio nos Ossos"}`
	daring = `"type":"hit_rider","hit_effect":{"conditions":["condition:frightened"],"visibility":"public"}`
)

func TestAHitRiderLeavesALastingEffect(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, stateOverlay(effectsFromJSON(t,
		`{"type":"hit_rider","forced_move":"push","forced_move_ft":10}`,
		`{`+chill+`,"lasts":"start_of_holder_turn","save_ability":"con","ability":"str"}`,
		`{`+daring+`,"lasts":"end_of_holder_turn"}`,
		`{`+daring+`,"duration_rounds":"3"}`,
	)))
	got := map[string]string{}
	for _, r := range ridersOf(t, Derive(stateBuild(5), c)) {
		got[r.Key] = r.EffectKey + "/" + r.ForcedMove
	}
	want := map[string]string{
		stateFeature: "/push", stateFeature + "#2": stateFeature + "#hit2/",
		stateFeature + "#3": stateFeature + "#hit3/", stateFeature + "#4": stateFeature + "#hit4/",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("riders = %v, want %v", got, want)
	}
	if _, ok := c.CombatEffect(stateFeature); ok {
		t.Error("the push has an effect")
	}
	for n, dur := range map[string]EffectDuration{
		"#hit2": {Kind: EffectDurationUntilStartOfTurnOf, Anchor: EffectAnchorCaster},
		"#hit3": {Kind: EffectDurationUntilEndOfTurnOf, Anchor: EffectAnchorCaster},
		"#hit4": {Kind: EffectDurationRounds, Rounds: 3, Anchor: EffectAnchorCaster},
	} {
		d, ok := c.CombatEffect(stateFeature + n)
		if !ok || d.Duration == nil {
			t.Fatalf("%s: effect = %+v, %v", n, d, ok)
		}
		if *d.Duration != dur || d.Key != stateFeature+n || d.Kind != "feature" || d.NamePT != "Postura Firme" || d.Applies != "all" || d.Concentration {
			t.Errorf("%s: effect = %+v, duration %+v, want %+v", n, d, *d.Duration, dur)
		}
	}
}

func TestAHitRidersEffectHoldsWhatItsRiderGave(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, stateOverlay(effectsFromJSON(t,
		`{`+chill+`,"lasts":"start_of_holder_turn"}`,
		`{`+daring+`,"lasts":"end_of_holder_turn"}`,
	)))
	first, _ := c.CombatEffect(stateFeature + "#hit1")
	want2 := []EffectModifier{{Kind: ModifierAttackDisadvantage, ExceptSource: true}}
	if !reflect.DeepEqual(first.Modifiers, want2) || first.PlayerLabelPT != "Frio nos Ossos" || first.Visibility != EffectVisibilityOwner {
		t.Errorf("effect = %+v", first)
	}
	second, _ := c.CombatEffect(stateFeature + "#hit2")
	if !slices.Equal(second.Conditions, []string{"condition:frightened"}) || second.Visibility != EffectVisibilityPublic {
		t.Errorf("effect = %+v", second)
	}
}

// The key of a rider's effect is found when its entry is archived or off: a running effect keeps its name and clock.
func TestAHitRidersEffectOutlivesItsEntry(t *testing.T) {
	t.Parallel()
	effects := effectsFromJSON(t, `{`+daring+`,"lasts":"end_of_holder_turn"}`)
	archived := stateOverlay(effects)
	archived.Subclasses[0].Archived = true
	off := stateOverlay(effects)
	off.Off = []string{stateSubclass}
	for name, o := range map[string]Overlay{"archived": archived, "off": off} {
		if d, ok := withOverlay(t, o).CombatEffect(stateFeature + "#hit1"); !ok || d.NamePT != "Postura Firme" {
			t.Errorf("%s: effect = %+v, %v", name, d, ok)
		}
	}
}

// The effect of a rider has a key of its own, "<feature>#hit<n>": never the feature's, which its aura and the effect
// of its own use have, so a feature may have all of them.
func TestAHitRidersEffectKeyCollidesWithNone(t *testing.T) {
	t.Parallel()
	for _, k := range loadForTest(t).CombatEffectKeys() {
		if !strings.HasPrefix(k, "effect:") {
			t.Errorf("catalog effect %q could be a rider's key", k)
		}
	}
	use := Effect{Type: "grant_action", Economy: "action", Use: &FeatureUse{Applies: &FeatureApplies{
		Effect: &TableSpellEffect{Modifiers: []EffectModifier{{Kind: ModifierACBonus, Value: 1}}}, EffectRounds: 1,
	}}}
	riders := effectsFromJSON(t, `{`+chill+`,"lasts":"start_of_holder_turn"}`, `{`+daring+`,"lasts":"end_of_holder_turn"}`)
	o := stateOverlay([]Effect{auraEffect(10, chaSaveBonus), use, riders[0], riders[1]})
	o.Strict = []string{stateSubclass}
	c := withOverlay(t, o)
	d := Derive(stateBuild(5), c)
	if len(d.Auras) != 1 || d.Auras[0].Source != stateFeature || d.Auras[0].Def.PlayerLabelPT != "Aura de proteção" {
		t.Errorf("auras = %+v", d.Auras)
	}
	if own, ok := c.CombatSpellEffect(stateFeature); !ok || own.Modifiers[0].Kind != ModifierACBonus {
		t.Errorf("use effect = %+v, %v", own, ok)
	}
	if d, ok := c.CombatEffect(stateFeature); ok && d.PlayerLabelPT == "Frio nos Ossos" {
		t.Errorf("the feature's key answers a rider's effect: %+v", d)
	}
	want := []string{stateFeature + "#hit1", stateFeature + "#hit2"}
	if keys := checkRidersEffects(t, c, ridersOf(t, d)); !slices.Equal(keys, want) {
		t.Errorf("effect keys = %v, want %v", keys, want)
	}
}

// checkRidersEffects checks that each rider's effect is found by its key, has the feature's name and is no spell's,
// and returns the keys.
func checkRidersEffects(t *testing.T, c *Content, riders []riderSheet) (keys []string) {
	t.Helper()
	for _, r := range riders {
		keys = append(keys, r.EffectKey)
		if def, ok := c.CombatEffect(r.EffectKey); !ok || def.Key != r.EffectKey {
			t.Errorf("%s: effect = %+v, %v", r.EffectKey, def, ok)
		}
		if _, ok := c.CombatSpellEffect(r.EffectKey); ok {
			t.Errorf("%s: the hit effect answers as a spell's", r.EffectKey)
		}
		if got := c.NamePT(r.EffectKey); got != "Postura Firme" {
			t.Errorf("name of %s = %q, want the feature's", r.EffectKey, got)
		}
	}
	return keys
}

// What only an aura reads is refused in a hit's effect: nothing would work the number out.
func TestAHitEffectTakesNoValueFromAnAbility(t *testing.T) {
	t.Parallel()
	for name, m := range map[string]string{
		"an ability":   `{"kind":"roll_bonus","applies_to":["attack"],"value_ability":"cha","value_min":1}`,
		"only a floor": `{"kind":"roll_bonus","applies_to":["attack"],"value":1,"value_min":1}`,
	} {
		o := stateOverlay(effectsFromJSON(t, `{"type":"hit_rider","lasts":"end_of_holder_turn","hit_effect":{"modifiers":[`+m+`]}}`))
		o.Strict = []string{stateSubclass}
		_, err := loadForTest(t).With(o)
		var oe *OverlayError
		if !errors.As(err, &oe) || !strings.HasSuffix(oe.Field, ".hit_effect.modifiers[0].value_ability") || oe.Reason != ReasonValue {
			t.Errorf("%s: error = %v, want a refusal at value_ability", name, err)
		}
	}
}

// A hit's effect may slow its target, as the SRD's Ray of Frost does: -5 to -60 ft in steps of 5.
func TestAHitEffectMaySlow(t *testing.T) {
	t.Parallel()
	slow := func(ft int) string {
		return `{"type":"hit_rider","lasts":"end_of_holder_turn","hit_effect":{"modifiers":[{"kind":"speed_add","value":` + strconv.Itoa(ft) + `}]}}`
	}
	for _, ft := range []int{-5, -10, -60, 10, 120} {
		o := stateOverlay(effectsFromJSON(t, slow(ft)))
		o.Strict = []string{stateSubclass}
		c := withOverlay(t, o)
		d, ok := c.CombatEffect(stateFeature + "#hit1")
		if !ok || len(d.Modifiers) != 1 || d.Modifiers[0].Value != ft {
			t.Errorf("%d: effect = %+v, %v", ft, d, ok)
		}
	}
	for _, ft := range []int{0, -7, -65, -125, 125} {
		o := stateOverlay(effectsFromJSON(t, slow(ft)))
		o.Strict = []string{stateSubclass}
		_, err := loadForTest(t).With(o)
		var oe *OverlayError
		if !errors.As(err, &oe) || !strings.HasSuffix(oe.Field, ".hit_effect.modifiers[0].value") {
			t.Errorf("%d: error = %v, want a refusal at value", ft, err)
		}
	}
	_, err := withEffectSpell(t, func(ts *TableSpell) {
		ts.Effect.Modifiers = []EffectModifier{{Kind: ModifierSpeedAdd, Value: -10}}
	})
	var oe *OverlayError
	if !errors.As(err, &oe) || !strings.HasSuffix(oe.Field, ".effect.modifiers[0].value") {
		t.Errorf("a table spell: error = %v, want a refusal at value", err)
	}
	if got := EffectTagsPT([]EffectModifier{{Kind: ModifierSpeedAdd, Value: -10}}); !slices.Equal(got, []string{"Deslocamento −3 m"}) {
		t.Errorf("tags = %q", got)
	}
}

func TestAHitEffectRefusalNamesItsField(t *testing.T) {
	t.Parallel()
	const lasts = `,"lasts":"end_of_holder_turn"`
	effect := func(body string) string { return `{"type":"hit_rider","hit_effect":` + body + lasts + `}` }
	cases := []struct{ name, effect, field string }{
		{"a move and an effect", `{` + daring + `,"forced_move":"push","forced_move_ft":10` + lasts + `}`, ".hit_effect"},
		{"neither", `{"type":"hit_rider"}`, ".forced_move"},
		{"a distance with an effect", `{` + daring + `,"forced_move_ft":10` + lasts + `}`, ".forced_move_ft"},
		{"no end", `{` + daring + `}`, ".lasts"},
		{"two ends", `{` + daring + lasts + `,"duration_rounds":"1"}`, ".lasts"},
		{"an unknown end", `{` + daring + `,"lasts":"one_day"}`, ".lasts"},
		{"a formula of rounds", `{` + daring + `,"duration_rounds":"level()"}`, ".duration_rounds"},
		{"no rounds", `{` + daring + `,"duration_rounds":"0"}`, ".duration_rounds"},
		{"over 100 rounds", `{` + daring + `,"duration_rounds":"101"}`, ".duration_rounds"},
		{"rounds with a sign", `{` + daring + `,"duration_rounds":"+2"}`, ".duration_rounds"},
		{"lasts with a move", `{"type":"hit_rider","forced_move":"push","forced_move_ft":10` + lasts + `}`, ".lasts"},
		{"rounds with a move", `{"type":"hit_rider","forced_move":"push","forced_move_ft":10,"duration_rounds":"1"}`, ".duration_rounds"},
		{"lasts on a note", `{"type":"note","text_pt":"x"` + lasts + `}`, ".lasts"},
		{"an effect on a note", `{"type":"note","text_pt":"x","hit_effect":{"conditions":["condition:prone"]}}`, ".hit_effect"},
		{"rounds on a note", `{"type":"note","text_pt":"x","duration_rounds":"1"}`, ".duration_rounds"},
		{"an empty effect", effect(`{}`), ".hit_effect"},
		{"applies", effect(`{"applies":"failed_save","conditions":["condition:prone"]}`), ".hit_effect.applies"},
		{"applies to all", effect(`{"applies":"all","conditions":["condition:prone"]}`), ".hit_effect.applies"},
		{"an aura", effect(`{"aura":{"radius_ft":10,"affects":"allies"},"conditions":["condition:prone"]}`), ".hit_effect.aura"},
		{"an unknown condition", effect(`{"conditions":["condition:bored"]}`), ".hit_effect.conditions[0]"},
		{"next-hit damage", effect(`{"modifiers":[{"kind":"weapon_hit_damage","trigger":"next_hit","die":6,"dice":1}]}`), ".hit_effect.modifiers[0].kind"},
		{"except_source on another kind", effect(`{"modifiers":[{"kind":"ac_bonus","value":1,"except_source":true}]}`), ".hit_effect.modifiers[0].except_source"},
		{"spell_attacks on another kind", effect(`{"modifiers":[{"kind":"ac_bonus","value":1,"spell_attacks":true}]}`), ".hit_effect.modifiers[0].spell_attacks"},
		{"a long label", effect(`{"conditions":["condition:prone"],"PlayerLabelPT":"` + strings.Repeat("a", 31) + `"}`), ".hit_effect.player_label_pt"},
		{"an unknown audience", effect(`{"conditions":["condition:prone"],"visibility":"all"}`), ".hit_effect.visibility"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := stateOverlay(effectsFromJSON(t, tc.effect))
			o.Strict = []string{stateSubclass}
			_, err := loadForTest(t).With(o)
			var oe *OverlayError
			if !errors.As(err, &oe) {
				t.Fatalf("error = %v, want a refusal", err)
			}
			if want := "subclasses[0].levels[0].features[0].effects[0]" + tc.field; oe.Field != want {
				t.Errorf("error = %v (field %s), want %s", err, oe.Field, want)
			}
		})
	}
}

func TestExceptSourceIsRefusedOnATableSpell(t *testing.T) {
	t.Parallel()
	_, err := withEffectSpell(t, func(ts *TableSpell) {
		ts.Effect.Modifiers = []EffectModifier{{Kind: ModifierAttackDisadvantage, ExceptSource: true}}
	})
	var oe *OverlayError
	if !errors.As(err, &oe) || !strings.HasSuffix(oe.Field, ".effect.modifiers[0].except_source") {
		t.Errorf("error = %v, want a refusal at except_source", err)
	}
}
