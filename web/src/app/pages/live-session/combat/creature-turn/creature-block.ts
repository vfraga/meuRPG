import {
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import {
  type Combatant,
  CreatureAttack,
  type GetTurnOptionsResponse,
  type PendingDamage,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  type ActionOption,
  type AttackOption,
  type DisabledReason,
  DisabledReasonCode,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { combatantArmorClass } from '../../../../core/combat/combat-effects';
import { attackDetail, attackName, reasonText } from '../../../../core/combat/combat-options';
import { article } from '../../../../core/combat/combat-log';
import { stateWord } from '../../../../core/combat/combat-view';
import {
  type CommandView,
  OWED_SENTENCE,
  TEXT_ACTION_SENTENCE,
  actedReason,
  moveLabel,
  passable,
  textActions,
} from '../../../../core/combat/commanded';
import type { Warlock } from '../../../../core/combat/mine';
import { CreaturesClient } from '../../../../core/creatures/creatures-client';
import { standUpRow } from '../../../../core/combat/stand-up';
import { tight } from '../../../../core/format/text';
import type { FallNote } from '../../../../core/traps/trap-log';
import { metersFixed } from '../../../../core/units';
import { CreatureArt } from '../../../../shared/creatures/creature-art';
import { EconomyMark } from '../../../../shared/economy-shapes/economy-shapes';
import { TableMark } from '../../../../shared/table-mark/table-mark';
import { ActionRow } from '../action-groups/action-row';
import { PartState } from '../joint-turn/part-state';

/**
 * One creature of the player on the page of its turn (MR-037, E9-12 states 3 and 6): the picture, the name, its
 * hit points (the owner's and the master's; RN-20) and armor class (the combat's where it sends one, else the
 * book's; either way with the bonus and the floor the combat sends the controller), the state of its part in a
 * joint turn, its action and its movement, then what it can do:
 *   - a creature that attacks: its attacks with "Atacar" and "Mover o Lobo atroz 1";
 *   - a familiar, which does not attack: "O familiar não ataca. Ele usa as outras ações:" and the standard actions;
 *   - the familiar of the Pacto da Corrente, which attacks with its reaction, for an attack its warlock gives up on
 *     the warlock's turn: a "Reação" row with "Atacar".
 * Each creature has its own action and its own movement: attacking with one never spends another's. Off its turn
 * every button but the familiar's "Reação" row is off with the reason in a line. The numbers and the lists are what the server sent (`GetTurnOptions`
 * on the creature); nothing is worked out here.
 * A creature that acts with its owner's bonus action (#874, `command`, from `commanded.ts`) has that tile in place of
 * "Ação", the text actions the app does not roll, none of the standard actions, and where it stays.
 */
@Component({
  selector: 'app-creature-block',
  imports: [
    ActionRow,
    CreatureArt,
    EconomyMark,
    MatButtonModule,
    MatIconModule,
    PartState,
    TableMark,
  ],
  templateUrl: './creature-block.html',
  styleUrl: './creature-block.scss',
})
export class CreatureBlock {
  private readonly client = inject(CreaturesClient);

  readonly campaignId = input.required<string>();
  readonly creature = input.required<Combatant>();
  /** Its options (`GetTurnOptions`); `null` until they are read. */
  readonly options = input<GetTurnOptionsResponse | null>(null);
  /** It may act now (its part of the turn is running). */
  readonly acting = input(false);
  /** Part of a joint turn of two or more: the state pill says whether its part ended. */
  readonly joint = input(false);
  readonly busy = input(false);
  /** Why nothing can be done now ("Esperando a reação do mestre"); empty when free. */
  readonly locked = input('');
  /** A hit of this creature whose damage is not rolled yet (the sheet was closed): it blocks ending the turn. */
  readonly pending = input<PendingDamage | null>(null);
  /** What a trap did to this creature this round (9.14's note, for the creature whose part is showing). */
  readonly trapNote = input<FallNote | null>(null);

  /** The character that owns it (the chain's familiar reads its turn and name). */
  readonly warlock = input<Warlock | null>(null);

  /** In the air with nothing left and both speeds: "Mover" stays, to land. */
  readonly mayLand = input(false);

  /** Set for a creature that acts with its owner's bonus action (#874). */
  readonly command = input<CommandView | null>(null);
  /** It already attacked this turn (the log or a hit still open says so). */
  readonly attacked = input(false);
  /** "O mestre desfez o ataque do Canhão: ..."; empty when nothing was undone. */
  readonly undone = input('');

  /** "Usar" of a text action of a commanded creature, by key. */
  readonly useText = output<string>();

  /** "Atacar": the attack's key. */
  readonly attack = output<string>();
  /** A reaction attack of the familiar of the Pacto da Corrente. */
  readonly reactionAttack = output<string>();
  /** A standard action, by key ("standard:dash"). */
  readonly action = output<string>();
  readonly move = output<void>();
  /** "Levantar-se" of a prone creature (half its speed). */
  readonly standUp = output<void>();
  /** "Rolar o dano" of the pending hit. */
  readonly rollDamage = output<void>();

  /** The armor class of its book, for a creature whose own the combat does not send (RN-20). */
  private readonly bookAc = signal<number | null>(null);
  private readonly ac = computed(() => {
    const c = this.creature();
    return combatantArmorClass({
      armorClass: c.armorClass ?? this.bookAc() ?? undefined,
      armorClassBonus: c.armorClassBonus,
      armorClassMin: c.armorClassMin,
    });
  });

  protected readonly c = computed(() => this.creature());
  protected readonly mode = computed(() => this.creature().creatureAttack);
  protected readonly hp = computed(() => {
    const c = this.creature();
    const own =
      c.hitPointsCurrent !== undefined && c.hitPointsMax !== undefined
        ? `PV ${c.hitPointsCurrent} de ${c.hitPointsMax}`
        : stateWord(c.state);
    const ac = this.ac();
    return tight(c.hitPointsCurrent !== undefined && ac !== undefined ? `${own} · CA ${ac}` : own);
  });
  protected readonly ended = computed(() => this.creature().turnPartEnded);
  /** The reason every button is off: not its turn, its part ended, or the turn waits for an answer. */
  protected readonly why = computed(() => {
    const command = this.command();
    if (command) {
      return command.line?.text ?? '';
    }
    if (this.locked()) {
      return this.locked();
    }
    if (this.acting()) {
      return '';
    }
    if (this.ended()) {
      return 'Esta parte do turno já foi encerrada.';
    }
    const warlock = this.onWarlocksTurn();
    return warlock
      ? `Na vez de ${warlock.name}, o familiar só ataca, com a reação.`
      : `Ainda não é a vez ${article(this.creature().label) === 'a' ? 'dela' : 'dele'}.`;
  });
  /** The warlock whose running turn is when the chain's familiar attacks, else `null`. */
  private readonly onWarlocksTurn = computed(() => {
    const warlock = this.warlock();
    const attacks = this.mode() === CreatureAttack.REACTION && !this.creature().defeated;
    return attacks && warlock?.acting ? warlock : null;
  });
  /** The line over the block is news of what may be done, not a block: it has the info icon. */
  protected readonly whyIcon = computed(
    () =>
      this.command()?.line?.icon ??
      (!this.locked() && !this.ended() && this.onWarlocksTurn() ? 'info' : 'block'),
  );
  /** The chain's familiar's own line under its attack: whose attack it spends. */
  protected readonly spends = computed(() =>
    this.warlock() ? 'Gasta um ataque seu e a reação do familiar.' : '',
  );
  protected readonly off = computed(() => this.command()?.off ?? !!this.why());
  /** A row is off with the block, or when the server says so; the master's page keeps on the ones he is only warned of. */
  protected rowOff(a: { enabled: boolean; reason?: DisabledReason }): boolean {
    const warnedOnly = !!this.command()?.passes && passable(a.reason?.code);
    return this.off() || (!a.enabled && !warnedOnly);
  }
  /** Why an attack or text row is off: the block's reason, else the server's; a commanded creature that acted is named. */
  protected rowReason(reason: DisabledReason | undefined): string {
    if (this.off()) {
      return this.why();
    }
    const acted =
      reason?.code === DisabledReasonCode.ACTION_USED ||
      reason?.code === DisabledReasonCode.COMMAND_DONE;
    return this.command() && acted
      ? actedReason(this.creature(), this.attacked())
      : reasonText(reason);
  }
  /** The id of the line that says what walking or attacking costs, `''` when there is none: the buttons point to it. */
  protected readonly costId = computed(() =>
    this.command()?.line?.icon === 'info' ? `cost-${this.creature().id}` : '',
  );
  /** A creature of the table's own content: "Da mesa" beside its name. */
  protected readonly fromTable = computed(() => this.creature().monsterKey.endsWith('@mesa'));
  protected readonly actionWord = computed(() =>
    this.creature().actionUsed ? 'Usada' : 'Disponível',
  );
  protected readonly flies = computed(() => this.creature().speedFlyFt > 0);
  protected readonly moveLeft = computed(() =>
    tight(metersFixed(this.creature().movementLeftDft / 10)),
  );
  protected readonly moveTotal = computed(() =>
    tight(metersFixed(Math.max(1, this.creature().speedDft) / 10)),
  );
  protected readonly spent = computed(
    () => this.creature().movementLeftDft <= 0 && !this.mayLand(),
  );
  protected readonly standRow = computed(() => standUpRow(this.creature()));
  protected readonly moveLabel = computed(() =>
    this.command() ? moveLabel(this.creature()) : `Mover o ${this.creature().label}`,
  );

  /** What it attacks with as an action; a familiar of the chain attacks with its reaction instead. */
  protected readonly attacks = computed<readonly AttackOption[]>(() =>
    this.command() || this.mode() === CreatureAttack.FULL
      ? (this.options()?.options?.attacks ?? [])
      : [],
  );
  protected readonly reactionAttacks = computed<readonly AttackOption[]>(() =>
    !this.command() && this.mode() === CreatureAttack.REACTION
      ? (this.options()?.options?.attacks ?? [])
      : [],
  );
  protected readonly cannotAttack = computed(
    () => !this.command() && this.mode() === CreatureAttack.NONE,
  );
  protected readonly texts = computed(() =>
    this.command() ? textActions(this.options()?.options) : [],
  );
  protected readonly textSentence = TEXT_ACTION_SENTENCE;
  protected readonly owedSentence = computed(() =>
    this.command() ? OWED_SENTENCE : 'Role para poder encerrar a vez.',
  );
  /** The actions everyone has, without Atacar and Conjurar (a creature has the first only as its attacks). */
  protected readonly standard = computed<readonly ActionOption[]>(() =>
    (this.options()?.options?.standardActions ?? []).filter(
      (a) => !/^standard:(attack|cast-a-spell)$/.test(a.action?.key ?? ''),
    ),
  );

  /** "do Lobo atroz 1", "da Cobra 2". */
  protected readonly ofCreature = computed(
    () => `${article(this.creature().label) === 'a' ? 'da' : 'do'} ${this.creature().label}`,
  );
  protected readonly attackName = attackName;
  protected readonly reasonText = reasonText;
  protected readonly reactionWhy = computed(() =>
    this.creature().reactionUsed ? 'Reação já usada' : '',
  );

  constructor() {
    // The book's armor class, read once per kind (the client keeps it).
    effect(() => {
      const key = this.creature().monsterKey;
      untracked(() => {
        if (!key) {
          return;
        }
        void this.client.statBlock(this.campaignId(), key).then(
          (block) => this.bookAc.set(block.armorClass),
          () => this.bookAc.set(null),
        );
      });
    });
  }

  /** The server's reason, with the warlock's name where it is about the warlock. */
  protected familiarReason(reason: DisabledReason | undefined): string {
    const name = this.warlock()?.name;
    if (name && reason?.code === DisabledReasonCode.FAMILIAR_NOT_OWNER_TURN) {
      return `Só na vez de ${name}`;
    }
    if (name && reason?.code === DisabledReasonCode.FAMILIAR_NO_ATTACK_LEFT) {
      return `${name} não tem mais ataques nesta ação`;
    }
    return reasonText(reason);
  }

  protected detail(o: AttackOption): string {
    return o.attack ? attackDetail(o.attack, true) : '';
  }
}
