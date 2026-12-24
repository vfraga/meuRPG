import type { Routes } from '@angular/router';

import { askBeforeLeaving } from '../../../shared/leave-question/leave-guard';

/** Lazily loaded from `app.routes.ts`, so the leave guard stays out of the eager bundle. */
export const MAP_ROUTES: Routes = [
  {
    path: '',
    // The master's editor may hold strokes the server has not taken yet: it sends them, or asks, before the page goes.
    canDeactivate: [askBeforeLeaving],
    loadComponent: () => import('./map-page').then((m) => m.MapPage),
  },
];
