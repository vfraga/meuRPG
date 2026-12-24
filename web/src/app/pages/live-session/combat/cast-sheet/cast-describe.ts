import type { MatBottomSheet } from '@angular/material/bottom-sheet';
import type { MatDialog } from '@angular/material/dialog';

import type { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { openSpellDetails } from '../../../../shared/spell-details/open-spell-details';
import {
  spellDetailsFromGen,
  withoutMaterial,
} from '../../../../shared/spell-details/spell-details-map';
import type { CastChoices } from './cast-choices';
import type { CastSheetData } from './cast-sheet-types';

/** The spell's description over the cast sheet, so the slot and the targets chosen stay. */
export function describeSpell(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  catalog: SpellCatalog,
  data: CastSheetData,
  choices: CastChoices,
): void {
  const { campaignId, spellKey, name } = data;
  openSpellDetails(
    dialog,
    bottomSheet,
    {
      namePt: name,
      load: async () => {
        const details = await catalog.details(campaignId, spellKey);
        if (!details) {
          throw new Error('spell details unavailable');
        }
        const vm = spellDetailsFromGen(details);
        // A grant that waives the material takes the "M" off the component line (the text goes with it).
        return choices.viaGrant() && choices.grant?.noMaterialComponents
          ? withoutMaterial(vm, choices.grant.sourceNamePt)
          : vm;
      },
    },
    true,
  );
}
