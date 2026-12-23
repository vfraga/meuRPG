import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { PairFoot } from './pair-foot';

/** The pair in a phone's sheet, 358 px wide, with words of a fixed width; `resize` measures it again. */
function phonePair() {
  vi.stubGlobal('matchMedia', (query: string) => ({ matches: false, media: query }));
  let resize = (): void => undefined;
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(check: () => void) {
        resize = check;
      }
      observe(): void {}
      disconnect(): void {}
    },
  );
  const width = { label: 60 };
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(358);
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(
    () => ({ width: width.label }) as DOMRect,
  );
  const fixture = TestBed.createComponent(PairFoot);
  fixture.componentRef.setInput('confirmLabel', 'Fazer mesmo assim');
  fixture.componentRef.setInput('safe', true);
  document.body.append(fixture.nativeElement as HTMLElement);
  const el = fixture.nativeElement as HTMLElement;
  const named = (text: string) =>
    [...el.querySelectorAll('button')].find((b) => b.textContent?.trim() === text)!;
  return { fixture, el, width, named, resize: () => resize() };
}

describe('PairFoot, the focus when it stacks', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    document.body.innerHTML = '';
  });

  it.each(['Cancelar', 'Fazer mesmo assim'])(
    'keeps the focus on "%s" when the buttons change places',
    async (label) => {
      const { fixture, el, width, named, resize } = phonePair();
      await fixture.whenStable();
      expect(el.querySelector('.pf--stacked')).toBeNull();
      named(label).focus();

      width.label = 200;
      resize();
      await fixture.whenStable();

      expect(el.querySelector('.pf--stacked')).not.toBeNull();
      expect(document.activeElement).toBe(named(label));
    },
  );

  it('keeps the focus a dialog gives right after the pair measured itself, before the next render', async () => {
    const { fixture, el, width, named, resize } = phonePair();
    await fixture.whenStable();

    width.label = 200;
    resize();
    named('Cancelar').focus();
    await fixture.whenStable();

    expect(el.querySelector('.pf--stacked')).not.toBeNull();
    expect(document.activeElement).toBe(named('Cancelar'));
  });

  it('takes no focus when neither button had it', async () => {
    const { fixture, el, width, resize } = phonePair();
    await fixture.whenStable();
    width.label = 200;
    resize();
    await fixture.whenStable();
    expect(el.querySelector('.pf--stacked')).not.toBeNull();
    expect(document.activeElement).toBe(document.body);
  });

  it('leaves the focus on a field elsewhere in the page', async () => {
    const { fixture, el, width, resize } = phonePair();
    const field = document.createElement('input');
    document.body.append(field);
    await fixture.whenStable();
    field.focus();

    width.label = 200;
    resize();
    await fixture.whenStable();

    expect(el.querySelector('.pf--stacked')).not.toBeNull();
    expect(document.activeElement).toBe(field);
  });

  it('keeps the focus on the button that cannot be pressed yet', async () => {
    const { fixture, el, width, resize } = phonePair();
    fixture.componentRef.setInput('ready', false);
    await fixture.whenStable();
    const off = () => el.querySelector<HTMLButtonElement>('.pf__off')!;
    off().focus();

    width.label = 200;
    resize();
    await fixture.whenStable();

    expect(el.querySelector('.pf--stacked')).not.toBeNull();
    expect(document.activeElement).toBe(off());
  });
});
