import { type CombatLogEntry, SpellEffectKind } from '../../../gen/meurpg/play/v1/combat_pb';
import { creatureActionText } from './combat-log-creature';
import { castCountedNotes, castTreatedNotes, rerollNote } from './combat-log-dice';
import { castText, reviveCastText } from './combat-log-attack';
import type { LogContext, LogLine } from './combat-log-types';
import { luckyText } from './lucky';
import { spellNotes } from './spell-notes';

/** What a cast that failed says ("A magia falhou."), with the cause when the server sends one (the master's); `''` otherwise. */
export function castFailedText(
  cast: { failed: boolean; failedWhyPt: string } | null | undefined,
): string {
  return cast?.failed ? ['A magia falhou.', cast.failedWhyPt].filter(Boolean).join(' ') : '';
}

/** The line of a cast (`SPELL_CAST`): a creature's action, a revival or a spell with its targets. */
export function spellCastLine(
  e: CombatLogEntry,
  base: { id: string; actor: string; hidden: boolean; undoable: boolean },
  ctx: LogContext,
): LogLine {
  if (e.creatureAction) {
    // The master also reads the SRD's text of the action, as a line under the sentence; a commanded creature's text is
    // its entry's, in Portuguese, for its owner too (#874).
    const { text } = e.creatureAction;
    const note = ctx.commanded?.has(e.actorId) ? text : `Texto do SRD: ${text}`;
    return {
      ...base,
      icon: 'bolt',
      text: creatureActionText(e, ctx),
      ...(text ? { notes: [note] } : {}),
    };
  }
  if (e.spell?.effectKind === SpellEffectKind.REVIVE) {
    return { ...base, icon: 'favorite', ...reviveCastText(e, ctx) };
  }
  const cast = castText(e, ctx);
  // "Sortudo: 1 → 14": a spell attack's d20 the halfling's Lucky rolled again, or a halfling player's save the app
  // rolled again by itself (the server sends the roll to whoever may read it), kept by the event so a reload still
  // finds it.
  const targets = e.spell?.targets ?? [];
  const lucky = [
    ...targets.flatMap((t) => [rerollNote(t.attackRoll), luckyText(t.save?.roll)]),
    ...castTreatedNotes(targets),
    ...castCountedNotes(targets),
  ].filter(Boolean);
  // What the spell leaves to the table, under the line, for the master alone.
  const notes = [...lucky, ...(ctx.master ? spellNotes(e.key, e.spell) : [])];
  const failed = castFailedText(e.spell);
  return {
    ...base,
    icon: 'auto_awesome',
    text: failed ? `${cast.text}. ${failed}` : cast.text,
    card: cast.card,
    ...(notes.length ? { notes } : {}),
  };
}
