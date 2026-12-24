import type { MatBottomSheet } from '@angular/material/bottom-sheet';
import type { MatDialog } from '@angular/material/dialog';

import { openSheet } from '../sheet/sheet-host';
import { SummonSheet, type SummonSheetData, type SummonSheetResult } from './summon-sheet';

/** The sheet over the character sheet: it closes itself, after its own question (#1641). */
export function openSummonSheet(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  data: SummonSheetData,
  ariaLabel: string,
) {
  return openSheet<SummonSheet, SummonSheetData, SummonSheetResult>(
    dialog,
    bottomSheet,
    SummonSheet,
    { data, ariaLabel, labelledBy: 'summon-t', width: '520px', closeOnNavigation: false },
  );
}
