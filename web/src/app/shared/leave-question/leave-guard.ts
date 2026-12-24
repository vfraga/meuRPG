import { inject } from '@angular/core';
import type { CanDeactivateFn } from '@angular/router';

import { OpenSheets } from './open-sheets';

/** A page that can be asked whether it is fine to leave it (see `LeaveQuestion`). */
export interface AsksBeforeLeaving {
  confirmLeave(): boolean | Promise<boolean>;
}

/** The sheets open over the page are asked first. */
export const askBeforeLeaving: CanDeactivateFn<AsksBeforeLeaving> = (page) =>
  inject(OpenSheets).ask(() => page.confirmLeave());
