import { Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { AttackRoll, PendingDamage } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { landingAmount } from '../../../../core/combat/amount-ignoring';
import { article } from '../../../../core/combat/combat-log';
import { coverBonusText, degreeWord, sourceWord } from '../../../../core/combat/cover';
import { luckyText } from '../../../../core/combat/lucky';
import { weaponAlone } from '../../../../core/combat/second-creature';
import { HiddenReminder } from '../hidden-reminder/hidden-reminder';
import { DamageBreakdown } from '../damage-parts/damage-breakdown';
import { D20Faces } from '../roll-mode/d20-faces';
import { BesideNote } from '../theatre/beside-note';
import { upFirst } from '../../../../core/format/text';
import { isMasterWait } from '../../../../core/combat/reactions';
import { DuplicatesLine } from '../duplicates/duplicates-line';
import { MasterWait } from '../../../../shared/master-wait/master-wait';
import {
  DUPLICATE_ICON,
  DUPLICATE_NO_DAMAGE,
  DUPLICATE_PILL,
  afterText,
  dieLead,
  struckText,
} from '../../../../core/combat/duplicates';

/**
 * What the attack sheet has shown so far, as a list of done steps (E6-07,
 * last frame): the target, the d20 with its formula and the outcome pill
 * ("Acertou", "Crítico" or "Errou"), and, once rolled, the damage. A live
 * region, so the roll is read out when it arrives. Never an armor class.
 */
@Component({
  selector: 'app-attack-result',
  imports: [BesideNote, D20Faces, DamageBreakdown, DuplicatesLine, MasterWait, MatIconModule],
  template: `
    <div class="result" role="status" aria-live="polite">
      <div class="part">
        <mat-icon class="part__check" aria-hidden="true">check</mat-icon>
        <div class="part__body">
          <span class="part__cap">Alvo</span>
          <span class="part__line"><b>{{ targetLabel() }}</b>{{ targetAction() ? ' · ' + targetAction() : '' }}</span>
        </div>
      </div>
      @if (duplicate(); as d) {
        <div class="part">
          <mat-icon class="part__check" aria-hidden="true">check</mat-icon>
          <div class="part__body">
            <span class="part__cap">Reflexos</span>
            <app-duplicates-line class="part__line" [lead]="d.lead" [text]="d.where" />
          </div>
        </div>
      }
      @if (roll(); as r) {
        <div class="part">
          <mat-icon class="part__check" aria-hidden="true">check</mat-icon>
          <div class="part__body">
            <span class="part__cap">Rolar</span>
            <span class="part__row">
              <span class="part__num">{{ r.d20?.total }}</span>
              <span class="part__formula">{{ d20Formula() }}{{ r.d20?.physical ? ' · dado físico' : '' }}</span>
              @if (duplicate()?.destroyed && outcome()) {
                <span class="pill pill--neutral">
                  <mat-icon aria-hidden="true">{{ duplicateIcon }}</mat-icon>{{ duplicatePill }}
                </span>
              } @else if (outcome(); as o) {
                <span class="pill" [class.pill--miss]="!o.hit">
                  <mat-icon aria-hidden="true">{{ o.hit ? 'check' : 'close' }}</mat-icon>{{ o.word }}{{ o.natural ? ' · ' + o.natural : '' }}
                </span>
              }
            </span>
            @if (duplicate()?.after; as after) {
              <span class="part__line part__after">{{ after }}</span>
            }
            <app-d20-faces [roll]="r.d20" [mode]="r.mode" [suggested]="r.suggestedMode" [reason]="r.modeReason" [sources]="r.sources" />
            @if (tradeLine()) {
              <span class="part__line part__trade"><mat-icon aria-hidden="true">fitness_center</mat-icon>{{ tradeLine() }}</span>
            }
            @if (luckyLine()) {
              <span class="part__line">{{ luckyLine() }}</span>
            }
            @if (r.criticalOnHit) {
              <span class="part__line">Acerto crítico automático (a 1,5 m de alvo paralisado ou inconsciente)</span>
            }
            @if (asking()) {
              <span class="part__line">O mestre ainda não disse se acertou.</span>
            }
            @if (bonusLine()) {
              <span class="part__line">{{ bonusLine() }}</span>
            }
            @if (held(); as h) {
              @if (!isMasterWait(h)) {
                <span class="part__line"><b>{{ h.title }}.</b> {{ h.detail }}</span>
              }
            }
            @if (coverLine()) {
              <span class="part__line">{{ coverLine() }}</span>
            }
            <app-beside-note [text]="beside()" />
          </div>
        </div>
        @if (held(); as h) {
          @if (isMasterWait(h)) {
            <!-- The master's own window holds the result (an NPC's reaction, a check, Parry, Legendary Resistance): the same neutral card for all (RN-10). -->
            <app-master-wait [title]="h.title" [detail]="h.detail" />
          }
        }
      }
      @if (showDamage() && !held() && !asking() && !hitWithNone()) {
        <div class="part">
          <mat-icon class="part__check" aria-hidden="true">check</mat-icon>
          <div class="part__body">
            <span class="part__cap">Dano</span>
            @if (damage(); as d) {
              <span class="part__row">
                <span class="part__num">{{ landingAmount(d) }}</span>
                <span class="part__formula">{{ damageLine() }}{{ d.roll?.physical ? ' · dado físico' : '' }}</span>
              </span>
              @if (also(); as a) {
                <span class="part__line">
                  <b>Também em {{ a.label }}:</b> {{ a.words }}
                  @if (a.formula) {
                    <span class="part__also">· {{ a.formula }}</span>
                  }
                </span>
              }
              @if (breakdown()) {
                <app-damage-breakdown
                  [rolls]="rolls()"
                  [steps]="d.steps"
                  [amount]="d.amount"
                  [amountAfterSteps]="d.amountAfterSteps"
                />
              }
            } @else if (duplicate()?.struck) {
              <span class="part__line">{{ noDamage }}</span>
            } @else if (waiting()) {
              <span class="part__line">{{ waitingLine() }}</span>
            } @else {
              <span class="part__line">Sem dano: o ataque errou.</span>
            }
          </div>
        </div>
      }
    </div>
  `,
  styleUrl: './attack-result.scss',
})
export class AttackResult {
  protected readonly isMasterWait = (w: { title: string }): boolean => isMasterWait(w.title);
  protected readonly landingAmount = landingAmount;
  protected readonly duplicateIcon = DUPLICATE_ICON;
  protected readonly duplicatePill = DUPLICATE_PILL;
  protected readonly noDamage = DUPLICATE_NO_DAMAGE;
  readonly targetLabel = input.required<string>();
  /** "Orc e Lira agora estão juntos.", when this attack put them beside each other. */
  readonly beside = input('');
  /** What was used on the target, after its name ("Ogro · Espada longa"); empty where the sheet's title says it. */
  readonly targetAction = input('');
  readonly roll = input<AttackRoll | null>(null);
  readonly d20Formula = input('');
  /** What the power attack trade did to the roll: "Golpe Pesado: −5 no ataque"; empty for an attack that made none. */
  readonly tradeLine = input('');
  /** `natural`: "1 natural" beside "Errou" (a natural 1 always misses, SRD 5.1), empty otherwise. */
  readonly outcome = input<{ word: string; hit: boolean; natural?: string } | null>(null);
  /** A reaction holds the roll: what the combat waits for, instead of an outcome. */
  readonly held = input<{ title: string; detail: string } | null>(null);
  /** The Dano step is finished: show it (a miss says there is none). */
  readonly showDamage = input(false);
  readonly damage = input<PendingDamage | null>(null);
  /** The hit's damage waits for the target's reaction (Escudo): it is not a miss. */
  readonly waiting = input(false);
  /** Who is waited for while it does. */
  readonly waitingLine = input('');
  readonly damageLine = input('');
  /** The attack hit and there is no damage to say (a Net, a web): the outcome says it all, and "Dano" would call it a miss. */
  protected readonly hitWithNone = computed(
    () => !!this.outcome()?.hit && !this.damage() && !this.waiting() && !this.duplicate()?.struck,
  );
  /** The second creature of a weapon cantrip and what it took; `formula` is empty for a player's character. */
  readonly also = input<{ label: string; words: string; formula: string } | null>(null);
  /** The d20 of the target's duplicates, as far as the reader may read it; `null` for an ordinary attack. */
  protected readonly duplicate = computed(() => {
    const d = this.roll()?.duplicateRoll;
    return d
      ? {
          lead: dieLead(d.face),
          where: struckText(d.struck),
          after: afterText(d),
          struck: d.struck,
          destroyed: d.destroyed,
        }
      : null;
  });
  /** What each part of the damage rolled, and the steps resistance took, once there is any. */
  protected readonly breakdown = computed(() => {
    const d = this.damage();
    return !!d && ((d.partRolls ?? []).length > 0 || (d.steps ?? []).length > 0);
  });
  /** The roll is held for a question (Lucky, the Bardic Inspiration die): the d20 is shown, the result is not (and there
   * is no armor class). */
  readonly asking = input(false);
  /** The rows of the breakdown: a weapon cantrip's weapon row names the weapon alone. */
  protected readonly rolls = computed(() => {
    const d = this.damage();
    return weaponAlone(d?.attackKey ?? '', d?.partRolls ?? []);
  });
  /** "Sortudo: 1 → 14": the d20 the halfling's Lucky rolled again; the faces and the total are already the new ones. */
  protected readonly luckyLine = computed(() => luckyText(this.roll()?.d20));
  /** "+ 6 no d8 da Inspiração de Bardo": the die the player added after the d20; the total already has it. */
  protected readonly bonusLine = computed(() =>
    (this.roll()?.bonusDice ?? [])
      .filter((b) => b.used)
      .map((b) => `Com o d${b.sides} da Inspiração de Bardo (+${b.face}).`)
      .join(' '),
  );
  /** "O Goblin 2 estava com meia cobertura.": says why a miss missed, never by how much (RN-20). */
  protected readonly coverLine = computed(() => {
    const r = this.roll();
    const word = r ? degreeWord(r.cover).toLowerCase() : '';
    if (!r || !word) {
      return '';
    }
    // "Meia cobertura (marcada pelo mestre): +2 na CA.", the degree, where it came from and what it added, never the armor class (RN-20).
    const from = sourceWord(r.coverSource);
    const bonus = coverBonusText(r.cover);
    return `${upFirst(`${article(this.targetLabel())} ${this.targetLabel()}`)} estava com ${word}${from ? ` (${from})` : ''}${bonus ? `: ${bonus}` : ''}.`;
  });
}

export const ATTACK_RESULT = [AttackResult, HiddenReminder] as const;
