import { Code, ConnectError } from '@connectrpc/connect';

import {
  CoverSource,
  type Encounter,
  type TargetInReach,
} from '../../../gen/meurpg/play/v1/combat_pb';
import {
  MasterRule,
  type MasterRuleBreak,
  type MasterRuleWarning,
  MasterRuleWarningSchema,
} from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerLost, newKey, type Pending } from '../connect/idempotency';
import { metersText } from '../units';
import { MASTER_RULE_TEXT } from './combat-errors';
import { sourceWord } from './cover';
import { grappleLine } from './grapple-warning';
import { ruleOwners } from './rules-past';

/** The warning in a refused call of the master's, or `null` (another code, another detail). Never read from the message. */
export function ruleWarningOf(err: unknown): MasterRuleWarning | null {
  const connectErr = ConnectError.from(err, Code.Unavailable);
  if (connectErr.code !== Code.FailedPrecondition) {
    return null;
  }
  return connectErr.findDetails(MasterRuleWarningSchema)[0] ?? null;
}

/** What a call answers when the master read the warning and chose "Cancelar": not an error, nothing was written. */
export const RULE_CANCELLED = Symbol('rule-cancelled');
export type RuleCancelled = typeof RULE_CANCELLED;

/** A call that can be sent past rules: the rules the master confirmed, and the idempotency key of this request. */
export type WarnedSend<T> = (confirmedRules: MasterRule[] | undefined, key: string) => Promise<T>;

/** A request the master confirmed: the rules it goes past and its own key. */
export interface Confirmed {
  readonly rules: MasterRule[];
  readonly key: string;
}

/**
 * Sends the call; on the warning asks, and on a yes sends the same call again with the rules the warning listed. A request
 * with rules is another request, so it has its own key. It is held in `unanswered`, under the caller's `key`, until the
 * server answers it: after a lost answer the next send with that key repeats it, with no dialog, so the server answers with
 * what it already made. A new warning asks again with its list; a yes is for one call. Any other error is thrown as it came.
 * An empty `key` holds nothing: the client that makes those keys holds its own requests.
 */
export function sendPastRules<T>(
  key: string,
  send: WarnedSend<T>,
  ask: (warning: MasterRuleWarning) => Promise<boolean>,
  unanswered: Pending<Confirmed>,
): Promise<T | RuleCancelled> {
  const attempt = (confirmed: Confirmed | undefined): Promise<T | RuleCancelled> => {
    if (confirmed && key) {
      unanswered.set(key, confirmed);
    }
    const answered = () => {
      if (confirmed) {
        unanswered.forget(key);
      }
    };
    // One `then` on the call: a call that breaks no rule settles as fast as it did without the warning.
    return send(confirmed?.rules, confirmed?.key ?? key).then(
      (result) => {
        answered();
        return result;
      },
      // Not `async`: another refusal goes through with no extra turn.
      (err: unknown) => {
        if (!answerLost(err)) {
          answered();
        }
        const warning = ruleWarningOf(err);
        if (!warning) {
          throw err;
        }
        return ask(warning).then((yes) =>
          yes ? attempt({ rules: [...warning.rules], key: newKey() }) : RULE_CANCELLED,
        );
      },
    );
  };
  return attempt(unanswered.get(key));
}

/** What the caller knows about a target that the warning does not carry. */
export interface RuleTarget {
  readonly name?: string;
  readonly coverSource?: CoverSource;
  /** "Grande". */
  readonly size?: string;
}

/** Who and what the warning is about, and what only the screen that called holds. */
export interface RuleSubject {
  /** "Brisa · Perdição". */
  readonly subtitle: string;
  /** The character the master acts for, or whose creature acts; left out for a creature of the master's. */
  readonly actingFor?: string;
  readonly target?: (targetId: string) => RuleTarget | undefined;
  /** How many targets or rays were picked (the count's line). */
  readonly picked?: number;
}

