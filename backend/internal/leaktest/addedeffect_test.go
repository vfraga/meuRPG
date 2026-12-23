package leaktest

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The restraint of a web (RN-22, RN-10): a player reads it on a goblin that failed the web's save at the start of its
// turn as they read it on one that walked into the web.

const (
	webZoneSpell = "spell:web"
	webAdded     = "effect:web-restrained"
)

// newWebTable is a combat on the wizard's turn with Toren and two goblins the players see.
func newWebTable(t *testing.T) (*quietSaveTable, []string) {
	t.Helper()
	q := &quietSaveTable{w: quietSaveWorld(t)}
	w, ctx := q.w, t.Context()
	m := w.master
	spells := []string{webZoneSpell}
	wizard := must(w.ana.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8},
			RaceKey:    "race:gnome", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 5}},
			KnownSpellKeys: spells, PreparedSpellKeys: spells,
		}}},
	}))).GetCharacter()
	toren := w.pc(w.caio, "Toren", "race:human")
	shown := false
	q.encounter = must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: w.secrets.public("web-encounter"),
		Participants: []*playv1.Participant{{CharacterId: wizard.GetId()}, {CharacterId: toren.GetId()}},
	}))).GetEncounter().GetId()
	must(m.combat.AddMonsters(ctx, rq(&playv1.AddMonstersRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, CreatureKey: "monster:goblin", Count: 2, Name: "Goblin", Hidden: &shown, IdempotencyKey: newKey(),
	})))
	var goblins []string
	for _, c := range q.read().GetCombatants() {
		col, row := int32(13), int32(5) // beside the area the web will cover
		switch {
		case c.GetCharacterId() == wizard.GetId():
			q.caster, col = c.GetId(), 3
		case c.GetCharacterId() == toren.GetId():
			q.toren, col, row = c.GetId(), 2, 9
		default:
			if goblins = append(goblins, c.GetId()); len(goblins) == 2 {
				col, row = 5, 12
			}
		}
		q.enter(t, c, col, row)
	}
	if len(goblins) != 2 {
		t.Fatalf("goblins in the combat = %d, want 2", len(goblins))
	}
	q.begin(t)
	return q, goblins
}

// restraintRead is the restraint of one goblin as a player reads it: the goblin in the combat and its line of the log,
// without what tells one goblin from the other.
func (q *quietSaveTable) restraintRead(t *testing.T, p *person, goblin string) (*playv1.Combatant, []*playv1.CombatLogEntry) {
	t.Helper()
	ctx := t.Context()
	fight := must(p.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: q.w.campaign}))).GetEncounter()
	var seen *playv1.Combatant
	for _, c := range fight.GetCombatants() {
		if c.GetId() == goblin {
			seen = proto.CloneOf(c)
		}
	}
	if seen == nil {
		t.Fatalf("%s does not read the goblin", p.name)
	}
	var lines []*playv1.CombatLogEntry
	log := must(p.combat.ListCombatLog(ctx, rq(&playv1.ListCombatLogRequest{CampaignId: q.w.campaign, EncounterId: q.encounter})))
	for _, r := range log.GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetEffect().GetSourceKey() == webAdded && slices.Contains(en.GetEffect().GetTargetLabels(), seen.GetLabel()) {
				line := unnumbered(en)
				line.Effect.TargetLabels = nil
				line.TargetId, line.TargetLabel, line.Round, line.Undoable = "", "", 0, false
				lines = append(lines, line)
			}
		}
	}
	seen.Id, seen.Label, seen.Col, seen.Row = "", "", 0, 0
	seen.Initiative, seen.InitiativeBonus, seen.InitiativeFace, seen.TieUnresolved = nil, nil, nil, false
	seen.MovementUsedFt, seen.MovementUsedDft, seen.MovementLeftFt, seen.MovementLeftDft = 0, 0, 0, 0
	seen.TurnPartEnded, seen.ReactionRound = false, 0
	for _, l := range seen.GetEffectLabels() {
		l.EffectId = ""
	}
	return seen, lines
}

func TestRN10_TheRestraintOfAFailedWebSaveReadsAsThatOfAGoblinThatWalkedIn(t *testing.T) {
	t.Parallel()
	q, goblins := newWebTable(t)
	w, ctx := q.w, t.Context()
	m := w.master
	walked, failed := goblins[0], goblins[1]
	must(w.ana.combat.CastSpell(ctx, rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, CasterId: q.caster, SpellKey: webZoneSpell, Slot: &playv1.SpellSlot{Level: 2}, IdempotencyKey: newKey(),
		Area: &playv1.CastSpellRequest_Origin{Origin: &playv1.SpellOrigin{Col: 15, Row: 5}},
	})))
	if _, err := w.pool.Exec(ctx, `UPDATE spell_zones SET save_dc = 40 WHERE encounter_id = $1`, q.encounter); err != nil {
		t.Fatalf("set the DC of the zone: %v", err) // the goblin's save is rolled by the server: it must fail
	}

	// One goblin has a web of the master's, its owner's by the catalog, and fails the save its turn asks.
	must(m.lasting.AddLastingEffect(ctx, rq(&playv1.AddLastingEffectRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey(), CatalogKey: webZoneSpell,
		TargetIds: []string{failed}, CasterId: q.caster,
		Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: q.caster},
	})))
	q.passTurns(t, failed)
	window := ""
	for _, rw := range q.read().GetReactionWindows() {
		if rw.GetKind() == playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE {
			window = rw.GetId()
		}
	}
	must(m.lasting.RollEffectSave(ctx, rq(&playv1.RollEffectSaveRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, WindowId: window, IdempotencyKey: newKey(), Roll: &playv1.RollEffectSaveRequest_D20Face{D20Face: 1},
	})))

	// The other walks into the web on its turn.
	q.passTurns(t, walked)
	must(m.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{CampaignId: w.campaign, EncounterId: q.encounter, CombatantId: walked, IdempotencyKey: newKey(), Col: 14, Row: 5})))

	for _, p := range []*person{w.ana, w.caio} {
		walkedIn, walkedLines := q.restraintRead(t, p, walked)
		turned, turnedLines := q.restraintRead(t, p, failed)
		if len(walkedIn.GetEffectLabels()) != 1 || len(walkedLines) != 1 {
			t.Fatalf("%s reads %d labels and %d lines on the goblin that walked in, want 1 and 1: the control is missing", p.name, len(walkedIn.GetEffectLabels()), len(walkedLines))
		}
		sameMessage(t, p.name+": the goblin in the combat", walkedIn, turned)
		if !slices.EqualFunc(walkedLines, turnedLines, func(a, b *playv1.CombatLogEntry) bool { return proto.Equal(a, b) }) {
			t.Errorf("%s reads the lines %v and %v", p.name, walkedLines, turnedLines)
		}
	}
}
