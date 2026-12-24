import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant, Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatantStateKind } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { HideAttemptStatus } from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { hiddenWord, possessive } from '../../../../core/combat/contest-view';
import { article } from '../../../../core/format/article';
import { cannotAct, listNames } from '../../../../core/combat/conditions';
import { MasterHides } from '../contest-master/master-hides';

/** Every speed the creature has now is 0 (the server leaves them all 0 while something holds it). */
function heldStill({ speedsNow: now }: Combatant): boolean {
  return !!now && !(now.walkDft || now.flyDft || now.swimDft || now.climbDft || now.burrowDft);
}

/** What the NPC did with a standard action, under the chips, while it holds; after a Hide, that the players still see it. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-npc-status',
  imports: [MatIconModule],
  host: { '[class.mr-visually-hidden]': '!lines().length' },
  styleUrl: './npc-status.scss',
  template: `
    <div class="after" role="status">
      @for (l of lines(); track l.text) {
        <p class="after__line">
          <mat-icon aria-hidden="true">{{ l.icon }}</mat-icon><span>{{ l.text }}</span>
        </p>
      }
      @if (seen(); as s) {
        <p class="mr-notice mr-notice--neutral">
          <mat-icon aria-hidden="true">visibility</mat-icon>
          <span><b>{{ s.lead }}</b> {{ s.rest }}</span>
        </p>
      }
    </div>
  `,
})
export class NpcStatus {
  private readonly hides = inject(MasterHides);

  readonly subject = input.required<Combatant>();
  readonly encounter = input.required<Encounter>();
  /** The card is an NPC's: nothing is said on a player's. */
  readonly npc = input.required<boolean>();

  private readonly hidden = computed(
    () => this.hides.current()?.hidden().includes(this.subject().id) ?? false,
  );
  /** "Vex, Brisa e Pensantus": who does not notice it, from the applied Hide. */
  private readonly unaware = computed(() => {
    const attempt = this.hides
      .current()
      ?.attempts()
      .find((a) => a.hiderId === this.subject().id && a.status === HideAttemptStatus.APPLIED);
    const people = this.encounter().combatants;
    return (attempt?.observers ?? [])
      .filter((o) => !o.noticed)
      .flatMap((o) => people.find((c) => c.id === o.combatantId)?.label ?? []);
  });
  protected readonly lines = computed(() => {
    const subject = this.subject();
    const { label, disengaged, dashed, states } = subject;
    const out: { icon: string; text: string }[] = [];
    if (!this.npc()) {
      return out;
    }
    if (disengaged) {
      out.push({
        icon: 'logout',
        text: `${label} usou Desengajar: os movimentos ${possessive(label)} neste turno não provocam ataque de oportunidade.`,
      });
    }
    // SRD: a Dodge gives nothing to who is incapacitated or has speed 0; the line comes back if that ends first.
    const dodging = states.some((s) => s.kind === CombatantStateKind.DODGING);
    if (dodging && !cannotAct(subject) && !heldStill(subject)) {
      out.push({
        icon: 'shield',
        text: `${label} está esquivando até o começo do próximo turno ${possessive(label)}.`,
      });
    }
    if (dashed) {
      out.push({ icon: 'directions_run', text: `${label} usou Disparada.` });
    }
    const names = this.unaware();
    // While the server says it is hidden the line stands, with the names when the attempt it sends is the applied one.
    if (this.hidden()) {
      const from = names.length ? ` de ${listNames(names)}` : '';
      out.push({ icon: 'visibility_off', text: `${label} está ${hiddenWord(label)}${from}.` });
    }
    return out;
  });
  /** Hidden in the rules, still on the players' screens. */
  protected readonly seen = computed(() => {
    const { label, hidden } = this.subject();
    if (!this.npc() || !this.hidden() || hidden) {
      return null;
    }
    const a = article(label);
    return {
      lead: `Os jogadores ainda veem ${a} ${label}.`,
      rest: `Para tirá-l${a} da tela deles, use “Esconder” na ordem.`,
    };
  });
}
