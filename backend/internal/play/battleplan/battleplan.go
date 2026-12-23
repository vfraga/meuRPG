// Package battleplan is the pure part of the encounter builder (MR-043): what a request of it may hold, how a saved
// encounter is written and read back.
package battleplan

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"uuid"

	"google.golang.org/protobuf/encoding/protojson"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/names"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpcerr"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/encounter"
)

const (
	// MaxEntries is how many kinds of creature an encounter lists.
	MaxEntries = 20
	// MaxEntryCount is the most monsters of one creature in an entry: a combat holds 40.
	MaxEntryCount = 40
	// MaxMonsterName is the longest base name: a label is the name, a space and a number.
	MaxMonsterName = 30
	// maxExtraParty is how many NPCs the master may add to the party for an encounter.
	maxExtraParty = 10
	// maxPartyNpcName is the longest name of an extra party member.
	maxPartyNpcName = 80
	// maxCreatureLevel is the top character level (rules.MaxLevel).
	maxCreatureLevel = rules.MaxLevel
)

// protoIn reads the stored rows: older ones without the newer fields still read.
var protoIn = protojson.UnmarshalOptions{DiscardUnknown: true}

// n32 is a count or an XP as an int32: every number the builder sends is small.
func n32(n int) int32 { return conv.Int32(min(max(n, 0), math.MaxInt32)) }

func invalid(format string, a ...any) error {
	return rpcerr.Invalid(fmt.Errorf(format, a...))
}

