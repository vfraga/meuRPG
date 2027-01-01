package leaktest

import (
	"net/http"
	"regexp"
	"slices"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

// The answer to the question of a readied attack that does not find its target ends the question (RN-10): what the players and the
// table screen read does not say why, and is the same whether the master hid the creature, it went where nobody sees it or it left the
// fight.
// A readied weapon attack is released by RollAttack and a readied spell attack by CastSpell: both are held to it.

// readiedUse is what Toren readies against the Esqueleto, with what the table needs for him to ready it.
type readiedUse struct {
	name  string
	setup func(rt *rollsTable)
	ready func(req *playv1.ReadyActionRequest)
}

var readiedUses = []readiedUse{
	{name: "weapon attack", ready: func(req *playv1.ReadyActionRequest) {
		req.Kind, req.ActionKey = playv1.ReadiedKind_READIED_KIND_ATTACK, dagger
	}},
	// Inflict Wounds is a melee spell attack: the adjacent enemies give it no disadvantage.
	{name: "spell attack", setup: torenCastsInflictWounds, ready: func(req *playv1.ReadyActionRequest) {
		req.Kind, req.SpellKey, req.SlotLevel = playv1.ReadiedKind_READIED_KIND_SPELL, "spell:inflict-wounds", 1
	}},
}

// torenCastsInflictWounds gives Toren a level of cleric with the spell prepared, as the master, who passes the multiclass
// prerequisite.
func torenCastsInflictWounds(rt *rollsTable) {
	w := rt.world
	full := proto.Clone(w.toren.GetSheet().GetFull()).(*charactersv1.FullSheet)
	full.Classes = append(full.Classes, &charactersv1.ClassLevel{ClassKey: "class:cleric", Level: 1})
	full.PreparedSpellKeys = []string{"spell:inflict-wounds"}
	w.toren = must(rt.master.characters.UpdateCharacter(rt.t.Context(), rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: w.toren.GetId(), Revision: w.toren.GetRevision(), Name: w.toren.GetName(),
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: full}},
	}))).GetCharacter()
}

// askedReadied is Toren's readied use on the Esqueleto, released by his player and waiting for the die's question.
func askedReadied(t *testing.T, use readiedUse) (rt *rollsTable, cur *playv1.Encounter, window, holdID string) {
	t.Helper()
	rt = newRollsTableWith(t, use.setup)
	w, caio := rt.world, rt.caio
	ctx := t.Context()
	rt.toTurn(labelToren)
	toren := rt.combatantOf(rt.master, labelToren)
	trigger := w.secrets.marker("readied-passed-trigger", caio)
	req := &playv1.ReadyActionRequest{
		CampaignId: w.campaign, EncounterId: rt.encounterOf(rt.master).GetId(), CombatantId: toren.GetId(), IdempotencyKey: newKey(),
		TriggerText: trigger, TargetCombatantId: rt.ids["Esqueleto"],
	}
	use.ready(req)
	readied := must(caio.ready.ReadyAction(ctx, rq(req))).GetEncounter()
	rt.giveDie(labelToren)
	cur = rt.encounterOf(rt.master)
	w.encounter = must(rt.master.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{
		CampaignId: w.campaign, EncounterId: cur.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound(),
	}))).GetEncounter()
	i := slices.IndexFunc(readied.GetCombatants(), func(c *playv1.Combatant) bool { return c.GetId() == toren.GetId() })
	must(rt.master.ready.FireReadied(ctx, rq(&playv1.FireReadiedRequest{CampaignId: w.campaign, EncounterId: cur.GetId(), ReadiedId: readied.GetCombatants()[i].GetReadied().GetId(), IdempotencyKey: newKey()})))
	window = rt.encounterOf(rt.master).GetReactionWindows()[0].GetId()
	held := must(caio.combat.AnswerReaction(ctx, rq(&playv1.AnswerReactionRequest{
		CampaignId: w.campaign, EncounterId: cur.GetId(), WindowId: window, Answer: playv1.ReactionChoice_REACTION_CHOICE_USE,
		Roll: &playv1.AnswerReactionRequest_Typed{Typed: 14}, IdempotencyKey: newKey(),
	}))).GetHeldRollOffer()
	if held.GetHoldId() == "" {
		t.Fatal("the release asked no question")
	}
	return rt, cur, window, held.GetHoldId()
}

