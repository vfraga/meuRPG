package characters

import (
	"context"
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The high elf's cantrip is cast with Intelligence, and its damage grows with the character's level (SRD 5.1, Elf, High
// Elf, Cantrip). These tests need the database (MEURPG_TEST_DATABASE_URL).

func TestTheHighElfsCantripIsCastInCombatWithIntelligence(t *testing.T) {
	t.Parallel()
	const source = "trait:high-elf-cantrip"
	for _, tc := range []struct {
		name, class, subclass string
		level                 int32
		toHit                 int
		damage                string
		picks                 []string
	}{
		{"a level 4 fighter", "class:fighter", "subclass:champion", 4, 5, "1d10+0 damage-type:fire", []string{"feature:fighter-fighting-style-defense"}},
		{"a level 5 fighter", "class:fighter", "subclass:champion", 5, 6, "2d10+0 damage-type:fire", []string{"feature:fighter-fighting-style-defense"}},
		{"a level 4 cleric", "class:cleric", "subclass:life", 4, 5, "1d10+0 damage-type:fire", nil},
		{"a level 5 cleric", "class:cleric", "subclass:life", 5, 6, "2d10+0 damage-type:fire", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			master := h.newUser("Mestre")
			p := h.newUser("Jogador")
			campaign := h.newCampaign(master, "Mirathel", p)
			// Intelligence 15 + 1 of the high elf = 16 (+3); Wisdom 10, so a cleric's own numbers differ.
			sheet := casterSheet(tc.class, tc.subclass, tc.level, 14, 12, 14, 15, 10, 10, nil, nil, append(tc.picks, rules.ScopedChoice(source, "spell:fire-bolt"))...)
			sheet.GetFull().RaceKey, sheet.GetFull().SubraceKey = "race:elf", "subrace:high-elf"
			ch := p.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Ilvara", sheet)

			tx, err := h.pool.Begin(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) })

			bolt, err := h.svc.GrantedCombatSpell(t.Context(), tx, campaign, ch.GetId(), "spell:fire-bolt", source, 0, "")
			if err != nil {
				t.Fatalf("GrantedCombatSpell(fire bolt) error = %v", err)
			}
			if bolt.ToHit != tc.toHit {
				t.Errorf("attack bonus = %+d, want %+d (proficiency and Intelligence)", bolt.ToHit, tc.toHit)
			}
			if got := damagesOf(bolt); !slices.Equal(got, []string{tc.damage}) {
				t.Errorf("damage = %v, want %s", got, tc.damage)
			}
		})
	}
}
