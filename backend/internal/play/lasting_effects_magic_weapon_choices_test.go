package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/enchant"
)

// Magic Weapon: the weapons the app offers for each target (WeaponChoice), by who reads.

const sentry = "Sentinela"

// newSentryParty is Toren with a +1 battleaxe and a shortbow, and an NPC with a rapier on a sheet.
func newSentryParty(t *testing.T) (*armed, *charactersv1.Character) {
	t.Helper()
	a := newWeaponParty(t, []string{battleaxe, shortbowKey}, plusOneAxe)
	guard := a.master.armedSheet(t, a.campaignID, sentry, charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, []string{rapier}, nil)
	a.onStage(t, guard) // the targets of a cast outside a combat are the party and the NPCs on the stage
	return a, guard
}

// wantEligible checks the weapons offered as eligible, and that the others are offered as not.
func wantEligible(t *testing.T, what string, choices []*playv1.WeaponChoice, want ...string) {
	t.Helper()
	var got []string
	for _, c := range choices {
		if !c.GetEligible() {
			continue
		}
		got = append(got, c.GetKey())
		if c.GetNamePt() == "" {
			t.Errorf("%s: %s has no name", what, c.GetKey())
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: eligible weapons %v, want %v (all: %v)", what, got, want, choices)
	}
}

func wantNoChoices(t *testing.T, what string, choices []*playv1.WeaponChoice) {
	t.Helper()
	if len(choices) != 0 {
		t.Errorf("%s: weapon_choices = %v, want none", what, choices)
	}
}

// wantBonuses checks the bonus of each slot level the spell can be cast at.
func wantBonuses(t *testing.T, got []*playv1.WeaponBonusAtSlot) {
	t.Helper()
	at := map[int32]int32{}
	for _, b := range got {
		at[b.GetSlotLevel()] = b.GetBonus()
	}
	if len(got) != 8 || at[2] != 1 || at[3] != 1 || at[4] != 2 || at[6] != 3 {
		t.Errorf("weapon_bonuses = %v, want +1 at the 2nd and 3rd, +2 at the 4th and +3 at the 6th", got)
	}
}

// spellChoices is the weapons of each target of Magic Weapon, by label, as u reads Pensantus's turn.
func (a *armed) spellChoices(t *testing.T, u *user, e *playv1.Encounter) map[string][]*playv1.WeaponChoice {
	t.Helper()
	st := spellTargetsOf(a.mustOptions(t, u, e, "Pensantus"), magicWeaponKey)
	if st == nil {
		t.Fatalf("no targets of %s in the options", magicWeaponKey)
	}
	out := map[string][]*playv1.WeaponChoice{}
	for _, tg := range st.GetTargets() {
		out[tg.GetLabel()] = tg.GetWeaponChoices()
	}
	wantBonuses(t, st.GetWeaponBonuses())
	if len(out["Toren"]) == 0 {
		t.Fatalf("Toren has no weapon_choices for %s", magicWeaponKey)
	}
	return out
}

func TestMagicWeaponChoicesInACombat(t *testing.T) {
	t.Parallel()
	a, guard := newSentryParty(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: guard.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 20, "Toren": 15, "Brisa": 10}, reveal: []string{sentry},
		at: map[string][2]int32{"Pensantus": {5, 5}, "Toren": {6, 5}, "Brisa": {12, 3}, sentry: {4, 4}},
	})
	master := a.spellChoices(t, a.master, e)
	wantEligible(t, "the master, Toren", master["Toren"], shortbowKey)
	wantEligible(t, "the master, the NPC", master[sentry], rapier)
	player := a.spellChoices(t, a.ana, e)
	wantEligible(t, "a player, Toren", player["Toren"], shortbowKey)
	wantNoChoices(t, "a player, the NPC", player[sentry])
	wantNoChoices(t, "a player, a character out of reach", player["Brisa"])
}

