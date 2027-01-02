// What the screens say of a surprised creature (W7-X; SRD 5.1, Surprise: it does not move or take an action on its first turn, nor a reaction until that turn ends).

/** The mark of the master's order and turn panel. */
export const SURPRISED_MARK = 'Surpreso';
/** The movement row of a surprised character, as a grappled one reads. */
export const SURPRISED_UNAVAILABLE = 'Indisponível: Surpresa.';
/** What the master reads of a surprised creature on its turn panel, and why "Agir por" is off. The mark is only taken off before the combat begins, so it names no place. */
export const SURPRISED_WHY = 'Surpreso: não se move, não age e não reage até o fim do turno.';

/** The members that have something of their part to list: a surprised one has nothing. */
export function notSurprised<T extends { readonly id: string }>(
  members: readonly T[],
  surprised: readonly string[],
): readonly T[] {
  return members.filter((m) => !surprised.includes(m.id));
}
