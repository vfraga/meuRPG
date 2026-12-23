package effecttext

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

func TestADurationKindReadsBackAsItWasWritten(t *testing.T) {
	for n := range playv1.EffectDurationKind_name {
		k := playv1.EffectDurationKind(n)
		if k == playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNSPECIFIED {
			continue
		}
		if got := DurationKindProto(DurationKindOf(k)); got != k {
			t.Errorf("%v reads back as %v", k, got)
		}
	}
}

func TestSourceKindProtoOfAnEffectTheMasterMade(t *testing.T) {
	if got := SourceKindProto("", true); got != playv1.EffectSourceKind_EFFECT_SOURCE_KIND_CONDITION {
		t.Errorf("only conditions = %v", got)
	}
	if got := SourceKindProto("", false); got != playv1.EffectSourceKind_EFFECT_SOURCE_KIND_MASTER {
		t.Errorf("anything else = %v", got)
	}
	if got := SourceKindProto(SourceItem, true); got != playv1.EffectSourceKind_EFFECT_SOURCE_KIND_ITEM {
		t.Errorf("an item = %v", got)
	}
}
