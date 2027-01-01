import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  signal,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { Code, ConnectError } from '@connectrpc/connect';

import type { GetTurnOptionsResponse } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatantState } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { TurnOptions } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { combatErrorMessage, encounterBlocked } from '../../../../core/combat/combat-errors';
import type { CombatState } from '../../../../core/combat/combat-state';
import {
  READY_FAILED_TEXT,
  READY_TRIGGER_MAX,
  TRIGGER_HINT,
  readyArgs,
  readyAttackRows,
  readyGoneText,
  readyKinds,
  readyMissing,
  readyOtherRows,
  readySpellRows,
  triggerState,
  type ReadyKind,
  type ReadyRow,
} from '../../../../core/combat/ready';
import {
  concentrationNotice,
  readyLegend,
  readyMoveText,
} from '../../../../core/combat/ready-text';
import { isHostile, targetOrder } from '../../../../core/combat/attack-flow';
import { sided, targetSide } from '../../../../core/combat/target-side';
import { downWord } from '../../../../core/combat/combat-view';
import { joinDots } from '../../../../core/format/text';
import type { CastChoice } from '../../../../core/combat/ready-choices';
import { needsCondition } from '../../../../core/effects/condition-choice';
import { ActionKey } from '../../../../core/connect/idempotency';
import { sheetFollow } from '../../../../core/combat/live-distances';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import { injectSheet } from '../../../../shared/sheet/sheet-host';
import { ConditionPicker } from '../../casting/condition-picker/condition-picker';
import { ResourcePick } from '../resource-pick/resource-pick';

/** What the page hands the Ready sheet. */
export interface ReadySheetData {
  readonly campaignId: string;
  readonly encounterId: string;
  /** The readier: the player's character, or the combatant the master acts as. */
  readonly combatantId: string;
  readonly ownerLabel: string;
  /** The turn as `GetTurnOptions` sends it now: the attacks, the spells and the standard actions. */
  readonly options: () => TurnOptions;
  /** Why nothing is sent by those options now (they are being read again, or the turn passed), or `''`. */
  readonly reading: () => string;
  /** The summary line of each spell, by key (`GetSpellDetails`); none while it is not read. */
  readonly summaries: ReadonlyMap<string, string>;
  /** The spells that ask an ability, creatures or a damage type when they are cast: the window sends none of them yet, so they stay off. */
  readonly choices: ReadonlyMap<string, CastChoice>;
  /** The same response's target lists: the order of one says whether what is readied harms. */
  readonly lists: () => Pick<GetTurnOptionsResponse, 'attackTargets' | 'spellTargets'>;
  /** A combat with no map: no square to walk to. */
  readonly theatre: boolean;
  /** How far the readied move may go: the speed now, in feet, or 0 when it is not the walking speed. */
  readonly speedFt: () => number;
  /** The spell the readier concentrates on now ("Névoa Obscurecente"), or `''`. */
  readonly concentrating: string;
  /** Everyone of the combat, to name in the trigger. */
  readonly combatants: readonly Combatant[];
  readonly state: CombatState;
}

/**
 * "Preparar uma ação" (#582, boards 582-01, 582-02 and 582-09): the sheet of the Ready action (`ActionOption.via_ready_action`),
 * taken with `ReadyService.ReadyAction`. The player picks what to hold (an attack, a spell and the slot, a move, another
 * standard action), whom the trigger names, if anyone, and writes the trigger in their own words (1 to 200 characters,
 * counted). The server decides every refusal: its sentence is written in a red band, the sheet stays open, what was typed
 * stays and nothing was spent. While the call is in the air both buttons stop and the sheet does not close under it. A
 * bottom sheet on a phone and a dialog from a tablet up.
 */
@Component({
  selector: 'app-ready-sheet',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ConditionPicker, MatButtonModule, MatIconModule, ResourcePick, SheetFrame],
  templateUrl: './ready-sheet.html',
  styleUrls: ['../resource-pick/resource-sheet.scss', './ready-sheet.scss'],
})
export class ReadySheet {
  private readonly api = inject(CombatClient);
  private readonly sheet = injectSheet<ReadySheetData, boolean>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  protected readonly max = READY_TRIGGER_MAX;
  protected readonly hint = TRIGGER_HINT;

  protected readonly busy = signal(false);
  private readonly follow = sheetFollow(this.busy, this.data.reading, () => false);
  protected readonly reading = this.follow.reading;
  private readonly options = this.follow.keep(this.data.options);
  private readonly speedFt = this.follow.keep(this.data.speedFt);
  protected readonly kinds = computed(() =>
    readyKinds(this.options(), { theatre: this.data.theatre }),
  );
  protected readonly moveText = computed(() => readyMoveText(this.speedFt()));

  protected readonly kind = signal<ReadyKind>(
    this.kinds().find((k) => !k.blocked)?.key ?? 'attack',
  );
  protected readonly key = signal<string | null>(null);
  protected readonly slotLevel = signal(0);
  protected readonly targetId = signal('');
  protected readonly triggerText = signal('');
  protected readonly touched = signal(false);
  protected readonly error = signal('');

