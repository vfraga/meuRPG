package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The fixture of a creature that acts with its owner's bonus action (#874): a table feature summons a "Canhão" with one
// ranged attack and an action the app does not roll, in the mode OWNER_BONUS_ACTION at 60 ft. Pensantus, a level 5 guardian,
// is its owner; Toren is a druid with Moonbeam and Sálvia a wizard with Grease. The names are invented. These tests need the
// database (MEURPG_TEST_DATABASE_URL).

const (
	cannonOwner   = "Pensantus"
	cannonUses    = "cargas"
	cannonRangeFt = 60
	cannonStays   = "Fica por até 1 hora."
	cannonHP      = 31
	cannonSpeedFt = 25 // the animated armor's
)

// cannoneers is the party with the guardian who summons the cannon.
type cannoneers struct {
	*armed
	cannonKey string
	gaia      *charactersv1.Character
}

// cannonClass is a class whose level 1 feature brings one cannon with a use of "cargas", two a long rest.
func cannonClass(cannonKey string) *rulesv1.TableClass {
	c := &rulesv1.TableClass{
		NamePt: "Artífice de Guarda", HitDie: 8,
		SavingThrows: []rulesv1.Ability{rulesv1.Ability_ABILITY_CONSTITUTION, rulesv1.Ability_ABILITY_INTELLIGENCE},
		SkillChoose:  2, SkillFrom: []string{"skill:arcana", "skill:history", "skill:medicine", "skill:nature", "skill:survival"},
		Proficiencies: []string{"proficiency:light-armor", "proficiency:simple-weapons"}, SubclassLevel: 3,
	}
	for lvl := 1; lvl <= 20; lvl++ {
		row := &rulesv1.TableClassLevel{}
		if lvl == 1 {
			row.Features = []*rulesv1.TableFeature{{
				NamePt: "Canhão de Guarda", DescPt: []string{"O artífice ergue um canhão."},
				Effects: []*rulesv1.TableEffect{{Type: "resource", Resource: cannonUses, Max: "2", Recharge: "long_rest"}},
				Summon: &rulesv1.TableSummon{
					CreatureKeys: []string{cannonKey}, Count: "1", MaxLive: 4,
					TurnMode:       rulesv1.TableSummonTurnMode_TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION,
					CommandRangeFt: cannonRangeFt, ResourceKey: cannonUses,
					Duration: &rulesv1.TableSpellDuration{Kind: rulesv1.SpellDurationKind_SPELL_DURATION_KIND_TIMED, Amount: 1, Unit: rulesv1.SpellDurationUnit_SPELL_DURATION_UNIT_HOUR},
				},
			}}
		}
		c.Levels = append(c.Levels, row)
	}
	return c
}

func cannonEntry() *rulesv1.TableCreature {
	return &rulesv1.TableCreature{
		NamePt: "Canhão", BaseKey: "monster:animated-armor", HitPoints: cannonHP,
		Attacks: []*rulesv1.TableCreatureAttack{{
			NamePt: "Disparo", RangeFt: 120, DiceCount: 1, DiceSides: 10, DamageType: "damage-type:force", ToHit: "prof()",
		}},
		TextActions: []*rulesv1.TableCreatureTextAction{{NamePt: "Clarão", TextPt: "O canhão acende uma luz."}},
	}
}

func createCannonEntry(t *testing.T, a *armed, body *rulesv1.CreateTableEntryRequest) string {
	t.Helper()
	body.CampaignId = a.campaignID
	res, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(body))
	if err != nil {
		t.Fatalf("CreateTableEntry() error = %v", err)
	}
	return res.Msg.GetEntry().GetKey()
}

func newCannoneers(t *testing.T) *cannoneers {
	t.Helper()
	return newCannoneersOf(t, cannonEntry())
}

