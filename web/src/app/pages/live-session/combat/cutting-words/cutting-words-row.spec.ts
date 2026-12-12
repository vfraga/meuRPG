import { create } from '@bufbuild/protobuf';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { vi } from 'vitest';

import { CuttingWordsAsk } from '../../../../../gen/meurpg/characters/v1/characters_pb';
import {
  CombatantCuttingWordsSchema,
  CombatantSchema,
  CombatantState,
  type Combatant,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CuttingWordsClient } from '../../../../core/characters/cutting-words';
import { PHONE_QUERY } from '../../../../shared/map-view/media-query';
import { CuttingWordsRow } from './cutting-words-row';

function bard(
  over: Omit<Partial<Combatant>, '$typeName' | '$unknown'> = {},
  words: Partial<{ ask: CuttingWordsAsk; allies: boolean; usesLeft: number }> = {},
): Combatant {
  return create(CombatantSchema, {
    id: 'b1',
    label: 'Brisa',
    characterId: 'ch1',
    mine: true,
    state: CombatantState.UNHURT,
    cuttingWords: create(CombatantCuttingWordsSchema, {
      ask: CuttingWordsAsk.ONLY_ATTACKS,
      allies: false,
      usesLeft: 3,
      ...words,
    }),
    ...over,
  });
}

