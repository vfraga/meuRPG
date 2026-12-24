import { BrowserPlatformLocation, Location, PlatformLocation } from '@angular/common';
import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter, withRouterConfig } from '@angular/router';

import { nextTurn } from '../../../test-settle';
import { authGuard } from './auth.guard';
import { type AuthState, AuthService } from './auth.service';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: '',
})
class Page {}

// `signIn` leaves the app with `location.assign`, and a `history.go` after it cancels that redirect in the browser. With
// `canceledNavigationResolution: 'computed'` the router calls `historyGo` for a refused "back", so the guard must not refuse it.
describe('authGuard, "back" to a protected page after the session is gone', () => {
  afterEach(() => history.replaceState(null, '', '/'));

  it('sends the browser to sign in and leaves the history alone', async () => {
    const state = signal<AuthState>({
      status: 'signed-in',
      user: { id: 'u1', displayName: null },
      sessionExpiresAt: null,
    });
    const signIn = vi.fn();
    TestBed.configureTestingModule({
      providers: [
        { provide: PlatformLocation, useClass: BrowserPlatformLocation },
        { provide: AuthService, useValue: { state, signIn } },
        provideRouter(
          [
            { path: 'campaigns', component: Page, canActivate: [authGuard] },
            { path: '', component: Page },
          ],
          withRouterConfig({ canceledNavigationResolution: 'computed' }),
        ),
      ],
    });
    const router = TestBed.inject(Router);
    router.setUpLocationChangeListener();
    await router.navigateByUrl('/campaigns');
    await router.navigateByUrl('/');
    const location = TestBed.inject(Location);
    const historyGo = vi.spyOn(location, 'historyGo');

    state.set({ status: 'signed-out' });
    location.back();
    await vi.waitFor(() => expect(signIn).toHaveBeenCalledWith('/campaigns'));
    await nextTurn();
    expect(historyGo).not.toHaveBeenCalled();
  });
});
