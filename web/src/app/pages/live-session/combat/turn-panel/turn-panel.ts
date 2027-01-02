import { holdsReadied } from '../../../../core/combat/ready-card';
import { ReadiedCard } from '../readied-card/readied-card';
import { NgTemplateOutlet } from '@angular/common';
import {
  Component,
  ElementRef,
  computed,
  effect,
  inject,
  input,
  output,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import {
  type Combatant,
  CombatantState,
  type Encounter,
  type GetTurnOptionsResponse,
  type PendingDamage,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { ContestTurnState } from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import type { EffectNote } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import { contestNotes } from '../../../../core/combat/contest-view';
import { noteParts } from '../../../../core/effects/effects';
import { attackerLeft, owedDamages } from '../../../../core/combat/owed-damage';
import { article } from '../../../../core/combat/combat-log';
import {
  combatantInitial,
  isDead,
  isDown,
  isPlayer,
  ownCombatant,
  playerWord,
  roundLabel,
  stateWord,
  turnBanner,
} from '../../../../core/combat/combat-view';
import { isCreature } from '../../../../core/combat/creature-names';
import { leftCard } from '../../../../core/combat/left-words';
import { conditionTags } from '../../../../core/combat/conditions';
import {
  listNames,
  missingLine,
  passNote,
  playsBefore,
  partLeftOf,
} from '../../../../core/combat/joint-turn';
import type { TurnLeftLine } from '../../../../core/combat/turn-left';
import { keepClear } from '../../../../shared/scroll-clearance/scroll-clearance';
import { mediaQuery } from '../../../../shared/map-view/media-query';
import { FavorState } from '../../../../core/play/favor-state';
import { FavorChip } from '../../../../shared/favor-chip/favor-chip';
import { FormChip } from '../../../../shared/wild-shape/form-chip';
import type { FallNote } from '../../../../core/traps/trap-log';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import { EndPart } from '../joint-turn/end-part';
import { JointOthers } from '../joint-turn/joint-others';
import { JointPill } from '../joint-turn/joint-pill';
import { CombatantTags } from '../combatant-tags/combatant-tags';
import { RageStatus } from '../rage-end/rage-status';
import { EndTurn } from './end-turn';
import { TurnLeftSentence } from './turn-left-line';
import { OwedDamages } from './owed-damages';
import { type OwnHitPoints, OwnNumbers, type OwnSlots } from './own-numbers';
import { OrderStrip } from './order-strip';
import { ConcentrationLine, TurnReaction } from './turn-extras';
import { MasterWait } from '../../../../shared/master-wait/master-wait';
import { isMasterWait } from '../../../../core/combat/reactions';
import { EconomyMark } from '../../../../shared/economy-shapes/economy-shapes';
import { CuttingWordsRow } from '../cutting-words/cutting-words-row';

/**
 * What a player sees at the top of a running combat (E6-05, E6-06): whose
 * turn it is, who is next, and the order as a strip of chips. The banner is
 * a live region, so a turn change is heard once. When the turn is a hidden
 * combatant's it says "Vez do mestre", with no name and no highlighted chip.
 * On the player's own turn ("Sua vez") the banner is the hero, with the
 * character's own numbers under 1024px and "Encerrar turno" from there
 * (`EndTurn`). A character at 0 hit points gets the same hero in the danger
 * frame instead ("Brisa está caída", E6-13; the death saves are the page's `DeathSaves`). Off turn it
 * offers the opportunity attack under "Sua reação" (E6-28). The groups
 * of actions (`ActionGroups`) come right after it, with "Mover" in their
 * first row. Focus goes to the hero when the turn arrives, so the next
 * Tab reaches what the player can do.
 */
@Component({
  selector: 'app-turn-panel',
  imports: [
    CombatantTags,
    CuttingWordsRow,
    EconomyMark,
    CombatantToken,
    ConcentrationLine,
    EndPart,
    EndTurn,
    JointOthers,
    JointPill,
    MasterWait,
    MatButtonModule,
    MatIconModule,
    NgTemplateOutlet,
    OrderStrip,
    OwedDamages,
    OwnNumbers,
    RageStatus,
    ReadiedCard,
    TurnReaction,
    TurnLeftSentence,
    FavorChip,
    FormChip,
  ],
  templateUrl: './turn-panel.html',
  styleUrl: './turn-panel.scss',
})
export class TurnPanel {
  readonly encounter = input.required<Encounter>();
  /** The campaign of the combat, for the bard's Palavras de Interrupção settings. */
  readonly campaignId = input('');
  /** A Cutting Words window of the player's own bard is open (the view works it out once), for the bard's row. */
  readonly cuttingWindow = input(false);
  readonly busy = input(false);
  /** The master put the turn back to who was before this player (`TurnLeft`). */
  readonly turnLeft = input<TurnLeftLine | null>(null);
  /** Extra Attack: how many attacks remain after the first spent the action
   * (`TurnEconomy`), and how many the Attack action makes. */
  readonly attacksLeft = input(0);
  /** The beams or strikes still to make, `''` when there is none (`EndTurn` and `EndPart`). */
  readonly stillToMake = input('');
  readonly attacksPerAction = input(1);
  /** The turn's options are being read again after a change: "Encerrar turno" and "Encerrar a minha parte" wait for them (`EndTurn.settling`, `EndPart.settling`). */
  readonly optionsSettling = input(false);
  /** They could not be read (`EndTurn.unread`). */
  readonly optionsUnread = input(false);
  /** The turn on screen: a confirmation that waits does not outlive it (`EndPart.turn`). */
  readonly turn = input('');
  /** The player's maximum hit points, for "com 0 de 24 pontos de vida". */
  readonly hitPointsMax = input<number | null>(null);
  /** The melee attacks an opportunity attack can use (off turn, reaction free). */
  readonly opportunities = input<readonly { key: string; name: string }[]>([]);
  /** An opportunity attack waits for an answer: the title ("Esperando a reação do mestre") and the line under it (E9-13). */
  readonly waiting = input<{ readonly title: string; readonly detail: string } | null>(null);
  /** The wait is the master's: the neutral card reads it, and a player's own reaction keeps the plain notice. */
  protected readonly masterWait = (w: { title: string }): boolean => isMasterWait(w.title);
  /** What the last move said when it stopped short ("Você parou antes: algo bloqueou o caminho."). */
  readonly moveNote = input('');
  /** What a trap did to this player's character this round (E9-08 E), or `null`. */
  readonly trapNote = input<FallNote | null>(null);
  /** The name of the spell the player is concentrating on, or `''`. */
  readonly concentration = input('');
  /** The combat is played without a map (RN-25): the movement tile has no squares to count. */
  readonly theatre = input(false);
  /** What the effects on the combatant take away this turn ("Você está Paralisada. Não age nem se move neste turno."), already worded for the caller (RN-20). */
  readonly effectNotes = input<readonly EffectNote[]>([]);
  protected readonly noteParts = noteParts;
  /** The page draws the order strip itself, under the actions, on the player's own turn on a phone. */
  readonly orderBelow = input(false);
  /** The contest facts of the turn (`GetTurnOptions.contest_state`): hidden, surprised (W7-X). */
  readonly contest = input<ContestTurnState | undefined>(undefined);
  /** The player's armor class and slots: the line of numbers under the title (C4-03). */
  readonly armorClass = input<number | null>(null);
  readonly slots = input<OwnSlots>({ usage: [], pact: null });
  /** The player's hit points from its vitals, for the card's "PV 23 de 23" when the combatant has none of its own. */
  readonly hitPoints = input<OwnHitPoints | null>(null);

  /** The turn's options and each creature's of the player's: the damages that wait for them, on their turn and off it. */
  readonly options = input<GetTurnOptionsResponse | null>(null);
  readonly creatureOptions = input<ReadonlyMap<string, GetTurnOptionsResponse>>(new Map());
  /** "Rolar o dano" of one of those damages. */
  readonly rollOwed = output<PendingDamage>();
  protected readonly owed = computed(() =>
    owedDamages(this.encounter(), this.options(), this.creatureOptions()),
  );
  /** Up on their own turn the actions say the character's damage; on the character's tab a creature's is said only here. */
  protected readonly onTurnOwed = computed(() =>
    this.owed().filter((n) => n.creature || attackerLeft(this.encounter(), n.damage)),
  );

  readonly endTurn = output<void>();
  /** "Ataque de oportunidade": the key of the melee attack. */
  readonly opportunity = output<string>();
  readonly endConcentration = output<void>();
  /** "Encerrar fúria": the id of the raging character. */
  readonly endRage = output<string>();
  /** The time the form has left, as the server writes it ("52 min restantes"); empty when the reader may not have it. */
  readonly formTime = input('');

  private readonly hero = viewChild<ElementRef<HTMLElement>>('hero');
  private readonly bar = viewChild<ElementRef<HTMLElement>>('bar');

  /** From 1024px the player's own turn is a compact banner (E6-14); from
   * 1280px the order is a column on the left, so the strip goes. */
  protected readonly desktop = mediaQuery('(min-width: 1024px)');
  protected readonly wide = mediaQuery('(min-width: 1280px)');
  protected readonly compact = computed(() => this.desktop() && this.banner().mine && !this.down());
  protected readonly banner = computed(() => turnBanner(this.encounter()));
  /** "Escondida" and "Surpresa": the state tags of the turn with the sentence under each (W7-X). */
  protected readonly states = computed(() => contestNotes(this.contest(), this.own()?.label ?? ''));
  protected readonly surprised = computed(() => this.contest()?.surprised === true);
  protected readonly endLabel = computed(() =>
    this.surprised() ? 'Passar o turno' : 'Encerrar turno',
  );
  /** The members of a joint turn that is all creatures (the wolves): the header draws each one's token. */
  protected readonly groupTokens = computed<readonly Combatant[]>(() => {
    const members = this.banner().joint?.members ?? [];
    return members.length > 1 && members.every(isCreature) ? members : [];
  });
  protected readonly round = computed(() => roundLabel(this.encounter().round));
  protected readonly own = computed(() => ownCombatant(this.encounter()));
  /** The player's character left the fight (#1662): the card says so in place of the turn. */
  protected readonly gone = computed(() => leftCard(this.encounter(), this.own()));
  /** The action the player's character holds for its trigger, read off its turn (#582): the master decides when it happens. */
  protected readonly readied = computed(() => {
    const me = this.own();
    return holdsReadied(me) ? me!.readied! : null;
  });
  private readonly favor = inject(FavorState);
  /** The player's own character has the master's Inspiração (RN-43): the chip in the band. The read gives a player only their own characters (RN-10). */
  protected readonly hasFavor = computed(() => {
    const id = this.own()?.characterId;
    return !!id && this.favor.has(id);
  });
  /** The beast the druid is in, with its own reserve of hit points (only the druid's player and the master get the numbers). */
  protected readonly form = computed(() => {
    const c = this.own();
    return c?.wildShapeBeastKey
      ? {
          name: c.wildShapeBeastNamePt,
          current: c.wildShapeHitPointsCurrent,
          max: c.wildShapeHitPointsMax,
        }
      : null;
  });
  /** The player looks through their familiar's eyes: the character is blind and does not attack (the master resolves it, MR-036). */
  protected readonly blind = computed(() => !!this.own()?.familiarSightCreatureId);
  /** The player's character is at 0 hit points (any turn). */
  protected readonly dead = computed(() => {
    const me = this.own();
    return !!me && isDead(me);
  });
  protected readonly isDown = computed(() => {
    const own = this.own();
    return !!own && isDown(own);
  });
  /** It is their turn and they are down: the hero is the danger one. */
  protected readonly down = computed(() => this.isDown() && this.banner().mine);
  protected readonly downWord = computed(() =>
    article(this.own()?.label ?? '') === 'a' ? 'caída' : 'caído',
  );
  /** The line of a fallen character off turn: what is owed, or that the master decides. */
  protected readonly offTurnDown = computed(() => {
    const own = this.own();
    if (!own) {
      return '';
    }
    if (own.state === CombatantState.STABLE) {
      return `${own.label} está estável.`;
    }
    return own.deathFailures >= 3
      ? `${own.label} está ${this.downWord()}, com três falhas: o mestre decide.`
      : `${own.label} está ${this.downWord()}. Na sua vez, role o teste contra a morte.`;
  });
  protected readonly downTitle = computed(() =>
    this.down() ? `${this.own()?.label} está ${this.downWord()}` : '',
  );
  protected readonly downText = computed(() => {
    const own = this.own();
    const max = this.hitPointsMax();
    const pv = max === null ? '0 pontos de vida' : `0 de ${max} pontos de vida`;
    if (own?.state === CombatantState.STABLE) {
      return `É a sua vez, mas com ${pv} você está estável e não age.`;
    }
    return own?.deathSaveDue
      ? `É a sua vez, mas com ${pv} você não age. Role o teste contra a morte.`
      : `É a sua vez, mas com ${pv} você não age.`;
  });
  protected readonly strip = computed(() => this.encounter().combatants);
  /** The pill of a joint turn: "Turno conjunto com Brisa" for a member, "Turno
   * conjunto" for the other players. A group of NPCs alone has none (RN-20). */
  protected readonly pill = computed(() => {
    const joint = this.banner().joint;
    if (!joint || joint.npcOnly) {
      return '';
    }
    const others = joint.members.filter((m) => !m.mine).map((m) => m.label);
    return joint.members.some((m) => m.mine) && others.length > 0
      ? `Turno conjunto com ${listNames(others)}`
      : 'Turno conjunto';
  });
  protected readonly afterPrefix = computed(() =>
    this.banner().joint ? 'Depois de vocês' : 'Depois de você',
  );
  /** "O turno passa quando você e a Brisa encerrarem." */
  protected readonly footerNote = computed(() => {
    const joint = this.banner().joint;
    return passNote(
      (joint?.acting ?? []).filter((m) => !m.mine).map((m) => m.label),
      !!joint?.waitsForMaster,
    );
  });
  /** What the own part still has, for the question before ending it. */
  protected readonly partLeft = computed(() => {
    const c = this.own();
    return c ? partLeftOf(c, this.surprised()) : '';
  });
  /** "Falta a Brisa. O turno passa quando ela encerrar a parte dela." */
  protected readonly missing = computed(() => {
    const joint = this.banner().joint;
    return joint
      ? missingLine(
          joint.acting.filter((m) => !m.mine).map((m) => m.label),
          joint.waitsForMaster,
        )
      : '';
  });
  /** A player whose group is not on turn, with a joint turn of players going on. */
  protected readonly outsiderJoint = computed(() => {
    const joint = this.banner().joint;
    return !!joint && !joint.npcOnly && !joint.members.some((m) => m.mine);
  });
  /** "do Capitão Goblin": who plays right before the player's own turn. */
  protected readonly before = computed(() =>
    // One without initiative is last in the order only until it rolls: nobody plays before it yet.
    this.own()?.initiative === undefined || this.turnLeft() ? '' : playsBefore(this.encounter()),
  );
  protected readonly nextLine = computed(() => {
    const banner = this.banner();
    // One without initiative is last in the order and has no turn to be next for.
    const waits = this.own()?.initiative === undefined;
    // A turn that went back says its own sentence where this one stands.
    if (banner.mine || banner.masterTurn || !banner.next || waits || this.turnLeft()) {
      return null;
    }
    return banner.nextIsMine
      ? { prefix: 'Você é o próximo: depois dele, ', name: banner.next.label }
      : null;
  });

  constructor() {
    // From 1024px the turn bar sticks under the page's bars: what is focused or scrolled into view stops below it.
    keepClear(() => this.bar()?.nativeElement, 'top');
    // Focus moves to the hero when the turn arrives, once, so the next Tab
    // reaches "Mover".
    let wasMine = false;
    effect(() => {
      const mine = this.banner().mine;
      if (mine && !wasMine) {
        queueMicrotask(() => this.hero()?.nativeElement.focus());
      }
      wasMine = mine;
    });
  }

  protected initial(c: Pick<Combatant, 'label'>): string {
    return combatantInitial(c.label);
  }

  protected conditions(c: Combatant): string[] {
    return conditionTags(c);
  }

  protected npc(c: Combatant): boolean {
    return !isPlayer(c) && !isCreature(c);
  }

  protected creature(c: Combatant): boolean {
    return isCreature(c);
  }

  /** The chip's second line: an NPC's state word, "Jogador" for another
   * player (their name is not sent to the other players). */
  protected word(c: Combatant): string {
    return isPlayer(c) ? playerWord(c) : stateWord(c.state);
  }

  protected current(c: Combatant): boolean {
    return c.id === this.encounter().currentCombatantId;
  }
}
