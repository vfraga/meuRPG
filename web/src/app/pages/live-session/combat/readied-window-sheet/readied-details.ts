import { signal } from '@angular/core';

import type { SpellDetails } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import type { SpellCatalog } from '../../../../core/combat/spell-catalog';

/** The details of the held spell as the window reads them: they say whether its release rolls (a pool, a spell attack). */
export class ReadiedDetails {
  readonly details = signal<SpellDetails | null>(null);
  /** Being read: "Soltar" waits, so the roll step is there when the spell has one. */
  readonly pending = signal(false);
  /** The read did not get through: at a table where the dice are typed the use waits for "Tentar de novo". */
  readonly failed = signal(false);
  private asked = '';

  constructor(
    private readonly catalog: SpellCatalog,
    private readonly campaignId: string,
  ) {}

  async read(key: string): Promise<void> {
    if (this.asked === key) {
      return;
    }
    this.asked = key;
    this.pending.set(true);
    this.failed.set(false);
    let details: SpellDetails | null = null;
    try {
      details = await this.catalog.details(this.campaignId, key);
    } catch {
      // Read as not loaded.
    }
    this.details.set(details);
    this.failed.set(details === null);
    this.pending.set(false);
  }

  retry(key: string): Promise<void> {
    this.asked = '';
    return this.read(key);
  }
}
