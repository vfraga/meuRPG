package play

import (
	"context"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/play/cutting"
)

// cuttingWordsView sets Combatant.cutting_words on the copy of each bard the viewer plays and on the master's: a player's character
// with Cutting Words, dead or alive (the audience of readsHitPointsOf). A sheet that cannot be read has none.
func (s *Service) cuttingWordsView(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, vitals map[string]*playv1.CharacterVitals, out *playv1.Encounter) {
	for _, c := range d.cs {
		if c.Kind != kindPlayer || !v.readsHitPointsOf(c) {
			continue
		}
		st, err := s.roster.ReactionStats(ctx, nil, m.CampaignID, c.CharacterID)
		i := slices.IndexFunc(out.Combatants, func(p *playv1.Combatant) bool { return p.GetId() == c.ID })
		if err != nil || !st.CuttingWords || i < 0 {
			continue
		}
		out.Combatants[i].CuttingWords = &playv1.CombatantCuttingWords{
			Ask: cutting.AskEnum(st.CuttingAsk), Allies: st.CuttingAllies, UsesLeft: kit{who: c, vit: vitals[c.CharacterID]}.resourceLeft(resBardic),
		}
	}
}
