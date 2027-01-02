import type { MatBottomSheet } from '@angular/material/bottom-sheet';
import type { MatDialog } from '@angular/material/dialog';

import type { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { openSpellDetails } from '../../../../shared/spell-details/open-spell-details';
import {
  spellDetailsFromGen,
  withoutMaterial,
} from '../../../../shared/spell-details/spell-details-map';
import type { SpellTextData } from '../../../../shared/spell-details/spell-text';
import type { SpellDetailsVm } from '../../../../shared/spell-details/spell-details.types';
import type { CastChoices } from './cast-choices';
import type { CastSheetData } from './cast-sheet-types';

/** The spell's text as the result folds it. */
export function spellTextOf(
  catalog: SpellCatalog,
  data: CastSheetData,
  choices: CastChoices,
): SpellTextData {
  return { key: data.spellKey, name: data.name, load: spellLoader(catalog, data, choices) };
}

/** Reads the spell as the sheet's "?" shows it; fails when it could not be read. */
function spellLoader(
  catalog: SpellCatalog,
  data: CastSheetData,
  choices: CastChoices,
): () => Promise<SpellDetailsVm> {
  const { campaignId, spellKey } = data;
  return async () => {
    const details = await catalog.details(campaignId, spellKey);
    if (!details) {
      throw new Error('spell details unavailable');
    }
    const vm = spellDetailsFromGen(details);
    // A grant that waives the material takes the "M" off the component line (the text goes with it).
    return choices.viaGrant() && choices.grant?.noMaterialComponents
      ? withoutMaterial(vm, choices.grant.sourceNamePt)
      : vm;
  };
}

/** The spell's description over the cast sheet, so the slot and the targets chosen stay. */
export function describeSpell(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  catalog: SpellCatalog,
  data: CastSheetData,
  choices: CastChoices,
): void {
  const load = spellLoader(catalog, data, choices);
  openSpellDetails(dialog, bottomSheet, { namePt: data.name, load }, true);
}
