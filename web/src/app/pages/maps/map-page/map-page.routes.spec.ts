import { ChangeDetectionStrategy, Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';

import { MAP_ROUTES } from './map-page.routes';

const confirmLeave = vi.fn(() => true);

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: '',
})
class Page {
  readonly confirmLeave = confirmLeave;
}

describe("the map page's route", () => {
  it('asks the page before it shows another map, which it reuses the page for', async () => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([
          {
            path: 'maps/:mapId',
            loadChildren: () =>
              Promise.resolve([{ ...MAP_ROUTES[0], loadComponent: () => Promise.resolve(Page) }]),
          },
        ]),
      ],
    });
    const harness = await RouterTestingHarness.create();
    await harness.navigateByUrl('/maps/a');
    const router = TestBed.inject(Router);
    confirmLeave.mockReturnValueOnce(false);
    expect(await router.navigateByUrl('/maps/b')).toBe(false);
    expect(router.url).toBe('/maps/a');
  });
});
