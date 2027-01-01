import { warnsOnEconomy } from '../../../../core/combat/master-warns';
import type { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { ContestState } from '../../../../core/combat/contest-state';
import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  type CheckOption,
  type ContestAttackOption,
  type ContestSkillOption,
  type ContestView,
  type ManeuverGrappleOption,
  type RollNote,
  ContestKind,
  ContestPurpose,
  ContestSkill,
  ContestStatus,
  ContestTargetReason,
  RollModeKind,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { reasonText } from '../../../../core/combat/combat-options';
import type { CheckDie, StartContestInput } from '../../../../core/combat/contest-client';
import {
  sheetTitle,
  sheetTitleWith,
  shoveChoiceWords,
  isSettled,
  named,
  proneLine,
  pushLine,
  sizeWord,
  whoIs,
} from '../../../../core/combat/contest-view';
import type { Who } from '../../../../core/combat/contest-view';
import { sided, targetSide } from '../../../../core/combat/target-side';
import { downWord } from '../../../../core/combat/combat-view';
import { joinDots, tight } from '../../../../core/format/text';
import { metersText } from '../../../../core/units';
import { combatSubject, type RuleSubject } from '../../../../core/combat/rule-warning';
import type { Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { ShoveBlockedReason } from '../../../../../gen/meurpg/play/v1/contest_types_pb';

/** What the page hands the initiator's sheet: a grapple, a shove or an escape. */
export interface ContestSheetData {
  readonly campaignId: string;
  readonly encounterId: string;
  readonly initiatorId: string;
  readonly purpose: ContestPurpose;
  /** A grapple or a shove: the targets and what the Strength (Athletics) check rolls (`contest_attack_options`), as the
   * options have them now. */
  readonly attack?: () => ContestAttackOption | undefined;
  /** The creature the player tapped on the map: the sheet opens with it chosen, warned or not. */
  readonly target?: string;
  /** An escape: what each of the two skills rolls (`contest_state.escape_options`). */
  readonly escape?: () => readonly ContestSkillOption[];
  /** An escape: who holds the player (`contest_state.grappler_id`), when they see that creature. */
  readonly holderId?: () => string;
  /** Why nothing is sent by those options now (they are being read again, or the turn passed), or `''`. */
  readonly reading: () => string;
  /** The master acts for the character: a target out of the rules stays pickable, and the server warns. */
  readonly master?: boolean;
  readonly diceMode: DiceMode;
  readonly preference: DicePreference;
  /** Where each answer's combat goes (the page's copy of the combat). */
  readonly state: CombatState;
  /** The contests the player is in, read again by the page on every change of the combat. */
  readonly contests: ContestState;
  /** Opens at a contest that already exists: the wait, the result or the shove's choice. */
  readonly contestId?: string;
}

/** Where the sheet is: choosing the target, rolling, waiting for the other side, choosing what a won shove does, or the result. */
export type Stage = 'target' | 'roll' | 'wait' | 'choice' | 'result';

export const GRAPPLE_STEPS = ['Alvo', 'Disputa', 'Resultado'] as const;
export const ESCAPE_STEPS = ['Teste', 'Resultado'] as const;
/** The step each stage of a grapple or a shove is on (Resultado is the last). */
export const GRAPPLE_AT: Record<Stage, number> = {
  target: 0,
  roll: 1,
  wait: 1,
  choice: 2,
  result: 2,
};
export const ESCAPE_AT: Record<Stage, number> = {
  target: 0,
  roll: 0,
  wait: 0,
  choice: 1,
  result: 1,
};

/** What a check rolls, from what the server sent for it: the modifier, the mode and the circumstances behind the mode. */
export function checkOf(option: CheckOption | ContestSkillOption | undefined): {
  modifier: number;
  mode: RollModeKind;
  notes: readonly RollNote[];
} {
  return {
    modifier: option?.modifier ?? 0,
    mode: option?.mode ?? RollModeKind.NORMAL,
    notes: option?.notes ?? [],
  };
}

/** The stage of a contest the page already knows: the result, the choice of a won shove, or the wait. */
export function stageOf(c: ContestView): Stage {
  if (isSettled(c)) {
    return 'result';
  }
  if (c.status === ContestStatus.AWAITING_OUTCOME && c.youChoose) {
    return 'choice';
  }
  return 'wait';
}

/** The creatures the player can pick (those out of reach or off the map are not listed), the ones too big dashed.
 * The master's list keeps every one the server sent, out of the rules or not: each stays pickable, with its reason. */
export function targetRowsOf(
  attack: ContestAttackOption | undefined,
  people: readonly Combatant[],
  master = false,
  initiatorId = '',
) {
  const rows = (attack?.targets ?? [])
    .filter(
      (t) =>
        t.reason !== ContestTargetReason.NOT_PLACED &&
        (master || t.reason !== ContestTargetReason.OUT_OF_REACH),
    )
    .map((t) => {
      const c = people.find((x) => x.id === t.combatantId);
      const why = t.eligible
        ? ''
        : t.reason === ContestTargetReason.OUT_OF_REACH
          ? 'Fora do alcance'
          : 'Grande demais: no máximo um tamanho acima do seu.';
      return {
        id: t.combatantId,
        who: whoIs(c),
        label: c?.label ?? 'Alguém',
        sub: tight(
          joinDots(
            [
              c ? downWord(c) : '',
              sizeWord(t.size),
              t.distanceFt > 0 ? `a ${metersText(t.distanceFt)}` : '',
            ].filter(Boolean),
          ),
        ),
        blocked: master ? '' : why,
        warn: master ? why : '',
      };
    });
  const ids = rows.map((r) => r.id);
  return sided(rows, targetSide(people, initiatorId, ids, master, true));
}

/** "Alvo: no máximo um tamanho acima do seu (Médio), ao alcance." */
export function limitTextOf(size: string): string {
  return `Alvo: no máximo um tamanho acima do seu${size ? ` (${size})` : ''}, ao alcance.`;
}

/** Why "Rolar a disputa" is off, in words: the missing reminder first. */
export function whyOf(needsHand: boolean, free: boolean, hasTarget: boolean): string {
  if (needsHand && !free) {
    return 'Confirme que tem uma mão livre';
  }
  return hasTarget ? '' : 'Escolha o alvo';
}

/** The master's: only the turn's economy turns it off, so it is picked and the server warns. */
export function maneuverWarned(o: ManeuverGrappleOption, master: boolean | undefined): boolean {
  return !!master && !o.enabled && !o.noMeleeHit && warnsOnEconomy(o.reason);
}

/** What a maneuver says under its name: its die and uses, or why it is off. */
export function maneuverWhy(o: ManeuverGrappleOption): string {
  if (o.enabled) {
    return `d${o.sides} · ${o.usesLeft} ${o.usesLeft === 1 ? 'uso' : 'usos'} · ação bônus`;
  }
  return o.noMeleeHit ? 'Precisa de um acerto corpo a corpo neste turno.' : reasonText(o.reason);
}

/** The sheet's title: the purpose, then who it is against once the target is chosen. */
export function titleOf(
  escape: boolean,
  purpose: ContestPurpose,
  stage: Stage,
  other: Who,
): string {
  if (escape) {
    return sheetTitle(ContestPurpose.ESCAPE);
  }
  return stage === 'target' ? sheetTitle(purpose) : sheetTitleWith(purpose, named(other));
}

/** The line under the title. */
export function subtitleOf(escape: boolean, stage: Stage): string {
  if (escape) {
    return 'Ação';
  }
  if (stage === 'target') {
    return 'Ação · substitui um ataque';
  }
  return stage === 'choice' ? 'Resultado' : 'Disputa';
}

/** The request that starts the contest, as the sheet sends it: a plain grapple, shove or escape, or a grapple that a table maneuver starts. */
export function startInputOf(
  data: {
    readonly campaignId: string;
    readonly encounterId: string;
    readonly initiatorId: string;
    readonly purpose: ContestPurpose;
  },
  targetId: string,
  skill: ContestSkill,
  die: CheckDie,
  maneuverKey: string,
  maneuverFace: number,
  spendFavor = false,
): StartContestInput {
  return {
    campaignId: data.campaignId,
    encounterId: data.encounterId,
    initiatorId: data.initiatorId,
    targetId,
    purpose: data.purpose,
    kind: ContestKind.CONTEST,
    skill,
    die,
    ...(maneuverKey ? { maneuverKey, maneuverFace } : {}),
    ...(spendFavor ? { spendFavor } : {}),
  };
}

/** What the won shove's choice says: the lead, the two cards' sentences and whether the push is out. */
export function shoveTextOf(contest: ContestView | undefined, other: Who) {
  const c = contest?.shoveChoice;
  return {
    ...shoveChoiceWords(other),
    prone: proneLine(other),
    push: pushLine(c?.pushBlocked ?? ShoveBlockedReason.UNSPECIFIED),
    pushOff: !c || !c.pushAvailable,
  };
}

/** Who and what the master's warning is about, with the target's size when there is one. */
export function warningSubjectOf(
  encounter: Encounter | null | undefined,
  initiatorId: string,
  purpose: ContestPurpose,
  targetId: string,
): RuleSubject {
  return combatSubject(encounter, initiatorId, sheetTitle(purpose), {
    picked: targetId ? 1 : 0,
    size: (id) => sizeWord(encounter?.combatants.find((c) => c.id === id)?.size ?? 0),
  });
}