/** One rule of the warning, as the dialog draws it: a part of the turn's shape or an icon, the sentence and its lines. */
export interface RuleRow {
  readonly rule: MasterRule;
  readonly text: string;
  readonly economy?: 'action' | 'bonus' | 'reaction';
  readonly icon?: string;
  readonly lines: readonly { readonly left: string; readonly right: string }[];
}

const ICON: ReadonlyMap<MasterRule, string> = new Map([
  [MasterRule.SPELL_RANGE, 'straighten'],
  [MasterRule.REACH, 'straighten'],
  [MasterRule.ACTION_RANGE, 'straighten'],
  [MasterRule.COMMAND_RANGE, 'straighten'],
  [MasterRule.TOTAL_COVER, 'shield'],
  [MasterRule.ATTACKS_USED, 'swords'],
  [MasterRule.BONUS_ACTION_SPELL_LIMIT, 'auto_awesome'],
  [MasterRule.GRAPPLE_SIZE, 'open_in_full'],
  [MasterRule.TARGET_COUNT, 'groups'],
  [MasterRule.ATTACK_GRAPPLE_SIZE, 'open_in_full'],
  [MasterRule.ATTACK_ALREADY_HOLDS, 'pan_tool'],
]);

const ECONOMY: ReadonlyMap<MasterRule, 'action' | 'bonus' | 'reaction'> = new Map([
  [MasterRule.ACTION_USED, 'action'],
  [MasterRule.BONUS_ACTION_USED, 'bonus'],
  [MasterRule.REACTION_USED, 'reaction'],
]);

function breakLine(b: MasterRuleBreak, subject: RuleSubject): RuleRow['lines'][number] | null {
  const target = b.targetId ? subject.target?.(b.targetId) : undefined;
  const name = target?.name ?? '';
  // The three range rules are the ones drawn with the ruler.
  if (ICON.get(b.rule) === 'straighten') {
    return { left: name, right: `faltam ${metersText(b.missingFt)}` };
  }
  switch (b.rule) {
    case MasterRule.TOTAL_COVER:
      return { left: name, right: sourceWord(target?.coverSource ?? CoverSource.UNSPECIFIED) };
    case MasterRule.GRAPPLE_SIZE:
      return { left: name, right: target?.size ?? '' };
    case MasterRule.TARGET_COUNT:
      return {
        left: subject.picked === undefined ? '' : `${subject.picked} escolhidos`,
        right: `no máximo ${b.limit}`,
      };
    default:
      return grappleLine(b, name, (id) => subject.target?.(id)?.name);
  }
}

/** The warning's rules in its order, the breaks of one rule under it. */
export function ruleRows(warning: MasterRuleWarning, subject: RuleSubject): RuleRow[] {
  return warning.rules.map((rule) => ({
    rule,
    text: MASTER_RULE_TEXT.get(rule) ?? 'Uma regra do jogo',
    economy: ECONOMY.get(rule),
    icon: ICON.get(rule),
    lines: warning.breaks
      .filter((b) => b.rule === rule)
      .map((b) => breakLine(b, subject))
      .filter((line) => line !== null)
      .filter((line) => line.left || line.right),
  }));
}

/** The warning's subject for a call in a combat: who acts (and, for a character the master acts for, whose log it is) and what. */
export function combatSubject(
  encounter: Encounter | null | undefined,
  actorId: string,
  what: string,
  known: {
    readonly targets?: readonly TargetInReach[];
    readonly picked?: number;
    readonly size?: (targetId: string) => string | undefined;
  } = {},
): RuleSubject {
  const find = (id: string) => encounter?.combatants.find((c) => c.id === id);
  const actor = find(actorId);
  // The same owner the log names (`rules_passed` is read by the master and by who owns the one that acted).
  const owner = ruleOwners(encounter?.combatants ?? []).get(actorId);
  return {
    subtitle: actor ? `${actor.label} · ${what}` : what,
    actingFor: owner || undefined,
    picked: known.picked,
    target: (id) => ({
      name: find(id)?.label,
      coverSource: known.targets?.find((t) => t.combatantId === id)?.coverSource,
      size: known.size?.(id),
    }),
  };
}