// CheckExtraParty checks what the master wrote about the NPCs he adds, before the
// database is asked anything. It returns the ids of the characters it names.
func CheckExtraParty(extra []*playv1.PartyNpc) ([]string, error) {
	if len(extra) > maxExtraParty {
		return nil, invalid("extra_party has at most %d NPCs", maxExtraParty)
	}
	ids := make([]string, 0, len(extra))
	for i, e := range extra {
		id, err := checkPartyNpc(i, e)
		if err != nil {
			return nil, err
		}
		if id == "" {
			continue
		}
		if slices.Contains(ids, id) {
			return nil, invalid("extra_party[%d] repeats a character", i)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// checkPartyNpc checks one NPC the master adds: its level, its name and the
// character it names. It returns that character's id, empty for none.
func checkPartyNpc(i int, e *playv1.PartyNpc) (string, error) {
	if e.GetLevel() < 1 || e.GetLevel() > maxCreatureLevel {
		return "", invalid("extra_party[%d].level must be 1 to %d", i, maxCreatureLevel)
	}
	if strings.TrimSpace(e.GetName()) != "" || e.GetCharacterId() == "" {
		if _, err := names.Clean(e.GetName(), maxPartyNpcName); err != nil {
			return "", invalid("extra_party[%d].name %v", i, err)
		}
	}
	if e.GetCharacterId() == "" {
		return "", nil
	}
	id, err := uuid.Parse(e.GetCharacterId())
	if err != nil {
		return "", invalid("extra_party[%d].character_id is not a character of the campaign", i)
	}
	return id.String(), nil
}

// CmpName is the name the master gave a party NPC, or the NPC's own when he gave none.
func CmpName(given, own string) string {
	if given != "" {
		return given
	}
	return own
}

// Entries reads and checks the creatures of a request: each an SRD creature, a count
// of 1 to 40 (unset: 1), a creature once, at most 20 kinds, and a base name of 1 to 30
// characters when there is one. The names, in the order of the entries, come back too.
func Entries(c *rules.Content, in []*playv1.MonsterGroup, unknown func(key string) error) (entries []encounter.Entry, base []string, err error) {
	if len(in) > MaxEntries {
		return nil, nil, invalid("an encounter has at most %d kinds of creature", MaxEntries)
	}
	for i, g := range in {
		count := int(g.GetCount())
		if count == 0 {
			count = 1
		}
		switch {
		case !c.HasCreature(g.GetCreatureKey()):
			return nil, nil, unknown(g.GetCreatureKey())
		case count < 1 || count > MaxEntryCount:
			return nil, nil, invalid("entries[%d].count must be 1 to %d", i, MaxEntryCount)
		case slices.ContainsFunc(entries, func(e encounter.Entry) bool { return e.Key == g.GetCreatureKey() }):
			return nil, nil, invalid("entries[%d] repeats a creature", i)
		}
		name := ""
		if strings.TrimSpace(g.GetName()) != "" {
			if name, err = names.Clean(g.GetName(), MaxMonsterName); err != nil {
				return nil, nil, invalid("entries[%d].name %v", i, err)
			}
		}
		entries = append(entries, encounter.Entry{Key: g.GetCreatureKey(), Count: count})
		base = append(base, name)
	}
	return entries, base, nil
}

// SummaryOf is a creature as a list row shows it (the bestiary's CreatureSummary).
func SummaryOf(e rules.CreatureEntry) *rulesv1.CreatureSummary {
	return &rulesv1.CreatureSummary{
		Key: e.Key, Name: e.Name, NamePt: e.NamePT, Size: e.Size, SizePt: e.SizeNamePT,
		Type: e.Type, TypePt: e.TypeNamePT, Subtype: e.Subtype, ChallengeRating: e.ChallengeRating, Xp: n32(e.XP),
		CanFly: e.CanFly, CanSwim: e.CanSwim, ArmorClass: n32(e.ArmorClass), HitPoints: n32(e.HitPoints),
	}
}

// BandFromProto is the difficulty band asked for: moderate when none.
func BandFromProto(b playv1.EncounterBand) (encounter.Band, error) {
	switch b {
	case playv1.EncounterBand_ENCOUNTER_BAND_UNSPECIFIED, playv1.EncounterBand_ENCOUNTER_BAND_MODERATE:
		return encounter.BandModerate, nil
	case playv1.EncounterBand_ENCOUNTER_BAND_LOW:
		return encounter.BandLow, nil
	case playv1.EncounterBand_ENCOUNTER_BAND_HIGH:
		return encounter.BandHigh, nil
	default:
		return 0, invalid("band must be LOW, MODERATE or HIGH")
	}
}

// Normal checks the encounter of a save and writes it the way it is kept: the
// counts and the modes explicit, the names cleaned, so that saving the same encounter twice
// writes the same thing.
func Normal(c *rules.Content, in *playv1.BattleEncounter, unknown func(key string) error) (*playv1.BattleEncounter, []encounter.Entry, []string, error) {
	if len(in.GetMonsters()) == 0 {
		return nil, nil, nil, invalid("encounter.monsters must have at least one creature")
	}
	entries, base, err := Entries(c, in.GetMonsters(), unknown)
	if err != nil {
		return nil, nil, nil, err
	}
	hp := in.GetHitPoints()
	switch hp {
	case playv1.MonsterHitPoints_MONSTER_HIT_POINTS_UNSPECIFIED:
		hp = playv1.MonsterHitPoints_MONSTER_HIT_POINTS_AVERAGE
	case playv1.MonsterHitPoints_MONSTER_HIT_POINTS_AVERAGE, playv1.MonsterHitPoints_MONSTER_HIT_POINTS_ROLLED:
	default:
		return nil, nil, nil, invalid("encounter.hit_points is not a known mode")
	}
	hidden := in.Hidden == nil || in.GetHidden() // as a new NPC: hidden
	out := &playv1.BattleEncounter{HitPoints: hp, Hidden: &hidden}
	for i, e := range entries {
		out.Monsters = append(out.Monsters, &playv1.MonsterGroup{CreatureKey: e.Key, Count: n32(e.Count), Name: base[i]})
	}
	return out, entries, base, nil
}

// Read reads a saved encounter back.
func Read(raw []byte) (*playv1.BattleEncounter, error) {
	var be playv1.BattleEncounter
	if err := protoIn.Unmarshal(raw, &be); err != nil {
		return nil, fmt.Errorf("read a saved encounter: %w", err)
	}
	return &be, nil
}

// Saved is the entries and base names of a saved encounter.
func Saved(be *playv1.BattleEncounter) ([]encounter.Entry, []string) {
	entries := make([]encounter.Entry, len(be.GetMonsters()))
	base := make([]string, len(be.GetMonsters()))
	for i, g := range be.GetMonsters() {
		entries[i] = encounter.Entry{Key: g.GetCreatureKey(), Count: int(g.GetCount())}
		base[i] = g.GetName()
	}
	return entries, base
}
