import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { expect } from 'vitest';

/**
 * A part's button while the turn's options are read again, one attack after the other: a tap on the old number is kept
 * and asks once they are fresh, and an open question confirms nothing meanwhile. `root` holds the `app-end-part`, and
 * `settling` is the host's input for it.
 */
export function expectPartWaits(
  fixture: ComponentFixture<unknown>,
  settling: string,
  [before, after]: readonly [number, number],
): void {
  const root = fixture.nativeElement as HTMLElement;
  const set = (attacksLeft: number, reading: boolean) => {
    fixture.componentRef.setInput('attacksLeft', attacksLeft);
    fixture.componentRef.setInput(settling, reading);
    fixture.detectChanges();
    TestBed.tick();
  };
  const button = (selector: string) => root.querySelector<HTMLButtonElement>(selector)!;
  const tap = (selector: string) => {
    button(selector).click();
    TestBed.tick();
  };
  const question = () => root.querySelector('app-end-part [role="alertdialog"]');

  set(before, true);
  tap('app-end-part button');
  expect(question()).toBeNull();
  expect(button('app-end-part button').getAttribute('aria-busy')).toBe('true');
  expect(button('app-end-part button').getAttribute('aria-disabled')).toBe('true');

  set(after, false);
  const text = question()!.textContent!.replace(/\s+/g, ' ');
  if (after > 0) {
    expect(text).toContain(`Ainda falta ${after} ataque desta ação.`);
  } else {
    expect(text).not.toContain('desta ação');
  }

  set(after, true);
  const go = button('app-end-part .btn--go');
  // Off for assistive technology, and still in the tab order: a focused one keeps the focus.
  expect(go.disabled).toBe(false);
  expect(go.getAttribute('aria-disabled')).toBe('true');
  expect(go.getAttribute('aria-busy')).toBe('true');
  tap('app-end-part .btn--go');
  expect(question()).not.toBeNull();

  set(after, false);
  expect(go.getAttribute('aria-disabled')).not.toBe('true');
  expect(go.hasAttribute('aria-busy')).toBe(false);
  tap('app-end-part .btn--go');
  expect(question()).toBeNull();
}
