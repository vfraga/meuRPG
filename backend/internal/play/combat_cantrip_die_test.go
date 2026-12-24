package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The die of an always-on bonus_damage on a cantrip that rolls to hit (RollAttack). The names are invented.

// dieKey is the feature that gives the die.
func (a *armed) dieKey(t *testing.T) string {
	t.Helper()
	for _, f := range a.pens.GetDerived().GetFeatures() {
		if f.GetName() == "Foco Ardente" {
			return f.GetKey()
		}
	}
	t.Fatalf("Pensantus has no Foco Ardente among %v", a.pens.GetDerived().GetFeatures())
	return ""
}

var (
	dieFocus = cantripCaster{class: "class:wizard", subLevel: 2, level: 3, raceKey: "race:gnome", cantripKeys: []string{fireBolt}, dieSides: 8}
	dieBeams = cantripCaster{class: "class:warlock", subLevel: 1, level: 5, raceKey: "race:human", cantripKeys: []string{blast}, dieSides: 8}
	dieSurge = cantripCaster{class: "class:warlock", subLevel: 1, level: 5, raceKey: "race:human", cantripKeys: []string{blast}, dieSides: 8, fighter: 2}
)

// dieShot is one Fire Bolt of the caster with the die, and what it deals.
type dieShot struct {
	name      string
	bonusType string
	face      int32
	outcome   playv1.AttackOutcome
	dice      int32 // of the die
	faces     []int
	amount    int32
}

func TestAFireBoltHitTakesTheDie(t *testing.T) {
	t.Parallel()
	for _, tc := range []dieShot{
		{"a hit", "", 15, hit, 1, []int{4, 5}, 9},
		{"a die of another type", "damage-type:cold", 15, hit, 1, []int{4, 5}, 9},
		{"a critical", "", 20, crit, 2, []int{4, 6, 5, 7}, 22},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantDieShot(t, tc)
		})
	}
}

// wantDieShot fires the case's cantrip and checks the part offered, the roll and the log's part line.
func wantDieShot(t *testing.T, tc dieShot) {
	t.Helper()
	who := dieFocus
	who.bonusType = tc.bonusType
	g := newCantripTable(t, who)
	e := g.focusFight(t)
	key := g.dieKey(t)
	pending := wantHit(t, tc.name, g.mustAttack(t, g.ana, e, "Pensantus", fireBolt, "Capitão Goblin", d20(tc.face)), tc.outcome)
	want := tc.bonusType
	if want == "" {
		want = fireType
	}
	p := diePartOf(pending.GetParts(), key)
	if len(pending.GetParts()) != 2 || p.GetDiceCount() != tc.dice || p.GetDiceSides() != 8 || p.GetDamageTypeKey() != want || p.GetLabelPt() != "Foco Ardente" || pending.GetBonus() != 0 {
		t.Fatalf("parts = %v, want the fire dice and %dd8 of %s", pending.GetParts(), tc.dice, want)
	}
	g.h.roller.queue(tc.faces...)
	rolled := g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage).GetPendingDamage()
	if rolled.GetAmount() != tc.amount {
		t.Errorf("damage = %d, want %d", rolled.GetAmount(), tc.amount)
	}
	if line := dieRollOf(g.loggedParts(t, e), key); line.GetDiceCount() != tc.dice || line.GetDamageTypeKey() != want {
		t.Errorf("the log's die line = %v, want %dd8 of %s", line, tc.dice, want)
	}
}

// beamShot is one beam: its d20 and whether its hit asks for the die.
type beamShot struct {
	face int32
	die  bool
}

// shootBeam fires one beam and, on a hit, rolls its damage and checks the die.
func (a *armed) shootBeam(t *testing.T, e *playv1.Encounter, b beamShot) {
	t.Helper()
	res := a.mustAttack(t, a.ana, e, "Pensantus", blast, "Capitão Goblin", d20(b.face))
	pending := res.GetPendingDamage()
	if pending == nil {
		return
	}
	got := diePartOf(pending.GetParts(), a.dieKey(t)) != nil
	if got != b.die {
		t.Errorf("the beam offers the die = %v, want %v (parts %v)", got, b.die, pending.GetParts())
	}
	faces, amount := []int{2}, int32(2)
	if got {
		faces, amount = []int{2, 1}, 3
	}
	a.h.roller.queue(faces...)
	if n := a.mustDamage(t, a.ana, e, pending.GetId(), inAppDamage).GetPendingDamage().GetAmount(); n != amount {
		t.Errorf("damage = %d, want %d", n, amount)
	}
}

