package leaktest

import (
	"slices"
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master ends something hidden in a running fight and takes the end back with "Desfazer": the players read, and
// their streams hear, what they do in a world where there was nothing to end (RN-10, #2139).

// hiddenEnd is one thing hidden from the players and the press that ends it.
type hiddenEnd struct {
	opts  effOptions
	add   func(z *effTable) (effectID string) // the master's effect nobody else reads
	press func(z *effTable, effectID string)
	told  [2]bool // Ana, Caio: who sees the creature the effect is on, and so hears that the combat changed
}

// addHidden puts an effect of the catalog, hidden from the players, on the target.
func (z *effTable) addHidden(key, target, caster string, kind playv1.EffectDurationKind) string {
	z.t.Helper()
	req := &playv1.AddLastingEffectRequest{
		CampaignId: z.campaign, EncounterId: z.enc.GetId(), IdempotencyKey: newKey(), CatalogKey: key, TargetIds: []string{z.ids[target]},
		PlayerVisible: new(false), Audience: playv1.EffectAudience_EFFECT_AUDIENCE_ALL,
		Duration: &playv1.EffectDurationChoice{Kind: kind},
	}
	if kind == playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS {
		req.Duration.Rounds, req.Duration.AnchorCombatantId = 10, z.ids["ana"]
	}
	if caster != "" {
		req.CasterId = z.ids[caster]
	}
	must(z.master.lasting.AddLastingEffect(z.t.Context(), rq(req)))
	held := must(z.master.lasting.ListLastingEffects(z.t.Context(), rq(&playv1.ListLastingEffectsRequest{CampaignId: z.campaign, EncounterId: z.enc.GetId()}))).GetEffects()
	i := slices.IndexFunc(held, func(f *playv1.LastingEffect) bool { return f.GetSourceKey() == key })
	if i < 0 {
		z.t.Fatalf("%s on %s made no effect", key, target)
	}
	return held[i].GetId()
}

// pressAndUndo presses, and takes the press back with "Desfazer", which must offer it.
func (z *effTable) pressAndUndo(t *testing.T, press func()) {
	t.Helper()
	prior := z.log(z.master).GetUndoableEventId()
	press()
	if got := z.log(z.master).GetUndoableEventId(); got == "" || got == prior {
		t.Fatalf("after the press the master is offered %q (before it, %q), want the press", got, prior)
	}
	z.undoLast()
}

// hiddenEndReads is what the players read and heard in a world with the hidden effect, where the master goes as far as
// steps does, or in one with no effect at all (steps is nil).
func hiddenEndReads(t *testing.T, row hiddenEnd, steps func(z *effTable, effectID string)) (got removalReads) {
	t.Helper()
	z := newEffTableWith(t, row.opts)
	z.tableScreenOfTheCombat(t)
	var id string
	if steps != nil {
		id = row.add(z)
	}
	since := map[*person]int64{z.ana: z.log(z.ana).GetLastSeq(), z.caio: z.log(z.caio).GetLastSeq()}
	got.unshown = map[string]string{}
	got.heard = z.heardRemoving(t, func() {
		if steps != nil {
			steps(z, id)
		}
		z.playersAnswers(t, since, got.unshown)
	})
	return got
}

// wholeCycle ends the hidden effect and takes the end back.
func (row hiddenEnd) wholeCycle(t *testing.T) func(z *effTable, id string) {
	t.Helper()
	return func(z *effTable, id string) { z.pressAndUndo(t, func() { row.press(z, id) }) }
}

func pressEndOfEffect(scope playv1.EffectEndScope) func(z *effTable, id string) {
	return func(z *effTable, id string) {
		must(z.master.lasting.EndLastingEffect(z.t.Context(), rq(&playv1.EndLastingEffectRequest{
			CampaignId: z.campaign, EncounterId: z.enc.GetId(), IdempotencyKey: newKey(), EffectId: id, Scope: scope,
		})))
	}
}

func TestTheEndOfAHiddenEffectAndItsUndoReadLikeNothingToThePlayers(t *testing.T) {
	t.Parallel()
	const key = "spell:longstrider"
	rounds, held := playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, playv1.EffectDurationKind_EFFECT_DURATION_KIND_CONCENTRATION
	fixed, hidden := effOptions{fixedOrder: true}, effOptions{fixedOrder: true, hideB: true}
	open := effOptions{fixedOrder: true, noFog: true}
	onA := func(z *effTable) string { return z.addHidden(key, "A", "", rounds) }
	heldA := func(z *effTable) string { return z.addHidden("spell:hold-person", "A", "", rounds) } // its condition is the master's to read
	ofB := func(z *effTable) string { return z.addHidden("spell:bless", "B", "B", held) }
	// A condition marked by hand on a creature no player sees, on a map with no fog.
	unseen := effOptions{fixedOrder: true, hideB: true, noFog: true}
	// Who sees the creature: Ana alone sees A on the fog map, both with no fog, and nobody a hidden one.
	nobody, ana, both := [2]bool{}, [2]bool{true, false}, [2]bool{true, true}
	marked := func(z *effTable) string {
		must(z.master.combat.SetCombatantConditions(z.t.Context(), rq(&playv1.SetCombatantConditionsRequest{
			CampaignId: z.campaign, EncounterId: z.enc.GetId(), CombatantId: z.ids["B"], IdempotencyKey: newKey(),
			Conditions: &playv1.ConditionList{Keys: []string{"condition:poisoned"}},
		})))
		return "loose:" + z.ids["B"] + ":condition:poisoned"
	}
	for name, row := range map[string]hiddenEnd{
		"Encerrar, a condition marked by hand":    {unseen, marked, pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_THIS), nobody},
		"Encerrar, a hidden effect":               {fixed, onA, pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_THIS), ana},
		"Encerrar, a hidden effect's condition":   {open, heldA, pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_THIS), both},
		"Encerrar, a hidden caster's":             {hidden, ofB, pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_THIS), nobody},
		"Encerrar a hidden caster's whole effect": {hidden, ofB, pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_CONCENTRATION_GROUP), nobody},
		"Tirar de um alvo, a hidden effect": {fixed, onA, func(z *effTable, id string) {
			must(z.master.lasting.RemoveEffectTarget(z.t.Context(), rq(&playv1.RemoveEffectTargetRequest{
				CampaignId: z.campaign, EncounterId: z.enc.GetId(), IdempotencyKey: newKey(), EffectId: id, CombatantId: z.ids["A"],
			})))
		}, ana},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			touched, untouched := hiddenEndReads(t, row, row.wholeCycle(t)), hiddenEndReads(t, row, nil)
			wantSameRemovalReads(t, "after the end and its undo", touched.unshown, untouched.unshown)
			for i, got := range touched.heard {
				switch {
				case row.told[i]:
					toldMore(t, "the end and its undo", got, untouched.heard[i])
				case got != untouched.heard[i]:
					t.Errorf("player %d heard %q, want %q", i, got, untouched.heard[i])
				}
			}
		})
	}
}

