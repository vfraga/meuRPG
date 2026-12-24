import type { Provider } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { NavigationEnd, Router } from '@angular/router';
import { Subject } from 'rxjs';

import { appConfig } from './app.config';
import { AuthService } from './core/auth/auth.service';
import { ConfirmGuard } from './core/confirm-guard/confirm-guard';
import { SESSION_REFRESHER } from './core/auth/session-refresher';
import { BROWSER_REPORTER, BROWSER_REPORTS } from './core/system/browser-report-loader';

describe('appConfig', () => {
  it("binds the transport's session refresher to the AuthService instance", () => {
    const binding = (appConfig.providers as Provider[]).find(
      (p) => typeof p === 'object' && 'provide' in p && p.provide === SESSION_REFRESHER,
    );
    const auth = { refresh: () => Promise.resolve() };
    TestBed.configureTestingModule({
      providers: [binding as Provider, { provide: AuthService, useValue: auth }],
    });
    expect(TestBed.inject(SESSION_REFRESHER)).toBe(auth);
  });

  it('loads the error reporter once the first page has settled, with no error', () => {
    const events = new Subject<unknown>();
    const load = vi.fn(() => new Promise<never>(() => undefined));
    vi.stubGlobal('requestIdleCallback', (run: () => void) => run());
    try {
      TestBed.configureTestingModule({
        providers: [
          ...appConfig.providers,
          { provide: Router, useValue: { events } },
          { provide: BROWSER_REPORTS, useValue: true },
          { provide: BROWSER_REPORTER, useValue: load },
        ],
      });
      // The first injection runs the app initializers.
      TestBed.inject(Router);
      events.next(new NavigationEnd(1, '/', '/'));
      expect(load).toHaveBeenCalledTimes(1);
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('starts the double-click guard once the first page is drawn', async () => {
    const start = vi.fn();
    TestBed.configureTestingModule({
      providers: [
        ...appConfig.providers,
        { provide: Router, useValue: { events: new Subject<unknown>() } },
        { provide: ConfirmGuard, useValue: { start } },
      ],
    });
    TestBed.inject(Router);
    expect(start).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(start).toHaveBeenCalledTimes(1));
  });
});
