package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Spider Climb (RN-22, SRD 5.1): while the caster concentrates, the creature touched has a climbing speed equal to its
// walking speed. These tests need the database (MEURPG_TEST_DATABASE_URL). The fixture is the cave: Toren (30 ft) on
// (6,7), and Pensantus, a level 7 wizard with Spider Climb, diagonal to him.

const (
	spiderClimbKey  = "spell:spider-climb"
	spiderClimbTag  = "Escalada igual ao deslocamento"
	spiderClimbNote = "Pode andar por paredes e tetos, com as mãos livres. O mestre diz onde há parede ou teto."
)

// spiderHeroes are Toren, Pensantus with Spider Climb and Brisa.
func spiderHeroes(t *testing.T) func(a *armed) {
	t.Helper()
	spells := []string{spiderClimbKey, magicMissileSpell}
	return func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:halfling", 3,
			&rulesv1.AbilityScores{Strength: 8, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil, []string{cureWounds})
	}
}

// newClimbCave is the cave with a climbable corridor east of Toren, in a fight.
func newClimbCave(t *testing.T) (*cave, *playv1.Encounter) {
	t.Helper()
	c := newCaveFrom(t, spiderHeroes(t))
	c.terrain.paintSurface(grid.SurfaceClimb, corridor(7, 8, 9, 10)...)
	e := c.fight(t)
	return c, e
}

// spider has Pensantus, on his turn, cast Spider Climb on the label, and passes to Toren.
func (c *cave) spider(t *testing.T, e *playv1.Encounter, label string) *playv1.Encounter {
	t.Helper()
	e = c.passTo(t, e, "Pensantus")
	c.mustCast(t, c.ana, e, "Pensantus", spiderClimbKey, slotOfLevel(2), c.at(t, label), noCastRoll)
	return c.passTo(t, e, "Toren")
}

// wantClimbNow checks the walking and climbing speeds the combatant has now, in tenths of a foot, and that the sheet's
// climbing speed is sheet.
func (a *armed) wantClimbNow(t *testing.T, label string, walk, climb, sheet int32) {
	t.Helper()
	who := byLabel(t, a.get(t, a.master), label)
	now := who.GetSpeedsNow()
	if now.GetWalkDft() != walk || now.GetClimbDft() != climb || who.GetSpeedClimbFt() != sheet {
		t.Errorf("%s: walk %d, climb %d, sheet climb %d; want %d, %d and %d", label, now.GetWalkDft(), now.GetClimbDft(), who.GetSpeedClimbFt(), walk, climb, sheet)
	}
}

// wantSpiderCard checks the card says the tag and what the app does not count.
func wantSpiderCard(t *testing.T, card *playv1.LastingEffect) {
	t.Helper()
	if card == nil {
		t.Fatal("no card of Spider Climb")
	}
	if !slices.Contains(card.GetTagsPt(), spiderClimbTag) || !slices.Contains(card.GetChangesPt(), spiderClimbNote) {
		t.Errorf("the card = tags %q, changes %q; want %q and %q", card.GetTagsPt(), card.GetChangesPt(), spiderClimbTag, spiderClimbNote)
	}
}

// wantClimbCost checks what the options say of (9,7), three climbable squares away, and what the move there spends.
func (c *cave) wantClimbCost(t *testing.T, cost, extra int32) {
	t.Helper()
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions error = %v", err)
	}
	if r := reachableAt(opts, 9, 7); r == nil || r.GetCostDft() != cost || r.GetClimbExtraDft() != extra {
		t.Fatalf("the options say (9,7) = %v; want cost %d with %d of climb", r, cost, extra)
	}
	c.mustMove(t, c.caio, "Toren", 9, 7)
	if got := c.who(t, c.caio, "Toren").GetMovementUsedDft(); got != cost {
		t.Errorf("the move spent %d, want %d", got, cost)
	}
}

func TestSpiderClimbGivesAClimbingSpeedEqualToTheWalkingSpeed(t *testing.T) {
	t.Parallel()
	c, e := newClimbCave(t)
	c.wantClimbNow(t, "Toren", 300, 0, 0)
	e = c.passTo(t, e, "Pensantus")
	c.mustCast(t, c.ana, e, "Pensantus", spiderClimbKey, slotOfLevel(2), c.at(t, "Toren"), noCastRoll)
	card := cardOf(t, c.who(t, c.master, "Toren"), spiderClimbKey)
	wantSpiderCard(t, card)
	if !card.GetConcentration() || card.GetRoundsLeft() != 600 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 600 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	c.wantConcentrating(t, spiderClimbKey)
	c.passTo(t, e, "Toren")
	c.wantClimbNow(t, "Toren", 300, 300, 0)
	c.wantClimbCost(t, 150, 0)
}

func TestSpiderClimbAgainstTheOtherSpeeds(t *testing.T) {
	t.Parallel()
	c, e := newClimbCave(t)
	c.spider(t, e, "Toren")
	for _, tc := range []struct {
		name                   string
		walk, fly, climb       int
		walkNow, climbNow, raw int32
	}{
		{"a better climbing speed of its own stays", 30, 0, 40, 300, 400, 40},
		{"a worse one gives way", 30, 0, 20, 300, 300, 20},
		{"no walking speed gives none, whatever the flight", 0, 60, 0, 0, 0, 0},
		{"the walking speed, not the flight", 25, 60, 0, 250, 250, 0},
	} {
		c.execSQL(t, `UPDATE combatants SET speed_ft = $2, speed_fly_ft = $3, speed_climb_ft = $4 WHERE id = $1`, c.id(t, "Toren"), tc.walk, tc.fly, tc.climb)
		t.Log(tc.name)
		c.wantClimbNow(t, "Toren", tc.walkNow, tc.climbNow, tc.raw)
	}
}

