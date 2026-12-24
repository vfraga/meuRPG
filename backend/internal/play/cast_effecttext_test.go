package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The result of a cast says in Portuguese what the spell did to each target (RN-22, RN-20). These tests need the
// database (MEURPG_TEST_DATABASE_URL). The fixture is Toren, a level 5 fighter with a battleaxe; Pensantus, a level
// 7 wizard; Brisa, a level 5 druid with Barkskin.

// effectTextCase is one cast of one of the spells, by its caster's player, and the line of each target.
type effectTextCase struct {
	name, caster, spell string
	slot                int32
	targets             []string
	weapon              string
	// ends says the spell is a concentration the caster can end.
	ends bool
	want map[string]string
}

const protectionLine = "Aberrações, celestiais, elementais, fadas, ínferos e mortos-vivos atacam Toren com desvantagem e não podem enfeitiçar, amedrontar nem possuir, por até 10 minutos."

// effectTextCases are the six spells, with the battleaxe's name in Magic Weapon's line.
func effectTextCases(axe string) []effectTextCase {
	invisible := func(n string) string {
		return n + " está invisível por até 1 hora. Acaba para quem atacar ou conjurar."
	}
	weapon := axe + ": +2 no ataque e no dano, mágica, por até 1 hora."
	return []effectTextCase{
		{"invisibility on two", "Pensantus", veilKey, 3, []string{"Toren", "Pensantus"}, "", true, map[string]string{"Toren": invisible("Toren"), "Pensantus": invisible("Pensantus")}},
		{"greater invisibility", "Pensantus", greaterVeilKey, 4, []string{"Toren"}, "", true, map[string]string{"Toren": "Toren está invisível por até 1 minuto. Atacar ou conjurar não acaba com ela."}},
		{"blur", "Pensantus", blurKey, 2, nil, "", true, map[string]string{"Pensantus": "Ataques contra Pensantus têm desvantagem por até 1 minuto. Não vale para quem não depende da visão."}},
		{"mirror image", "Pensantus", mirrorKey, 2, nil, "", false, map[string]string{"Pensantus": "3 reflexos por 1 minuto."}},
		{"magic weapon by the slot", "Pensantus", magicWeaponKey, 4, []string{"Toren"}, battleaxe, true, map[string]string{"Toren": weapon}},
		{"barkskin", "Brisa", barkKey, 2, []string{"Toren"}, "", true, map[string]string{"Toren": "CA mínima 16 por até 1 hora."}},
		{"protection", "Pensantus", protectionKey, 1, []string{"Toren"}, "", true, map[string]string{"Toren": protectionLine}},
	}
}

func newEffectTellers(t *testing.T) *armed {
	t.Helper()
	spells := []string{veilKey, greaterVeilKey, blurKey, mirrorKey, magicWeaponKey, protectionKey}
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:druid", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, nil, nil, nil, []string{barkKey})
	})
}

func (a *armed) playerOf(caster string) *user {
	if caster == "Brisa" {
		return a.bia
	}
	return a.ana
}

// linesOf are the lines of a combat cast's answer, by the target's label.
func (a *armed) linesOf(t *testing.T, res *playv1.CastSpellResponse) map[string]string {
	t.Helper()
	labels := map[string]string{}
	for _, c := range a.get(t, a.master).GetCombatants() {
		labels[c.GetId()] = c.GetLabel()
	}
	out := map[string]string{}
	for _, r := range res.GetCast().GetTargets() {
		out[labels[r.GetCombatantId()]] = r.GetEffectTextPt()
	}
	return out
}

