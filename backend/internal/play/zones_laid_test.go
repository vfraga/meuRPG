package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// zone_laid says a cast laid its area on the map as a zone, whose card says what the spell leaves to the master: in
// the answer of the cast and on the master's line of the log. It is false for a cast with no point and for a fight with
// no map, where the screens say those words themselves.

// zoneCastLine is the line of the cast of the spell in the log u reads.
func (c *cave) zoneCastLine(t *testing.T, u *user, spell string) *playv1.CombatLogEntry {
	t.Helper()
	for _, r := range c.log(t, u, c.get(t, c.master)).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST && en.GetKey() == spell {
				return en
			}
		}
	}
	t.Fatalf("no line of the cast of %s", spell)
	return nil
}

// requireZoneLaidSaid casts the spell on a point of the map and reads zone_laid in the answer, on the master's line
// and not on the caster's, before and after the master ends the zone.
func (c *cave) requireZoneLaidSaid(t *testing.T, e *playv1.Encounter, by *user, caster, spell string, slot int32) {
	t.Helper()
	c.passTo(t, e, caster)
	res, err := c.castAt(t, by, caster, spell, slot, at(9, 7))
	if err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	if !res.GetCast().GetZoneLaid() {
		t.Errorf("cast = %v, want zone_laid", res.GetCast())
	}
	if line := c.zoneCastLine(t, c.master, spell); !line.GetSpell().GetZoneLaid() {
		t.Errorf("the master's line = %v, want zone_laid", line)
	}
	if line := c.zoneCastLine(t, by, spell); line.GetSpell().GetZoneLaid() {
		t.Errorf("the caster's line = %v, want no zone_laid: it is the master's", line)
	}

	// The line says what the cast did: a zone the master takes away does not change it.
	zone := c.oneZone(t, c.master, spell)
	if _, err := c.master.combat.EndSpellZone(t.Context(), connect.NewRequest(&playv1.EndSpellZoneRequest{
		CampaignId: c.campaignID, EncounterId: c.get(t, c.master).GetId(), ZoneId: zone.GetId(), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndSpellZone() error = %v", err)
	}
	if line := c.zoneCastLine(t, c.master, spell); !line.GetSpell().GetZoneLaid() {
		t.Errorf("the master's line after the zone ended = %v, want zone_laid still", line)
	}
}

func TestACastThatLaysAZoneSaysSoInTheAnswerAndOnTheMastersLine(t *testing.T) {
	t.Parallel()
	for _, row := range []struct {
		spell, caster string
		slot          int32
		cave          func(*testing.T) *cave
		by            func(*cave) *user
	}{
		{webKey, "Pensantus", 2, zoneCave, func(c *cave) *user { return c.ana }},
		{moonbeamKey, "Toren", 2, druidCave, func(c *cave) *user { return c.caio }},
		{fogCloudKey, "Pensantus", 1, obscureCave, func(c *cave) *user { return c.ana }},
	} {
		t.Run(row.spell, func(t *testing.T) {
			t.Parallel()
			c := row.cave(t)
			e := c.zoneFight(t)
			c.requireZoneLaidSaid(t, e, row.by(c), row.caster, row.spell, row.slot)
		})
	}
}

func TestACastWithNoPointOnAMapSaysNoZoneWasLaid(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	e := c.zoneFight(t)
	c.passTo(t, e, "Pensantus")
	res, err := c.castAt(t, c.ana, "Pensantus", webKey, 2, nil, "Ogro")
	if err != nil {
		t.Fatalf("CastSpell(Web) with only targets error = %v", err)
	}
	if res.GetCast().GetZoneLaid() || c.zoneCastLine(t, c.master, webKey).GetSpell().GetZoneLaid() {
		t.Errorf("cast = %v, want no zone_laid in the answer nor on the master's line", res.GetCast())
	}
}

func TestACastInAFightWithNoMapSaysNoZoneWasLaid(t *testing.T) {
	t.Parallel()
	for _, row := range []struct {
		spell, caster string
		slot          int32
		cave          func(*testing.T) *cave
		targets       []string
	}{
		{webKey, "Pensantus", 2, zoneCave, []string{"Ogro"}},
		{moonbeamKey, "Toren", 2, druidCave, []string{"Ogro"}},
		{fogCloudKey, "Pensantus", 1, obscureCave, nil},
	} {
		t.Run(row.spell, func(t *testing.T) {
			t.Parallel()
			c := row.cave(t)
			e := c.start(t, plan{
				theatre: true, npcs: []*playv1.Participant{{CharacterId: c.ogre.GetId()}}, npcRolls: []int{2},
				players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5}, reveal: []string{"Ogro"},
			})
			c.passTo(t, e, row.caster)
			res, err := c.castAt(t, c.master, row.caster, row.spell, row.slot, nil, row.targets...)
			if err != nil {
				t.Fatalf("CastSpell() error = %v", err)
			}
			if res.GetCast().GetZoneLaid() || c.zoneCastLine(t, c.master, row.spell).GetSpell().GetZoneLaid() {
				t.Errorf("cast = %v, want no zone_laid in the answer nor on the master's line", res.GetCast())
			}
		})
	}
}