// weaponReach is why each target is out of an outside cast of Magic Weapon of Pensantus, as u reads it; "" for one in reach.
func (a *armed) weaponReach(t *testing.T, u *user) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, sp := range a.castOptions(t, u).GetSpells() {
		if sp.GetSpell().GetKey() != magicWeaponKey {
			if len(sp.GetWeaponBonuses()) != 0 {
				t.Errorf("%s has weapon_bonuses", sp.GetSpell().GetKey())
			}
			continue
		}
		wantBonuses(t, sp.GetWeaponBonuses())
		for _, r := range sp.GetReach() {
			out[r.GetCharacterId()] = r.GetReasonPt()
		}
	}
	return out
}

func (a *armed) castOptions(t *testing.T, u *user) *playv1.GetCastOptionsResponse {
	t.Helper()
	res, err := u.casting.GetCastOptions(t.Context(), connect.NewRequest(&playv1.GetCastOptionsRequest{CampaignId: a.campaignID, CharacterId: a.pens.GetId()}))
	if err != nil {
		t.Fatalf("GetCastOptions() error = %v", err)
	}
	return res.Msg
}

// castTargets is the targets of an outside cast of Pensantus, as u reads them.
func (a *armed) castTargets(t *testing.T, u *user) []*playv1.CastingTarget {
	t.Helper()
	return a.castOptions(t, u).GetTargets()
}

func choicesOf(targets []*playv1.CastingTarget, id string) []*playv1.WeaponChoice {
	for _, tg := range targets {
		if tg.GetCharacterId() == id {
			return tg.GetWeaponChoices()
		}
	}
	return nil
}

func TestMagicWeaponChoicesOutsideACombat(t *testing.T) {
	t.Parallel()
	a, guard := newSentryParty(t)
	master, player := a.castTargets(t, a.master), a.castTargets(t, a.ana)
	if len(choicesOf(master, a.toren.GetId())) == 0 {
		t.Fatalf("Toren has no weapon_choices for %s", magicWeaponKey)
	}
	wantEligible(t, "the master, Toren", choicesOf(master, a.toren.GetId()), shortbowKey)
	wantEligible(t, "the master, the NPC", choicesOf(master, guard.GetId()), rapier)
	wantEligible(t, "a player, Toren", choicesOf(player, a.toren.GetId()), shortbowKey)
	wantEligible(t, "a player, Brisa", choicesOf(player, a.bri.GetId()), rapier)
	for _, tg := range player {
		if tg.GetNpc() {
			wantNoChoices(t, "a player, the NPC "+tg.GetName(), tg.GetWeaponChoices())
		}
	}
}

func TestMagicWeaponReasonsOutsideACombat(t *testing.T) {
	t.Parallel()
	a, guard := newSentryParty(t)
	player := a.castTargets(t, a.ana)
	asMaster, asPlayer := a.weaponReach(t, a.master), a.weaponReach(t, a.ana)
	if asMaster[a.toren.GetId()] != "" || asMaster[guard.GetId()] != "" || asPlayer[a.toren.GetId()] != "" {
		t.Errorf("reasons of who carries a weapon for it: the master reads %q and %q, a player %q, want none", asMaster[a.toren.GetId()], asMaster[guard.GetId()], asPlayer[a.toren.GetId()])
	}
	for _, tg := range player {
		if tg.GetNpc() && asPlayer[tg.GetCharacterId()] != enchant.MasterPicksPT {
			t.Errorf("a player reads %q for the NPC %s, want %q", asPlayer[tg.GetCharacterId()], tg.GetName(), enchant.MasterPicksPT)
		}
	}
	a.setWeapons(t, a.bri)
	if got := a.weaponReach(t, a.ana)[a.bri.GetId()]; got != enchant.NoWeaponPT {
		t.Errorf("a player reads %q for a character with no weapon, want %q", got, enchant.NoWeaponPT)
	}
}
