import type { Attack, AttackOption } from '../../../gen/meurpg/rules/v1/rules_pb';
import { joinDots } from '../format/text';
import { calledCantrip } from './combat-options';

/**
 * How an attack line reads as a cantrip's: the mark "Truque" (a spell's cantrip and a cantrip made with a weapon alike) and, for the
 * latter, what the spell adds at this level, in the server's words (`cast_adds_pt`, #868). Each is `''` when there is none.
 */
export function cantripLineOf(attack: Attack): { mark: string; note: string } {
  return { mark: calledCantrip(attack) ? 'Truque' : '', note: attack.castAddsPt };
}

/** "Truque · +1d8 trovejante no acerto": mark and note of a cantrip made with a weapon in one line, for a place with no tags of
 * its own; "Truque" alone while the spell adds nothing, and `''` for any other attack. */
export function cantripAddsLine(attack: Attack): string {
  const { mark, note } = cantripLineOf(attack);
  return attack.castSpellKey ? joinDots([mark, note].filter(Boolean)) : '';
}

/** The tags under an attack's name in the action list: "Truque" for a cantrip (its economy has its own mark). */
export function attackTagsOf(o: AttackOption): string[] {
  const mark = o.attack ? cantripLineOf(o.attack).mark : '';
  return mark ? [mark] : [];
}
