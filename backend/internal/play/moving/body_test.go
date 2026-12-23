package moving

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

func TestAProneCreatureMustStandUpFirstUnlessTheMasterAsks(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		body         Body
		master, want bool
	}{
		"standing":            {body: Body{WalkFt: 30}},
		"prone":               {body: Body{WalkFt: 30, Prone: true}, want: true},
		"prone in the air":    {body: Body{WalkFt: 30, FlyFt: 60, Airborne: true, Prone: true}, want: true},
		"prone, the master's": {body: Body{WalkFt: 30, Prone: true}, master: true},
	} {
		if got := tc.body.MustStandUpFirst(tc.master); got != tc.want {
			t.Errorf("%s: MustStandUpFirst = %v, want %v", name, got, tc.want)
		}
	}
}

func TestOnlyACrawlingCreaturePaysTwiceForAFoot(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		body Body
		want int
	}{
		"standing":         {body: Body{WalkFt: 30}, want: 1},
		"prone":            {body: Body{WalkFt: 30, Prone: true}, want: 2},
		"prone in the air": {body: Body{WalkFt: 30, FlyFt: 60, Airborne: true, Prone: true}, want: 1},
	} {
		if got := tc.body.CrawlFactor(); got != tc.want {
			t.Errorf("%s: CrawlFactor = %d, want %d", name, got, tc.want)
		}
	}
}

func TestASpendByNumberTakesTheFeetTheCrawlOrTheJump(t *testing.T) {
	t.Parallel()
	body := Body{WalkFt: 30, JumpLongDFt: 140, JumpHighDFt: 50}
	prone := body
	prone.Prone = true
	for name, tc := range map[string]struct {
		body Body
		req  *playv1.SpendMovementRequest
		want Spend
	}{
		"feet":  {body: body, req: &playv1.SpendMovementRequest{DistanceFt: 10}, want: Spend{CostDFt: 100, DistanceDFt: 100}},
		"crawl": {body: prone, req: &playv1.SpendMovementRequest{DistanceFt: 10}, want: Spend{CostDFt: 200, DistanceDFt: 100, Crawls: true}},
		"long, running": {
			body: body, req: &playv1.SpendMovementRequest{Jump: playv1.JumpKind_JUMP_KIND_LONG, JumpDft: 100, JumpRunningStart: true},
			want: Spend{CostDFt: 100, DistanceDFt: 100, LimitDFt: 140},
		},
		"high, standing": {
			body: body, req: &playv1.SpendMovementRequest{Jump: playv1.JumpKind_JUMP_KIND_HIGH, JumpDft: 20},
			want: Spend{CostDFt: 20, HeightDFt: 20, LimitDFt: 25},
		},
	} {
		if got := tc.body.SpendOf(tc.req); got != tc.want {
			t.Errorf("%s: SpendOf = %+v, want %+v", name, got, tc.want)
		}
	}
}

func TestASpendProblemNamesWhatIsWrong(t *testing.T) {
	t.Parallel()
	long := playv1.JumpKind_JUMP_KIND_LONG
	for name, tc := range map[string]struct {
		req   *playv1.SpendMovementRequest
		valid bool
	}{
		"feet":                  {req: &playv1.SpendMovementRequest{DistanceFt: 5}, valid: true},
		"no feet":               {req: &playv1.SpendMovementRequest{}},
		"too many feet":         {req: &playv1.SpendMovementRequest{DistanceFt: 601}},
		"a jump, no feet":       {req: &playv1.SpendMovementRequest{Jump: long, JumpDft: 1000}, valid: true},
		"a jump of zero":        {req: &playv1.SpendMovementRequest{Jump: long, DistanceFt: 5}},
		"a jump too long":       {req: &playv1.SpendMovementRequest{Jump: long, JumpDft: 1001}},
		"an unknown jump":       {req: &playv1.SpendMovementRequest{Jump: 9, JumpDft: 10}},
		"a landing, no jump":    {req: &playv1.SpendMovementRequest{DistanceFt: 5, LandingDifficult: true}},
		"a landing of a height": {req: &playv1.SpendMovementRequest{Jump: playv1.JumpKind_JUMP_KIND_HIGH, JumpDft: 20, LandingDifficult: true}},
	} {
		if got := SpendProblem(tc.req, 600, 1000); (got == "") != tc.valid {
			t.Errorf("%s: SpendProblem = %q, want valid %v", name, got, tc.valid)
		}
	}
}

func TestOnlyACreatureWithBothSpeedsThatDoesNotHoverMayChoose(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		body Body
		want bool
	}{
		"walks only":      {body: Body{WalkFt: 30}},
		"flies only":      {body: Body{FlyFt: 30}},
		"walks and flies": {body: Body{WalkFt: 10, FlyFt: 80}, want: true},
		"hovers":          {body: Body{WalkFt: 30, FlyFt: 30, Hovers: true}},
	} {
		if got := tc.body.MayChoose(); got != tc.want {
			t.Errorf("%s: MayChoose = %v, want %v", name, got, tc.want)
		}
	}
}

func TestASpeedTakenAwayStopsAtZero(t *testing.T) {
	t.Parallel()
	body := Body{WalkFt: 5, SpeedAddFt: -10, Dashed: true}
	if got := body.At(body.WalkFt); got != 0 {
		t.Errorf("At = %d, want 0", got)
	}
}
