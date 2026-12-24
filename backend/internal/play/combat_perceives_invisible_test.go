package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A creature that perceives the invisible one, by blindsight or truesight in range, neither gives
// it advantage nor takes disadvantage against it (RN-22, SRD 5.1). The mode is the true one for
// every reader; the list a player reads is what they would expect from what they know, plus the
// fewest "Outra fonte" lines that make it agree with the mode (RN-10). These tests need the
// database (MEURPG_TEST_DATABASE_URL). The fixture is blurHeroes in the cave.

// The source the master reads for an invisibility that the target perceives.
const perceivesInvisibleSource = playv1.AdvantageSourceKind(121)

// sensedFight starts the cave fight with one creature beside Toren; Toren plays first.
func sensedFight(t *testing.T, key string) (*cave, *playv1.Encounter) {
	t.Helper()
	c := newBlurCave(t)
	e := c.bestiaryFight(t, false, beast{"Vigia", key, 7, 7})
	return c, e
}

type invisibleAttackerCase struct {
	name, key string
	want      playv1.RollMode
	dice      int
}

// The attacker is invisible by the master's hand. The options, the roll mode request, the roll and
// a spell attack give the same mode.
func TestAnInvisibleAttackerHasNoAdvantageAgainstATargetThatPerceivesIt(t *testing.T) {
	t.Parallel()
	for _, tc := range []invisibleAttackerCase{
		{name: "truesight", key: "monster:pit-fiend", want: playv1.RollMode_ROLL_MODE_NORMAL, dice: 1},
		{name: "blindsight", key: "monster:giant-bat", want: playv1.RollMode_ROLL_MODE_NORMAL, dice: 1},
		{name: "darkvision only", key: "monster:orc", want: playv1.RollMode_ROLL_MODE_ADVANTAGE, dice: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runInvisibleAttacker(t, tc)
		})
	}
}

func runInvisibleAttacker(t *testing.T, tc invisibleAttackerCase) {
	t.Helper()
	c, e := sensedFight(t, tc.key)
	c.setConditions(t, e, "Toren", veilCondition)
	c.setConditions(t, e, "Brisa", veilCondition)
	if got := c.battleaxeOn(t, c.caio, e, "Vigia").GetRollMode(); got != tc.want {
		t.Errorf("options: mode = %v, want %v", got, tc.want)
	}
	c.wantRequestSuggests(t, e, tc.want)
	roll := c.mustAttack(t, c.caio, e, "Toren", battleaxe, "Vigia", inAppRoll).GetRoll()
	if roll.GetMode() != tc.want || len(roll.GetD20().GetFaces()) != tc.dice {
		t.Errorf("RollAttack: mode = %v with %d d20, want %v with %d", roll.GetMode(), len(roll.GetD20().GetFaces()), tc.want, tc.dice)
	}
	e = c.passTo(t, e, "Brisa")
	bolt := c.mustCast(t, c.bia, e, "Brisa", guidingBolt, slotOfLevel(1), c.at(t, "Vigia"), spellRollInApp).GetCast().GetTargets()[0]
	if bolt.GetAttackMode() != tc.want {
		t.Errorf("spell attack: mode = %v, want %v", bolt.GetAttackMode(), tc.want)
	}
}

// wantRequestSuggests asks for advantage with Toren's battleaxe: a normal suggestion takes the
// request, and an advantage one refuses it, as nothing is better.
func (c *cave) wantRequestSuggests(t *testing.T, e *playv1.Encounter, want playv1.RollMode) {
	t.Helper()
	res, err := c.caio.combat.RequestRollMode(t.Context(), connect.NewRequest(&playv1.RequestRollModeRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), AttackerId: c.id(t, "Toren"), AttackKey: battleaxe, TargetId: c.id(t, "Vigia"),
		RollMode: playv1.RollMode_ROLL_MODE_ADVANTAGE, Reason: "ele está distraído", IdempotencyKey: newKey(),
	}))
	if want == playv1.RollMode_ROLL_MODE_ADVANTAGE {
		if connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("request: error = %v, want invalid_argument, the suggestion being advantage", err)
		}
		return
	}
	if err != nil {
		t.Errorf("request: error = %v, want a suggestion of %v", err, want)
		return
	}
	asked := res.Msg.GetRequest()
	if asked.GetSuggestedMode() != want {
		t.Errorf("request: %v, want a suggestion of %v", asked, want)
	}
	if err := c.rmCancel(t, c.caio, e, asked.GetId()); err != nil {
		t.Errorf("CancelRollModeRequest() error = %v", err)
	}
}

