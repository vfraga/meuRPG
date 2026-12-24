/** The id of the server's label for a squeezing creature (`Combatant.effect_labels`): no effect is behind it. */
const SQUEEZED_LABEL_ID = 'squeezed';

/** The server's word for a squeezing creature ("Espremido"), `''` when it is not one. Decided by the id, never by the text. */
export function squeezedLabel(
  labels: readonly { readonly effectId: string; readonly textPt: string }[] | undefined,
): string {
  return labels?.find((l) => l.effectId === SQUEEZED_LABEL_ID)?.textPt ?? '';
}
