import { DOCUMENT } from '@angular/common';
import { Injectable, InjectionToken, Type, inject, isDevMode } from '@angular/core';
import { NavigationCancel, NavigationEnd, NavigationError, Router } from '@angular/router';
import { filter, take } from 'rxjs';

/** What the lazy reporter offers. */
export interface ErrorReporter {
  report(error: unknown): void;
}

/** Whether this build reports its errors: a development build sends nothing. */
export const BROWSER_REPORTS = new InjectionToken<boolean>('BROWSER_REPORTS', {
  factory: () => !isDevMode(),
});

/** Loads the reporter, out of the initial bundle. */
export const BROWSER_REPORTER = new InjectionToken<() => Promise<Type<ErrorReporter>>>(
  'BROWSER_REPORTER',
  { factory: () => () => import('./browser-report').then((m) => m.BrowserReporter) },
);

/** The wait in a browser with no `requestIdleCallback` (Safari), and the longest wait for an idle moment elsewhere. */
const NO_IDLE_WAIT_MS = 3000;
const IDLE_TIMEOUT_MS = 10_000;

/**
 * The reporter's one load. A failed one is forgotten, so the next call asks for the import again. A browser that
 * remembers a failed import answers it with the same failure until the page reloads.
 */
@Injectable({ providedIn: 'root' })
export class ReporterLoad {
  private readonly load = inject(BROWSER_REPORTER);
  private loaded?: Promise<Type<ErrorReporter>>;

  get(): Promise<Type<ErrorReporter>> {
    return (this.loaded ??= this.load().catch((error: unknown) => {
      this.loaded = undefined;
      throw error;
    }));
  }
}

/**
 * Loads the reporter while the page is healthy, once the first navigation settled and the browser is idle. A tab
 * older than the last deploy cannot fetch it later: its file is gone. A failure is silent.
 */
export function preloadBrowserReporter(): void {
  const view = inject(DOCUMENT).defaultView;
  const reporter = inject(ReporterLoad);
  if (!view || !inject(BROWSER_REPORTS)) {
    return;
  }
  const load = () => void reporter.get().catch(() => undefined);
  inject(Router)
    .events.pipe(
      filter(
        (event) =>
          event instanceof NavigationEnd ||
          event instanceof NavigationCancel ||
          event instanceof NavigationError,
      ),
      take(1),
    )
    .subscribe(() => {
      if (typeof view.requestIdleCallback === 'function') {
        view.requestIdleCallback(load, { timeout: IDLE_TIMEOUT_MS });
      } else {
        view.setTimeout(load, NO_IDLE_WAIT_MS);
      }
    });
}