// newCannoneersOf is newCannoneers with another entry for the cannon.
func newCannoneersOf(t *testing.T, entry *rulesv1.TableCreature) *cannoneers {
	t.Helper()
	f := &cannoneers{}
	f.armed = newArmedWith(t, func(a *armed) {
		f.cannonKey = createCannonEntry(t, a, &rulesv1.CreateTableEntryRequest{Body: &rulesv1.CreateTableEntryRequest_TableCreature{TableCreature: entry}})
		class := createCannonEntry(t, a, &rulesv1.CreateTableEntryRequest{Body: &rulesv1.CreateTableEntryRequest_TableClass{TableClass: cannonClass(f.cannonKey)}})
		a.toren = a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 5, abilities(10, 13, 14, 16, 8), nil, nil, nil, []string{moonbeamKey})
		f.gaia = a.ana.heroSheet(t, a.campaignID, cannonOwner, &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8},
			RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{{ClassKey: class, Level: 5}},
		})
		a.pens = f.gaia
		a.bri = a.bia.caster(t, a.campaignID, "Sálvia", "class:wizard", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 8},
			nil, nil, []string{greaseKey}, []string{greaseKey})
	})
	return f
}

// option is the feature's summon in the owner's options.
func (f *cannoneers) option(t *testing.T) *charactersv1.SummonSpellOptions {
	t.Helper()
	for _, s := range f.summonOptions(t, f.ana, f.gaia).GetSpells() {
		if s.GetGrantedBy() != "" {
			return s
		}
	}
	t.Fatal("the owner has no feature summon")
	return nil
}

// summonBefore casts the feature outside a combat and returns the new creature's id (the commonest road of an evening).
func (f *cannoneers) summonBefore(t *testing.T) string {
	t.Helper()
	opts := f.option(t)
	res, err := f.ana.play.CastSummon(t.Context(), connect.NewRequest(&playv1.CastSummonRequest{
		CampaignId: f.campaignID, CharacterId: f.gaia.GetId(), SpellKey: opts.GetSpellKey(), GrantedBy: opts.GetGrantedBy(), IdempotencyKey: newKey(),
		Summon: &playv1.SummonChoice{CreatureKeys: []string{f.cannonKey}},
	}))
	if err != nil {
		t.Fatalf("CastSummon(cannon) error = %v", err)
	}
	if len(res.Msg.GetCreatureIds()) != 1 {
		t.Fatalf("CastSummon(cannon) = %v, want one creature", res.Msg)
	}
	return res.Msg.GetCreatureIds()[0]
}

// summonInFight casts the feature as the owner's action in the combat.
func (f *cannoneers) summonInFight(t *testing.T, e *playv1.Encounter) *playv1.CastSpellResponse {
	t.Helper()
	opts := f.option(t)
	res, err := f.cast(t, f.ana, e, cannonOwner, opts.GetSpellKey(), nil, nil, func(r *playv1.CastSpellRequest) {
		r.GrantedBy = opts.GetGrantedBy()
		r.Roll = &playv1.CastSpellRequest_RollInApp{RollInApp: true}
		r.Summon = &playv1.SummonChoice{CreatureKeys: []string{f.cannonKey}}
	})
	if err != nil {
		t.Fatalf("CastSpell(cannon) error = %v", err)
	}
	if len(res.GetSummonedCombatantIds()) != 1 {
		t.Fatalf("CastSpell(cannon) = %v, want one combatant", res)
	}
	return res
}

// cannonPlan is the usual start: Pensantus first (22), then Sálvia (16), Toren (14) and the goblin (2). With no map nobody
// has a square.
func (f *cannoneers) cannonPlan(theatre bool) plan {
	p := plan{
		npcs:     []*playv1.Participant{{CharacterId: f.goblin.GetId()}},
		npcRolls: []int{2},
		players:  map[string]int32{cannonOwner: 20, "Sálvia": 15, "Toren": 12},
		reveal:   []string{"Goblin"},
		theatre:  theatre,
	}
	if !theatre {
		p.at = map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, cannonOwner: {10, 3}, "Sálvia": {6, 5}}
	}
	return p
}

