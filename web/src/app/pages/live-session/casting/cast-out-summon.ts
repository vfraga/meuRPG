import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatDialog } from '@angular/material/dialog';

import { openSheet } from '../../../shared/sheet/sheet-host';
import {
  SummonSheet,
  type SummonSheetData,
  type SummonSheetResult,
} from '../../../shared/summon-sheet/summon-sheet';

/** "Escolher a criatura" outside a combat: the creature sheet over "Conjurar". */
export function openCastSummon(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  ariaLabel: string,
  data: SummonSheetData,
) {
  return openSheet<SummonSheet, SummonSheetData, SummonSheetResult>(
    dialog,
    bottomSheet,
    SummonSheet,
    { data, ariaLabel, labelledBy: 'summon-t', width: '520px' },
  );
}
