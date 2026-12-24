/** The spell whose cast names a condition, Cego or Surdo (the server rejects it without one). */
export const BLINDNESS_DEAFNESS_KEY = 'spell:blindness-deafness';

/** The two conditions Cegueira/Surdez can leave, as choice cards: each line is the app's own text of the condition. */
export const CONDITION_CHOICES = [
  {
    id: 'condition:blinded',
    title: 'Cego',
    detail:
      'Não enxerga e falha em testes de habilidade que dependem da visão. Ataques contra ele têm vantagem, e os dele têm desvantagem.',
    enabled: true,
    reason: '',
  },
  {
    id: 'condition:deafened',
    title: 'Surdo',
    detail: 'Não ouve e falha em testes de habilidade que dependem da audição.',
    enabled: true,
    reason: '',
  },
] as const;

/** Whether casting this spell asks which condition it leaves. */
export function needsCondition(spellKey: string): boolean {
  return spellKey === BLINDNESS_DEAFNESS_KEY;
}

/** Why the cast cannot go yet, when the spell asks for a condition and none is chosen; `''` otherwise. */
export function conditionMissing(spellKey: string, conditionKey: string): string {
  return needsCondition(spellKey) && !CONDITION_CHOICES.some((c) => c.id === conditionKey)
    ? 'Escolha Cego ou Surdo.'
    : '';
}
