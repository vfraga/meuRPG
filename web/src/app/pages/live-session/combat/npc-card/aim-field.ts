import { NgTemplateOutlet } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  input,
  output,
  signal,
  untracked,
  type WritableSignal,
} from '@angular/core';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatSelectModule } from '@angular/material/select';

import type { Combatant, TargetInReach } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { type MapAim, mapAim, sided, targetSide } from '../../../../core/combat/target-side';
import { SideMark } from '../../../../shared/side-mark/side-mark';
import { SqueezedMark } from '../squeezed-mark/squeezed-mark';
import { AimWords } from './aim-words';
import { breaksRule } from './npc-card-view';

/** The "Alvo" of the NPC's attack: the other side, then the creature's own under its heading. It tells the map who it reaches. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-aim-field',
  imports: [
    AimWords,
    MatFormFieldModule,
    MatIconModule,
    MatSelectModule,
    NgTemplateOutlet,
    SideMark,
    SqueezedMark,
  ],
  templateUrl: './aim-field.html',
  styleUrl: './aim-field.scss',
})
export class AimField {
  readonly targets = input.required<readonly TargetInReach[]>();
  readonly targetId = input.required<string>();
  readonly combatants = input.required<readonly Combatant[]>();
  readonly subjectId = input.required<string>();
  /** Where the master's map reads its marks; none where there is no map. */
  readonly mapAim = input<WritableSignal<MapAim | null>>();
  readonly picked = output<string>();

  private readonly open = signal(false);
  protected readonly breaksRule = breaksRule;
  protected readonly rows = computed(() => {
    const rows = this.targets().map((t) => ({ id: t.combatantId, t }));
    const ids = rows.map((r) => r.id);
    const side = targetSide(this.combatants(), this.subjectId(), ids, true, true);
    const told = sided(rows, side);
    return { others: told.filter((r) => !r.ofSide), own: told.filter((r) => r.ofSide) };
  });

  constructor() {
    effect((done) => {
      const into = this.mapAim();
      if (!into) {
        return;
      }
      const [all, id, targets] = [this.combatants(), this.subjectId(), this.targets()];
      const aim = mapAim(all, id, targets, this.targetId(), this.open());
      untracked(() => into.set(aim));
      done(() => into.set(null));
    });
  }

  protected opened(open: boolean): void {
    this.open.set(open);
  }
}
