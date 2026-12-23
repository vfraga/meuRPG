package play

import (
	"testing"
	"time"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The mover nobody notices (#1163, SRD 5.1 "Opportunity Attacks": only a creature you can see
// provokes). These tests need the database (MEURPG_TEST_DATABASE_URL).

// hidFrom records, as a hide would, whether the observer noticed the hider.
func (a *armed) hidFrom(t *testing.T, e *playv1.Encounter, hider, observer string, noticed bool) {
	t.Helper()
	if err := playdb.New(a.h.pool).UpsertHiding(t.Context(), playdb.UpsertHidingParams{
		HiderID: a.id(t, hider), ObserverID: a.id(t, observer), EncounterID: e.GetId(), Noticed: noticed, Total: 20, Passive: 10, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("UpsertHiding(%s from %s) error = %v", hider, observer, err)
	}
}

// An invisible character leaves a reach on a map without fog: only a creature that senses it may react.
func TestAnInvisibleMoverProvokesOnlyWhoSensesIt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, key string
		want      bool
	}{
		{"an orc", "monster:orc", false},
		{"truesight", "monster:pit-fiend", true},
		{"blindsight", "monster:giant-bat", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			e := c.bestiaryFight(t, false, beast{"Vigia", tc.key, 7, 7})
			c.setConditions(t, e, "Toren", "condition:invisible")
			c.walkAway(t)
			var want []string
			if tc.want {
				want = []string{"Vigia"}
			}
			c.wantOffered(t, tc.name, want...)
		})
	}
}

// An unnoticed hider walks out: who noticed it is offered the attack, who did not is not.
func TestAnUnnoticedHiderProvokesOnlyWhoNoticedIt(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.bestiaryFight(t, false, beast{"Orc", "monster:orc", 6, 6}, beast{"Bandido", "monster:bandit", 7, 7})
	c.hidFrom(t, e, "Toren", "Orc", false)
	c.hidFrom(t, e, "Toren", "Bandido", true)
	c.walkAway(t)
	c.wantOffered(t, "a hider the orc did not notice", "Bandido")
}

// Blindsight passes a hide; truesight does not, for a hide is no invisibility.
func TestBlindsightPassesAHideAndTruesightDoesNot(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, key string
		want      bool
	}{
		{"blindsight", "monster:giant-bat", true},
		{"truesight", "monster:pit-fiend", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			e := c.bestiaryFight(t, false, beast{"Vigia", tc.key, 7, 7})
			c.hidFrom(t, e, "Toren", "Vigia", false)
			c.walkAway(t)
			var want []string
			if tc.want {
				want = []string{"Vigia"}
			}
			c.wantOffered(t, tc.name, want...)
		})
	}
}

// goblinLeavesToren is a goblin, on turn, walking out of Toren's reach, invisible and outlined or not.
func goblinLeavesToren(t *testing.T, invisible, outlined bool) *cave {
	t.Helper()
	c := newCave(t)
	e := c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: c.goblins.GetId()}},
		npcRolls: []int{20},
		players:  map[string]int32{"Toren": 5, "Pensantus": 4, "Brisa": 3},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {6, 7}, "Pensantus": {2, 7}, "Brisa": {3, 7}, "Goblin": {7, 7}},
	})
	if invisible {
		c.setConditions(t, e, "Goblin", "condition:invisible")
	}
	if outlined {
		c.mustAddEffect(t, e, "spell:faerie-fire", []string{"Goblin"}, c.rounds(t, 10, "Goblin"))
	}
	c.passTo(t, e, "Goblin")
	c.moveOffering(t, "Goblin", 10, 7)
	return c
}

// A player is asked nothing about an invisible foe that leaves their reach, unless Faerie Fire outlines
// it. The outlined row passed on main before #1163: it keeps the fix from forgetting the outline
// (#1402).
func TestAnInvisibleFoeLeavingAReachAsksThePlayerOnlyIfSeen(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                string
		invisible, outlined bool
		want                int
	}{
		{"visible", false, false, 1},
		{"invisible", true, false, 0},
		{"invisible and outlined", true, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := goblinLeavesToren(t, tc.invisible, tc.outlined)
			if got := c.offersOf(t, c.caio); len(got) != tc.want {
				t.Errorf("Toren's player reads %v, want %d offers", got, tc.want)
			}
		})
	}
}

// The master's offer by hand is refused for a mover the reactor cannot notice, as for a blinded one.
func TestTheHandOfferRefusesAMoverTheReactorCannotNotice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		make func(t *testing.T, c *cave, e *playv1.Encounter)
	}{
		{"invisible", func(t *testing.T, c *cave, e *playv1.Encounter) {
			t.Helper()
			c.setConditions(t, e, "Toren", "condition:invisible")
		}},
		{"unnoticed", func(t *testing.T, c *cave, e *playv1.Encounter) {
			t.Helper()
			c.hidFrom(t, e, "Toren", "Goblin 1", false)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			e := c.oppFight(t)
			tc.make(t, c, e)
			_, err := c.offer(t, c.master, e, "Toren", "Goblin 1")
			wantBlockedBy(t, "offer on a mover nobody notices", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_OPPORTUNITY)
		})
	}
}

// SRD 5.1, "Parry": the creature must see the attacker. An attack from an unnoticed hide is parried neither by the
// server nor by the master's answer, though the attack gives the attacker away.
func TestAnUnnoticedAttackerIsNeverParried(t *testing.T) {
	t.Parallel()
	for name, fight := range map[string]func(*testing.T, string, string) (*armed, *playv1.Encounter){"server": autoParryFight, "asked": parryFight} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := fight(t, knightKey, knight)
			a.hidFrom(t, e, "Toren", knight, false)
			hit := a.mustAttack(t, a.master, e, "Toren", battleaxe, knight, twoD20(knightHit))
			if hit.GetRoll().GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_HIT || a.windowOf(t, a.master, parryKind) != nil || a.reactionUsedBy(t, knight) {
				t.Errorf("the attack = %v, the Parry's window = %v, want a hit nobody parries", hit.GetRoll(), a.windowOf(t, a.master, parryKind))
			}
		})
	}
}
