package effecttext

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestAddedAudience(t *testing.T) {
	t.Parallel()
	const all, owner, public = "all", rules.EffectVisibilityOwner, rules.EffectVisibilityPublic
	for _, tc := range []struct{ stored, own, added, want string }{
		{owner, owner, public, public}, // a web: its entry is its owner's, the restraint it adds is public
		{owner, owner, owner, owner},
		{all, owner, public, public}, // chosen for all by hand
		{all, owner, owner, owner},
		{all, public, public, public},
		{all, public, owner, owner},
		{owner, public, public, owner}, // narrowed by hand
		{owner, public, owner, owner},
		{owner, "master", public, public}, // a master's entry opened to the owner: a widening
	} {
		if got := AddedAudience(tc.stored, tc.own, tc.added); got != tc.want {
			t.Errorf("AddedAudience(%q, %q, %q) = %q, want %q", tc.stored, tc.own, tc.added, got, tc.want)
		}
	}
}
