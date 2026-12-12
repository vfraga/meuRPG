import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import { SheetFrame } from './sheet-frame';
import { nextTurn } from '../../../../test-settle';

@Component({
  imports: [SheetFrame],
  template: `<app-sheet-frame title="Teste"><p id="first">Um</p>@if (more()) {<p id="later">Depois</p>}</app-sheet-frame>`,
})
class Host {
  more = signal(false);
}

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [SheetFrame],
  template: `<app-sheet-frame title="Teste" subtitle="Linha um" [subtitleIcon]="icon()" [subtitleMore]="more()"><p>Corpo</p></app-sheet-frame>`,
})
class SubHost {
  icon = signal('');
  more = signal('');
}

describe('SheetFrame', () => {
  const realResize = globalThis.ResizeObserver;
  const resizeCallbacks: (() => void)[] = [];

  beforeEach(() => {
    resizeCallbacks.length = 0;
    globalThis.ResizeObserver = class {
      constructor(cb: () => void) {
        resizeCallbacks.push(cb);
      }
      observe() {}
      disconnect() {}
      unobserve() {}
    } as never;
  });
  afterEach(() => {
    globalThis.ResizeObserver = realResize;
  });

  it('turns the shadows on when content added after the first render makes the body overflow', async () => {
    const fixture = TestBed.createComponent(Host);
    fixture.detectChanges();
    await fixture.whenStable();
    const body = fixture.nativeElement.querySelector('.frame__body') as HTMLElement;
    let tall = false;
    Object.defineProperty(body, 'scrollHeight', {
      get: () => (tall ? 500 : 100),
      configurable: true,
    });
    Object.defineProperty(body, 'clientHeight', { get: () => 200, configurable: true });
    expect(body.classList.contains('frame__body--scrolls')).toBe(false);

    tall = true;
    fixture.componentInstance.more.set(true);
    fixture.detectChanges();
    // The mutation observer reports the new child and the frame checks again.
    await nextTurn();
    fixture.detectChanges();
    expect(body.classList.contains('frame__body--scrolls')).toBe(true);
  });

  it('draws neither the icon nor a second line in the subtitle when both inputs are empty', () => {
    const fixture = TestBed.createComponent(SubHost);
    fixture.detectChanges();
    const sub = fixture.nativeElement.querySelector('.frame__sub') as HTMLElement;
    expect(sub.textContent?.trim()).toBe('Linha um');
    expect(sub.querySelector('mat-icon')).toBeNull();
    expect(sub.querySelector('.frame__sub-more')).toBeNull();
  });

  it('draws the icon and the second line inside the subtitle paragraph when they are set', () => {
    const fixture = TestBed.createComponent(SubHost);
    fixture.componentInstance.icon.set('handshake');
    fixture.componentInstance.more.set('a 1,5 m de você · Rodada 1');
    fixture.detectChanges();
    const sub = fixture.nativeElement.querySelector('.frame__sub') as HTMLElement;
    expect(sub.querySelector('mat-icon')?.textContent?.trim()).toBe('handshake');
    expect(sub.querySelector('.frame__sub-more')?.textContent).toBe('a 1,5 m de você · Rodada 1');
    expect(sub.firstElementChild?.tagName).toBe('MAT-ICON');
  });
});
