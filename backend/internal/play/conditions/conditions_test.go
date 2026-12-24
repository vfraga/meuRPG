package conditions

import (
	"slices"
	"testing"
)

func TestWithAndWithout(t *testing.T) {
	t.Parallel()
	all, added := With([]string{"a"}, []string{"a", "b"})
	if !slices.Equal(all, []string{"a", "b"}) || !slices.Equal(added, []string{"b"}) {
		t.Errorf("With = %v, added %v", all, added)
	}
	if got := Without(all, added); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Without = %v", got)
	}
}
