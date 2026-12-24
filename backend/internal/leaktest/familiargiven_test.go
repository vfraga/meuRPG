package leaktest

import (
	"slices"
	"strings"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The familiar of a warlock with the Pact of the Chain attacks as one attack its warlock gives up, and its log line
// names the warlock (attack_given_up_by) to who sees them: here the master, Ana, who plays the warlock, and Caio,
// who does not. The table screen's line names nobody who gave up the attack. No call hides a player's combatant, so
// the line of a hidden warlock is tested in play.

const warlockName = "Morwenna"

type givenUp struct {
	w            *world
	t            *testing.T
	encounter    string
	warlock, imp string // combatants
	goblin       string
}

func newGivenUp(t *testing.T) *givenUp {
	t.Helper()
	w := &world{stack: newStack(t), secrets: newSecrets(), pts: map[string]*mapsv1.MapPoint{}, puzzles: map[string]*playv1.Puzzle{}, notes: map[string]string{}}
	g := &givenUp{w: w, t: t}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("building the fixture: %v", r)
		}
	}()
	ctx := t.Context()
	w.buildPeople()
	m := w.master
	w.session = must(m.play.StartGameSession(ctx, rq(&playv1.StartGameSessionRequest{CampaignId: w.campaign}))).GetGameSession().GetId()
	warlock := must(w.ana.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: warlockName,
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 10, Wisdom: 10, Charisma: 16},
			RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:warlock", Level: 3}},
			FeatureChoiceKeys: []string{"feature:pact-of-the-chain"},
		}}},
	}))).GetCharacter()
	must(w.ana.play.CastSummon(ctx, rq(&playv1.CastSummonRequest{
		CampaignId: w.campaign, CharacterId: warlock.GetId(), SpellKey: "spell:find-familiar", Ritual: true, IdempotencyKey: newKey(),
		Summon: &playv1.SummonChoice{CreatureKeys: []string{"monster:imp"}, Names: []string{"Fagulha"}},
	})))
	goblin, _ := w.npc("given-goblin", &charactersv1.BasicSheet{HitPointsMax: 40, ArmorClass: 12, SpeedFt: 30})
	w.allow("given-goblin-name", w.ana, w.caio)
	e := must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: "Emboscada", Mode: playv1.EncounterMode_ENCOUNTER_MODE_THEATRE,
		Participants: []*playv1.Participant{{CharacterId: goblin.GetId()}},
	}))).GetEncounter()
	g.encounter = e.GetId()
	for _, c := range e.GetCombatants() {
		switch {
		case c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_CREATURE:
			g.imp = c.GetId()
		case c.GetCharacterId() == warlock.GetId():
			g.warlock = c.GetId()
		case c.GetCharacterId() == goblin.GetId():
			g.goblin = c.GetId()
		}
		if c.GetKind() != playv1.CombatantKind_COMBATANT_KIND_NPC {
			must(m.combat.SubmitInitiative(ctx, rq(&playv1.SubmitInitiativeRequest{
				CampaignId: w.campaign, EncounterId: g.encounter, CombatantId: c.GetId(), IdempotencyKey: newKey(),
				Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: 12},
			})))
		}
	}
	g.hide(g.goblin, false)
	must(m.combat.BeginCombat(ctx, rq(&playv1.BeginCombatRequest{CampaignId: w.campaign, EncounterId: g.encounter, IdempotencyKey: newKey()})))
	g.toWarlockTurn()
	screen := must(m.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign})))
	w.chooseScreen(t, screen.GetChoiceRevision(), false, playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT)
	return g
}

func (g *givenUp) toWarlockTurn() {
	g.t.Helper()
	w, ctx := g.w, g.t.Context()
	for range 10 {
		cur := must(w.master.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
		if cur.GetCurrentCombatantId() == g.warlock {
			return
		}
		must(w.master.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{CampaignId: w.campaign, EncounterId: g.encounter, IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
	}
	g.t.Fatal("the warlock's turn never came")
}

func (g *givenUp) hide(id string, hidden bool) {
	g.t.Helper()
	must(g.w.master.combat.SetCombatantHidden(g.t.Context(), rq(&playv1.SetCombatantHiddenRequest{
		CampaignId: g.w.campaign, EncounterId: g.encounter, CombatantId: id, IdempotencyKey: newKey(), Hidden: hidden,
	})))
}

func (g *givenUp) attack() {
	g.t.Helper()
	ctx := g.t.Context()
	opts := must(g.w.ana.combat.GetTurnOptions(ctx, rq(&playv1.GetTurnOptionsRequest{CampaignId: g.w.campaign, EncounterId: g.encounter, CombatantId: g.imp})))
	must(g.w.ana.combat.RollAttack(ctx, rq(&playv1.RollAttackRequest{
		CampaignId: g.w.campaign, EncounterId: g.encounter, AttackerId: g.imp, TargetId: g.goblin, IdempotencyKey: newKey(),
		AttackKey: opts.GetOptions().GetAttacks()[0].GetAttack().GetKey(), AsReaction: true,
		Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true},
	})))
}

// line is the one attack line the person reads.
func (g *givenUp) line(p *person) *playv1.CombatLogEntry {
	g.t.Helper()
	log := must(p.combat.ListCombatLog(g.t.Context(), rq(&playv1.ListCombatLogRequest{CampaignId: g.w.campaign, EncounterId: g.encounter})))
	var out []*playv1.CombatLogEntry
	for _, r := range log.GetRounds() {
		for _, e := range r.GetEntries() {
			if e.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK {
				out = append(out, e)
			}
		}
	}
	if len(out) != 1 {
		g.t.Fatalf("%s reads %d attack lines, want 1", p.name, len(out))
	}
	return out[0]
}

// tvLines are the table screen's lines about the familiar.
func (g *givenUp) tvLines() []string {
	g.t.Helper()
	screen := must(g.w.master.screen.GetTableScreen(g.t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: g.w.campaign})))
	return slices.DeleteFunc(screen.GetStage().GetCombat().GetLog(), func(line string) bool { return !strings.Contains(line, "Fagulha") })
}

func TestTheFamiliarsAttackLineNamesTheWarlockInSight(t *testing.T) {
	t.Parallel()
	g := newGivenUp(t)
	g.attack()
	w := g.w
	for _, p := range []*person{w.master, w.ana, w.caio} {
		if got := g.line(p).GetAttackGivenUpBy(); got != warlockName {
			t.Errorf("%s reads given up by %q, want the warlock, who they see", p.name, got)
		}
	}
	tv := g.tvLines()
	if len(tv) == 0 || strings.Contains(strings.Join(tv, "|"), warlockName) {
		t.Errorf("the table screen reads %q, want the familiar's line without the warlock's name", tv)
	}
}
