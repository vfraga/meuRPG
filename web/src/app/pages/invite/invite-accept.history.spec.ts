import { BrowserPlatformLocation, Location, PlatformLocation } from '@angular/common';
import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter, withRouterConfig } from '@angular/router';

import { AuthService, type AuthState } from '../../core/auth/auth.service';
import { CampaignsService } from '../../core/campaigns/campaigns.service';
import { InviteAccept } from './invite-accept';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: '',
})
class Form {}

// The real Router and the real history: what a refused "back" leaves in the address bar.
describe('InviteAccept, the history it leaves (#1641)', () => {
  afterEach(() => history.replaceState(null, '', '/'));

  it('keeps the address of the new sheet when "back" to the invite is refused', async () => {
    const asked = vi.fn(() => false);
    const signedIn: AuthState = {
      status: 'signed-in',
      user: { id: 'u1', displayName: 'Lia' },
      sessionExpiresAt: null,
    };
    TestBed.configureTestingModule({
      providers: [
        { provide: PlatformLocation, useClass: BrowserPlatformLocation },
        provideRouter(
          [
            { path: 'invite', component: InviteAccept },
            { path: 'campaigns/:id/characters/new', component: Form, canDeactivate: [asked] },
            { path: '', component: Form },
          ],
          withRouterConfig({ canceledNavigationResolution: 'computed' }),
        ),
        { provide: AuthService, useValue: { state: signal(signedIn).asReadonly() } },
        {
          provide: CampaignsService,
          useValue: {
            acceptInvite: () =>
              Promise.resolve({
                campaign: { id: 'camp-1', awaitingApproval: true },
                alreadyMember: false,
              }),
          },
        },
      ],
    });
    const router = TestBed.inject(Router);
    router.setUpLocationChangeListener();
    await router.navigateByUrl('/');
    await router.navigateByUrl('/invite#t=segredo');
    const fixture = TestBed.createComponent(InviteAccept);
    const form = '/campaigns/camp-1/characters/new';
    await vi.waitFor(() => expect(router.url).toBe(form));

    TestBed.inject(Location).back();
    await vi.waitFor(() => expect(asked).toHaveBeenCalled());
    await vi.waitFor(() => expect(window.location.pathname).toBe(form));
    fixture.destroy();
  });
});