// passedRead is what each reader gets of a fight where the roller's player answered that question and the master then let the readied
// use pass, with ids and times made alike. "refusal" is the whole refusal of the answer: status, code and message.
func passedRead(t *testing.T, use readiedUse, lose func(rt *rollsTable, target string)) map[string]string {
	t.Helper()
	rt, cur, window, holdID := askedReadied(t, use)
	w, caio := rt.world, rt.caio
	lose(rt, rt.ids["Esqueleto"])
	refused := caio.call(playv1connect.ResourceServiceAnswerHeldRollProcedure, &playv1.AnswerHeldRollRequest{
		CampaignId: w.campaign, HoldId: holdID, IdempotencyKey: newKey(),
		Answer: &playv1.AnswerHeldRollRequest_Die{Die: &playv1.DieAnswer{Use: false}},
	})
	if refused.status != http.StatusNotFound {
		t.Fatalf("the answer for a target that is not shown = %d %s, want not found", refused.status, refused.body)
	}
	if len(rt.listHeld(rt.master)) != 0 {
		t.Fatal("the question is still open after the refused answer")
	}
	out := passAndRead(t, rt, cur, window)
	out["refusal"] = normalizeRead(string(refused.body))
	// The turn after, which is where the fight stands when the target leaves on its own turn.
	now := rt.encounterOf(rt.master)
	must(rt.master.combat.EndTurn(t.Context(), rq(&playv1.EndTurnRequest{
		CampaignId: w.campaign, EncounterId: now.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: now.GetCurrentCombatantId(), ExpectedRound: now.GetRound(),
	})))
	for what, got := range rt.playersRead(t, now.GetId()) {
		out[nextTurn+what] = got
	}
	return out
}

// nextTurn begins the keys of what is read once the turn after the pass began.
const nextTurn = "next turn, "

// passAndRead has the master let the readied attack pass and reads the fight as the others do.
func passAndRead(t *testing.T, rt *rollsTable, cur *playv1.Encounter, window string, takeOut ...logEdit) map[string]string {
	t.Helper()
	must(rt.master.combat.AnswerReaction(t.Context(), rq(&playv1.AnswerReactionRequest{
		CampaignId: rt.campaign, EncounterId: cur.GetId(), WindowId: window, Answer: playv1.ReactionChoice_REACTION_CHOICE_PASS, IdempotencyKey: newKey(),
	})))
	return rt.playersRead(t, cur.GetId(), takeOut...)
}

// passedReadAfterLeaving is passedRead for a target the master takes out of the fight, which ends the question as it goes.
func passedReadAfterLeaving(t *testing.T, use readiedUse) map[string]string {
	t.Helper()
	rt, cur, window, _ := askedReadied(t, use)
	name := rt.labelOfFighter(t, rt.ids["Esqueleto"])
	must(rt.master.combat.RemoveCombatant(t.Context(), rq(&playv1.RemoveCombatantRequest{
		CampaignId: rt.campaign, EncounterId: cur.GetId(), CombatantId: rt.ids["Esqueleto"], IdempotencyKey: newKey(),
	})))
	if len(rt.listHeld(rt.master)) != 0 {
		t.Fatal("the question is still open after the target left")
	}
	return passAndRead(t, rt, cur, window, func(who string, log *playv1.ListCombatLogResponse) { takeOutLeft(t, who, log, name, false) })
}

// revisions are the counters that tell two runs apart and nothing about the creature.
var revisions = regexp.MustCompile(`"(revision|seq)":\s*"?-?\d+"?`)

// logEdit takes out of a person's log what a comparison sets aside.
type logEdit func(who string, log *playv1.ListCombatLogResponse)

