import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant, Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatantState } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  awaitsInitiative,
  combatantInitial,
  isDown,
  isPlayer,
  playerWord,
  stateWord,
} from '../../../../core/combat/combat-view';
import { isCreature, ofOwner } from '../../../../core/combat/creature-names';
import {
  type OrderItem,
  jointTurn,
  listNames,
  orderItems,
} from '../../../../core/combat/joint-turn';
import { commandedLine, withCommanded } from '../../../../core/combat/commanded';
import { orderWithoutCommanded } from '../../../../core/combat/order-rows';
import { conditionTags } from '../../../../core/combat/conditions';
import { combatPool } from '../../../../core/combat/form-pool';
import { labelTags } from '../../../../core/effects/effects';
import { coverMarkTags, sideTags } from '../../../../core/combat/cover';
import { CombatantTags, concentrationMark } from '../combatant-tags/combatant-tags';
import { FormTag } from '../combatant-tags/form-tag';
import { OrderGroup } from '../joint-turn/order-group';
import { PartState } from '../joint-turn/part-state';
import { OrderPair } from './order-pair';
import type { OwnHitPoints } from './own-numbers';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';

/**
 * "Ordem" (E6-14): the order of the turns as a column on the left, from
 * 1280px, numbered, with each one's token, name and one word: an NPC's state
 * ("Ileso", "Ferido"), "Jogador" for another player, "Você · 23 de 23 PV" for the person's
 * own, "✕ Derrotado"; a character at 0 hit points reads "Caída". The one on turn has the "Vez" pill on an `accent-soft`
 * row. Below 1280px the same is the strip (`order-strip`).
 */
@Component({
  selector: 'app-order-column',
  imports: [
    CombatantTags,
    FormTag,
    CombatantToken,
    MatIconModule,
    NgTemplateOutlet,
    OrderGroup,
    OrderPair,
    PartState,
  ],
  template: `
    <section class="panel" aria-labelledby="order-col-title">
      <h2 class="panel__title" id="order-col-title"><mat-icon aria-hidden="true">checklist</mat-icon>Ordem</h2>
      <ol class="rows">
        @for (item of items(); track key(item)) {
          @if (item.kind === 'group') {
            <li>
              <app-order-group class="dense" [total]="item.total" [onTurn]="item.onTurn" [label]="groupLabel(item)">
                <ol class="rows">
                  @for (c of item.members; track c.id) {
                    <ng-container *ngTemplateOutlet="itemTpl; context: { $implicit: c, grouped: true }" />
                  }
                </ol>
              </app-order-group>
            </li>
          } @else {
            <ng-container *ngTemplateOutlet="itemTpl; context: { $implicit: item.combatant, grouped: false }" />
          }
        }
      </ol>
      <ng-template #itemTpl let-c let-grouped="grouped">
        <ng-container *ngTemplateOutlet="withCommanded(encounter(), c).length > 1 ? pairTpl : rowTpl; context: { $implicit: c, grouped }" />
      </ng-template>
      <ng-template #pairTpl let-c let-grouped="grouped">
        <li><app-order-pair [members]="withCommanded(encounter(), c)" [row]="rowTpl" [turn]="current(c)" [grouped]="grouped" /></li>
      </ng-template>
      <ng-template #rowTpl let-c let-grouped="grouped" let-under="under">
        <li class="row" [class.row--turn]="current(c)" [class.row--under]="under">
          @if (!under) {<span class="row__n" aria-hidden="true">{{ number(c) }}</span>}
          <app-combatant-token [initial]="initial(c)" [npc]="npc(c)" [creature]="creature(c)" [defeated]="c.defeated" [mine]="c.mine" [current]="current(c)" [size]="30" />
          <span class="row__text">
            <span class="row__name" [class.row__name--out]="c.defeated">
              {{ c.label }}
              @if (current(c)) {<span class="row__turn">Vez</span>}
              @if (grouped && inTurn(c)) {<app-part-state [ended]="c.turnPartEnded" />}
            </span>
            @if (line(c); as whose) {<span class="row__word">{{ whose }}</span>}
            <span class="row__word" [class.row__word--out]="c.defeated">
              @if (c.defeated) {<mat-icon aria-hidden="true">close</mat-icon>}{{ word(c) }}
            </span>
            @if (c.wildShapeBeastKey && !c.mine) {
              <app-form-tag [beast]="c.wildShapeBeastNamePt" />
            }
            <app-combatant-tags [names]="tags(c)" [concentration]="concentration(c)" [effectLabels]="c.effectLabels" [label]="c.label" [states]="c.states" [sources]="c.conditionSources" [people]="encounter().combatants" />
          </span>
        </li>
      </ng-template>
    </section>
  `,
  styleUrl: './order-column.scss',
})
export class OrderColumn {
  readonly encounter = input.required<Encounter>();
  /** The player's hit points from its vitals, for "Você · 23 de 23 PV" when the combatant has none of its own (the server gives a player's character's numbers through its vitals). */
  readonly hitPoints = input<OwnHitPoints | null>(null);