// toldMore requires that the player heard more in told than in quiet, and only that the combat changed.
func toldMore(t *testing.T, when, told, quiet string) {
	t.Helper()
	if withoutRoster(told) != withoutRoster(quiet) || len(strings.Fields(told)) <= len(strings.Fields(quiet)) {
		t.Errorf("%s: a player heard %q, want %q and that the combat changed", when, told, quiet)
	}
}

// A hidden effect on a player's character: the end and its undo are told to that player, whose numbers they change, and
// the other player, who reads no difference, hears and reads what a table with no effect does.
func TestTheEndOfAHiddenEffectOnACharacterAndItsUndoAreToldToItsPlayerAlone(t *testing.T) {
	t.Parallel()
	row := hiddenEnd{
		effOptions{fixedOrder: true, noFog: true},
		func(z *effTable) string {
			return z.addHidden("spell:shield-of-faith", "ana", "", playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS)
		},
		pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_THIS),
		[2]bool{true, false},
	}
	quiet, pressed, undone := hiddenEndReads(t, row, nil), hiddenEndReads(t, row, row.press), hiddenEndReads(t, row, row.wholeCycle(t))
	toldMore(t, "the press", pressed.heard[0], quiet.heard[0])
	toldMore(t, "the undo", undone.heard[0], pressed.heard[0])
	for when, got := range map[string]removalReads{"the press": pressed, "the undo": undone} {
		if got.heard[1] != quiet.heard[1] {
			t.Errorf("%s: the other player heard %q, want %q", when, got.heard[1], quiet.heard[1])
		}
		for what, want := range quiet.unshown {
			if strings.HasPrefix(what, "caio") && got.unshown[what] != want {
				t.Errorf("%s: %s = %s, want %s", when, what, got.unshown[what], want)
			}
		}
	}
}

