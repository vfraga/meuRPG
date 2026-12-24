import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  ElementRef,
  inject,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatSelectModule } from '@angular/material/select';
import { MatIconModule } from '@angular/material/icon';

import {
  type Combatant,
  type Encounter,
  type GetTurnOptionsResponse,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { type Attack } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { NpcFigure } from './npc-figure';
import { AttackFigure } from '../attack-figure/attack-figure';
import { RechargeNotice } from './recharge-notice';
import { SunlightNotice } from './sunlight-notice';
import { StatBlockLoad } from './stat-block-load';
import { CreaturesClient } from '../../../../core/creatures/creatures-client';
import { CombatUndone } from '../../../../core/combat/combat-undone';
import { CombatClient } from '../../../../core/combat/combat-client';
import { newKey } from '../../../../core/connect/idempotency';
import { combatErrorMessage } from '../../../../core/combat/combat-errors';
import { ofThe } from '../../../../core/combat/move-plan';
import { standUpRow } from '../../../../core/combat/stand-up';
import { cannotAct, conditionTags } from '../../../../core/combat/conditions';
import { CombatantTags } from '../combatant-tags/combatant-tags';
import { RageStatus } from '../rage-end/rage-status';
import type { CombatState } from '../../../../core/combat/combat-state';
import { AIM_CHANGED, RULE_CANCELLED, sendNpcAttack } from './npc-attack';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import {
  combatantInitial,
  isDown,
  isPlayer,
  roundLabel,
} from '../../../../core/combat/combat-view';
import { joinDots } from '../../../../core/format/text';
import type { RechargeRoll } from '../../../../core/combat/combat-derived';
import { ownDamages } from '../../../../core/combat/attack-flow';
import { isCreature } from '../../../../core/combat/creature-names';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import { Portrait } from '../../../../shared/portrait/portrait';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { MasterSpend } from '../theatre/master-spend';
import { RollModePicker } from '../roll-mode/roll-mode-picker';
import { TabList } from '../../../../shared/tab-list/tab-list';
import { NpcCardMemory } from './npc-card-memory';
import { NpcSpells } from './npc-spells';
import { NpcStandard } from './npc-standard';
import { NpcStatus } from './npc-status';
import { NpcNumbers } from './npc-numbers';
import { NpcResult } from './npc-result';
import { NpcTabs } from './npc-tabs';
import { AttackAim } from './attack-aim';
import { AimWords } from './aim-words';
import { AttackChoice } from './attack-choice';
import { RuleLine } from './rule-line';
import { CreatureActions, type CreatureAreaRequest } from './creature-actions';
import { NpcRollMode } from './npc-mode';
import {
  D20_FIELDS,
  type LastRoll,
  attackShow,
  breaksRule,
  notesOf,
  pairHintOf,
  resultOf,
  rollLabelOf,
  ruleLineOf,
  onlyHealing,
  rollWhyOf,
  rollableAttacks,
} from './npc-card-view';
import { MultiattackTurn } from './multiattack';
import { DUPLICATE_REFUSAL } from '../../../../core/combat/duplicates';
import { DuplicateDie } from '../duplicates/duplicate-die';
import { DuplicatesState, targetsNow } from '../duplicates/duplicates-state';
import { NpcCardMenu } from './npc-card-menu';
import { PendingDamages } from './pending-damages';
import { SqueezedMark } from '../squeezed-mark/squeezed-mark';

/**
 * The master's card of the one on turn (E6-11, E6-12): "Ações do Capitão
 * Goblin" with its PV, CA and speed, the economy it spent, the attack (radio
 * rows), the target with the distance and "Rolar ataque" (the app rolls it,
 * or the master types a value). The result shows the armor class the roll
 * was compared with ("Acertou contra CA 18 do Toren"), then the damage to
 * roll and apply (`PendingDamages`). The one filled button of the screen
 * stays "Próximo turno". When a player is on turn the card has no attack
 * form, only the damage their hits left for the master to apply. An NPC's
 * portrait (MR-031) stands at the left of the title, or its initials when it
 * has none; the order list and the map keep their tokens.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-npc-card',
  imports: [
    SqueezedMark,
    AimWords,
    AttackChoice,
    AttackFigure,
    CombatantTags,
    CombatantToken,
    CreatureActions,
    MasterSpend,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatSelectModule,
    DuplicateDie,
    NpcCardMenu,
    NpcNumbers,
    NpcResult,
    NpcSpells,
    NpcStandard,
    NpcStatus,
    PendingDamages,
    Portrait,
    RageStatus,
    RechargeNotice,
    SunlightNotice,
    MultiRoll,
    RollModePicker,
    RollPicker,
    RuleLine,
    TabList,
  ],
  templateUrl: './npc-card.html',
  styleUrl: './npc-card.scss',
})
export class NpcCard {
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly spells = viewChild(NpcSpells);
  private readonly api = inject(CombatClient);
  private readonly animator = inject(RollAnimator);
  private readonly warning = inject(MasterWarning);
  private readonly undone = inject(CombatUndone);
  private readonly creatures = inject(CreaturesClient);

  readonly campaignId = input.required<string>();
  readonly encounter = input.required<Encounter>();
  /** The one on turn (a player's character too: only its pending damage). */
  readonly subject = input.required<Combatant>();
  readonly options = input<GetTurnOptionsResponse | null>(null);
  readonly state = input.required<CombatState>();
  /** The card has its own accent frame (the theatre's, in the middle of the page); inside the rail it is bare. */
  readonly framed = input(true);
  /** The newest attack of this one was stopped by the target's Escudo (from the log). */
  readonly reactionStopped = input(false);
  /** The d6 the server rolled for this creature at the start of its turn (a Recharge action it had spent), from the log. */
  readonly rechargeRolls = input<readonly RechargeRoll[]>([]);
  /** The page's own call (the turn passing) is in flight. */
  readonly turnBusy = input(false);
  /** The combat is played without a map (RN-25): movement is a number. The opportunity offer is in "Mais ações" with a map too. */
  readonly theatre = input(false);
  /** Why "Oferecer ataque de oportunidade" cannot be used now ("Ninguém pode reagir agora."), or `''`. */
  readonly offerWhy = input('');
  /** The offer panel is open under the stats: the numbers and chips of what was used leave (screen readers keep them), so its buttons stay in view. */
  readonly offerOpen = input(false);
  /** "Oferecer ataque de oportunidade": the page opens the form. */
  readonly offer = output<void>();
  /** A row of the NPC's spells was tapped: the cast reference (`castRefOf`). */
  readonly castSpell = output<string>();
  /** "Ajudar" or "Esconder-se" of "Ações padrão": the page opens the sheet for the NPC. */
  readonly standardSheet = output<string>();
  /** "Usar" on a creature's action with a shape, on a map: the page opens the picker of the area and answers with what the action did. */
  readonly creatureArea = output<CreatureAreaRequest>();
  /** A damage was applied or discarded (`PendingDamages`): the page keeps the card for its note. */
  readonly settledNote = output<void>();
  /** "Encerrar fúria": the id of the raging combatant. */
  readonly endRage = output<string>();

  protected readonly attackKey = signal('');
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  /** The master is typing the d20: the roll takes the whole row. */
  protected readonly typing = signal(false);
  private readonly picker = viewChild(RollPicker);
  private readonly multi = viewChild(MultiRoll);
  /** The d20 just rolled: shown with the armor class, until the turn changes. */
  protected readonly last = signal<LastRoll | null>(null);
  private key = newKey();
  /** The creature's stat block, read once per kind (the client keeps it): its Multiattack routines. `null` until read, and when it cannot be. */
  protected readonly statBlock = new StatBlockLoad();
  protected readonly blockState = this.statBlock.state;
  protected readonly block = this.statBlock.block;
  protected readonly creatureDamageIds = signal<readonly string[]>([]);
  /** The reaction spell's name, remembered from the prompt that waited (it is gone once answered). */
  protected readonly shieldName = signal('Escudo Arcano');

  protected readonly conditions = computed(() => conditionTags(this.subject()));
  protected readonly round = computed(() => roundLabel(this.encounter().round));
  protected readonly initial = computed(() => combatantInitial(this.subject().label));
  protected readonly isCreatureSubject = computed(() => isCreature(this.subject()));
  /** "Goblin · ND 1/4": what it is, under the title; empty for a character or a creature of a player. */
  protected readonly identity = computed(() => {
    const c = this.subject();
    const nd = c.challengeRating ? `ND\u00a0${c.challengeRating}` : '';
    return joinDots([c.monsterNamePt, nd].filter(Boolean));
  });
  protected readonly isNpc = computed(
    () => !isPlayer(this.subject()) && !isCreature(this.subject()),
  );
  /** "do Goblin", "da Brisa". */
  protected readonly ofLabel = computed(() => ofThe([this.subject().label]));
  protected readonly down = computed(() => isDown(this.subject()));
  /** The card with the stats, the economy and the movement: an NPC's, and in a combat without a map also a player's (the master spends their movement when they are away). */
  protected readonly full = computed(
    () => this.isNpc() || (this.theatre() && !this.isCreatureSubject()),
  );
  protected readonly attacks = computed<Attack[]>(() => rollableAttacks(this.options()));
  protected readonly attack = computed(
    () => this.attacks().find((a) => a.key === this.attackKey()) ?? null,
  );
  protected readonly figure = new NpcFigure({
    subjectId: () => this.subject().id,
    attacks: () => this.attacks(),
    attack: () => this.attack(),
    target: () => this.aim.target(),
    tapped: () => (this.key = newKey()),
  });
  protected readonly targets = computed(
    () =>
      this.options()?.attackTargets.find((t) => t.attackKey === this.attackKey())?.targets ?? [],
  );
  /** The subject's own damages: the options list the whole fight's. `waiting` leaves out the applied one, which holds nothing. */
  protected readonly own = computed(() => ownDamages(this.options(), this.subject().id));
  protected readonly pendings = computed(() => this.own().waiting);
  /** What heads the card of one who is not an NPC: "Cura" when all that waits is healing. */
  protected readonly owedWord = computed(() => (onlyHealing(this.pendings()) ? 'Cura' : 'Dano'));
  /** A hit whose damage is still to roll or to apply holds the attacker's next attack: the server refuses it too. */
  protected readonly rollWhy = computed(() => rollWhyOf(this.options(), this.pendings()));
  // Every condition `rollAttack` checks, in one place, so a "Confirmar" that looks enabled is never dropped: the attack, the
  // target and the reason can change under the card when the turn's options are read again, e.g. after the turn passes.
  protected readonly canRoll = computed(
    () =>
      !!this.attack() && !!this.targetId() && !this.busy() && !this.rollWhy() && this.mode.ready(),
  );
  /** The damage of the attack just rolled shows inside its result box. */
  protected readonly inBox = computed(() => this.pendings().filter((p) => this.isLast(p.id)));
  protected readonly others = computed(() =>
    this.pendings().filter((p) => !this.isLast(p.id) && !this.creatureDamageIds().includes(p.id)),
  );
  private isLast(id: string): boolean {
    return this.last()?.pending?.id === id;
  }
  protected readonly turn = new MultiattackTurn({
    id: () => this.subject().id,
    block: () => this.block(),
    attacks: () => this.attacks(),
    economy: () => this.options()?.options?.economy,
    actionUsed: () => this.subject().actionUsed,
  });
  protected readonly result = computed(() =>
    resultOf(
      this.last(),
      this.encounter(),
      this.reactionStopped(),
      this.shieldName(),
      this.attacks(),
    ),
  );
  protected readonly tabs = new NpcTabs(inject(NpcCardMemory), {
    encounterId: () => this.encounter().id,
    subject: () => this.subject(),
    npc: () => this.isNpc(),
    options: () => this.options(),
  });
  private readonly aim = new AttackAim({
    targets: () => this.targets(),
    encounter: () => this.encounter(),
    subject: () => this.subject(),
    moved: () => this.restart(),
  });
  protected readonly targetId = this.aim.id;
  /** What the roll breaks, said before it is sent. */
  protected readonly ruleLine = computed(() =>
    ruleLineOf(this.options(), this.attackKey(), this.aim.target(), this.encounter()),
  );
  /** What the roll buttons point to: the rule's line and the duplicates' notice. */
  protected readonly rollNotes = computed(() => notesOf(this.ruleLine(), this.dups.describedBy()));
  protected readonly breaksRule = breaksRule;
  /** How the d20 rolls: the server's suggestion for the target and the master's choice (the player's dialog has the same). */
  protected readonly mode = new NpcRollMode(() => this.aim.target());
  protected readonly faceCount = this.mode.faceCount;
  /** The target's duplicates (Reflexos): the notice, and the d20 typed before the attack's. */
  protected readonly dups = new DuplicatesState({
    target: () => this.targetId(),
    row: () => this.aim.target() ?? undefined,
    typing: () => this.typing(),
    pair: () => this.faceCount() === 2,
    attack: () => this.attackKey(),
  });
  protected readonly d20Fields = D20_FIELDS;
  protected readonly combine = this.mode.combine;
  protected readonly pairHint = computed(() => pairHintOf(this.combine()));
  protected readonly rollLabel = computed(() => rollLabelOf(this.attack()));

  constructor() {
    // Each new turn starts clean, with the first attack and the first target.
    let turnOf = '';
    effect(() => {
      const id = this.subject().id;
      if (id !== turnOf) {
        turnOf = id;
        untracked(() => {
          this.typing.set(false);
          this.aim.release();
          this.last.set(null);
          this.error.set('');
        });
      }
    });
    // "Desfazer última ação" took back an action: the result card of the last roll may be that action, so it goes.
    let undoneSeen = this.undone.count();
    effect(() => {
      const n = this.undone.count();
      if (n !== undoneSeen) {
        undoneSeen = n;
        untracked(() => {
          this.last.set(null);
          this.turn.restart();
        });
      }
    });
    // The creature's Multiattack: read its stat block once per kind.
    effect(() => {
      const key = this.subject().bestiaryCreatureKey ?? '';
      const campaignId = this.campaignId();
      untracked(() => {
        this.statBlock.reset(!!key);
        this.turn.routineIdx.set(0);
        if (key) {
          this.statBlock.read(this.creatures, campaignId, key, () =>
            untracked(() => this.subject().bestiaryCreatureKey ?? ''),
          );
        }
      });
    });
    // A new turn (no attack counted, the action free) starts the routine again.
    effect(() => {
      if (
        this.turn.made() === 0 &&
        !this.subject().actionUsed &&
        untracked(() => this.turn.ended())
      ) {
        this.turn.restart();
      }
    });
    effect(() => {
      const keys = this.attacks().map((a) => a.key);
      if (!keys.includes(this.attackKey())) {
        this.attackKey.set(keys[0] ?? '');
        this.key = newKey();
      }
    });
    this.aim.follow();
  }

  /** After a cast's sheet closes: focus back to the spell's row, else its level's button, else the "Magias" tab. */
  focusSpell(ref: string): void {
    if (!this.spells()?.focusRow(ref)) {
      this.host.nativeElement
        .querySelector<HTMLElement>(`#${this.tabs.buttonId('spells')}`)
        ?.focus();
    }
  }

  /** Another target or attack: the roll mode and the request key are its own. */
  private restart(): void {
    this.mode.reset();
    this.key = newKey();
  }

  protected pickAttack(key: string): void {
    this.attackKey.set(key);
    this.restart();
  }

  protected pickTarget(id: string): void {
    this.aim.pick(id);
    this.restart();
  }

  protected rollApp(): Promise<void> {
    return this.rollAttack({ inApp: true });
  }

  protected rollTyped(face: number): Promise<void> {
    return this.rollAttack({ face });
  }

  /** The two d20 of an advantage or a disadvantage, in the order they were rolled. */
  protected rollTypedPair(faces: number[]): Promise<void> {
    return this.rollAttack({ faces });
  }

  /** "Levantar-se" of a prone card (half the speed; the master may for anyone on turn). An incapacitated one is not offered it: Riso Histérico keeps it prone. */
  protected readonly standRow = computed(() =>
    cannotAct(this.subject()) ? null : standUpRow(this.subject()),
  );

  protected async standUp(): Promise<void> {
    if (this.busy() || this.turnBusy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    try {
      this.state().apply(
        await this.api.moves.standUp(this.campaignId(), this.encounter().id, this.subject().id),
      );
    } catch (err) {
      this.error.set(combatErrorMessage(err, 'levantar'));
    } finally {
      this.busy.set(false);
    }
  }

  private async rollAttack(
    die: { inApp: true } | { face: number } | { faces: number[] },
  ): Promise<void> {
    const a = this.attack();
    const target = this.targetId();
    if (this.busy()) {
      return; // the roll already on its way answers
    }
    if (this.rollWhy()) {
      return; // its reason is already written under the roll (#roll-why)
    }
    if (!a || !target) {
      // Never silent: the options changed between the tap and now (the button state follows them a frame later).
      this.error.set(AIM_CHANGED);
      return;
    }
    const dup = this.dups.take(!('inApp' in die));
    if (dup === null) {
      this.error.set(DUPLICATE_REFUSAL);
      return;
    }
    this.busy.set(true);
    this.error.set('');
    // The turn may move while the warning is open: the result is the creature's that rolled.
    const attackerId = this.subject().id;
    const answered = this.figure.answered(a);
    try {
      const res = await sendNpcAttack(this.warning, this.api, {
        campaignId: this.campaignId(),
        encounter: this.encounter(),
        attackerId,
        attack: a,
        targets: this.targets(),
        target,
        die,
        mode: this.mode.choice(),
        key: this.key,
        figure: this.figure.sent(a),
        duplicateFace: dup,
      });
      if (res === RULE_CANCELLED) {
        return;
      }
      answered();
      this.key = newKey();
      this.dups.succeeded(target);
      this.state().apply(res.encounter);
      if (this.subject().id === attackerId) {
        this.last.set({ roll: res.roll, pending: res.pending ?? null, subject: attackerId });
      }
      const show = attackShow(a, res.roll);
      if (show) {
        this.animator.play(show);
      }
      this.mode.reset();
      this.picker()?.reset();
      this.multi()?.reset();
    } catch (err) {
      this.error.set(combatErrorMessage(err, 'rolar o ataque'));
      const who = {
        campaignId: this.campaignId(),
        encounterId: this.encounter().id,
        attackerId: this.subject().id,
      };
      await this.dups.refuse(err, target, () =>
        targetsNow(this.api, who, { attackKey: this.attackKey() }),
      );
    } finally {
      this.busy.set(false);
    }
  }
}
