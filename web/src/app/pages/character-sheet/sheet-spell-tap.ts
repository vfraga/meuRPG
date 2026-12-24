import type { MatBottomSheet } from '@angular/material/bottom-sheet';
import type { MatDialog } from '@angular/material/dialog';

import { openSpellDetails } from '../../shared/spell-details/open-spell-details';
import type { SpellDetailsVm } from '../../shared/spell-details/spell-details.types';
import type { CharacterSheetSource, FullSheetVm } from './character-sheet.types';

/** What a tap on a spell of the sheet needs from the page. */
export interface SpellTapContext {
  readonly source: Pick<CharacterSheetSource, 'loadSpellDetails'>;
  readonly dialog: MatDialog;
  readonly bottomSheet: MatBottomSheet;
  readonly campaignId: () => string;
  /** The full sheet on screen, `null` for any other state. */
  readonly sheet: () => FullSheetVm | null;
}

/**
 * Opens a spell's description, a bottom sheet on a phone and a dialog from a tablet up. The descriptions already asked
 * for are kept by spell, so a second tap opens at once; one that failed is asked again.
 */
export function spellDescriber(context: SpellTapContext): (key: string) => void {
  const asked = new Map<string, Promise<SpellDetailsVm>>();
  return (key) => {
    const campaignId = context.campaignId();
    const spell = context.sheet()?.spells.find((x) => x.key === key);
    if (!spell) {
      return;
    }
    openSpellDetails(context.dialog, context.bottomSheet, {
      namePt: spell.namePt,
      load: () => {
        let pending = asked.get(key);
        if (!pending) {
          pending = context.source.loadSpellDetails(campaignId, key);
          asked.set(key, pending);
          pending.catch(() => asked.delete(key));
        }
        return pending;
      },
    });
  };
}