func wantEffectLines(t *testing.T, what string, got, want map[string]string) {
	t.Helper()
	for label, line := range want {
		if got[label] != line {
			t.Errorf("%s: %s reads %q, want %q", what, label, got[label], line)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%s: lines = %v, want %v", what, got, want)
	}
}

// combatEffectText casts in a combat as u, then retries with the same key, before and after the effect ended.
func combatEffectText(t *testing.T, tc effectTextCase, byMaster bool) {
	t.Helper()
	a := newEffectTellers(t)
	want := effectTextCases(sheetLine(t, a.toren, battleaxe).GetNamePt())
	tc.want = want[slices.IndexFunc(want, func(c effectTextCase) bool { return c.name == tc.name })].want
	u := a.playerOf(tc.caster)
	if byMaster {
		u = a.master
	}
	e := a.passTo(t, a.castersFight(t, 1), tc.caster)
	key := newKey()
	call := func() map[string]string {
		res, err := a.castKey(t, u, e, tc.caster, tc.spell, slotOfLevel(tc.slot), a.at(t, tc.targets...), onWeapon(tc.weapon), key)
		if err != nil {
			t.Fatalf("CastSpell(%s) error = %v", tc.spell, err)
		}
		return a.linesOf(t, res)
	}
	wantEffectLines(t, "the cast", call(), tc.want)
	wantEffectLines(t, "a retry", call(), tc.want)
	if !tc.ends {
		return
	}
	if _, err := u.combat.EndConcentration(t.Context(), connect.NewRequest(&playv1.EndConcentrationRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, tc.caster), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndConcentration() error = %v", err)
	}
	wantEffectLines(t, "a retry after the effect ended", call(), tc.want)
}

func TestEffectTextOfACombatCast(t *testing.T) {
	t.Parallel()
	for _, tc := range effectTextCases("") {
		for who, byMaster := range map[string]bool{"the caster's player": false, "the master": true} {
			t.Run(tc.name+" read by "+who, func(t *testing.T) {
				t.Parallel()
				combatEffectText(t, tc, byMaster)
			})
		}
	}
}

// outsideLines are the lines of an outside cast, by the target's name.
func outsideLines(c *playv1.OutsideCast) map[string]string {
	out := map[string]string{}
	for _, tg := range c.GetTargets() {
		out[tg.GetName()] = tg.GetEffectTextPt()
	}
	return out
}

// listedCast is the cast of the id as u reads it in the list.
func (a *armed) listedCast(t *testing.T, u *user, id string) *playv1.OutsideCast {
	t.Helper()
	list := a.casts(t, u)
	for _, c := range append(list.GetActive(), list.GetLog()...) {
		if c.GetId() == id {
			return c
		}
	}
	t.Fatalf("the cast %s is not listed", id)
	return nil
}

// wantLineReaders checks what each viewer reads of the lines: the master and the caster's player all of them, the
// target's player only their own character's, a third player none.
func (a *armed) wantLineReaders(t *testing.T, tc effectTextCase, id string) {
	t.Helper()
	caster := a.playerOf(tc.caster)
	for who, u := range map[string]*user{"the master": a.master, "Toren's player": a.caio, "Pensantus's player": a.ana, "Brisa's player": a.bia} {
		want := map[string]string{}
		for label, line := range tc.want {
			own := map[*user]string{a.caio: "Toren", a.ana: "Pensantus", a.bia: "Brisa"}[u]
			if u != a.master && u != caster && own != label {
				line = ""
			}
			want[label] = line
		}
		wantEffectLines(t, who, outsideLines(a.listedCast(t, u, id)), want)
	}
}

func outsideEffectText(t *testing.T, name string) {
	t.Helper()
	a := newEffectTellers(t)
	cases := effectTextCases(sheetLine(t, a.toren, battleaxe).GetNamePt())
	tc := cases[slices.IndexFunc(cases, func(c effectTextCase) bool { return c.name == name })]
	chars := map[string]*charactersv1.Character{"Toren": a.toren, "Pensantus": a.pens, "Brisa": a.bri}
	var targets []*charactersv1.Character
	for _, l := range tc.targets {
		targets = append(targets, chars[l])
	}
	key := newKey()
	edit := func(r *playv1.CastSpellOutsideCombatRequest) { r.IdempotencyKey, r.WeaponKey = key, tc.weapon }
	call := func() *playv1.OutsideCast {
		return a.mustCastOut(t, a.playerOf(tc.caster), chars[tc.caster], tc.spell, slotOfLevel(tc.slot), false, targets, edit).GetCast()
	}
	first := call()
	wantEffectLines(t, "the cast", outsideLines(first), tc.want)
	wantEffectLines(t, "a retry", outsideLines(call()), tc.want)
	a.wantLineReaders(t, tc, first.GetId())
	if !tc.ends {
		return
	}
	if _, err := a.endSpell(t, a.playerOf(tc.caster), first.GetId()); err != nil {
		t.Fatalf("EndActiveSpell() error = %v", err)
	}
	wantEffectLines(t, "a retry after the effect ended", outsideLines(call()), tc.want)
	a.wantLineReaders(t, tc, first.GetId())
}

func TestEffectTextOfAnOutsideCast(t *testing.T) {
	t.Parallel()
	for _, tc := range effectTextCases("") {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			outsideEffectText(t, tc.name)
		})
	}
}

func TestEffectTextOfAnNPCOutsideACombat(t *testing.T) {
	t.Parallel()
	a := newEffectTellers(t)
	a.onStage(t, a.goblin)
	var place string // a player names an NPC by its place on the stage (RN-20)
	if err := a.h.pool.QueryRow(t.Context(), `SELECT id FROM stage_npcs WHERE character_id = $1`, a.goblin.GetId()).Scan(&place); err != nil {
		t.Fatalf("read the goblin's place on the stage: %v", err)
	}
	cast := a.mustCastOut(t, a.ana, a.pens, veilKey, slotOfLevel(2), false, nil, func(r *playv1.CastSpellOutsideCombatRequest) { r.TargetIds = []string{place} }).GetCast()
	const line = "O mestre aplica o efeito em Goblin: fora de combate o app não o guarda."
	for who, tc := range map[string]struct {
		u    *user
		want string
	}{"the master": {a.master, line}, "the caster's player": {a.ana, line}, "a third player": {a.caio, ""}} {
		wantEffectLines(t, who, outsideLines(a.listedCast(t, tc.u, cast.GetId())), map[string]string{"Goblin": tc.want})
	}
}
