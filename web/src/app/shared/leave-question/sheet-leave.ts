import { DestroyRef, inject } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router } from '@angular/router';
import { filter } from 'rxjs';

import { LeaveQuestion, typedIn } from './leave-question';
import { OpenSheets } from './open-sheets';

/**
 * The question of a sheet over a page that holds something typed (#1641): the route guard and the browser's own question
 * ask by it, and the sheet draws `app-leave-question`. The sheet is opened with `closeOnNavigation: false`, so it is
 * still there to ask. Once the answer lets the page go, `close` runs and the page is asked only when the sheet is gone
 * (behind it the page is `aria-hidden`); it also runs after a navigation to another page that asked nobody. Call it in
 * the sheet's field initializers, with where the text is ("em “Última carga”") or `null`.
 */
export function asksInSheet(where: () => string | null, close: () => void): LeaveQuestion {
  const leave = new LeaveQuestion(
    () => {
      const typed = where();
      return typed === null ? null : typedIn(typed);
    },
    { browser: true },
  );
  const destroyRef = inject(DestroyRef);
  const gone = new Promise<void>((done) => destroyRef.onDestroy(done));
  const closeFirst = (go: boolean) => {
    if (!go) {
      return false;
    }
    close();
    return gone.then(() => true);
  };
  destroyRef.onDestroy(
    inject(OpenSheets).add(() => {
      const answer = leave.confirm();
      return typeof answer === 'boolean' ? closeFirst(answer) : answer.then(closeFirst);
    }),
  );
  const router = inject(Router);
  const path = () => router.url.split(/[?#]/)[0];
  const opened = path();
  router.events
    .pipe(
      filter((e) => e instanceof NavigationEnd),
      takeUntilDestroyed(),
    )
    .subscribe(() => {
      if (path() !== opened) {
        close();
      }
    });
  return leave;
}
