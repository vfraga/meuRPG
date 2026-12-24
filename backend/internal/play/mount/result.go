package mount

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// HideResult takes out of a player's result what the player does not read: the master's note that no square next to the mount was
// free, and the DC when the table does not show it (RN-24).
func HideResult(res *playv1.MountSaveResult, showDC bool) {
	if res == nil {
		return
	}
	res.NoRoomNextToMount = false
	if !showDC {
		res.Dc = 0
	}
}
