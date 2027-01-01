import {
  AttackOutcome,
  CombatLogEffectChange,
  type CombatLogEntry,
  CombatLogKind,
  type UndoStep,
  UndoStepKind,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { article } from '../format/article';
import { undoLabel } from './combat-log';
import { withCreatures } from './combat-log-initiative';
import { inThe, the } from './combat-log-words';
import { listNames } from './conditions';

/**
 * The words of the master's question before "Desfazer": what goes back and what stays. They come from the event that
 * goes back (`ListCombatLog.undo_step`), not from the line that offers the undo; with no step, the line's words are true.
 * Pure functions.
 */

export interface UndoWords {
  /** "o dano de 5 aplicado em Toren", for "Desfazer …?". */
  readonly what: string;
  /** The second line of the question; empty for a step that has none. */
  readonly stays: string;
}

export interface UndoWho {
  readonly name: string;
  /** A player's character takes no article. */
  readonly player: boolean;
}

const LAST_ACTION: UndoWords = { what: 'a última ação', stays: '' };
const SOMEONE: UndoWho = { name: 'alguém', player: true };

const RESOURCE_NAMES: ReadonlyMap<string, string> = new Map([
  ['feature:lay-on-hands', 'Cura pelas Mãos'],
  ['feature:bardic-inspiration', 'Inspiração de Bardo'],
  ['feature:flexible-casting-creating-spell-slots', 'Conjuração Flexível'],
  ['feature:flexible-casting-converting-spell-slot', 'Conjuração Flexível'],
]);

/** "do Toren", "da Brisa"; "de alguém". */
const ofName = (w: UndoWho): string =>
  w === SOMEONE ? `de ${w.name}` : `${article(w.name) === 'a' ? 'da' : 'do'} ${w.name}`;
/** "de Brisa", "do Goblin 1". */
const ofSubject = (w: UndoWho): string => (w.player ? `de ${w.name}` : ofName(w));
/** "em Toren", "no Goblin 1". */
const on = (w: UndoWho): string => (w.player ? `em ${w.name}` : inThe(w.name));
/** "Brisa", "o Goblin 1". */
const subject = (w: UndoWho): string => (w.player ? w.name : the(w.name));

interface Ask {
  readonly step: UndoStep;
  readonly entry: CombatLogEntry | null;
  readonly actor: UndoWho;
  readonly target: UndoWho;
}

/** The creature of a step: the list's, or the label the entry holds for the same id. */
function whoIs(
  id: string,
  entry: CombatLogEntry | null,
  combatants: ReadonlyMap<string, UndoWho>,
): UndoWho {
  const listed = combatants.get(id);
  if (listed) {
    return listed;
  }
  const label =
    entry &&
    ((id === entry.actorId && entry.actorLabel) ||
      (id === entry.targetId && entry.targetLabel) ||
      entry.spell?.targets.find((t) => t.targetId === id)?.targetLabel);
  return label ? { name: label, player: false } : SOMEONE;
}

const OF_NOBODY: ReadonlySet<CombatLogKind> = new Set([
  CombatLogKind.TRAP_TRIGGERED,
  CombatLogKind.EFFECT,
]);

/** What stays of the entry that hosts a damage or a heal. */
function hostStays({ step, entry }: Ask): string {
  // Only an area and a trap stay with nobody's name.
  if (!entry || !(entry.actorLabel || OF_NOBODY.has(entry.kind))) {
    return '';
  }
  // What stays of a hit: only the hit itself when the damage goes back, or was never rolled.
  const rolled = hitOnly(step);
  switch (entry.kind) {
    case CombatLogKind.ATTACK:
      return chainStays(`o ataque ${ofName({ name: entry.actorLabel, player: false })}`, rolled);
    case CombatLogKind.SPELL_CAST:
      return spellStays(step, entry);
    case CombatLogKind.TRAP_TRIGGERED:
      return 'Fica a armadilha disparada.';
    case CombatLogKind.EFFECT:
      return 'Fica a área.';
    case CombatLogKind.REACTION:
    case CombatLogKind.REACTION_WINDOW:
      return `Fica a reação ${ofName({ name: entry.actorLabel, player: false })}.`;
    default:
      return '';
  }
}

const hitOnly = (step: UndoStep): boolean =>
  step.kind === UndoStepKind.DAMAGE_ROLLED || step.notRolled;

const chainStays = (first: string, rolled: boolean): string =>
  rolled ? `Fica ${first}, que acertou.` : `Ficam ${first} e o dano rolado.`;

/** A spell's damage: "que acertou" only for a spell attack that hit the step's creature, and the saves of one roll for several. */
function spellStays(step: UndoStep, entry: CombatLogEntry): string {
  const magic = `a magia ${ofName({ name: entry.actorLabel, player: false })}`;
  const targets = entry.spell?.targets ?? [];
  if (step.targetCombatantId === '') {
    return targets.some((t) => t.save)
      ? `Fica ${magic}, com os testes de resistência.`
      : `Fica ${magic}.`;
  }
  const outcome = targets.find((t) => t.targetId === step.targetCombatantId)?.outcome;
  const hit = outcome === AttackOutcome.HIT || outcome === AttackOutcome.CRITICAL_HIT;
  if (step.heal || (hitOnly(step) && !hit)) {
    return `Fica ${magic}.`;
  }
  return chainStays(magic, hitOnly(step));
}

/** The name one roll for several creatures is told by: the spell's, the area's or the trap's. */
const sourceName = (entry: CombatLogEntry | null): string =>
  entry?.effect?.sourceNamePt || entry?.trap?.name || entry?.keyNamePt || '';

/** A damage or a heal: rolled, applied or not applied. */
function damageWords(ask: Ask): UndoWords {
  const { step, target } = ask;
  const stays = hostStays(ask);
  // No number for what was never rolled.
  const of = step.notRolled ? '' : ` de ${step.amount}`;
  const amount = `${step.heal ? 'a cura' : 'o dano'}${of}`;
  if (step.targetCombatantId === '') {
    const source = sourceName(ask.entry);
    return source && !step.heal
      ? {
          what: `a rolagem do dano${of} ${ofName({ name: source, player: false })}`,
          stays,
        }
      : LAST_ACTION;
  }
  if (step.kind === UndoStepKind.DAMAGE_DISCARDED) {
    return { what: `o descarte ${step.heal ? 'da cura' : 'do dano'}${of} ${on(target)}`, stays };
  }
  if (step.heal) {
    return { what: `${amount} ${on(target)}`, stays };
  }
  const damage = `dano${of}`;
  switch (step.kind) {
    case UndoStepKind.DAMAGE_APPLIED:
      return { what: `${amount} aplicado ${on(target)}`, stays };
    default:
      return step.appliedAtOnce
        ? { what: `${amount} ${on(target)}`, stays }
        : { what: `a rolagem do ${damage} ${on(target)}`, stays };
  }
}

/** "A vez volta para Brisa. O que Brisa já gastou continua gasto." */
const spent = (w: UndoWho): string => `O que ${subject(w)} já gastou continua gasto.`;
const turnWords = ({ actor }: Ask): UndoWords => ({
  what: `o fim do turno ${ofName(actor)}`,
  stays: `A vez volta para ${subject(actor)}. ${spent(actor)}`,
});

/** A step whose words name a creature says nothing of one when the step has none. */
const named =
  (words: (ask: Ask) => UndoWords) =>
  (ask: Ask): UndoWords =>
    ask.step.actorCombatantId || ask.step.targetCombatantId ? words(ask) : LAST_ACTION;

const STEP_WORDS: ReadonlyMap<UndoStepKind, (ask: Ask) => UndoWords> = new Map([
  [UndoStepKind.DAMAGE_ROLLED, damageWords],
  [UndoStepKind.DAMAGE_APPLIED, damageWords],
  [UndoStepKind.DAMAGE_DISCARDED, damageWords],
  [UndoStepKind.MOVE, named(({ actor }) => ({ what: `o movimento ${ofName(actor)}`, stays: '' }))],
  [
    UndoStepKind.RESOURCE_USED,
    named(({ actor, entry }) => {
      const name =
        RESOURCE_NAMES.get(entry?.resource?.key ?? '') ??
        (entry?.keyNamePt || 'uma característica');
      return { what: `o uso de ${name} ${ofName(actor)}`, stays: '' };
    }),
  ],
  [
    UndoStepKind.CONCENTRATION_ENDED,
    named(({ step, actor, target }) => ({
      what: `o fim da concentração ${ofName(step.targetCombatantId ? target : actor)}`,
      stays: '',
    })),
  ],
  [
    UndoStepKind.LEGENDARY_SAVE_ANSWERED,
    ({ entry }) => ({
      what: 'a resposta sobre a Resistência Lendária',
      stays:
        entry?.kind === CombatLogKind.SPELL_CAST && entry.actorLabel
          ? `Fica a magia ${ofName({ name: entry.actorLabel, player: false })}, e a pergunta volta.`
          : '',
    }),
  ],
  [
    UndoStepKind.REACTION_DECLINED,
    named(({ actor }) => ({
      what: `o "Deixar passar" ${ofSubject(actor)}`,
      stays: `A pergunta volta para ${subject(actor)}.`,
    })),
  ],
  [
    UndoStepKind.OPPORTUNITY_DECLINED,
    named(({ actor }) => ({
      what: `a resposta ${ofSubject(actor)} ao ataque de oportunidade`,
      stays: `A oferta volta para ${subject(actor)}.`,
    })),
  ],
  [UndoStepKind.TURN_ENDED, named(turnWords)],
  [
    UndoStepKind.TURN_PART_ENDED,
    named((ask) => ({ what: `o fim da parte ${ofName(ask.actor)}`, stays: spent(ask.actor) })),
  ],
]);

/** A removal: who left, and the creatures that went along, come back as they were. */
function leaveWords({ actorLabel, leftWith }: CombatLogEntry): UndoWords {
  const who = ofName({ name: actorLabel, player: false });
  const back = leftWith.length > 0 ? 'Voltam como estavam' : 'Volta como estava';
  return {
    what: `a saída ${who}${withCreatures(leftWith)}`,
    stays: `${back}, no mesmo lugar da ordem.`,
  };
}

/**
 * The end of an effect or of an area. An area's event carries its spell's key (the entry's `key`) and names only the
 * caster as its target; an effect's carries no key and names the creatures it was on.
 */
function endWords({ key, effect }: CombatLogEntry, players: ReadonlySet<string>): UndoWords {
  if (!effect?.sourceNamePt) {
    return LAST_ACTION;
  }
  const labels = key ? [] : effect.targetLabels;
  const where = labels.map((name) => on({ name, player: players.has(name) }));
  const named =
    where.length > 2 ? `${where[0]}, ${where[1]} e mais ${where.length - 2}` : listNames(where);
  return { what: `o fim de ${effect.sourceNamePt} ${named}`.trimEnd(), stays: '' };
}

/** What the line that offers the undo says of its own action, when the answer names no step. */
function lineWords(
  entry: CombatLogEntry | null,
  combatants: ReadonlyMap<string, UndoWho>,
): UndoWords {
  if (!entry) {
    return LAST_ACTION;
  }
  if (entry.kind === CombatLogKind.COMBATANT_LEFT) {
    return leaveWords(entry);
  }
  const players = new Set([...combatants.values()].filter((w) => w.player).map((w) => w.name));
  if (entry.effect?.change === CombatLogEffectChange.ENDED) {
    return endWords(entry, players);
  }
  let stays = '';
  const hit = entry.outcome === AttackOutcome.HIT || entry.outcome === AttackOutcome.CRITICAL_HIT;
  if (entry.kind === CombatLogKind.ATTACK && hit) {
    stays = 'Não fica nada deste ataque.';
  } else if (
    entry.kind === CombatLogKind.SPELL_CAST &&
    entry.spell?.targets.some((t) => t.damage)
  ) {
    stays = 'Não fica nada desta magia.';
  }
  return { what: undoLabel(entry, players), stays };
}

/**
 * The words of the step `UndoLastAction` would take back. `entry` is the one that offers the undo, `combatants` the
 * encounter's by id, and `turnIds` the combatants on turn: a part of a group of one is a turn (a save held it).
 */
export function undoWords(
  step: UndoStep | undefined,
  entry: CombatLogEntry | null,
  combatants: ReadonlyMap<string, UndoWho>,
  turnIds: readonly string[],
): UndoWords {
  if (!step) {
    return lineWords(entry, combatants);
  }
  const alone =
    step.kind === UndoStepKind.TURN_PART_ENDED &&
    turnIds.length === 1 &&
    turnIds[0] === step.actorCombatantId;
  const words = STEP_WORDS.get(alone ? UndoStepKind.TURN_ENDED : step.kind);
  return words
    ? words({
        step,
        entry,
        actor: whoIs(step.actorCombatantId, entry, combatants),
        target: whoIs(step.targetCombatantId, entry, combatants),
      })
    : LAST_ACTION;
}
