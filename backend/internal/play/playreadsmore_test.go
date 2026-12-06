package play

import (
	"slices"
	"strconv"
	"strings"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The reads of a creature's stat block, of counts and of the armor class an attack was compared with.

// creatureFields are the facts of a stat block a creature read can name.
var creatureFields = map[string]func(c *rulesv1.Creature, sel map[string]any) any{
	"armor_class": func(c *rulesv1.Creature, _ map[string]any) any { return int(c.GetArmorClass()) },
	"hit_points":  func(c *rulesv1.Creature, _ map[string]any) any { return int(c.GetHitPoints()) },
	"speed":       creatureSpeed,
	"sense":       creatureSense,
	"saving_throw": func(c *rulesv1.Creature, sel map[string]any) any {
		return creatureBonus(c.GetSavingThrows(), func(b *rulesv1.CreatureBonus) bool {
			return enumWord(b.GetAbility(), "ABILITY_") == selString(sel, "ability")
		})
	},
	"resistances":          func(c *rulesv1.Creature, _ map[string]any) any { return damageTypeKeys(c.GetResistances()) },
	"immunities":           func(c *rulesv1.Creature, _ map[string]any) any { return damageTypeKeys(c.GetImmunities()) },
	"vulnerabilities":      func(c *rulesv1.Creature, _ map[string]any) any { return damageTypeKeys(c.GetVulnerabilities()) },
	"condition_immunities": func(c *rulesv1.Creature, _ map[string]any) any { return conditionKeys(c.GetConditionImmunities()) },
	"skill": func(c *rulesv1.Creature, sel map[string]any) any {
		return creatureBonus(c.GetSkills(), func(b *rulesv1.CreatureBonus) bool { return b.GetKey() == selString(sel, "key") })
	},
}

// damageTypeKeys are the damage types of the stat block's modifiers, sorted.
func damageTypeKeys(list []*rulesv1.CreatureDamageModifier) []string {
	out := []string{}
	for _, m := range list {
		for _, t := range m.GetTypes() {
			out = append(out, t.GetKey())
		}
	}
	slices.Sort(out)
	return out
}

func conditionKeys(list []*rulesv1.CreatureNamedKey) []string {
	out := []string{}
	for _, k := range list {
		out = append(out, k.GetKey())
	}
	slices.Sort(out)
	return out
}

// creatureAttack is the attack of the stat block of that name: its bonus, its dice joined by " + " and the type of its first damage.
func creatureAttack(c *rulesv1.Creature, sel map[string]any) observed {
	for _, a := range c.GetActions() {
		if !a.GetHasAttack() || a.GetName() != selString(sel, "name") {
			continue
		}
		dice := []string{}
		for _, d := range a.GetDamage() {
			dice = append(dice, d.GetDice())
		}
		out := observed{"bonus": int(a.GetAttackBonus()), "damage": strings.Join(dice, " + ")}
		if len(a.GetDamage()) > 0 {
			out["type"] = a.GetDamage()[0].GetDamageTypeKey()
		}
		return out
	}
	playFail("%s has no attack %q", selString(sel, "monster"), selString(sel, "name"))
	return nil
}

func creatureBonus(list []*rulesv1.CreatureBonus, is func(*rulesv1.CreatureBonus) bool) any {
	for _, b := range list {
		if is(b) {
			return int(b.GetBonus())
		}
	}
	return nil
}

func creatureSpeed(c *rulesv1.Creature, sel map[string]any) any {
	speeds := map[string]int32{
		"walk": c.GetSpeedWalkFt(), "fly": c.GetSpeedFlyFt(), "swim": c.GetSpeedSwimFt(), "climb": c.GetSpeedClimbFt(), "burrow": c.GetSpeedBurrowFt(),
	}
	feet, ok := speeds[selString(sel, "kind")]
	if !ok {
		playFail("the runner does not read the speed %q", selString(sel, "kind"))
	}
	return int(feet)
}

func creatureSense(c *rulesv1.Creature, sel map[string]any) any {
	for _, s := range c.GetSenses() {
		if s.GetSense() == selString(sel, "key") {
			return int(s.GetRangeFt())
		}
	}
	return 0
}

// playReadCreature reads the stat block the app returns for a bestiary key.
func playReadCreature(p *playRun, sel map[string]any) observed {
	which := selString(sel, "which")
	field, ok := creatureFields[which]
	if !ok && which != "attack" {
		playFail("the runner does not read the creature fact %q", which)
	}
	c := playCall(p, p.master.content.GetCreature, &rulesv1.GetCreatureRequest{CampaignId: p.camp, Key: selString(sel, "monster")}).GetCreature()
	if which == "attack" {
		return creatureAttack(c, sel)
	}
	return observed{"value": field(c, sel)}
}

// countSources gives the count a read names: what is left and the total.
var countSources = map[string]func(p *playRun, who, arg string) (left, total int){
	"spell_slots":          countSpellSlots,
	"pact_slots":           countPactSlots,
	"resource":             countResource,
	"hit_dice":             countHitDice,
	"legendary_actions":    countLegendaryActions,
	"legendary_resistance": countLegendaryResistance,
	"coins":                countCoins,
	"ammunition":           countAmmunition,
	"charges":              countCharges,
	"quantity":             countQuantity,
}

func playReadCount(p *playRun, sel map[string]any) observed {
	which := selString(sel, "which")
	if which != "left" && which != "total" {
		playFail("count: which is left or total, not %q", which)
	}
	name, arg, _ := strings.Cut(selString(sel, "count"), ":")
	count, ok := countSources[name]
	if !ok {
		playFail("the runner does not count %q", name)
	}
	left, total := count(p, selString(sel, "who"), arg)
	if which == "total" {
		return observed{"value": total}
	}
	return observed{"value": left}
}

func countSpellSlots(p *playRun, who, arg string) (left, total int) {
	for _, s := range p.vitals(who).GetSpellSlots() {
		if arg == strconv.Itoa(int(s.GetLevel())) {
			return int(s.GetTotal() - s.GetUsed()), int(s.GetTotal())
		}
	}
	return 0, 0
}

func countPactSlots(p *playRun, who, _ string) (left, total int) {
	pact := p.vitals(who).GetPactSlots()
	return int(pact.GetTotal() - pact.GetUsed()), int(pact.GetTotal())
}

func countResource(p *playRun, who, arg string) (left, total int) {
	for _, r := range p.vitals(who).GetResources() {
		if r.GetKey() == arg {
			return int(r.GetTotal() - r.GetUsed()), int(r.GetTotal())
		}
	}
	playFail("%s has no resource %q", who, arg)
	return 0, 0
}

func countHitDice(p *playRun, who, arg string) (left, total int) {
	v := p.vitals(who)
	for _, d := range v.GetHitDice() {
		if "d"+strconv.Itoa(int(d.GetFaces())) == arg {
			return int(d.GetCount() - v.GetHitDiceUsedByDie()[d.GetFaces()]), int(d.GetCount())
		}
	}
	return 0, 0
}

func countLegendaryActions(p *playRun, who, _ string) (left, total int) {
	l := p.combatant(who).GetLegendary()
	return int(l.GetActionsLeft()), int(l.GetActionsPerRound())
}

func countLegendaryResistance(p *playRun, who, _ string) (left, total int) {
	l := p.combatant(who).GetLegendary()
	return int(l.GetResistanceLeft()), int(l.GetResistancePerDay())
}

// sheetOf is the full sheet of a party character as the master reads it.
func (p *playRun) sheetOf(label string) *charactersv1.FullSheet {
	res := playCall(p, p.master.characters.GetCharacter, &charactersv1.GetCharacterRequest{CampaignId: p.camp, CharacterId: p.chars[label].GetId()})
	return res.GetCharacter().GetSheet().GetFull()
}

var coinsOf = map[string]func(*charactersv1.Coins) int32{
	"copper": (*charactersv1.Coins).GetCopper, "silver": (*charactersv1.Coins).GetSilver, "electrum": (*charactersv1.Coins).GetElectrum,
	"gold": (*charactersv1.Coins).GetGold, "platinum": (*charactersv1.Coins).GetPlatinum,
}

func countCoins(p *playRun, who, arg string) (left, total int) {
	get, ok := coinsOf[arg]
	if !ok {
		playFail("the runner does not count the coins %q", arg)
	}
	n := int(get(p.sheetOf(who).GetCoins()))
	return n, n
}

func countAmmunition(p *playRun, who, arg string) (left, total int) {
	for _, a := range p.sheetOf(who).GetAmmunition() {
		if a.GetKey() == arg {
			return int(a.GetQuantity()), int(a.GetQuantity())
		}
	}
	playFail("%s carries no ammunition %q", who, arg)
	return 0, 0
}

func countCharges(p *playRun, who, arg string) (left, total int) {
	for _, m := range p.sheetOf(who).GetMagicItems() {
		if m.GetKey() == arg {
			return int(m.GetChargesLeft()), int(m.GetChargesMax())
		}
	}
	playFail("%s has no magic item %q", who, arg)
	return 0, 0
}

// playReadArmorClass reads the armor class the Nth attack of the act against the target was compared with, from the log.
func playReadArmorClass(p *playRun, sel map[string]any) observed {
	if which := selString(sel, "which"); which != "compared" {
		playFail("the runner reads the armor class %q: only compared", which)
	}
	var compared []int
	who := selString(sel, "who")
	for _, e := range p.actEntries() {
		if e.GetAttackRoll() != nil && e.GetTargetLabel() == who {
			compared = append(compared, int(e.GetTargetArmorClass()))
		}
	}
	return observed{"value": compared[rollIndex(sel, len(compared), "attack against "+who)]}
}

// countQuantity is the quantity of an item: the sheet's magic-item entries of that key.
// A consumable's units are its entries; plain gear has no read.
func countQuantity(p *playRun, who, arg string) (left, total int) {
	n := quantityOf(p.sheetOf(who).GetMagicItems(), arg)
	return n, n
}

// quantityOf counts the entries of the key.
func quantityOf(items []*charactersv1.SheetMagicItem, key string) int {
	n := 0
	for _, m := range items {
		if m.GetKey() == key {
			n++
		}
	}
	return n
}

// playReadHitDie reads the hit die the act spent: its face, the Constitution modifier and the hit points regained.
func playReadHitDie(p *playRun, sel map[string]any) observed {
	who := selString(sel, "who")
	if p.hitDie == nil || p.hitDie.who != who {
		playFail("no hit die of %s was spent", who)
	}
	r := p.hitDie.roll
	return observed{
		"face": int(r.GetFace()), "constitution_modifier": int(r.GetConstitutionModifier()), "healed": int(r.GetHealed()),
		"song_of_rest_sides": int(r.GetSongOfRestSides()), "song_of_rest_face": int(r.GetSongOfRestFace()),
	}
}
