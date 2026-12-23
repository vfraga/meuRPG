package apiwords

import (
	"strings"
	"testing"
)

func TestASaveThatRestrainsSaysTheConditionsName(t *testing.T) {
	t.Parallel()
	if text := ZoneSave("Destreza", "", false, false, true); !strings.Contains(text, "impedido até se soltar") {
		t.Errorf("a restraining zone's save says %q, want the condition's own name", text)
	}
}
