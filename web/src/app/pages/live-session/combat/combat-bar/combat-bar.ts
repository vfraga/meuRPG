import { FormChip } from '../../../../shared/wild-shape/form-chip';
import { NgTemplateOutlet } from '@angular/common';
import {
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { type Encounter, EncounterStatus } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  combatantInitial,
  missingInitiative,
  isPlayer,
  roundLabel,
  turnBanner,
} from '../../../../core/combat/combat-view';
import { isCreature } from '../../../../core/combat/creature-names';
import { pendingCountText } from '../../../../core/held-rolls/held-text';
import { unactedPlayerOnTurn } from '../../../../core/combat/combat-derived';
import { NextTurn } from './next-turn';
import { SunSwitch } from './sun-switch';
import { PHONE_QUERY, mediaQuery } from '../../../../shared/map-view/media-query';
import { TheatrePill } from '../theatre/theatre-pill';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import { waitIcon } from '../../../../core/combat/readied-wait';
import { MasterHides } from '../contest-master/master-hides';

/**
 * The master's combat bar (E6-04, E6-11, E6-12, E6-16): which combat, whose
 * turn, and the two buttons that move it. From 1024 px it sticks under the app bar. In SETUP it says "Iniciativa"
 * and what to do, and "Começar o combate" (the page's one filled button, dashed and `aria-disabled` while someone has not
 * rolled) and "Cancelar combate" sit where "Próximo turno" and "Encerrar combate" will be. Running, "Próximo turno" is the page's one filled button
 * (EndTurn), and "Encerrar combate" asks in place: the confirmation takes
 * the bar's buttons, and the focus goes to the safe "Cancelar".
 */
@Component({
  selector: 'app-combat-bar',
  imports: [
    FormChip,
    CombatantToken,
    MatButtonModule,
    MatIconModule,
    NextTurn,
    NgTemplateOutlet,
    SunSwitch,
    TheatrePill,
  ],
  templateUrl: './combat-bar.html',
  styleUrl: './combat-bar.scss',
})
export class CombatBar {
  protected readonly waitIcon = waitIcon;
  readonly encounter = input.required<Encounter>();
  readonly busy = input(false);
  /** The opportunity offer panel is open: it has the filled button, "Próximo turno" is outlined. */
  readonly quiet = input(false);
  /** How many questions about the rolls that wait for their roller are open: a chip beside the combat's title. */
  readonly pending = input(0);
  protected readonly pendingText = computed(() => pendingCountText(this.pending()));
  /** Only "Encerrar combate" and its question: the phone's page end (E6-12). */
  readonly endOnly = input(false);
  /** What the turn still owes ("Falta aplicar 5 de dano"), or `null`. */
  readonly pendingNote = input<string | null>(null);
  /** The same for the damage of one who is not on turn: said in the bar, and "Próximo turno" asks nothing about it. */
  readonly otherNote = input<string | null>(null);
  /** What ending now discards ("Será descartado: ..."), or `''`. */
  readonly endLoss = input('');
  /** An opportunity attack waits for an answer ("Esperando a sua reação: Goblin 2"): the turn does not pass. */
  readonly waitNote = input('');
  /** Why "Próximo turno" waits, written under it ("Responda ao pedido abaixo para seguir."), or `''`. */
  readonly waitWhy = input('');
  /** "Restam 2 ações lendárias: ...": under "Próximo turno". */
  readonly legendary = input('');
  /** The name of the character the master acts for (C8-01): the bar says "Você age por …" and its one filled button ends that turn. */
  readonly actingFor = input('');
  /** What that character still has to make, and whether its options are being read again: "Encerrar o turno de …" asks or waits. */
  readonly stillToMake = input('');
  readonly settling = input(false);
  protected readonly nextLabel = computed(() =>
    this.actingFor() ? `Encerrar o turno de ${this.actingFor()}` : 'Próximo turno',
  );
  /** The player character on turn who has not acted: passing their turn asks first, also while the master acts for them. */
  private readonly hides = inject(MasterHides);
  protected readonly idle = computed(() =>
    unactedPlayerOnTurn(this.encounter(), (id) => this.hides.isSurprised(id)),
  );
  /** The combat is played without a map (RN-25): the pill says it, and the end of the combat leaves no tokens behind. */
  readonly theatre = input(false);
  /** "Próximo turno": ends the turn of whoever is on turn; `true` when the
   * master passes it although a damage waits (it is discarded). */
  readonly next = output<boolean>();
  /** "Encerrar combate", confirmed. */
  readonly end = output<void>();
  /** "Começar o combate" (setup, everyone has rolled): the first turn begins. */
  readonly begin = output<void>();
  /** "Cancelar combate" in setup, confirmed. */
  readonly cancelCombat = output<void>();
  /** The sun switch: `true` asks for the sun, `false` takes it out (the scope stays). */
  readonly sunlight = output<boolean>();

  /** On a phone the sun switch is in the combat header (active) or the bar's head (setup), not among the buttons. */
  protected readonly phone = mediaQuery(PHONE_QUERY);

  protected readonly confirming = signal(false);
  /** The question "Cancelar o combate?" of the setup is open. */
  protected readonly cancelling = signal(false);
  private readonly cancelButton = viewChild('safe', { read: ElementRef<HTMLButtonElement> });

  /** Setup: someone has no initiative yet, so "Começar o combate" waits (it keeps its focus stop and points at the reason). */
  protected readonly ready = computed(
    () => missingInitiative(this.encounter().combatants).length === 0,
  );
  protected readonly setup = computed(() => this.encounter().status === EncounterStatus.SETUP);
  protected readonly turnKey = computed(
    () => `${this.encounter().currentCombatantId}:${this.encounter().round}`,
  );
  protected readonly banner = computed(() => turnBanner(this.encounter()));
  protected readonly round = computed(() => roundLabel(this.encounter().round));
  protected readonly initial = computed(() => combatantInitial(this.banner().who?.label ?? ''));
  protected readonly npc = computed(() => {
    const who = this.banner().who;
    return !who || (!isPlayer(who) && !isCreature(who));
  });
  protected readonly creature = computed(() => {
    const who = this.banner().who;
    return !!who && isCreature(who);
  });
  protected readonly nextLine = computed(() => {
    const after = this.banner().after;
    return after ? `Em seguida: ${after.name}` : '';
  });

  private readonly injector = inject(Injector);

  protected ask(): void {
    this.confirming.set(true);
    // The confirmation opens on the safe button (a stray Enter must not end
    // a combat).
    afterNextRender(() => this.cancelButton()?.nativeElement.focus(), { injector: this.injector });
  }

  protected cancel(): void {
    this.confirming.set(false);
    this.cancelling.set(false);
  }

  protected start(): void {
    if (this.ready() && !this.busy()) {
      this.begin.emit();
    }
  }

  protected askCancel(): void {
    this.cancelling.set(true);
    afterNextRender(() => this.cancelButton()?.nativeElement.focus(), { injector: this.injector });
  }

  protected confirmCancel(): void {
    this.cancelling.set(false);
    this.cancelCombat.emit();
  }

  protected confirmEnd(): void {
    this.confirming.set(false);
    this.end.emit();
  }
}
