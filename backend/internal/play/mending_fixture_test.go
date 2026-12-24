package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The fixture of Mending on the caster's own creatures: Pensantus, a wizard with Mending, has a "Relógio" whose entry has
// mending dice and a "Boneco" whose entry has none; Brisa, a Life cleric with Mending, and Toren, a fighter without it, have
// one mendable creature each. The names are invented. These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	mendingSpell  = "spell:mending"
	mendingFullPt = "Já está com todos os pontos de vida."
)

type menders struct {
	*armed
	entryKey, plainKey string
	entryRevision      int32
	clock, doll        *charactersv1.CharacterCreature // Pensantus's: mendable, not mendable
	brisas, torens     *charactersv1.CharacterCreature // mendable
}

// mendableEntry is a table creature with 31 hit points and the mending dice.
func mendableEntry(name, dice string) *rulesv1.TableCreature {
	e := cannonEntry()
	e.NamePt, e.MendingDice = name, dice
	return e
}

func createCreatureEntry(t *testing.T, a *armed, c *rulesv1.TableCreature) (string, int32) {
	t.Helper()
	res, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableCreature{TableCreature: c},
	}))
	if err != nil {
		t.Fatalf("CreateTableEntry() error = %v", err)
	}
	return res.Msg.GetEntry().GetKey(), res.Msg.GetEntry().GetRevision()
}

func newMenders(t *testing.T) *menders {
	t.Helper()
	m := &menders{}
	m.armed = newArmedWith(t, func(a *armed) {
		m.entryKey, m.entryRevision = createCreatureEntry(t, a, mendableEntry("Autômato", "2d6"))
		m.plainKey, _ = createCreatureEntry(t, a, mendableEntry("Espantalho", ""))
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.castingHero(t, a.campaignID, "Pensantus", classLevel("class:wizard", 5, ""),
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8},
			[]string{fireBolt, mendingSpell}, nil, nil, "")
		a.bri = a.bia.castingHero(t, a.campaignID, "Brisa", classLevel("class:cleric", 3, "subclass:life"),
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8},
			[]string{sacredFlame, mendingSpell}, nil, nil, "")
	})
	m.clock = m.give(t, m.pens, m.entryKey, "Relógio")
	m.doll = m.give(t, m.pens, m.plainKey, "Boneco")
	m.brisas = m.give(t, m.bri, m.entryKey, "Sino")
	m.torens = m.give(t, m.toren, m.entryKey, "Pardal")
	return m
}

// damage takes hit points of a creature by the master's hand.
func (m *menders) damage(t *testing.T, c *charactersv1.CharacterCreature, n int32) {
	t.Helper()
	m.correct(t, c, &charactersv1.AdjustCreatureHitPointsRequest{Change: &charactersv1.AdjustCreatureHitPointsRequest_Damage{Damage: n}})
}

func (m *menders) correct(t *testing.T, c *charactersv1.CharacterCreature, req *charactersv1.AdjustCreatureHitPointsRequest) {
	t.Helper()
	req.CampaignId, req.CreatureId = m.campaignID, c.GetId()
	if _, err := m.master.characters.AdjustCreatureHitPoints(t.Context(), connect.NewRequest(req)); err != nil {
		t.Fatalf("AdjustCreatureHitPoints() error = %v", err)
	}
}

// hitPoints is a creature's hit points now, -1 when it is gone.
func (m *menders) hitPoints(t *testing.T, owner *charactersv1.Character, c *charactersv1.CharacterCreature) int32 {
	t.Helper()
	for _, x := range m.mustCreatures(t, m.master, owner) {
		if x.GetId() == c.GetId() {
			return x.GetHitPointsCurrent()
		}
	}
	return -1
}

func targeting(ids ...string) func(*playv1.CastSpellOutsideCombatRequest) {
	return func(r *playv1.CastSpellOutsideCombatRequest) { r.TargetCreatureIds = ids }
}

// mend starts Mending on the creature as its caster's player.
func (m *menders) mend(t *testing.T, u *user, caster *charactersv1.Character, c *charactersv1.CharacterCreature) *playv1.OutsideCast {
	t.Helper()
	return m.mustCastOut(t, u, caster, mendingSpell, nil, false, nil, targeting(c.GetId())).GetCast()
}

// mustFinish says the minute has passed.
func (m *menders) mustFinish(t *testing.T, castID string, edit ...func(*playv1.ConfirmCastTimePassedRequest)) *playv1.OutsideCast {
	t.Helper()
	res, err := m.finish(t, m.master, castID, edit...)
	if err != nil {
		t.Fatalf("ConfirmCastTimePassed() error = %v", err)
	}
	return res.GetCast()
}

func mendSum(n int32) func(*playv1.ConfirmCastTimePassedRequest) {
	return func(r *playv1.ConfirmCastTimePassedRequest) {
		r.Roll = &playv1.ConfirmCastTimePassedRequest_TypedSum{TypedSum: n}
	}
}

func noRoll(r *playv1.ConfirmCastTimePassedRequest) { r.Roll = nil }

// creatureTargets are the creatures the options offer as targets of the caster.
func (m *menders) creatureTargets(t *testing.T, u *user, caster *charactersv1.Character) []*playv1.CastingTarget {
	t.Helper()
	o, err := m.casting(t, u, caster)
	if err != nil {
		t.Fatalf("GetCastOptions() error = %v", err)
	}
	return slices.DeleteFunc(o.GetTargets(), func(x *playv1.CastingTarget) bool { return x.GetCreatureId() == "" })
}

// written counts what a cast writes: the casts and the session's events.
func (m *menders) written(t *testing.T) [2]int {
	t.Helper()
	var casts int
	if err := m.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM spell_casts`).Scan(&casts); err != nil {
		t.Fatalf("count the casts: %v", err)
	}
	return [2]int{casts, m.events(t)}
}

// wantMended fails unless the cast says the named creature went from before to after.
func wantMended(t *testing.T, who string, cast *playv1.OutsideCast, name string, before, after int32) {
	t.Helper()
	i := slices.IndexFunc(cast.GetTargets(), func(x *playv1.OutsideCastTarget) bool { return x.GetName() == name })
	if i < 0 {
		t.Fatalf("%s reads targets %v, want %s", who, cast.GetTargets(), name)
	}
	got := cast.GetTargets()[i]
	if got.GetEffect() != playv1.CastEffect_CAST_EFFECT_HEAL || got.GetAmount() != after-before || got.GetHitPointsBefore() != before || got.GetHitPointsAfter() != after {
		t.Errorf("%s reads %v, want a heal of %d from %d to %d", who, got, after-before, before, after)
	}
}