func TestEldritchBlastsBeamsShareOneDie(t *testing.T) {
	t.Parallel()
	for name, beams := range map[string][]beamShot{
		"the first beam hits":   {{15, true}, {15, false}},
		"the first beam misses": {{2, false}, {15, true}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newCantripTable(t, dieBeams)
			e := g.focusFight(t)
			for _, b := range beams {
				g.shootBeam(t, e, b)
			}
		})
	}
}

// A second casting on the same turn, with Action Surge's action, has a die of its own.
func TestASecondCastingOfTheTurnHasADieOfItsOwn(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, dieSurge)
	e := g.focusFight(t)
	g.shootBeam(t, e, beamShot{15, true})
	g.shootBeam(t, e, beamShot{15, false})
	if _, err := g.feature(t, g.ana, e, "Pensantus", actionSurgeKey, noTakeRoll); err != nil {
		t.Fatalf("Action Surge: %v", err)
	}
	g.shootBeam(t, e, beamShot{15, true})
}

func TestTheUndoOfACantripsDamageFreesTheDie(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, dieBeams)
	e := g.focusFight(t)
	pending := wantHit(t, "beam", g.mustAttack(t, g.ana, e, "Pensantus", blast, "Capitão Goblin", d20(15)), hit)
	g.undoes(t, "the damage of a beam with the die", func() {
		g.h.roller.queue(2, 1)
		g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage)
	})
	if diePartOf(g.offeredParts(t, e, pending.GetId()), g.dieKey(t)) == nil {
		t.Error("the damage no longer offers the die after the undo")
	}
}

// The die is a player's: an NPC with a full sheet of the same subclass rolls the plain cantrip.
func TestAnNPCOfTheSameSubclassHasNoDie(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, dieFocus)
	made, err := g.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: g.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Nádia", Sheet: g.pens.GetSheet(),
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Nádia) error = %v", err)
	}
	e := g.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: made.Msg.GetCharacter().GetId(), Hidden: new(false)}, {CharacterId: g.capitao.GetId(), Hidden: new(false)}},
		npcRolls: []int{20, 1},
		players:  map[string]int32{"Pensantus": 10, "Toren": 8, "Brisa": 5},
		at:       map[string][2]int32{"Nádia": {10, 3}, "Capitão Goblin": {4, 3}, "Pensantus": {10, 8}, "Toren": {3, 8}, "Brisa": {8, 8}},
	})
	pending := wantHit(t, "fire bolt", g.mustAttack(t, g.master, e, "Nádia", fireBolt, "Capitão Goblin", d20(15)), hit)
	if slices.ContainsFunc(pending.GetParts(), func(p *playv1.DamagePart) bool { return p.GetDiceSides() == 8 }) {
		t.Errorf("parts = %v, want no die", pending.GetParts())
	}
}

// A beam held by a reaction window is still of the casting of the beam before it: one die in all.
func TestABeamHeldForAReactionSharesTheCastingsDie(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, dieBeams)
	e := g.focusFight(t)
	g.shootBeam(t, e, beamShot{15, true})
	g.setRules(t, enemyReactionsAlways) // the master's check holds every attack and hit on an enemy
	g.mustAttack(t, g.ana, e, "Pensantus", blast, "Capitão Goblin", d20(15))
	for range 2 { // the attack's check, then the hit's
		w := g.windowOf(t, g.master, playv1.ReactionKind_REACTION_KIND_MASTER_CHECK)
		if w == nil {
			t.Fatal("the master has no check to answer")
		}
		g.mustAnswer(t, g.master, e, w.GetId(), passAnswer)
	}
	listed := g.mustOptions(t, g.ana, e, "Pensantus").GetPendingDamages()
	if len(listed) != 1 || diePartOf(listed[0].GetParts(), g.dieKey(t)) != nil {
		t.Errorf("pending damages = %v, want the held beam's with no die: the first beam took it", listed)
	}
}
