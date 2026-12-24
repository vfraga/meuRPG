// Package choicetest is for the tests of other packages that create player characters
// with the sheets of a class or a race that asks for choices (a Fighting Style, a Pact
// Boon, a favored enemy...): the server refuses such a sheet while a choice is open
// (CHOICES_MISSING), so the tests' client makes the choices a player would, as the editor
// does, before it creates or saves the sheet. It only fills what is open: a sheet that
// already has its picks is sent as it is.
//
// An open ability score increase is paid by moving its points from the ability's base
// score to the manual bonus, so no total of the test's sheet moves (TradeForIncrease).
//
// The picks are the first the sheet can take that change no number of a fight (a fighting
// style that adds to AC or to an attack, an invocation that adds damage or a sense), so a
// test's expected numbers do not move because of them.
package choicetest

import (
	"context"
	"math"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// numeric are the options that change a number or the actions of a fight: they are the
// last ones taken.
var numeric = []string{
	"archery", "defense", "dueling", "protection", "two-weapon-fighting", "agonizing-blast", "beguiling-influence",
	"devils-sight", "giant-killer", "evasion", "uncanny-dodge", "volley", "whirlwind",
}

const (
	maxRounds      = 12
	maxManualBonus = 10 // the largest manual bonus the server takes
)

// Interceptor makes the open choices of the sheet of a CreateCharacter or UpdateCharacter
// request that comes from a player's character. raw is a client of the same server that
// does not go through the interceptor.
func Interceptor(raw charactersv1connect.CharacterServiceClient) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			switch m := req.Any().(type) {
			case *charactersv1.CreateCharacterRequest:
				if m.GetKind() == charactersv1.CharacterKind_CHARACTER_KIND_PLAYER {
					fill(ctx, raw, m.GetCampaignId(), "", m.GetKind(), m.GetSheet())
				}
			case *charactersv1.UpdateCharacterRequest:
				fill(ctx, raw, m.GetCampaignId(), m.GetCharacterId(), charactersv1.CharacterKind_CHARACTER_KIND_UNSPECIFIED, m.GetSheet())
			}
			return next(ctx, req)
		}
	}
}

// fill appends to the sheet's picks the ones that complete its choices. An error from the
// preview leaves the sheet alone: the call that follows answers it.
func fill(ctx context.Context, raw charactersv1connect.CharacterServiceClient, campaignID, characterID string, kind charactersv1.CharacterKind, sheet *charactersv1.CharacterSheet) {
	full := sheet.GetFull()
	if full == nil {
		return
	}
	owed := int32(math.MaxInt32)
	for range maxRounds {
		preview := connect.NewRequest(&charactersv1.PreviewChoicesRequest{CampaignId: campaignID, CharacterId: characterID, Kind: kind, Sheet: sheet})
		res, err := raw.PreviewChoices(ctx, preview)
		if err != nil {
			return
		}
		// An increase is paid again only while the last payment shortened what is owed: a
		// preview that reads the stored sheet (a locked one) never sees it.
		missing := missingIncrease(res.Msg.GetGroups())
		added := takeRound(res.Msg.GetGroups(), full, missing < owed)
		owed = missing
		if !added {
			return
		}
	}
}

// takeRound answers the choices of one preview, the increases only where pay says so, and reports
// whether it added any.
func takeRound(groups []*charactersv1.ChoiceGroup, full *charactersv1.FullSheet, pay bool) bool {
	added := false
	taken := map[string]bool{}
	for _, g := range groups {
		for _, ch := range g.GetChoices() {
			if ch.GetKind() == charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT {
				added = (pay && TradeForIncrease(ch, full)) || added
				continue
			}
			added = take(ch, full, taken) || added
		}
	}
	return added
}

// missingIncrease are the points the preview's increases still ask.
func missingIncrease(groups []*charactersv1.ChoiceGroup) int32 {
	var n int32
	for _, g := range groups {
		for _, ch := range g.GetChoices() {
			if ch.GetKind() == charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT {
				n += ch.GetMissing()
			}
		}
	}
	return n
}

// TradeForIncrease answers an open ability score increase on a draft without moving any
// total: the missing points go to extra_ability_bonuses and come off the same ability's
// base score, which stays at 8 or more where it can (3, the lowest typed score, where it
// must). An ability with a negative bonus takes none. It reports whether it moved any.
func TradeForIncrease(ch *charactersv1.Choice, full *charactersv1.FullSheet) bool {
	need := ch.GetMissing()
	if ch.GetKind() != charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT || need == 0 || full.GetBaseScores() == nil {
		return false
	}
	// Copies: a table of tests builds many sheets from one set of scores, which a payment must not lower.
	base, x := proto.CloneOf(full.GetBaseScores()), &rulesv1.AbilityScores{}
	if b := full.GetExtraAbilityBonuses(); b != nil {
		x = proto.CloneOf(b)
	}
	full.BaseScores, full.ExtraAbilityBonuses = base, x
	from := []struct{ base, bonus *int32 }{
		{&base.Strength, &x.Strength},
		{&base.Dexterity, &x.Dexterity},
		{&base.Constitution, &x.Constitution},
		{&base.Intelligence, &x.Intelligence},
		{&base.Wisdom, &x.Wisdom},
		{&base.Charisma, &x.Charisma},
	}
	for _, floor := range []int32{8, 3} {
		for _, a := range from {
			if n := min(need, *a.base-floor, maxManualBonus-*a.bonus); *a.bonus >= 0 && n > 0 {
				*a.base -= n
				*a.bonus += n
				need -= n
			}
		}
	}
	return need < ch.GetMissing()
}

// take adds the picks of a choice that is open and reports whether it added any. An
// option another choice took in the same round is left to the next round, whose preview
// says whether the sheet can take it twice (a ranger's second favored enemy cannot repeat
// the first).
func take(ch *charactersv1.Choice, full *charactersv1.FullSheet, taken map[string]bool) bool {
	need := int(ch.GetMissing())
	if need == 0 {
		return false
	}
	options := slices.Clone(ch.GetOptions())
	slices.SortStableFunc(options, func(a, b *charactersv1.ChoiceOption) int { return rank(a) - rank(b) })
	added := false
	for _, o := range options {
		if need == 0 {
			break
		}
		if o.GetStoredKey() == "" || o.GetReasonPt() != "" || o.GetNeedsText() || taken[o.GetKey()] || slices.Contains(ch.GetPicked(), o.GetKey()) || slices.Contains(full.FeatureChoiceKeys, o.GetStoredKey()) {
			continue
		}
		taken[o.GetKey()] = true
		full.FeatureChoiceKeys = append(full.FeatureChoiceKeys, o.GetStoredKey())
		need--
		added = true
	}
	return added
}

func rank(o *charactersv1.ChoiceOption) int {
	for _, n := range numeric {
		if strings.Contains(o.GetKey(), n) {
			return 1
		}
	}
	return 0
}
