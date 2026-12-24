package rules

import (
	"strings"
	"testing"
)

// An option of an ability score increase has no stored key (#1704): a client that sends the
// empty one is told so, in words of its own.
func TestAnEmptyChoiceKeyIsRefusedAsEmpty(t *testing.T) {
	t.Parallel()
	b := druidOf(1)
	b.FeatureChoices = []string{""}
	err := validate(b, loadForTest(t).c)
	if err == nil || !strings.Contains(err.Error(), "feature_choice_keys[0]") || !strings.Contains(err.Error(), "empty") {
		t.Errorf("err = %v", err)
	}
}
