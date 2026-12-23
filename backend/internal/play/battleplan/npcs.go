package battleplan

import (
	"strings"
	"uuid"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// AddNpcs adds the NPCs the master named to the party's members and levels. found is the name of each NPC of the campaign by id.
func AddNpcs(members []*playv1.EncounterPartyMember, levels []int, extra []*playv1.PartyNpc, found map[string]string) ([]*playv1.EncounterPartyMember, []int, error) {
	for i, e := range extra {
		name := strings.TrimSpace(e.GetName())
		if e.GetCharacterId() != "" {
			id, _ := uuid.Parse(e.GetCharacterId())
			npcName, ok := found[id.String()]
			if !ok {
				return nil, nil, invalid("extra_party[%d].character_id is not an NPC of the campaign", i)
			}
			name = CmpName(name, npcName)
		}
		members = append(members, &playv1.EncounterPartyMember{CharacterId: e.GetCharacterId(), Name: name, Level: e.GetLevel(), Npc: true})
		levels = append(levels, int(e.GetLevel()))
	}
	return members, levels, nil
}