// An invisible target gives no disadvantage to the creature that perceives it.
func TestAnInvisibleTargetGivesNoDisadvantageToAnAttackerThatPerceivesIt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		key  string
		want playv1.RollMode
	}{
		"truesight":       {"monster:pit-fiend", playv1.RollMode_ROLL_MODE_NORMAL},
		"blindsight":      {"monster:giant-bat", playv1.RollMode_ROLL_MODE_NORMAL},
		"darkvision only": {"monster:orc", playv1.RollMode_ROLL_MODE_DISADVANTAGE},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, e := sensedFight(t, tc.key)
			c.setConditions(t, e, "Toren", veilCondition)
			e = c.passTo(t, e, "Vigia")
			tg := c.firstAttackOn(t, e, "Vigia", "Toren")
			if tg.GetRollMode() != tc.want {
				t.Errorf("options: mode = %v, want %v (sources %v)", tg.GetRollMode(), tc.want, tg.GetSources())
			}
			key := c.mustOptions(t, c.master, e, "Vigia").GetAttackTargets()[0].GetAttackKey()
			roll := c.mustAttack(t, c.master, e, "Vigia", key, "Toren", inAppRoll).GetRoll()
			if roll.GetMode() != tc.want {
				t.Errorf("RollAttack: mode = %v, want %v", roll.GetMode(), tc.want)
			}
		})
	}
}

// listCase is what Toren's player knows (Toren invisible, the target restrained, Toren poisoned)
// and whether the target perceives him; lines are the sources he reads.
type listCase struct {
	name                            string
	invisible, restrained, poisoned bool
	perceived                       bool
	want                            playv1.RollMode
	lines                           []string
}

const (
	invisibleLine  = "INVISIBLE_ATTACKER ADVANTAGE"
	restrainedLine = "RESTRAINED_TARGET ADVANTAGE"
	poisonedLine   = "POISONED_ATTACKER DISADVANTAGE"
	otherLine      = "OTHER_SOURCE DISADVANTAGE"
)

// sourceLines writes each source as its kind and effect, sorted.
func sourceLines(sources []*playv1.AdvantageSource) []string {
	var out []string
	for _, s := range sources {
		out = append(out, strings.TrimPrefix(s.GetKind().String(), "ADVANTAGE_SOURCE_KIND_")+" "+strings.TrimPrefix(s.GetEffect().String(), "ROLL_MODE_"))
	}
	slices.Sort(out)
	return out
}

// resolved is the mode the listed effects give: both signs cancel.
func resolved(sources []*playv1.AdvantageSource) playv1.RollMode {
	has := func(m playv1.RollMode) bool {
		return slices.ContainsFunc(sources, func(s *playv1.AdvantageSource) bool { return s.GetEffect() == m })
	}
	adv, dis := has(playv1.RollMode_ROLL_MODE_ADVANTAGE), has(playv1.RollMode_ROLL_MODE_DISADVANTAGE)
	switch {
	case adv && !dis:
		return playv1.RollMode_ROLL_MODE_ADVANTAGE
	case dis && !adv:
		return playv1.RollMode_ROLL_MODE_DISADVANTAGE
	default:
		return playv1.RollMode_ROLL_MODE_NORMAL
	}
}

// wantPlayerRead checks the mode, that the list gives it, the exact list and that the answer names
// no sense.
func wantPlayerRead(t *testing.T, what string, tc listCase, mode playv1.RollMode, sources []*playv1.AdvantageSource, answer proto.Message) {
	t.Helper()
	want := slices.Sorted(slices.Values(tc.lines))
	if got := sourceLines(sources); mode != tc.want || !slices.Equal(got, want) {
		t.Errorf("%s: mode %v, list %v; want %v, %v", what, mode, got, tc.want, want)
	}
	if got := resolved(sources); got != mode {
		t.Errorf("%s: the list gives %v, the mode read is %v", what, got, mode)
	}
	for _, s := range sources {
		if s.GetKind() == playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_OTHER_SOURCE && s.GetTextPt() != "Outra fonte: desvantagem" {
			t.Errorf("%s: the other source reads %q", what, s.GetTextPt())
		}
		if s.GetKind() == perceivesInvisibleSource {
			t.Errorf("%s: the player reads the kind %d", what, perceivesInvisibleSource)
		}
	}
	raw, err := protojson.Marshal(answer)
	if err != nil {
		t.Fatalf("%s: Marshal() error = %v", what, err)
	}
	for _, word := range []string{"às cegas", "verdadeira", "sísmico", "PERCEIVES_INVISIBLE"} {
		if strings.Contains(string(raw), word) {
			t.Errorf("%s: the player's answer names a sense (%q)", what, word)
		}
	}
}