// playersRead is the whole answers of the readier, another player and the table screen.
func (rt *rollsTable) playersRead(t *testing.T, encounterID string, takeOut ...logEdit) map[string]string {
	t.Helper()
	w := rt.world
	out := map[string]string{}
	alike := func(body []byte) string { return revisions.ReplaceAllString(normalizeRead(string(body)), `"$1":0`) }
	for label, p := range map[string]*person{labelToren: rt.caio, labelPens: rt.ana} {
		enc := p.call(playv1connect.CombatServiceGetEncounterProcedure, &playv1.GetEncounterRequest{CampaignId: w.campaign})
		log := must(p.combat.ListCombatLog(t.Context(), rq(&playv1.ListCombatLogRequest{CampaignId: w.campaign, EncounterId: encounterID})))
		// A walk out of sight writes its own line, which a hidden creature does not: it is no part of the pass.
		for _, r := range log.GetRounds() {
			r.Entries = slices.DeleteFunc(r.Entries, func(e *playv1.CombatLogEntry) bool {
				return e.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_MOVED
			})
		}
		for _, edit := range takeOut {
			edit(label, log)
		}
		logBody, err := protojson.Marshal(log)
		if err != nil {
			t.Fatalf("marshal the log: %v", err)
		}
		options := p.call(playv1connect.CombatServiceGetTurnOptionsProcedure, &playv1.GetTurnOptionsRequest{CampaignId: w.campaign, EncounterId: encounterID, CombatantId: rt.ids[label]})
		asked := p.call(playv1connect.ResourceServiceListHeldRollsProcedure, &playv1.ListHeldRollsRequest{CampaignId: w.campaign})
		out[label+" encounter"], out[label+" log"] = alike(enc.body), alike(logBody)
		out[label+" turn options"], out[label+" held rolls"] = alike(options.body), alike(asked.body)
		for _, f := range w.inspect(p, enc, nil) {
			t.Errorf("%s: %s", p.name, f)
		}
	}
	screen, err := protojson.Marshal(w.readScreen(t, "after the readied attack passed", w.tvReader(), nil))
	if err != nil {
		t.Fatalf("marshal the table screen: %v", err)
	}
	out["table screen"] = alike(screen)
	return out
}

func TestARefusedReadiedAnswerReadsTheSameWhateverTookTheTarget(t *testing.T) {
	for _, use := range readiedUses {
		t.Run(use.name, func(t *testing.T) { refusedReadsAlike(t, use) })
	}
}

// refusedReadsAlike compares what the others read after the three ways of losing the target.
func refusedReadsAlike(t *testing.T, use readiedUse) {
	t.Helper()
	var hidden, walled, left map[string]string
	t.Run("the master hides the target", func(t *testing.T) {
		hidden = passedRead(t, use, func(rt *rollsTable, target string) {
			must(rt.master.combat.SetCombatantHidden(t.Context(), rq(&playv1.SetCombatantHiddenRequest{
				CampaignId: rt.campaign, EncounterId: rt.encounterOf(rt.master).GetId(), CombatantId: target, IdempotencyKey: newKey(), Hidden: true,
			})))
		})
	})
	t.Run("the target goes behind walls", func(t *testing.T) {
		walled = passedRead(t, use, func(rt *rollsTable, target string) {
			rt.placeForced(rt.master, rt.encounterOf(rt.master).GetId(), placement{target, 19, 3})
		})
	})
	for what, got := range hidden {
		if got != walled[what] {
			t.Errorf("%s: hidden by the master %s\nbehind walls %s", what, got, walled[what])
		}
	}
	// A target that leaves the fight ends the question as it leaves, so the refusal is of a question that is gone: it is not compared.
	// It leaves on its own turn, so the fight reads as one turn later.
	t.Run("the target leaves the fight", func(t *testing.T) {
		left = passedReadAfterLeaving(t, use)
	})
	for what, got := range left {
		if got != hidden[nextTurn+what] {
			t.Errorf("%s: left the fight %s\nhidden by the master %s", what, got, hidden[nextTurn+what])
		}
	}
}
