package mount

import playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"

// The words a window of a rider's save keeps for its cause.
const (
	CausePushed = "pushed"
	CauseProne  = "prone"
)

// CauseKey is the word a window keeps for the cause.
func CauseKey(cause playv1.MountSaveCause) string {
	if cause == playv1.MountSaveCause_MOUNT_SAVE_CAUSE_PRONE {
		return CauseProne
	}
	return CausePushed
}

// CauseOf is the cause a stored word says, unspecified for the fall of a dismount, where no save was asked.
func CauseOf(key string) playv1.MountSaveCause {
	switch key {
	case CauseProne:
		return playv1.MountSaveCause_MOUNT_SAVE_CAUSE_PRONE
	case CausePushed:
		return playv1.MountSaveCause_MOUNT_SAVE_CAUSE_PUSHED
	}
	return playv1.MountSaveCause_MOUNT_SAVE_CAUSE_UNSPECIFIED
}