  protected initial(c: Combatant): string {
    return combatantInitial(c.label);
  }

  protected readonly concentration = concentrationMark;

  /** The conditions, "Aliado" and the master's cover mark under the name: what everyone who sees it may read. */
  protected tags(c: Combatant): string[] {
    return [...labelTags(conditionTags(c), c.effectLabels), ...coverMarkTags(c)];
  }

  protected npc(c: Combatant): boolean {
    return !isPlayer(c) && !isCreature(c);
  }

  protected creature(c: Combatant): boolean {
    return isCreature(c);
  }

  /** Boxes only for groups that hold a player's character (RN-20). */
  protected readonly items = computed(() => orderItems(this.encounter(), false));
  private readonly joint = computed(() => jointTurn(this.encounter()));

  protected current(c: Combatant): boolean {
    return !this.joint() && c.id === this.encounter().currentCombatantId;
  }

  /** Its place in the whole order, from 1. */
  protected number(c: Combatant): number {
    return orderWithoutCommanded(this.encounter()).indexOf(c) + 1;
  }

  protected readonly withCommanded = withCommanded;

  protected line(c: Combatant): string {
    return commandedLine(this.encounter(), c, false);
  }

  protected inTurn(c: Combatant): boolean {
    return !!this.joint()?.members.some((m) => m.id === c.id);
  }

  protected key(item: OrderItem): string {
    return item.kind === 'group' ? item.members.map((m) => m.id).join('+') : item.combatant.id;
  }

  protected groupLabel(item: OrderItem): string {
    return item.kind === 'group'
      ? `Turno conjunto: ${listNames(item.members.map((m) => m.label))}, iniciativa ${item.total}`
      : '';
  }

  /** " · 23 de 23 PV": the combatant's own numbers, or the player's vitals when the server sent none with it; empty when neither is there. In a form they are the beast's, named once: " · 7 de 11 PV (Lobo)" (584-02). */
  private ownNumbers(c: Combatant): string {
    const pool = combatPool(c) ?? this.hitPoints();
    const beast = c.wildShapeBeastKey ? ` (${c.wildShapeBeastNamePt})` : '';
    return pool ? ` · ${pool.current} de ${pool.max} PV${beast}` : '';
  }

  /** The person's own numbers are theirs to read: "Você · 23 de 23 PV" (C6-07); every other creature has a word, never a number (RN-20). A character at 0 hit points says so, even the person's own ("Você, caída"). */
  private mineWord(c: Combatant): string {
    const down = isPlayer(c) && isDown(c) ? stateWord(c.state, c.label) : '';
    const own = this.ownNumbers(c);
    return down ? `Você, ${down.toLowerCase()}${own}` : `Você${own}`;
  }

  protected word(c: Combatant): string {
    if (c.defeated) {
      return isPlayer(c) ? stateWord(CombatantState.DEAD, c.label) : 'Derrotado';
    }
    const waits = !isDown(c) && awaitsInitiative(this.encounter().status, c);
    if (c.mine) {
      return waits ? 'Você · Falta a iniciativa' : this.mineWord(c);
    }
    const usual = isPlayer(c) ? playerWord(c) : stateWord(c.state);
    const word = waits ? 'Esperando a iniciativa' : usual;
    if (this.line(c)) {
      // A commanded creature: its owner reads its numbers, anyone else a word (RN-20).
      const pool = c.controlledByMe ? combatPool(c) : null;
      return pool ? `${pool.current} de ${pool.max} PV` : word;
    }
    if (isCreature(c)) {
      // "da Sálvia · Ileso": whose it is and how hurt, in a word (RN-20: never its hit points).
      return [ofOwner(this.encounter(), c), word].filter(Boolean).join(' · ');
    }
    return sideTags(c).length > 0 ? `${word} · Aliado` : word;
  }
}