// fightWithCannon summons the cannon before the fight and starts it.
func (f *cannoneers) fightWithCannon(t *testing.T) *playv1.Encounter {
	t.Helper()
	f.summonBefore(t)
	return f.start(t, f.cannonPlan(false))
}

// cannonOf is the only creature of the combat as u reads it.
func (f *cannoneers) cannonOf(t *testing.T, u *user) *playv1.Combatant {
	t.Helper()
	var out []*playv1.Combatant
	for _, c := range f.get(t, u).GetCombatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_CREATURE {
			out = append(out, c)
		}
	}
	if len(out) != 1 {
		t.Fatalf("creatures in the combat = %v, want one", out)
	}
	return out[0]
}

// turnStateOf is the stored turn state of a combatant.
func (a *armed) turnStateOf(t *testing.T, id string) string {
	t.Helper()
	var s string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT turn_state FROM combatants WHERE id = $1`, id).Scan(&s); err != nil {
		t.Fatalf("read turn_state: %v", err)
	}
	return s
}

// initiativeRowOf is the four initiative columns of a combatant, as one text.
func (a *armed) initiativeRowOf(t *testing.T, id string) string {
	t.Helper()
	var s string
	if err := a.h.pool.QueryRow(t.Context(),
		`SELECT concat_ws('|', COALESCE(initiative::text, '-'), COALESCE(initiative_face::text, '-'), initiative_bonus::text, tie_ordered::text) FROM combatants WHERE id = $1`, id,
	).Scan(&s); err != nil {
		t.Fatalf("read the initiative: %v", err)
	}
	return s
}

// wantSeats fails unless the master's order is exactly want.
func (a *armed) wantSeats(t *testing.T, when string, want ...string) {
	t.Helper()
	if got := labels(a.get(t, a.master)); !slices.Equal(got, want) {
		t.Errorf("%s: order = %v, want %v", when, got, want)
	}
}

// wantNoNumber fails when the combatant shows any initiative.
func wantNoNumber(t *testing.T, c *playv1.Combatant) {
	t.Helper()
	if c.Initiative != nil || c.InitiativeFace != nil || c.InitiativeBonus != nil || c.GetTieUnresolved() {
		t.Errorf("%s: initiative %v, face %v, bonus %v, tie %v; want none", c.GetLabel(), c.Initiative, c.InitiativeFace, c.InitiativeBonus, c.GetTieUnresolved())
	}
}

// ownerAsCreature fails unless the cannon sits with its owner's four columns and no number of its own in the view.
func (f *cannoneers) wantSeatedOnOwner(t *testing.T) {
	t.Helper()
	cannon := f.cannonOf(t, f.master)
	owner := f.initiativeRowOf(t, f.id(t, cannonOwner))
	if got := f.initiativeRowOf(t, cannon.GetId()); got != owner {
		t.Errorf("the cannon's initiative columns = %s, want its owner's %s", got, owner)
	}
	wantNoNumber(t, cannon)
}

// endCannonPart asks to end the cannon's part as u.
func (f *cannoneers) endCannonPart(t *testing.T, u *user) error {
	t.Helper()
	_, err := u.combat.EndTurn(t.Context(), connect.NewRequest(&playv1.EndTurnRequest{
		CampaignId: f.campaignID, EncounterId: f.get(t, f.master).GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: f.cannonOf(t, f.master).GetId(),
	}))
	return err
}

// putCannon sets the cannon on a square, as the master does.
func (f *cannoneers) putCannon(t *testing.T, col, row int32) {
	t.Helper()
	if _, err := f.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: f.campaignID, EncounterId: f.get(t, f.master).GetId(), CombatantId: f.cannonOf(t, f.master).GetId(), IdempotencyKey: newKey(), Col: col, Row: row,
	})); err != nil {
		t.Fatalf("MoveCombatant(cannon) error = %v", err)
	}
}
