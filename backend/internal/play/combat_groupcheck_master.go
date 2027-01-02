package play

import (
	"context"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/groupverdict"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollnote"
)

// What the master alone reads on the row of a member who has not answered: whether the roll would fail with no die, and
// how it will be made, since the master who types a player's dice types as many as the mode asks.

func (s *Service) addMastersParts(ctx context.Context, campaignID string, check playdb.GroupCheck, view *playv1.GroupCheckMemberView) error {
	if view.Answered || check.Status != "open" {
		return nil
	}
	if err := s.markFailing(ctx, campaignID, check, view); err != nil {
		return err
	}
	option, err := s.groupYourOption(ctx, campaignID, check, view.CharacterId, true)
	view.MasterOption = option
	return err
}

// masterNotes are the circumstances of the roll as the master reads them, nil for a player's option.
func masterNotes(cm checkMode, master bool) []*playv1.RollNote {
	if !master {
		return nil
	}
	return rollnote.Protos(rollnote.OfSources(cm.Sources, cm.hide), true)
}

// verdictSettled reports whether the rolls still missing can no longer change the group's verdict.
func verdictSettled(passed int, members []playdb.GroupCheckMember) bool {
	missing := 0
	for _, mb := range members {
		if len(mb.Roll) == 0 {
			missing++
		}
	}
	return groupverdict.Settled(passed, missing, len(members))
}
