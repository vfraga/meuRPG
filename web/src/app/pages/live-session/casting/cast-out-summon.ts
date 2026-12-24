import type { MatBottomSheet } from '@angular/material/bottom-sheet';
import type { MatDialog } from '@angular/material/dialog';

import type { CastingSpell } from '../../../../gen/meurpg/play/v1/casting_pb';

import { openSheet } from '../../../shared/sheet/sheet-host';
import {
  SummonSheet,
  type SummonSheetData,
  type SummonSheetResult,
} from '../../../shared/summon-sheet/summon-sheet';
import { summonedNotice } from './cast-out-view';

/** "Escolher a criatura": the creature sheet picks the form, the slot or ritual and casts (CastSummon). `done` gets the
 * line that says who arrived, when one did. */
export function openSummonSheet(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  ids: Pick<SummonSheetData, 'campaignId' | 'characterId'>,
  spell: CastingSpell,
  done: (notice: string) => void,
): void {
  openSheet<SummonSheet, SummonSheetData, SummonSheetResult>(dialog, bottomSheet, SummonSheet, {
    data: { ...ids, spellKey: spell.spell?.key ?? '' },
    ariaLabel: spell.spell?.namePt ?? '',
    labelledBy: 'summon-t',
    width: '520px',
  }).subscribe((r) => {
    if (r) {
      done(summonedNotice(r));
    }
  });
}
