// The tooltip of the eye of a concentration: the button's label, on hover and keyboard focus, never on touch.
import { Platform } from '@angular/cdk/platform';
import { TestBed } from '@angular/core/testing';

import { combatant } from '../../../../core/combat/combat-testing';
import { settle } from '../../../../../test-settle';
import { RowConcentration } from './row-concentration';

/** Longer than Material's long press (500 ms), after which a touch would show the tooltip. */
const PAST_LONG_PRESS_MS = 1000;

async function setup(touchPlatform = false) {
  if (touchPlatform) {
    // Material asks the platform whether it is a touch one; jsdom cannot say.
    TestBed.inject(Platform).ANDROID = true;
  }
  const fixture = TestBed.createComponent(RowConcentration);
  fixture.componentRef.setInput(
    'c',
    combatant({
      id: 'a',
      concentrating: true,
      concentrationSpell: 'spell:bless',
      concentrationSpellNamePt: 'Bênção',
      concentrationNameSeen: false,
    } as never),
  );
  fixture.componentRef.setInput('send', () => Promise.resolve());
  document.body.appendChild(fixture.nativeElement);
  await settle(fixture);
  const eye = (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>('.eye')!;
  const tooltip = () => document.querySelector('.mat-mdc-tooltip-panel')?.textContent?.trim();
  return { fixture, eye, tooltip };
}

describe('the tooltip of the eye of a concentration', () => {
  afterEach(() => {
    vi.useRealTimers();
    document.body.replaceChildren();
  });

  it("says the button's label on hover", async () => {
    const { fixture, eye, tooltip } = await setup();
    expect(tooltip()).toBeUndefined();
    eye.dispatchEvent(new MouseEvent('mouseenter'));
    await settle(fixture);
    expect(eye.getAttribute('aria-label')).toBe('Mostrar Bênção aos jogadores');
    expect(tooltip()).toBe(eye.getAttribute('aria-label'));
  });

  it("says the button's label on keyboard focus", async () => {
    const { fixture, eye, tooltip } = await setup();
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', keyCode: 9 }));
    eye.focus();
    await settle(fixture);
    expect(tooltip()).toBe(eye.getAttribute('aria-label'));
  });

  it('opens nothing on touch', async () => {
    vi.useFakeTimers();
    const { fixture, eye, tooltip } = await setup(true);
    eye.dispatchEvent(new MouseEvent('mouseenter')); // a touch platform has no hover: the stub took effect
    eye.dispatchEvent(new TouchEvent('touchstart', { targetTouches: [] }));
    await vi.advanceTimersByTimeAsync(PAST_LONG_PRESS_MS);
    await settle(fixture);
    expect(tooltip()).toBeUndefined();
  });
});