func TestSpiderClimbCountsDashAndTheSpeedEffectsOnce(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, effect string
		now          int32
		dash         bool
	}{
		{"Dash", "", 600, true},
		{"Haste", "spell:haste", 600, false},
		{"Longstrider", "spell:longstrider", 400, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, e := newClimbCave(t)
			e = c.spider(t, e, "Toren")
			if tc.effect != "" {
				c.mustAddEffect(t, e, tc.effect, []string{"Toren"}, nil)
			}
			if tc.dash {
				if _, err := c.action(t, c.caio, e, "Toren", "standard:dash"); err != nil {
					t.Fatalf("Dash error = %v", err)
				}
			}
			c.wantClimbNow(t, "Toren", tc.now, tc.now, 0)
			c.wantClimbCost(t, 150, 0)
		})
	}
}

// The end of the concentration in the middle of a turn: what was spent stays, and the rest costs as a climb again.
func TestTheEndOfSpiderClimbInTheMiddleOfATurn(t *testing.T) {
	t.Parallel()
	c, e := newClimbCave(t)
	e = c.spider(t, e, "Toren")
	c.mustMove(t, c.caio, "Toren", 8, 7)
	c.dropVeil(t, e) // ends Pensantus's concentration
	if cardOf(t, c.who(t, c.master, "Toren"), spiderClimbKey) != nil {
		t.Error("the card outlasts the concentration")
	}
	if got := c.who(t, c.caio, "Toren").GetMovementUsedDft(); got != 100 {
		t.Errorf("spent after the end = %d, want 100", got)
	}
	c.wantClimbNow(t, "Toren", 300, 0, 0)
	c.mustMove(t, c.caio, "Toren", 10, 7)
	if got := c.who(t, c.caio, "Toren").GetMovementUsedDft(); got != 300 {
		t.Errorf("spent after two more climbable squares = %d, want 300", got)
	}
}

func TestUndoKindSpellCastSpiderClimb(t *testing.T) {
	t.Parallel()
	c, e := newClimbCave(t)
	e = c.passTo(t, e, "Pensantus")
	w := newUndoWatch(t, c.armed)
	w.run(t, "Patas de Aranha", nil, func() {
		c.mustCast(t, c.ana, e, "Pensantus", spiderClimbKey, slotOfLevel(2), c.at(t, "Toren"), noCastRoll)
		c.wantClimbNow(t, "Toren", 300, 300, 0)
	})
	c.wantClimbNow(t, "Toren", 300, 0, 0)
	c.wantConcentrating(t, "")
}

// Cast out of a combat, the card says it; the combat then starts with it.
func TestSpiderClimbCastBeforeTheFightEntersIt(t *testing.T) {
	t.Parallel()
	c := newCaveFrom(t, spiderHeroes(t))
	c.terrain.paintSurface(grid.SurfaceClimb, corridor(7, 8, 9, 10)...)
	c.mustCastOut(t, c.ana, c.pens, spiderClimbKey, slotOfLevel(2), false, []*charactersv1.Character{c.toren})
	c.wantSpiderTagsOutside(t)
	c.fight(t)
	wantSpiderCard(t, cardOf(t, c.who(t, c.master, "Toren"), spiderClimbKey))
	c.wantClimbNow(t, "Toren", 300, 300, 0)
	c.wantClimbCost(t, 150, 0)
}

// wantSpiderTagsOutside checks the card Toren's player reads out of a combat says the tag and the note.
func (c *cave) wantSpiderTagsOutside(t *testing.T) {
	t.Helper()
	res, err := c.caio.lasting.ListCharacterEffects(t.Context(), connect.NewRequest(&playv1.ListCharacterEffectsRequest{CampaignId: c.campaignID}))
	if err != nil {
		t.Fatalf("ListCharacterEffects() error = %v", err)
	}
	for _, f := range res.Msg.GetEffects() {
		if f.GetCharacterId() == c.toren.GetId() {
			if !slices.Contains(f.GetTagsPt(), spiderClimbTag) || !slices.Contains(f.GetTagsPt(), spiderClimbNote) {
				t.Errorf("out of a combat the tags are %q", f.GetTagsPt())
			}
			return
		}
	}
	t.Error("Toren has no effect out of a combat")
}

// Without a map nothing is painted: the card says it and the speeds hold.
func TestSpiderClimbWithoutAMap(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, spiderHeroes(t))
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 20, "Toren": 15, "Brisa": 10}, reveal: []string{"Goblin"}, theatre: true,
	})
	a.mustCast(t, a.ana, e, "Pensantus", spiderClimbKey, slotOfLevel(2), a.at(t, "Toren"), noCastRoll)
	wantSpiderCard(t, cardOf(t, byLabel(t, a.get(t, a.caio), "Toren"), spiderClimbKey))
	a.wantClimbNow(t, "Toren", 300, 300, 0)
}
