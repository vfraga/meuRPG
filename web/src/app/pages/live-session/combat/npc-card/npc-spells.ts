import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  inject,
  input,
  output,
} from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { GetTurnOptionsResponse } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { EconomyMark } from '../../../../shared/economy-shapes/economy-shapes';
import { Fold } from '../../../../shared/fold/fold';
import { SlotDots } from '../../../../shared/slot-dots/slot-dots';
import { NpcCardMemory } from './npc-card-memory';
import { type NpcSpellGroup, type NpcSpellRow, npcSpellView } from './npc-spells-view';
import { RuleLine } from './rule-line';

let nextId = 0;

/**
 * The spells an NPC can cast from its card (#1586): a line for each level, folded, that opens into a row for each spell. A row
 * is one button that hands the cast reference to the page; what cannot be a row is named under "Fora desta lista".
 */
@Component({
  selector: 'app-npc-spells',
  imports: [EconomyMark, Fold, MatIconModule, RuleLine, SlotDots],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './npc-spells.html',
  styleUrl: './npc-spells.scss',
})
export class NpcSpells {
  private readonly memory = inject(NpcCardMemory);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  readonly options = input<GetTurnOptionsResponse | null>(null);
  /** The combatant in this combat, for what stays open. */
  readonly memoryKey = input.required<string>();
  /** A row's tap: the spell's cast reference. */
  readonly cast = output<string>();

  protected readonly uid = `npc-spells-${nextId++}`;
  protected readonly view = computed(() => npcSpellView(this.options()));
  /** The level of the spell tapped last, for the focus to return to when its row is gone. */
  private lastGroup = '';

  /** Every level starts folded, but a list with a single group. */
  private readonly open = computed<ReadonlySet<string>>(() => {
    const chosen = this.memory.read(this.memoryKey()).open;
    const groups = this.view().groups;
    return chosen ?? new Set(groups.length === 1 ? [groups[0].id] : []);
  });

  protected isOpen(g: NpcSpellGroup): boolean {
    return this.open().has(g.id);
  }

  protected toggle(g: NpcSpellGroup): void {
    const open = new Set(this.open());
    if (!open.delete(g.id)) {
      open.add(g.id);
    }
    this.memory.write(this.memoryKey(), { open });
  }

  protected tap(g: NpcSpellGroup, r: NpcSpellRow): void {
    if (r.off) {
      return;
    }
    this.lastGroup = g.id;
    this.cast.emit(r.ref);
  }

  protected describedBy(g: NpcSpellGroup, r: NpcSpellRow): string | null {
    const ids = [
      r.may ? `${this.uid}-warn` : '',
      r.noSlot && g.sub ? `${this.uid}-${g.id}-sub` : '',
      r.note ? `${this.uid}-${r.ref}-note` : '',
    ].filter(Boolean);
    return ids.length ? ids.join(' ') : null;
  }

  /** Focus on the spell's row, else on its level's button. `false` when the list has neither. */
  focusRow(ref: string): boolean {
    const group = this.view().groups.find((g) => g.rows.some((r) => r.ref === ref));
    const id = group?.id ?? this.lastGroup;
    const row = group && this.open().has(group.id) ? this.find('data-ref', ref) : null;
    const target = row ?? this.find('data-group', id);
    target?.focus();
    return !!target;
  }

  private find(attribute: string, value: string): HTMLElement | null {
    const all = this.host.nativeElement.querySelectorAll<HTMLElement>(`[${attribute}]`);
    return [...all].find((e) => e.getAttribute(attribute) === value) ?? null;
  }
}
