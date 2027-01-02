import {
  ChangeDetectionStrategy,
  Component,
  computed,
  ElementRef,
  inject,
  input,
  output,
  signal,
  TemplateRef,
  viewChild,
} from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatSelectModule } from '@angular/material/select';
import { MatIconModule } from '@angular/material/icon';

import {
  type Combatant,
  type Encounter,
  type GetTurnOptionsResponse,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { NpcFigure } from './npc-figure';
import { AttackFigure } from '../attack-figure/attack-figure';
import { RechargeNotice } from './recharge-notice';
import { SunlightNotice } from './sunlight-notice';
import { StatBlockLoad } from './stat-block-load';
import { CreaturesClient } from '../../../../core/creatures/creatures-client';
import { CombatUndone } from '../../../../core/combat/combat-undone';
import { CombatClient } from '../../../../core/combat/combat-client';
import { ActionKey } from '../../../../core/connect/idempotency';
import { combatErrorMessage } from '../../../../core/combat/combat-errors';
import { ofThe } from '../../../../core/combat/move-plan';
import { conditionTags } from '../../../../core/combat/conditions';
import { CombatantTags } from '../combatant-tags/combatant-tags';
import { RageStatus } from '../rage-end/rage-status';
import type { CombatState } from '../../../../core/combat/combat-state';
import { AIM_CHANGED, RULE_CANCELLED, sendNpcAttack } from './npc-attack';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import { combatantInitial, isDown, isPlayer } from '../../../../core/combat/combat-view';
import type { LoggedAttack, RechargeRoll } from '../../../../core/combat/combat-derived';
import { ownDamages } from '../../../../core/combat/attack-flow';
import { isCreature } from '../../../../core/combat/creature-names';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import { Portrait } from '../../../../shared/portrait/portrait';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { RollModePicker } from '../roll-mode/roll-mode-picker';
import { TabList } from '../../../../shared/tab-list/tab-list';
import { NpcCardMemory } from './npc-card-memory';
import { NpcSpells } from './npc-spells';
import { NpcStandard } from './npc-standard';
import { NpcStatus } from './npc-status';
import { NpcNumbers } from './npc-numbers';
import { NPC_RESULT } from './npc-result';
import { NpcTabs } from './npc-tabs';
import { AttackAim, keepAttackPicked } from './attack-aim';
import { AimWords } from './aim-words';
import { AttackChoice } from './attack-choice';
import { FollowTab } from './follow-tab';
import { MeleeMark } from './melee-mark';
import { RuleLine } from './rule-line';
import { CreatureActions, type CreatureAreaRequest } from './creature-actions';
import { NpcDistance } from './npc-distance';
import { DistanceRowView } from '../distance-row/distance-row';
import { NpcMove } from './npc-move';
import { NpcMultiattack } from './npc-multiattack';
import {
  D20_FIELDS,
  type LastRoll,
  asideLabelOf,
  identityOf,
  attackShow,
  breaksRule,
  lastRollOf,
  notesOf,
  pairHintOf,
  resultOf,
  targetListOf,
  rollLabelOf,
  ruleLineOf,
  onlyHealing,
  rollWhyOf,
  rollableAttacks,
} from './npc-card-view';
import { onChange } from './on-change';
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
    FollowTab,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatSelectModule,
    DuplicateDie,
    NpcCardMenu,
    NpcMove,
    NpcMultiattack,
    NgTemplateOutlet,
    NpcNumbers,
    NPC_RESULT,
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
    DistanceRowView,
    MeleeMark,
    RollPicker,
    RuleLine,
    TabList,
  ],
  templateUrl: './npc-card.html',
  styleUrls: ['./npc-card.scss', './npc-offer.scss'],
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
  readonly unread = input(false);
  readonly state = input.required<CombatState>();
  /** The card has its own accent frame (the theatre's, in the middle of the page); inside the rail it is bare. */
  readonly framed = input(true);
  /** What the log says of this one's newest attack: a Shield that stopped it, or the class it was compared with. */
  readonly reactionStopped = input<Parameters<typeof resultOf>[2]>(false);
  /** The d6 the server rolled for this creature at the start of its turn (a Recharge action it had spent), from the log. */
  readonly rechargeRolls = input<readonly RechargeRoll[]>([]);
  /** The attacks this one made this round, newest first (from the log: no reaction, no undone one); `null` while the log is not read. */
  readonly attacksLogged = input<readonly LoggedAttack[] | null>(null);
  /** The page's own call (the turn passing) is in flight. */
  readonly turnBusy = input(false);
  /** The turn's options are being read: the card sends nothing by the old ones. */
  readonly reading = input(false);
  /** The combat is played without a map (RN-25): movement is a number. The opportunity offer is in "Mais ações" with a map too. */
  readonly theatre = input(false);
  /** Why "Oferecer ataque de oportunidade" cannot be used now ("Ninguém pode reagir agora."), or `''`. */
  readonly offerWhy = input('');
  /** The offer panel is open under the stats: the numbers and chips of what was used leave (screen readers keep them), so its buttons stay in view. */
  readonly offerOpen = input(false);
  /** A screen of 1280 px or more, where the master's rail has room for `aside`. */
  readonly wide = input(false);
  readonly aside = viewChild<TemplateRef<unknown>>('aside');
  /** Without a map, on a wide screen, an NPC's numbers, chips and "Movimento" are the rail's and not the card's. */
  readonly railed = computed(() => this.wide() && this.theatre() && this.isNpc());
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
  /** "Levantar-se" refused without a map, said by `NpcMove` under its button. */
  protected readonly standError = signal('');
  /** The master is typing the d20: the roll takes the whole row. */
  protected readonly typing = signal(false);
  private readonly picker = viewChild(RollPicker);
  private readonly multi = viewChild(MultiRoll);
  /** The d20 just rolled: shown with the armor class, until the turn changes. */
  protected readonly last = signal<LastRoll | null>(null);
  /** The key of an attack roll: what it sends again is a retry, anything else another request. */
  private readonly keys = new ActionKey();
  /** The creature's stat block, read once per kind (the client keeps it): its Multiattack routines. `null` until read, and when it cannot be. */
  protected readonly statBlock = new StatBlockLoad();
  protected readonly blockState = this.statBlock.state;
  protected readonly block = this.statBlock.block;
  protected readonly creatureDamageIds = signal<readonly string[]>([]);
  /** The reaction spell's name, remembered from the prompt that waited (it is gone once answered). */
  protected readonly shieldName = signal('Escudo Arcano');

  protected readonly conditions = computed(() => conditionTags(this.subject()));
  protected readonly initial = computed(() => combatantInitial(this.subject().label));
  protected readonly isCreatureSubject = computed(() => isCreature(this.subject()));
  protected readonly identity = computed(() => identityOf(this.subject()));
  protected readonly asideLabel = computed(() => asideLabelOf(this.ofLabel()));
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
  protected readonly attacks = computed(() => rollableAttacks(this.options()));
  protected readonly attack = computed(
    () => this.attacks().find((a) => a.key === this.attackKey()) ?? null,
  );
  private readonly list = computed(() => targetListOf(this.options(), this.attackKey()));
  protected readonly targets = computed(() => this.list()?.targets ?? []);
  protected readonly figure = new NpcFigure({
    subjectId: () => this.subject().id,
    attacks: () => this.attacks(),
    attack: () => this.attack(),
    target: () => this.far.target(),
  });
  /** The subject's own damages: the master's options list the whole fight's, and the others' are drawn over the turn. */
  protected readonly own = computed(() => ownDamages(this.options(), this.subject().id));
  protected readonly pendings = computed(() => this.own().waiting);
  /** What heads the card of one who is not an NPC: "Cura" when all that waits is healing. */
  protected readonly owedWord = computed(() => (onlyHealing(this.pendings()) ? 'Cura' : 'Dano'));
  /** A hit whose damage is still to roll or to apply holds the attacker's next attack: the server refuses it too. */
  protected readonly rollWhy = computed(() => rollWhyOf(this.options(), this.pendings(), this));
  // Every condition `rollAttack` checks, so an enabled "Confirmar" is never dropped: a new read can change them under the card.
  protected readonly canRoll = computed(
    () =>
      !!this.attack() &&
      !!this.targetId() &&
      !this.busy() &&
      !this.reading() &&
      !this.rollWhy() &&
      this.mode.ready(),
  );
  /** The damage of the attack just rolled shows inside its result box. */
  protected readonly inBox = computed(() => this.pendings().filter((p) => this.isLast(p.id)));
  protected readonly others = computed(() =>
    this.pendings().filter((p) => !this.isLast(p.id) && !this.creatureDamageIds().includes(p.id)),
  );
  private readonly isLast = (id: string): boolean => this.last()?.pending?.id === id;
  protected readonly turn = new MultiattackTurn({
    id: () => this.subject().id,
    block: () => this.block(),
    attacks: () => this.attacks(),
    economy: () => this.options()?.options?.economy,
    actionUsed: () => this.subject().actionUsed,
    logged: () => this.attacksLogged(),
    round: () => this.encounter().round,
    shown: this.attackKey,
    moved: () => this.far.reset(),
    dice: () => ({ typing: this.typing(), picker: this.picker(), multi: this.multi() }),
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
    made: () => this.turn.made(),
    moved: () => this.far.reset(),
  });
  protected readonly targetId = this.aim.id;
  /** What the roll breaks, said before it is sent. */
  protected readonly ruleLine = computed(() =>
    ruleLineOf(this.options(), this.attackKey(), this.aim.target(), this.encounter()),
  );
  /** What the roll buttons point to: the rule's line, the duplicates' notice and the distance's line. */
  protected readonly rollNotes = computed(() =>
    notesOf(this.ruleLine(), this.dups.describedBy(), this.far.lineId()),
  );
  protected readonly breaksRule = breaksRule;
  /** Without a map: the chips and the line under "Alvo", and the roll as that distance has it. */
  protected readonly far: NpcDistance = new NpcDistance({
    attack: () => this.figure.chosen(),
    distances: () => this.list()?.distances ?? [],
    target: () => this.aim.target(),
    fight: () => (this.theatre() ? this.encounter().combatants : null),
    attacker: () => this.subject(),
  });
  protected readonly mode = this.far.mode;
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
  protected readonly sayReading = () => 'Lendo as opções…';
  protected readonly pairHint = computed(() => pairHintOf(this.mode.combine()));
  protected readonly rollLabel = computed(() => rollLabelOf(this.attack()));

  constructor() {
    // Each new turn starts clean, with the first attack and the first target.
    const turnOf = () => this.subject().id;
    onChange(turnOf, () => {
      this.far.reset();
      this.typing.set(false);
      this.aim.release();
      this.last.set(null);
      this.error.set('');
      this.standError.set('');
    });
    // "Desfazer última ação" took back an action: the result card of the last roll may be that action, so it goes.
    onChange(this.undone.count, () => {
      this.last.set(null);
      this.turn.restart();
    });
    // The creature's Multiattack: read its stat block once per kind.
    const kind = () => this.subject().bestiaryCreatureKey ?? '';
    this.statBlock.follow(this.creatures, this.campaignId, kind, () => this.turn.routineIdx.set(0));
    this.turn.follow();
    keepAttackPicked(this.attacks, this.attackKey, () => this.far.reset());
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

  protected pickAttack(key: string): void {
    this.turn.pick(key);
    this.attackKey.set(key);
    this.far.reset();
  }

  protected pickTarget(id: string): void {
    this.aim.pick(id);
    this.far.reset();
  }

  protected readonly rollApp = () => this.rollAttack({ inApp: true });
  protected readonly rollTyped = (face: number) => this.rollAttack({ face });
  /** The two d20 of an advantage or a disadvantage, in the order they were rolled. */
  protected readonly rollTypedPair = (faces: number[]) => this.rollAttack({ faces });

  private async rollAttack(
    die: { inApp: true } | { face: number } | { faces: number[] },
  ): Promise<void> {
    const a = this.attack();
    const target = this.targetId();
    if (this.busy() || this.reading()) {
      return; // the roll on its way answers, or the button says that the options are read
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
    const seen = this.turn.seen();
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
        distance: this.far.row(),
        keys: this.keys,
        figure: this.figure.sent(a),
        duplicateFace: dup,
      });
      if (res === RULE_CANCELLED) {
        return;
      }
      answered();
      this.keys.renew();
      this.dups.succeeded(target);
      this.state().apply(res.encounter);
      this.turn.rolled(attackerId, a.key, seen, res.roll);
      this.aim.rolled(attackerId, target);
      if (this.subject().id === attackerId) {
        this.last.set(lastRollOf(res, attackerId, target));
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
