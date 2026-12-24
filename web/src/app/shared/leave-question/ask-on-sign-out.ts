import { DestroyRef, inject } from '@angular/core';

import { AuthService } from '../../core/auth/auth.service';

/**
 * "Sair" asks the page's own "may I go?" before the session ends, for as long as the page is there (#1641). A second
 * press while the question is open, or once the session is ending, does nothing: one question, one sign-out.
 */
export function askOnSignOut(page: () => boolean | Promise<boolean>): void {
  const auth = inject(AuthService);
  let taken = false;
  const ask = async () => {
    if (taken) {
      return false;
    }
    taken = true;
    const leave = await page();
    taken = leave;
    return leave;
  };
  auth.mayLeave = ask;
  inject(DestroyRef).onDestroy(() => {
    if (auth.mayLeave === ask) {
      auth.mayLeave = undefined;
    }
  });
}
