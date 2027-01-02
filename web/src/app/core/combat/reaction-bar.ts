import {
  type Encounter,
  type OpportunityOffer,
  type PendingDamage,
  ReactionKind,
  type ReactionWindow,
  CombatantKind,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { EffectPhase } from '../../../gen/meurpg/play/v1/lasting_effects_pb';
import { ofThe } from './move-plan';
import { listNames, turnMembers } from './joint-turn';
import { offersToAnswer, reactorIsMasters, rolledOnWindow } from './opportunity';
import {
  MASTER_WAIT_TITLE,
  cameToMaster,
  contestWindows,
  holdingWindows,
  reactionWait,
} from './reactions';

/** "do Mago 1" for an NPC, "de Pensantus" for a player's character: a player's name takes no article. */
export function ofReactor(w: ReactionWindow, player: boolean): string {
  return player ? `de ${w.reactorLabel}` : ofThe([w.reactorLabel]);
}

export function combatantIsPlayer(e: Encounter, id: string): boolean {
  return e.combatants.some((c) => c.id === id && c.kind === CombatantKind.PLAYER);
}

/** Why a held action of the master is off while a window is open: "Espere a reação do Mago 1." or "Responda ao pedido acima.". */
export function heldReason(e: Encounter, open = holdingWindows(e)): string {
  const of = (w: ReactionWindow): string =>
    ofReactor(w, w.reactorIsPlayer || combatantIsPlayer(e, w.reactorId));
  if (open.length === 0) {
    return '';
  }
  const first = open.find((w) => w.answerNow) ?? open[0];
  if (
    first.kind === ReactionKind.MASTER_CHECK ||
    first.kind === ReactionKind.LEGENDARY_RESISTANCE
  ) {
    return 'Responda ao pedido acima.';
  }
  if (open.some(mastersRoll) || new Set(open.map((w) => w.reactorId)).size > 1) {
    const offers = offersToAnswer(e).filter((o) => open.some((w) => w.id === o.id));
    return `${tableWaits(e, open, offers).text}.`;
  }
  if (first.kind === ReactionKind.CONCENTRATION_SAVE) {
    return `Espere o teste de concentração ${of(first)}.`;
  }
  return first.reactorLabel ? `Espere a reação ${of(first)}.` : 'Responda ao pedido acima.';
}

/** A save an effect asked on damage: not one of a zone, of a turn's start, or of the end of the turn of who saves. */
function savesOnDamage(e: Encounter, w: ReactionWindow): boolean {
  return (
    w.prompt.case === 'effectSave' &&
    w.prompt.value.phase === EffectPhase.END &&
    !w.prompt.value.zoneId &&
    !turnMembers(e).some((c) => c.id === w.reactorId)
  );
}

/** Why "Aplicar" of this damage is off, or ''. A save that another creature owes for the same cast does not hold it.
 * A window says no cast: only the server tells an earlier cast's damage from this one's (RN-31). */
export function applyHeldReason(e: Encounter, p: PendingDamage): string {
  const beside = (w: ReactionWindow): boolean => {
    if (!p.castId || w.reactorId === p.targetId) {
      return false;
    }
    if (w.kind === ReactionKind.EFFECT_SAVE) {
      return savesOnDamage(e, w);
    }
    return (
      w.kind === ReactionKind.CONCENTRATION_SAVE &&
      w.trigger?.actorId === p.attackerId &&
      w.trigger?.actionKey === p.attackKey
    );
  };
  // A contest's window holds the damage too; the question about hidden creatures does not.
  const open = [...holdingWindows(e), ...contestWindows(e).filter((w) => !w.holdsNothing)];
  return heldReason(
    e,
    open.filter((w) => !beside(w)),
  );
}

/** One who is awaited: a creature of the master's, or a player's (`late`: the answer came to the master). */
interface Awaited {
  readonly id: string;
  readonly label: string;
  readonly masters: boolean;
  readonly late: boolean;
}

/** Repreensão Infernal's aggressor's save: the master's own roll. */
function mastersRoll(w: ReactionWindow): boolean {
  return w.secondStep && w.prompt.case === 'hellishRebukeSave';
}

/** How long a group's joined names may be before the rest is a count: the band is one line on a phone. */
const NAMES_FIT = 30;

/** The names that fit `room`, whole and at least one, then how many more. */
function cut(names: readonly string[], room = NAMES_FIT): string {
  let n = 1;
  while (n < names.length && listNames(names.slice(0, n + 1)).length <= room) {
    n++;
  }
  return names.length > n
    ? `${names.slice(0, n).join(', ')} e mais ${names.length - n}`
    : listNames(names);
}

/** Everybody awaited by these windows and offers, each once, in initiative order. An offer is never late, and the
 * reactor of one whose attack waits on a window has acted. */
function awaitedOf(
  e: Encounter,
  windows: readonly ReactionWindow[],
  offers: readonly OpportunityOffer[],
): Awaited[] {
  const all = [
    ...windows
      .filter((w) => w.kind !== ReactionKind.OPPORTUNITY && w.reactorLabel)
      .map((w) => ({
        id: w.reactorId,
        label: w.reactorLabel,
        masters: !w.reactorIsPlayer && !combatantIsPlayer(e, w.reactorId),
        late: cameToMaster(w),
      })),
    ...offers
      .filter((o) => !rolledOnWindow(e, o))
      .map((o) => ({
        id: o.reactorId,
        label: o.reactorLabel,
        masters: reactorIsMasters(e, o),
        late: false,
      })),
  ];
  const once = new Map<string, Awaited>();
  for (const a of all) {
    once.set(a.id, { ...a, late: a.late || !!once.get(a.id)?.late });
  }
  const at = (a: Awaited): number => e.combatants.findIndex((c) => c.id === a.id);
  return [...once.values()].sort((a, b) => at(a) - at(b));
}

/** A piece of the sentence: as it reads by itself, and inside "Falta …, … e …". */
interface Part {
  readonly alone: string;
  readonly joined: string;
}

/** The players' pieces: the late ones the master may answer for, and the others; who comes first opens. */
function playerParts(players: readonly Awaited[]): Part[] {
  const groups = [...new Set(players.map((p) => p.late))];
  return groups.map((late) => {
    const names = players.filter((p) => p.late === late).map((p) => p.label);
    const joined = `${late ? 'responder por' : 'a reação de'} ${cut(names, NAMES_FIT / groups.length)}`;
    return { alone: late ? `Falta ${joined}` : `Esperando ${joined}`, joined };
  });
}

/** Two or more pieces: "Falta …, … e …", with a comma before the last "e" when an earlier piece has its own. */
function together(parts: readonly Part[]): string {
  const said = parts.map((p) => p.joined);
  const head = said.slice(0, -1);
  return head.some((s) => s.includes(' e '))
    ? `Falta ${head.join(', ')}, e ${said.at(-1)}`
    : `Falta ${listNames(said)}`;
}

/**
 * Who the table waits for, as the master reads it: the band, the sheets that wait and the card of a cast that waits.
 * The master's own roll first (Repreensão Infernal's aggressor's save, late or not), then his creatures or the
 * question for him, then the players, over the windows that hold and the opportunity offers. `roll`: that roll is
 * missing, and it has no clock.
 */
export function tableWaits(
  e: Encounter,
  windows: readonly ReactionWindow[] = holdingWindows(e),
  offers: readonly OpportunityOffer[] = offersToAnswer(e),
): { readonly text: string; readonly roll: boolean } {
  const rolls = windows.filter(mastersRoll);
  const aggressors = rolls.flatMap((w) =>
    w.prompt.case === 'hellishRebukeSave' ? [w.prompt.value.aggressorLabel] : [],
  );
  const awaited = awaitedOf(
    e,
    windows.filter((w) => !rolls.includes(w)),
    offers,
  );
  const parts: Part[] = [];
  if (rolls.length > 0) {
    const roll = `o teste ${ofThe([...new Set(aggressors)])}`;
    parts.push({ alone: `Falta ${roll}`, joined: roll });
  }
  const mine = cut(awaited.filter((a) => a.masters).map((a) => a.label));
  // The Legendary Resistance window has no reactor: it is the master's alone to answer.
  const asked = windows.some(
    (w) => w.kind === ReactionKind.MASTER_CHECK || w.kind === ReactionKind.LEGENDARY_RESISTANCE,
  );
  if (mine) {
    parts.push({ alone: `Esperando a sua reação: ${mine}`, joined: `a sua reação (${mine})` });
  } else if (asked) {
    parts.push({ alone: 'Esperando a sua resposta', joined: 'a sua resposta' });
  }
  parts.push(...playerParts(awaited.filter((a) => !a.masters)));
  const text = parts.length > 1 ? together(parts) : (parts[0]?.alone ?? '');
  return { text, roll: rolls.length > 0 };
}

/** The line of a sheet whose hit or cast waits: the master reads who is awaited, a player what the server wrote for them. */
export function awaitedLine(e: Encounter | null, master: boolean): string {
  if (master) {
    return `${(e && tableWaits(e).text) || 'Falta a reação do alvo'}.`;
  }
  return `${(e && reactionWait(e)?.title) || MASTER_WAIT_TITLE}.`;
}