// hiddenAreaReads is what each player reads and hears in a fight with a hidden caster who casts a Moonbeam out of their
// sight, which the master ends and takes back, or who casts nothing.
func hiddenAreaReads(t *testing.T, acts bool) (reads map[string]string, heard map[string][]string) {
	t.Helper()
	z := newZoneTableOf(t, &hiddenCaster{level: 5, spells: []string{"spell:moonbeam"}, fixedOrder: true})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%v", r)
		}
	}()
	z.untilTurn(z.casterC)
	var zoneID string
	if acts {
		zones := z.cast(z.master, z.casterC, "spell:moonbeam", 2, awayCol, awayRow).GetEncounter().GetZones()
		if len(zones) != 1 {
			t.Fatalf("the master's cast holds the zones %v, want the beam", zones)
		}
		zoneID = zones[0].GetId()
	}
	watchers := z.streamsOf()
	if acts {
		prior := must(z.master.combat.ListCombatLog(t.Context(), rq(&playv1.ListCombatLogRequest{CampaignId: z.campaign, EncounterId: z.enc.GetId()}))).GetUndoableEventId()
		z.endArea(z.enc.GetId(), zoneID)
		if got := must(z.master.combat.ListCombatLog(t.Context(), rq(&playv1.ListCombatLogRequest{CampaignId: z.campaign, EncounterId: z.enc.GetId()}))).GetUndoableEventId(); got == "" || got == prior {
			t.Fatalf("after the press the master is offered %q (before it, %q), want the press", got, prior)
		}
		z.undoLast(z.enc.GetId())
	}
	reads = map[string]string{"the table screen": normalizeRead(screenRevision.ReplaceAllString(z.screenRead(), ""))}
	for name, p := range map[string]*person{"ana": z.ana, "caio": z.caio} {
		now := z.seenBy(p)
		text := jsonOf(now.e) + jsonOf(now.log) + string(now.states)
		reads[name] = normalizeRead(strings.ReplaceAll(text, z.foeName, "<foe>"))
	}
	events := z.endAndCollect(watchers)
	heard = map[string][]string{"ana": hintCases(events[z.ana]), "caio": hintCases(events[z.caio])}
	return reads, heard
}

func TestTheEndOfAHiddenCastersAreaAndItsUndoReadLikeNothingToThePlayers(t *testing.T) {
	t.Parallel()
	reads, heard := hiddenAreaReads(t, true)
	quiet, quietHeard := hiddenAreaReads(t, false)
	wantSameRemovalReads(t, "after the end of the area and its undo", reads, quiet)
	for who, want := range quietHeard {
		if !slices.Equal(heard[who], want) {
			t.Errorf("%s heard %v, want %v: what a table with no area hears", who, heard[who], want)
		}
	}
}

// The undo of a secret end that takes a line away from the log tells who reads that line that the log changed, and
// nobody else: a hidden Haste ends and leaves the public line of its lethargy.
func TestTheUndoOfAHiddenEndTellsWhoReadsTheLineItTakesAway(t *testing.T) {
	t.Parallel()
	const changed = "combat_log_changed"
	for name, row := range map[string]struct {
		opts   effOptions
		target string
		told   [2]bool // Ana, Caio
	}{
		"a creature both see, with no fog": {effOptions{fixedOrder: true, noFog: true}, "A", [2]bool{true, true}},
		"a creature Ana alone sees":        {effOptions{fixedOrder: true}, "A", [2]bool{true, false}},
		"a creature nobody sees":           {effOptions{fixedOrder: true}, "C", [2]bool{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			end := hiddenEnd{
				opts: row.opts,
				add: func(z *effTable) string {
					return z.addHidden("spell:haste", row.target, "", playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS)
				},
				press: pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_THIS),
			}
			pressed, undone := hiddenEndReads(t, end, end.press), hiddenEndReads(t, end, end.wholeCycle(t))
			for i, told := range row.told {
				was, is := strings.Count(pressed.heard[i], changed), strings.Count(undone.heard[i], changed)
				if told && (was == 0 || is <= was) || !told && (was != 0 || is != 0) {
					t.Errorf("player %d heard %q after the end and %q with its undo, told the line = %v", i, pressed.heard[i], undone.heard[i], told)
				}
			}
		})
	}
}
