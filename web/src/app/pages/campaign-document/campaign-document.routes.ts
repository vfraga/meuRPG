import type { Routes } from '@angular/router';

import { askBeforeLeaving } from '../../shared/leave-question/leave-guard';

/** Lazily loaded from `app.routes.ts`, so the leave guard stays out of the eager bundle. */
export const DOCUMENT_ROUTES: Routes = [
  {
    path: '',
    canDeactivate: [askBeforeLeaving],
    loadComponent: () => import('./campaign-document').then((m) => m.CampaignDocumentPage),
  },
];
