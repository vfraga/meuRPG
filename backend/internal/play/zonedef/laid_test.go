package zonedef

import (
	"context"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestLaid(t *testing.T) {
	t.Parallel()
	noContent := func(context.Context) *rules.Content { return nil }
	for _, tc := range []struct {
		name, key      string
		placed, failed bool
		want           bool
	}{
		{"an SRD zone the server placed", "spell:moonbeam", true, false, true},
		{"a wall", "spell:wall-of-fire", true, false, true},
		{"no point chosen, or no map", "spell:web", false, false, false},
		{"a cast that failed", "spell:web", true, true, false},
		{"an area that keeps no zone, rules unreadable", "spell:fireball", true, false, false},
	} {
		if got := Laid(t.Context(), tc.key, tc.placed, tc.failed, noContent); got != tc.want {
			t.Errorf("%s: Laid() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
