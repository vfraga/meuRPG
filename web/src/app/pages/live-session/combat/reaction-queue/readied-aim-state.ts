import { signal } from '@angular/core';

import type { ReactionAnswer } from '../../../../core/combat/combat-client-types';
import type {
  Encounter,
  GetTurnOptionsResponse,
  ReactionWindow,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { AimNeed } from '../../../../core/combat/readied-aim';
import type { QueueRow } from '../../../../core/combat/reaction-master';
import { ReadiedKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { masterRowWait, rollingDice } from '../../../../core/combat/readied-wait';
import { releaseRollOf } from '../../../../core/combat/release-roll';
import type { ReadiedDetails } from '../readied-window-sheet/readied-details';
import type { MasterReleasePicked } from './master-release-picked';
import type { ReleaseUnread } from './master-release';
import { readiedOfWindow } from '../../../../core/combat/reaction-readied';
import { readiedRefusalText } from '../../../../core/combat/readied-refusal';
import {
  NO_PICK,
  type ReleasePick,
  type ReleasePlan,
  aimedUse,
  releaseComplete,
} from '../../../../core/combat/readied-release';

/** "Soltar por X" and "Mover por X" open the map for the master (#857, #856): the window, and the plan of a held spell (`null` for a move). */
export interface ReleaseRequest {
  readonly window: ReactionWindow;
  readonly plan: ReleasePlan | null;
}

/**
 * What the master picked in the list of each readied window: the creature of an attack, the darts and creatures of a held spell. It
 * is held by who outlives the queue (`MasterReleases`), so a queue drawn again shows the pick and sends it.
 */
export class AimPicks {
  readonly targets = signal<Readonly<Record<string, string | null>>>({});
  readonly picks = signal<Readonly<Record<string, ReleasePick>>>({});

  /** Whether the list of the window was already picked from: a new read keeps the pick instead of setting its own. */
  has(windowId: string): boolean {
    return windowId in this.targets() || windowId in this.picks();
  }
}

/**
 * What the master's list of creatures of each readied window asks, and what he picked (`app-readied-aim`): "Atacar por X" and
 * "Soltar por X" wait for a creature when the attack needs one (the server refuses an attack with none).
 */
export class ReadiedAimState {
  private readonly needs = signal<Readonly<Record<string, AimNeed>>>({});
  private readonly plans = signal<Readonly<Record<string, ReleasePlan | null>>>({});
  private readonly lists = signal<Readonly<Record<string, GetTurnOptionsResponse | null>>>({});
  /** The details of the held spell of a window, read when its release may roll (a pool, a spell attack). */
  private readonly spells = signal<ReadonlyMap<string, ReadiedDetails>>(new Map());

  constructor(
    private readonly encounter: () => Encounter,
    /** The prefix of the ids of the queue's rows, for what a row's buttons point to. */
    private readonly uid = '',
    private readonly newDetails: () => ReadiedDetails | null = () => null,
    private readonly picked: AimPicks = new AimPicks(),
  ) {}

  /** Whether a read of the row's list keeps what was picked. */
  keeps(row: Pick<QueueRow, 'window'>): boolean {
    return this.picked.has(row.window.id);
  }

  /** What did not load of a row whose use may roll: nothing is rolled for want of it. */
  unreadOf(row: QueueRow): ReleaseUnread | null {
    if (!row.readied?.aims || !this.held(row)) {
      return null;
    }
    if (this.needOf(row) === 'failed') {
      return 'options';
    }
    return this.spells().get(row.window.id)?.failed() ? 'spell' : null;
  }

  setOptions(row: QueueRow, options: GetTurnOptionsResponse | null): void {
    this.lists.update((m) => ({ ...m, [row.window.id]: options }));
  }

  /** Reads the details of each held spell that may roll: the darts and rays, and what goes on the map, say it without them. */
  readSpells(): void {
    for (const [windowId, plan] of Object.entries(this.plans())) {
      const readied = this.readiedAt(windowId);
      if (
        !plan ||
        plan.onMap ||
        plan.rule.kind === 'darts' ||
        readied?.kind !== ReadiedKind.SPELL ||
        this.spells().has(windowId)
      ) {
        continue;
      }
      const details = this.newDetails();
      if (details) {
        this.spells.update((m) => new Map(m).set(windowId, details));
        void details.read(readied.actionKey);
      }
    }
  }

  /** A step read what had failed in its row: the row reads it again, so it says the failure no more. */
  recover(row: QueueRow, list: { retry(): void } | undefined): void {
    if (this.needOf(row) === 'failed') {
      list?.retry();
    }
    const spell = this.spells().get(row.window.id);
    const readied = this.held(row);
    if (spell?.failed() && readied) {
      void spell.retry(readied.actionKey);
    }
  }

  private readiedAt(windowId: string) {
    const window = this.encounter().reactionWindows.find((w) => w.id === windowId);
    return window ? this.held({ window }) : undefined;
  }

  /** What the use of the row would roll, with what is picked now; `null` when it rolls nothing here (and all of it loaded). */
  rollPicked(row: QueueRow): MasterReleasePicked | null {
    const readied = this.held(row);
    if (!readied || !row.readied?.aims) {
      return null;
    }
    const picked: MasterReleasePicked = {
      readied,
      options: this.lists()[row.window.id] ?? null,
      plan: this.planOf(row),
      pick: this.pickOf(row),
      target: this.targetOf(row),
      details: this.spells().get(row.window.id)?.details() ?? null,
    };
    return this.unreadOf(row) || releaseRollOf(picked) ? picked : null;
  }

  /** What a row's buttons point to: the reason "use" is off, the wait another window holds, or the line that says who the table waits for. */
  describedBy(row: QueueRow): string | null {
    const id = this.uid + row.window.id;
    if (row.status) {
      return `${id}-why`;
    }
    return row.readied ? `${id}-wait` : null;
  }

  /** The wait line of a readied row: where the player is and the time left (`undefined` for a window with no clock). */
  waitOf(row: QueueRow, seconds: number | undefined) {
    // The mark is also set by a player who only chooses targets in the window: "No mapa" is for a held action that is released on the map.
    const dice = rollingDice(row.window);
    return masterRowWait(
      row.window.reactorLabel,
      !dice && row.window.rolling && this.mapRelease(row) !== null,
      seconds,
      dice,
    );
  }

  held(row: Pick<QueueRow, 'window'>) {
    return readiedOfWindow(this.encounter(), row.window);
  }

  /** The words of a refused answer of the row's window: its held action, and the darts when the held spell splits them. */
  refusalText(err: unknown, row: Pick<QueueRow, 'window'>, doing: string): string {
    return readiedRefusalText(err, this.held(row), doing, this.planOf(row));
  }

  needOf(row: QueueRow): AimNeed {
    return this.needs()[row.window.id] ?? 'loading';
  }

  targetOf(row: QueueRow): string | null {
    return this.picked.targets()[row.window.id] ?? null;
  }

  pickOf(row: QueueRow): ReleasePick {
    return this.picked.picks()[row.window.id] ?? NO_PICK;
  }

  planOf(row: Pick<QueueRow, 'window'>): ReleasePlan | null {
    return this.plans()[row.window.id] ?? null;
  }

  setPick(row: QueueRow, pick: ReleasePick): void {
    this.picked.picks.update((m) => ({ ...m, [row.window.id]: pick }));
  }

  setPlan(row: QueueRow, plan: ReleasePlan | null): void {
    this.plans.update((m) => ({ ...m, [row.window.id]: plan }));
  }

  setNeed(row: QueueRow, need: AimNeed): void {
    this.needs.update((m) => ({ ...m, [row.window.id]: need }));
  }

  setTarget(row: QueueRow, target: string | null): void {
    this.picked.targets.update((m) => ({ ...m, [row.window.id]: target }));
  }

  /** A held move, or a held spell the options place on the map: its use opens the map (`plan` is `null` for a move); `null` for any other. */
  mapRelease(row: QueueRow): { readonly plan: ReleasePlan | null } | null {
    const kind = this.held(row)?.kind;
    if (kind === ReadiedKind.MOVE) {
      return { plan: null };
    }
    const plan = this.planOf(row);
    return kind === ReadiedKind.SPELL && plan?.onMap ? { plan } : null;
  }

  /** Whether the use waits for a creature to be picked. */
  off(row: QueueRow): boolean {
    if (!row.readied?.aims) {
      return false;
    }
    switch (this.needOf(row)) {
      case 'required':
        return this.targetOf(row) === null;
      case 'optional': {
        const plan = this.planOf(row);
        // The use waits for the spell's details, so its roll step is there when it has one.
        const reading = this.spells().get(row.window.id)?.pending() ?? false;
        return (!!plan && !releaseComplete(plan, this.pickOf(row))) || reading;
      }
      case 'failed':
        return (this.held(row)?.targetCombatantId ?? '') === '';
      default:
        return true;
    }
  }

  /** Whether the use button is off: not this window's turn, a use the queue cannot make, or a creature still to pick. */
  useOff(row: QueueRow): boolean {
    return !row.answerNow || this.off(row);
  }

  /** The use of a readied action: the creature picked or the held spell's targets, and the d20 of the app (`creature_ids` or `targets`, `roll`); `null` while it is off. */
  answerOf(row: QueueRow): ReactionAnswer | null {
    if (this.off(row)) {
      return null;
    }
    return row.readied?.aims
      ? aimedUse(this.planOf(row), this.pickOf(row), this.targetOf(row))
      : { use: true };
  }
}