describe('CuttingWordsRow', () => {
  let set: ReturnType<typeof vi.fn>;
  let fixture: ComponentFixture<CuttingWordsRow>;

  function setup(own: Combatant, windowOpen = false, show = true) {
    set = vi.fn().mockResolvedValue(undefined);
    TestBed.configureTestingModule({
      providers: [{ provide: CuttingWordsClient, useValue: { set } }],
    });
    fixture = TestBed.createComponent(CuttingWordsRow);
    fixture.componentRef.setInput('own', own);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('windowOpen', windowOpen);
    fixture.componentRef.setInput('show', show);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }
  const gear = (el: HTMLElement) => el.querySelector<HTMLButtonElement>('button.row__gear')!;
  const sentence = (el: HTMLElement) =>
    el.querySelector('[data-testid="row-sentence"] > span')!.textContent!.trim();
  const flush = async () => {
    await fixture.whenStable();
    fixture.detectChanges();
  };

  afterEach(() =>
    document.querySelectorAll('.cdk-overlay-container').forEach((o) => (o.innerHTML = '')),
  );

  it('says what it is set to with one settings button and no action button', () => {
    const el = setup(bard());
    expect(el.textContent).toContain('Palavras de Interrupção');
    expect(el.textContent).toContain('3 usos');
    expect(sentence(el)).toBe('Pergunta só em ataques');
    expect(el.querySelectorAll('button').length).toBe(1);
    expect(gear(el).getAttribute('aria-label')).toBe('Ajustes de Palavras de Interrupção');
    expect(gear(el).getAttribute('aria-expanded')).toBe('false');
    expect(el.querySelector('.row__why')).toBeNull();
  });

  it.each([
    [CuttingWordsAsk.ALL, true, 'Pergunta em ataques, testes e dano · aliados também'],
    [CuttingWordsAsk.ONLY_ATTACKS, true, 'Pergunta só em ataques · aliados também'],
    [CuttingWordsAsk.NEVER, true, 'Não pergunta'],
    [CuttingWordsAsk.UNSPECIFIED, false, 'Pergunta só em ataques'],
  ])('reads ask %s with allies %s as "%s"', (ask, allies, text) => {
    expect(sentence(setup(bard({}, { ask, allies })))).toBe(text);
  });

  it.each([
    [
      'no use left',
      bard({}, { usesLeft: 0 }),
      'Sem usos de Inspiração de Bardo: nenhuma janela abre até um descanso.',
    ],
    [
      'the reaction used',
      bard({ reactionUsed: true }),
      'Reação usada: nenhuma janela abre até a sua próxima vez.',
    ],
    ['0 PV', bard({ state: CombatantState.DOWN }), 'Brisa está a 0 PV: nenhuma janela abre agora.'],
  ])(
    'goes unavailable with its reason with %s and keeps the settings button live',
    (_n, own, why) => {
      const el = setup(own);
      expect(el.querySelector('.row__why')!.lastChild!.textContent).toBe(why);
      expect(gear(el).getAttribute('aria-disabled')).toBeNull();
      expect(gear(el).getAttribute('aria-describedby')).toBeNull();
      gear(el).click();
      fixture.detectChanges();
      expect(gear(el).getAttribute('aria-expanded')).toBe('true');
    },
  );

  it.each([
    ['no use left', bard({}, { usesLeft: 0 })],
    ['dead', bard({ state: CombatantState.DEAD })],
  ])('draws no uses line with %s', (_n, own) => {
    const el = setup(own);
    expect(el.textContent).not.toMatch(/\d+ usos?/);
    expect(el.querySelector('.row__detail:not(.row__sentence)')).toBeNull();
  });

  it('keeps the uses line at 1 uso and with the reaction used', () => {
    expect(setup(bard({}, { usesLeft: 1 })).textContent).toContain('1 uso');
    TestBed.resetTestingModule();
    expect(setup(bard({ reactionUsed: true })).textContent).toContain('3 usos');
  });

  it('keeps the settings button a 44 px Material outlined button with its aria wiring', () => {
    const el = setup(bard());
    expect(gear(el).classList).toContain('mat-mdc-outlined-button');
    expect(gear(el).getAttribute('aria-expanded')).toBe('false');
    expect(el.querySelector('app-action-row')!.classList).toContain('row--settings');
  });

  it("keeps a dead bard's row with a dashed, aria-disabled button that says why and opens nothing", () => {
    const el = setup(bard({ state: CombatantState.DEAD }));
    const why = el.querySelector('.row__why')!;
    expect(why.lastChild!.textContent).toBe('Brisa morreu: os ajustes não mudam.');
    expect(gear(el).getAttribute('aria-disabled')).toBe('true');
    expect(gear(el).getAttribute('aria-describedby')).toBe(why.id);
    expect(gear(el).classList).toContain('mr-button--off');
    expect(gear(el).classList).toContain('mat-mdc-button-base');
    gear(el).click();
    fixture.detectChanges();
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(gear(el).getAttribute('aria-expanded')).toBe('false');
  });

  it('scrolls the whole row below the app bar when the panel opens, so the row and the panel are both in view', () => {
    const el = setup(bard());
    const scroll = vi.mocked(Element.prototype.scrollIntoView);
    scroll.mockClear();
    document.documentElement.style.setProperty('--mr-app-bar-height', '64px');
    gear(el).click();
    fixture.detectChanges();
    // No layout in the test run: the row reads as under the bar (top 0 < the token's 64 px).
    expect(scroll).toHaveBeenCalledTimes(1);
    expect(scroll.mock.contexts[0]).toBe(el);
    expect(el.style.scrollMarginTop).toBe('var(--mr-app-bar-height)');
    document.documentElement.style.removeProperty('--mr-app-bar-height');
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });

  it('updates the sentence in place and says in a status what the master changed', () => {
    const el = setup(bard());
    const status = el.querySelector('[role="status"]')!;
    expect(status.textContent!.trim()).toBe('');
    fixture.componentRef.setInput('own', bard({}, { allies: true }));
    fixture.detectChanges();
    expect(sentence(el)).toBe('Pergunta só em ataques · aliados também');
    expect(status.textContent!.trim()).toBe(
      'O mestre mudou Palavras de Interrupção: pergunta só em ataques, aliados também.',
    );
    expect(status.classList).toContain('mr-visually-hidden');
  });

  it('opens the dialog named by its title, changes one setting at once and closes with Esc, the focus back on the button', async () => {
    const el = setup(bard());
    gear(el).click();
    fixture.detectChanges();
    const dialog = document.querySelector('[role="dialog"]')!;
    expect(dialog.getAttribute('aria-labelledby')).toBe('cw-title');
    expect(document.getElementById('cw-title')!.textContent).toContain('Palavras de Interrupção');
    expect(gear(el).getAttribute('aria-expanded')).toBe('true');
    const radios = dialog.querySelectorAll<HTMLInputElement>('[role="radiogroup"] input');
    expect(radios.length).toBe(3);
    radios[2].click();
    fixture.detectChanges();
    expect(set).toHaveBeenCalledWith('camp', 'ch1', { ask: CuttingWordsAsk.NEVER });
    expect(sentence(el)).toBe('Não pergunta');
    await flush();
    expect(dialog.querySelector('[role="status"]')!.textContent).toContain('Nunca');
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    fixture.detectChanges();
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(gear(el).getAttribute('aria-expanded')).toBe('false');
    expect(document.activeElement).toBe(gear(el));
  });

  it("draws nothing, and no status region, when it is not the row's place or the character is no bard", () => {
    expect(setup(bard(), false, false).querySelector('app-action-row, [role="status"]')).toBeNull();
    TestBed.resetTestingModule();
    const plain = setup(bard({ cuttingWords: undefined }));
    expect(plain.querySelector('app-action-row, [role="status"]')).toBeNull();
  });

  it("gives its panel the row's width and anchors it on the row's left edge", () => {
    const el = setup(bard());
    // No layout in the test run: the row says its width.
    el.getBoundingClientRect = () => ({ width: 368, top: 0, bottom: 0 }) as DOMRect;
    gear(el).click();
    fixture.detectChanges();
    expect(document.querySelector<HTMLElement>('.cdk-overlay-pane')!.style.width).toBe('368px');
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });

  it('caps the panel to the room under the row, still a panel under it, when even the shortest list does not fit', async () => {
    // No layout in the test run: the sheet says it holds more than the screen has room for.
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(5000);
    const el = setup(bard());
    el.getBoundingClientRect = () => ({ width: 368, top: 0, bottom: 100 }) as DOMRect;
    gear(el).click();
    fixture.detectChanges();
    await flush();
    const panel = document.querySelector<HTMLElement>('.cdk-overlay-pane .cw-panel');
    expect(panel).not.toBeNull();
    expect(document.querySelector('mat-bottom-sheet-container')).toBeNull();
    expect(panel!.style.getPropertyValue('--cw-panel-height')).toBe(
      `${window.innerHeight - 8 - 100 - 4}px`,
    );
    vi.restoreAllMocks();
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });

  describe('on a phone', () => {
    afterEach(() => vi.unstubAllGlobals());

    it('opens a bottom sheet named by its title, not by a label', async () => {
      vi.stubGlobal('matchMedia', (query: string) => ({
        matches: query === PHONE_QUERY,
        media: query,
        addEventListener: () => undefined,
        addListener: () => undefined,
        removeListener: () => undefined,
        removeEventListener: () => undefined,
      }));
      const el = setup(bard());
      gear(el).click();
      fixture.detectChanges();
      await flush();
      const sheet = document.querySelector('mat-bottom-sheet-container')!;
      expect(sheet).not.toBeNull();
      expect(sheet.getAttribute('aria-labelledby')).toBe('cw-title');
      expect(sheet.getAttribute('aria-label')).toBeNull();
      expect(document.getElementById('cw-title')!.textContent).toContain('Palavras de Interrupção');
      expect(gear(el).getAttribute('aria-expanded')).toBe('true');
    });
  });
});
