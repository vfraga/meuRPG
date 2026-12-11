// The master's Palavras de Interrupção of a bard: the line of the opened row and the items of the "Mais" menu.
import { TestBed } from '@angular/core/testing';

import { CuttingWordsAsk } from '../../../../../gen/meurpg/characters/v1/characters_pb';
import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CuttingWordsClient } from '../../../../core/characters/cutting-words';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { OrderList } from './order-list';
import { openAllRows } from './order-list-testing';

describe('Palavras de Interrupção in the master order', () => {
  const flat = (n: Element | null | undefined) => n?.textContent?.replace(/\s+/g, ' ').trim();
  const calls: unknown[] = [];
  let fail = false;

  function bard(cw: { ask: CuttingWordsAsk; allies: boolean } | undefined, extra = {}) {
    return combatant({
      id: 'bard',
      label: 'Brisa',
      characterId: 'ch1',
      ...(cw ? { cuttingWords: { ...cw, usesLeft: 3 } } : {}),
      ...extra,
    } as never);
  }

  function mount(b: ReturnType<typeof bard>, windows: unknown[] = []) {
    calls.length = 0;
    fail = false;
    TestBed.configureTestingModule({
      providers: [
        {
          provide: CuttingWordsClient,
          useValue: {
            set: (...a: unknown[]) => {
              calls.push(a);
              return fail ? Promise.reject(new Error('x')) : Promise.resolve();
            },
          },
        },
      ],
    });
    const fixture = TestBed.createComponent(OrderList);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        combatants: [b, combatant({ id: 'gob', label: 'Goblin 1' })],
        currentCombatantId: 'gob',
        reactionWindows: windows,
      } as never),
    );
    fixture.detectChanges();
    openAllRows(fixture);
    return fixture;
  }

  function items(fixture: ReturnType<typeof mount>) {
    (fixture.nativeElement as HTMLElement)
      .querySelector<HTMLButtonElement>('button[aria-label="Mais ações para Brisa"]')!
      .click();
    fixture.detectChanges();
    return Array.from(document.querySelectorAll<HTMLElement>('.mat-mdc-menu-item'));
  }

  const line = (f: ReturnType<typeof mount>) =>
    flat((f.nativeElement as HTMLElement).querySelector('[data-testid="order-cutting-words"]'));

  it('says the settings in a line of the opened row', () => {
    const f = mount(bard({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: true }));
    expect(line(f)).toBe(
      'record_voice_overPalavras de Interrupção: pergunta só em ataques · aliados também',
    );
  });

  it('has no line for a character without the feature', () => {
    const f = mount(bard(undefined));
    expect(line(f)).toBeUndefined();
  });

  it('says "vale na próxima jogada" while a window of the bard is open', () => {
    const f = mount(bard({ ask: CuttingWordsAsk.NEVER, allies: false }), [
      reactionWindow({
        id: 'w',
        reactorId: 'bard',
        prompt: { case: 'cuttingWords', value: {} },
      } as never),
    ]);
    expect(line(f)).toBe(
      'record_voice_overPalavras de Interrupção: não pergunta · vale na próxima jogada',
    );
  });

  it('offers a radio group and a switch, and sends only what changed', async () => {
    const f = mount(bard({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false }));
    const all = items(f);
    const radios = all.filter((i) => i.getAttribute('role') === 'menuitemradio');
    expect(radios.map((i) => flat(i))).toEqual([
      'radio_button_uncheckedEm ataques, testes e dano',
      'radio_button_checkedSó em ataques',
      'radio_button_uncheckedNunca',
    ]);
    expect(radios.map((i) => i.getAttribute('aria-checked'))).toEqual(['false', 'true', 'false']);
    expect(document.querySelector('[role="group"]')?.textContent).toContain(
      'Palavras de Interrupção · Perguntar',
    );
    const box = all.find(
      (i) => i.getAttribute('role') === 'menuitemcheckbox' && flat(i)?.includes('aliados'),
    )!;
    expect(box.getAttribute('aria-checked')).toBe('false');
    radios[0].click();
    box.click();
    radios[1].click(); // already the value: nothing is sent
    await f.whenStable();
    expect(calls).toEqual([
      ['camp', 'ch1', { ask: CuttingWordsAsk.ALL }],
      ['camp', 'ch1', { allies: true }],
    ]);
  });

  it('sends the switch alone', async () => {
    const f = mount(bard({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false }));
    items(f)
      .find((i) => i.getAttribute('role') === 'menuitemcheckbox' && flat(i)?.includes('aliados'))!
      .click();
    await f.whenStable();
    expect(calls).toEqual([['camp', 'ch1', { allies: true }]]);
  });

  it('warns in the row when the call is refused', async () => {
    const f = mount(bard({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false }));
    const all = items(f);
    fail = true;
    all.find((i) => flat(i)?.includes('Nunca'))!.click();
    await f.whenStable();
    f.detectChanges();
    const notice = (f.nativeElement as HTMLElement).querySelector('.mr-notice--warning');
    expect(flat(notice)).toBe(
      'Palavras de Interrupção não mudou. O servidor não respondeu: tente de novo.',
    );
  });

  it('disables the four items of a dead bard and says why', async () => {
    const f = mount(bard({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false }, { state: 8 }));
    const all = items(f).filter(
      (i) =>
        i.getAttribute('role')?.startsWith('menuitem') && i.getAttribute('role') !== 'menuitem',
    );
    expect(all.length).toBe(4);
    expect(all.every((i) => i.getAttribute('aria-disabled') === 'true')).toBe(true);
    expect(document.body.textContent).toContain('Brisa morreu: os ajustes não mudam.');
    all[0].click();
    await f.whenStable();
    expect(calls).toEqual([]);
  });

  it('closes the menu on a tap on an item', async () => {
    const f = mount(bard({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false }));
    items(f)
      .find((i) => i.getAttribute('role') === 'menuitemcheckbox' && flat(i)?.includes('aliados'))!
      .click();
    await f.whenStable();
    f.detectChanges();
    const more = (f.nativeElement as HTMLElement).querySelector(
      'button[aria-label="Mais ações para Brisa"]',
    );
    expect(more?.getAttribute('aria-expanded')).toBe('false');
  });

  it('leaves the rest of a defeated player\'s row as it was: no "Condições", only "Mais"', () => {
    const f = mount(
      bard(
        { ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false },
        { state: 8, kind: CombatantKind.PLAYER, defeated: true },
      ),
    );
    const root = f.nativeElement as HTMLElement;
    expect(root.querySelector<HTMLElement>('button[aria-label="Condições de Brisa"]')?.hidden).toBe(
      true,
    );
    expect(root.querySelector('button[aria-label="Mais ações para Brisa"]')).not.toBeNull();
  });

  it('holds only the Palavras group in a defeated player\'s "Mais" menu', () => {
    const f = mount(
      bard(
        { ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false },
        { state: 8, kind: CombatantKind.PLAYER, defeated: true, parryAsk: true },
      ),
    );
    const labels = items(f).map((i) => flat(i));
    expect(labels.length).toBe(4);
    expect(labels.join('|')).not.toMatch(/condições|cobertura|Aparar|Inspiração/);
  });
});