// The list a player reads always gives the mode they read; it holds what they know to be true,
// then the fewest "Outra fonte" lines, and leaves out a line only when no line added can make the
// two agree. Each known advantage and disadvantage, against a target that perceives Toren or not.
func TestTheListOfAnInvisibleAttackersPlayerAgreesWithTheMode(t *testing.T) {
	t.Parallel()
	for _, tc := range listCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runList(t, tc)
		})
	}
}

func listCases() []listCase {
	normal, adv, dis := playv1.RollMode_ROLL_MODE_NORMAL, playv1.RollMode_ROLL_MODE_ADVANTAGE, playv1.RollMode_ROLL_MODE_DISADVANTAGE
	var out []listCase
	// What does not rest on Toren being unseen reads the same whether the target perceives him.
	for _, perceived := range []bool{false, true} {
		out = append(out,
			listCase{name: "nothing", perceived: perceived, want: normal},
			listCase{name: "poisoned", poisoned: true, perceived: perceived, want: dis, lines: []string{poisonedLine}},
			listCase{name: "restrained", restrained: true, perceived: perceived, want: adv, lines: []string{restrainedLine}},
			listCase{name: "restrained, poisoned", restrained: true, poisoned: true, perceived: perceived, want: normal, lines: []string{restrainedLine, poisonedLine}},
			listCase{name: "invisible, restrained", invisible: true, restrained: true, perceived: perceived, want: adv, lines: []string{invisibleLine, restrainedLine}},
			listCase{
				name: "invisible, restrained, poisoned", invisible: true, restrained: true, poisoned: true, perceived: perceived, want: normal,
				lines: []string{invisibleLine, restrainedLine, poisonedLine},
			},
		)
	}
	out = append(out,
		listCase{name: "invisible", invisible: true, want: adv, lines: []string{invisibleLine}},
		listCase{name: "invisible", invisible: true, perceived: true, want: normal, lines: []string{invisibleLine, otherLine}},
		listCase{name: "invisible, poisoned", invisible: true, poisoned: true, want: normal, lines: []string{invisibleLine, poisonedLine}},
		listCase{name: "invisible, poisoned", invisible: true, poisoned: true, perceived: true, want: dis, lines: []string{poisonedLine}},
	)
	for i := range out {
		if out[i].perceived {
			out[i].name += ", perceived"
		}
	}
	return out
}

func runList(t *testing.T, tc listCase) {
	t.Helper()
	key := "monster:orc" // darkvision only
	if tc.perceived {
		key = "monster:giant-bat" // blindsight
	}
	c, e := sensedFight(t, key)
	var own []string
	if tc.invisible {
		own = append(own, veilCondition)
	}
	if tc.poisoned {
		own = append(own, "condition:poisoned")
	}
	if len(own) > 0 {
		c.setConditions(t, e, "Toren", own...)
	}
	if tc.restrained {
		c.setConditions(t, e, "Vigia", "condition:restrained")
	}
	options := c.mustOptions(t, c.caio, e, "Toren")
	tg := targetOf(options, battleaxe, "Vigia")
	wantPlayerRead(t, "options", tc, tg.GetRollMode(), tg.GetSources(), options)
	res := c.mustAttack(t, c.caio, e, "Toren", battleaxe, "Vigia", inAppRoll)
	wantPlayerRead(t, "RollAttack", tc, res.GetRoll().GetMode(), res.GetRoll().GetSources(), res)
}

// The master reads the sense behind the mode.
func TestTheMasterReadsThatTheTargetPerceivesTheInvisibleAttacker(t *testing.T) {
	t.Parallel()
	c, e := sensedFight(t, "monster:giant-bat")
	c.setConditions(t, e, "Toren", veilCondition)
	tg := c.battleaxeOn(t, c.master, e, "Vigia")
	if tg.GetRollMode() != playv1.RollMode_ROLL_MODE_NORMAL || !carriesKind(tg.GetSources(), perceivesInvisibleSource) {
		t.Errorf("the master reads %v %v, want normal with the kind %d", tg.GetRollMode(), tg.GetSources(), perceivesInvisibleSource)
	}
}
