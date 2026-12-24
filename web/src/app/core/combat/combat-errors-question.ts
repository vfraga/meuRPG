import {
  INDOMITABLE_PENDING_TEXT,
  INSPIRATION_PENDING_TEXT,
  LUCKY_PENDING_TEXT,
  REROLL_PENDING_TEXT,
  STROKE_OF_LUCK_PENDING_TEXT,
} from './combat-errors';

/** Whether a sentence is one of the refusals of a roll that waits for an answer. */
export function isPendingQuestionText(text: string): boolean {
  return [
    INSPIRATION_PENDING_TEXT,
    LUCKY_PENDING_TEXT,
    INDOMITABLE_PENDING_TEXT,
    STROKE_OF_LUCK_PENDING_TEXT,
    REROLL_PENDING_TEXT,
  ].includes(text);
}
