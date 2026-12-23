import type { VitalsVm } from '../../core/play/live-session.types';
import type { LiveSessionParts } from './live-session-deps';
import type { LiveSessionState } from './live-session-state';

/**
 * A save of a character may start or stop failing with no die (0 hit points, a condition), and the open scene and the group
 * check say so: read both again, since no hint of their own comes for it.
 */
export function readSavesAgain(state: LiveSessionState, parts: LiveSessionParts): void {
  void parts.scene.refresh();
  state.groupCheckTick.update((n) => n + 1);
}

/** Changes the vitals on the page. A character on it that goes to 0 hit points, or comes up from 0, has the saves read again. */
export function changeVitals(
  state: LiveSessionState,
  parts: LiveSessionParts,
  change: (current: readonly VitalsVm[]) => readonly VitalsVm[],
): void {
  const before = new Map(state.vitals().map((v) => [v.characterId, v.hitPointsCurrent === 0]));
  state.vitals.update(change);
  const crossed = state.vitals().some((v) => {
    const down = before.get(v.characterId);
    return down !== undefined && down !== (v.hitPointsCurrent === 0);
  });
  if (crossed) {
    readSavesAgain(state, parts);
  }
}
