package featurepay_test

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/featurepay"
)

func TestCheck(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                  string
		minLevel              int
		level                 int32
		usesLeft, cost        int
		wantUseLeft, wantFail bool
	}{
		{name: "no use left and the lowest circle", minLevel: 2, level: 2, cost: 1},
		{name: "a higher circle", minLevel: 2, level: 9},
		{name: "fewer uses than one casting costs", minLevel: 1, level: 1, usesLeft: 1, cost: 2},
		{name: "an entry no slot pays", level: 1, wantFail: true},
		{name: "a use left", minLevel: 1, level: 1, usesLeft: 1, wantUseLeft: true, wantFail: true},
		{name: "below the lowest circle", minLevel: 2, level: 1, wantFail: true},
		{name: "above the ninth circle", minLevel: 1, level: 10, wantFail: true},
	} {
		useLeft, err := featurepay.Check(c.minLevel, &playv1.SpellSlot{Level: c.level}, c.usesLeft, c.cost)
		if useLeft != c.wantUseLeft || (err != nil) != c.wantFail {
			t.Errorf("%s: Check() = %v, %v; want use left %v, refused %v", c.name, useLeft, err, c.wantUseLeft, c.wantFail)
		}
	}
}