  protected readonly rows = computed<readonly ReadyRow[]>(() => {
    switch (this.kind()) {
      case 'attack':
        return readyAttackRows(this.options());
      case 'spell':
        return readySpellRows(this.options(), this.data.summaries, this.data.choices);
      case 'other':
        return readyOtherRows(this.options());
      default:
        return [];
    }
  });
  protected readonly row = computed(() => this.rows().find((r) => r.id === this.key()));
  /** The creatures the trigger may name, never the readier or the defeated, ordered as the server's list of the picked key is. */
  protected readonly targets = computed(() => {
    const { attackTargets, spellTargets } = this.data.lists();
    const listed =
      attackTargets.find((l) => l.attackKey === this.key()) ??
      spellTargets.find((l) => l.spellKey === this.key());
    const all = this.data.combatants.filter((c) => c.state !== CombatantState.DEFEATED);
    const own = all.find((c) => c.id === this.data.combatantId);
    const first = all.find((c) => c.id === listed?.targets[0]?.combatantId);
    const harms = own && first ? isHostile(own.side, first.side) : this.kind() === 'attack';
    const rows = targetOrder(all, this.data.combatantId, harms).map((c) => ({
      id: c.id,
      label: joinDots([c.label, downWord(c)].filter(Boolean)),
    }));
    const ids = rows.map((r) => r.id);
    const side = harms ? targetSide(all, this.data.combatantId, ids, !own?.mine, true) : null;
    return sided(rows, side);
  });
  protected readonly others = computed(() => this.targets().filter((t) => !t.ofSide));
  protected readonly ownSide = computed(() => this.targets().filter((t) => t.ofSide));
  protected readonly conditionKey = signal('');
  protected readonly asksCondition = computed(
    () => this.kind() === 'spell' && needsCondition(this.key() ?? ''),
  );
  protected readonly slots = computed(() =>
    this.kind() === 'spell' ? (this.row()?.slots ?? []) : [],
  );
  protected readonly kindBlocked = computed(
    () => this.kinds().find((k) => k.key === this.kind())?.blocked ?? '',
  );
  protected readonly listLabel = computed(() => {
    switch (this.kind()) {
      case 'attack':
        return 'Qual ataque';
      case 'spell':
        return 'Qual magia · só as de 1 ação';
      default:
        return 'Qual ação';
    }
  });
  protected readonly trigger = computed(() => triggerState(this.triggerText(), this.touched()));
  private readonly pick = computed(() => ({
    kind: this.kind(),
    key: this.key() ?? '',
    slotLevel: this.slotLevel(),
    targetId: this.targetId(),
    trigger: this.triggerText(),
    conditionKey: this.conditionKey(),
  }));
  protected readonly missing = computed(() =>
    readyMissing(this.pick(), this.row(), this.kindBlocked()),
  );
  protected readonly doLabel = computed(() =>
    this.kind() === 'spell' && this.row() ? `Preparar ${this.row()?.title}` : 'Preparar',
  );
  protected readonly legend = computed(() => readyLegend(this.kind(), this.slotLevel()));
  protected readonly concentration = computed(() =>
    this.kind() === 'spell' && this.row() && !this.row()?.blocked
      ? concentrationNotice(this.data.concentrating, this.row()?.title ?? '')
      : null,
  );

  /** A request in the air: Esc and the backdrop do not close the sheet under it. */
  protected readonly lockWhileBusy = effect(() => this.sheet.lock(this.busy()));
  private readonly callKey = new ActionKey();

  constructor() {
    this.fill();
    const gone = (id?: string) =>
      this.error.set(readyGoneText(this.rows().find((r) => r.id === id)?.blocked ?? ''));
    this.follow.drop(this.rows, this.key, gone);
    // The same for the slot level: one that can be spent no more goes, and no other is chosen for it.
    effect(() => {
      const level = this.slotLevel();
      const row = this.row();
      if (level > 0 && this.follow.follows() && !row?.slots.some((slot) => slot.level === level)) {
        this.slotLevel.set(0);
        // A card that went has been said already.
        if (row) {
          gone();
        }
      }
    });
  }

  /** The first card that can be held is chosen, as the board shows it, and its lowest slot. */
  private fill(): void {
    const first = this.rows().find((r) => !r.blocked);
    this.key.set(first?.id ?? null);
    this.slotLevel.set(first?.slots[0]?.level ?? 0);
  }

  protected pickKind(kind: ReadyKind): void {
    this.kind.set(kind);
    this.error.set('');
    this.fill();
  }

  protected pickRow(id: string): void {
    this.key.set(id);
    this.slotLevel.set(this.rows().find((r) => r.id === id)?.slots[0]?.level ?? 0);
    this.error.set('');
  }

  protected pickSlot(level: number): void {
    this.slotLevel.set(level);
  }

  protected pickTarget(event: Event): void {
    this.targetId.set((event.target as HTMLSelectElement).value);
  }

  protected typed(event: Event): void {
    this.triggerText.set((event.target as HTMLTextAreaElement).value);
    this.error.set('');
  }

  protected async ready(): Promise<void> {
    this.touched.set(true);
    if (this.busy() || this.reading() || this.missing()) {
      return;
    }
    const args = {
      campaignId: this.data.campaignId,
      encounterId: this.data.encounterId,
      combatantId: this.data.combatantId,
      ...readyArgs(this.pick()),
    };
    this.busy.set(true);
    this.error.set('');
    try {
      const enc = await this.api.ready.readyAction(args, this.callKey.keyFor(args));
      this.follow.lost.set(false);
      this.callKey.renew();
      this.data.state.apply(enc);
      this.sheet.close(true);
    } catch (err) {
      this.follow.failed(err);
      this.error.set(this.refusal(err));
      this.busy.set(false);
    }
  }

  /** A refusal the server worded is read as it is; a call that did not get through says nothing was spent and to try again. */
  private refusal(err: unknown): string {
    if (encounterBlocked(err)) {
      return combatErrorMessage(err);
    }
    const code = ConnectError.from(err, Code.Unavailable).code;
    return code === Code.Unavailable || code === Code.Unknown || code === Code.Internal
      ? READY_FAILED_TEXT
      : combatErrorMessage(err, 'preparar a ação');
  }

  protected close(): void {
    if (this.busy()) {
      return;
    }
    this.sheet.close();
  }
}
