const D20 = 20;

/** The d20 face typed from a physical die, or `null` while it is not a number from 1 to 20. */
export function faceOf(text: string): number | null {
  const value = text.trim();
  return /^\d{1,2}$/.test(value) && +value >= 1 && +value <= D20 ? +value : null;
}
