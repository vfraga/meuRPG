import { computed, signal } from '@angular/core';

import type { TargetInReach } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from '../../../../core/combat/combat-client';
import { metOf } from '../../../../core/combat/duplicates';
import type { RayRow } from '../../../../shared/ray-roll/ray-roll';
import type { Noted } from '../duplicates/duplicate-die';
import { DuplicatesState, targetsNow } from '../duplicates/duplicates-state';
import type { CastChoices } from './cast-choices';
import type { CastMode } from './cast-mode';
import { withImages } from './cast-sheet-view';
import type { CastState } from './cast-state';

/** The duplicates (Reflexos) of the targets of a spell attack: the notices, and the d20 typed for a single one. Plain
 * class the cast sheet builds. */
export class CastDuplicates {
  /** The rows of the targets read again after a refusal of typed rays; `null` while the sheet's own stand. */
  private readonly again = signal<readonly TargetInReach[] | null>(null);
  /** The one target of a single attack roll: its d20 has the field above the attack's. Each of several rays has its own row. */
  private readonly single = computed(() =>
    this.choices.kind() === 'attack' &&
    this.choices.rule().kind !== 'darts' &&
    !this.choices.severalRays() &&
    this.s.chosen().length === 1
      ? this.s.chosen()[0]
      : null,
  );
  readonly state: DuplicatesState;
  /** One notice for each target attacked that has duplicates. */
  readonly notes = computed<readonly Noted[]>(() => {
    if (this.choices.kind() !== 'attack') {
      return [];
    }
    if (this.single()) {
      const met = this.state.met();
      return met ? [{ ...met, noteId: this.state.noteId }] : [];
    }
    return this.choices.attackedIds().flatMap((id) => {
      const met = metOf(this.row(id));
      return met ? [{ ...met, noteId: `${this.state.noteId}-${id}` }] : [];
    });
  });
  /** The rows of the typed rays: a ray at a creature with duplicates asks their d20 first. */
  readonly rays = computed<readonly RayRow[]>(() =>
    withImages(this.choices.rayRows(), new Set(this.notes().map((n) => n.id))),
  );
  /** The ids of the notices, for `aria-describedby`. */
  readonly noteIds = computed(() =>
    this.notes()
      .map((n) => n.noteId)
      .join(' '),
  );

  constructor(
    private readonly s: CastState,
    private readonly choices: CastChoices,
    md: () => CastMode,
    canApp: boolean,
  ) {
    this.state = new DuplicatesState({
      target: () => this.single(),
      row: () => this.row(this.single()),
      typing: () => this.s.typing() || !canApp,
      pair: () => md().faceCount() === 2,
    });
  }

  private row(id: string | null): TargetInReach | undefined {
    const rows = (this.single() ? null : this.again()) ?? this.s.data.targets?.targets;
    return rows?.find((t) => t.combatantId === id);
  }

  /** The cast went through: what a refusal taught about its target is over. */
  succeeded(): void {
    this.state.succeeded(this.single() ?? '');
  }

  /** The server refused a typed roll for want of the duplicates' d20: the field, and the row read again. */
  async refused(err: unknown, api: CombatClient): Promise<void> {
    const { data } = this.s;
    const who = {
      campaignId: data.campaignId,
      encounterId: data.encounterId,
      attackerId: data.casterId,
    };
    const now = () => targetsNow(api, who, { spellKey: data.spellKey });
    if (this.choices.severalRays()) {
      try {
        this.again.set((await now()) ?? null);
        this.state.focus();
      } catch {
        // Nothing was spent: sending again reads the rows again.
      }
      return;
    }
    await this.state.refuse(err, this.single() ?? '', now);
  }
}
