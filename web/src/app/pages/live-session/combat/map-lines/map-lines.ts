import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { spaceSide } from '../../../../core/combat/space';
import { spaceLine, squeezedLine, type SpaceLine } from '../../../../core/combat/space-line';
import type { SpaceHeld } from '../../../../shared/combat-map/combat-map';
import type { RefusedDrop } from '../move-space';

/**
 * What the master's map card says under the map, one thing at a time: what the big creature held would take (and after a
 * drop that it squeezes) in a status region that is there before the words; the server's refusal of such a drop as an
 * alert; "Mover mesmo assim?" with its two answers; and what a forced drag did.
 */
@Component({
  selector: 'app-map-lines',
  imports: [MatButtonModule, MatIconModule],
  templateUrl: './map-lines.html',
  styleUrl: './map-lines.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MapLines {
  readonly held = input<SpaceHeld | null>(null);
  readonly refused = input<RefusedDrop | null>(null);
  /** The name of the creature the last drop left squeezed. */
  readonly squeezed = input('');
  readonly combatants = input<readonly Combatant[]>([]);
  /** A running combat on a map: the over-ask question and the forced note have their place. */
  readonly forcedSwitch = input(false);
  readonly overAsk = input<{ readonly label: string; readonly missing: string } | null>(null);
  readonly forcedNote = input('');
  readonly overAskConfirm = output<void>();
  readonly overAskCancel = output<void>();

  // A creature's space comes before the over-ask question and the forced note.
  protected readonly ask = computed(() => (this.held() ? null : this.overAsk()));
  protected readonly note = computed(() =>
    this.held() || this.refused() || this.squeezed() ? '' : this.forcedNote(),
  );

  protected readonly status = computed<SpaceLine | null>(() => {
    const held = this.held();
    if (held) {
      return spaceLine(held.state, held.name, held.side, held.who);
    }
    const squeezed = this.squeezed();
    return squeezed && !this.refused() ? squeezedLine(squeezed) : null;
  });

  protected readonly alert = computed<SpaceLine | null>(() => {
    const refused = this.refused();
    const mover = refused && this.combatants().find((c) => c.id === refused.id);
    return refused && mover && !this.held()
      ? spaceLine(refused.state, mover.label, spaceSide(mover), refused.who)
      : null;
  });
}
