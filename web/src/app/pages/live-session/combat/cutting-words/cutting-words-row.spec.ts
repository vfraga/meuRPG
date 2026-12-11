import { create } from '@bufbuild/protobuf';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { CuttingWordsAsk } from '../../../../../gen/meurpg/characters/v1/characters_pb';
import {
  CombatantCuttingWordsSchema,
  CombatantSchema,
  CombatantState,
  type Combatant,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CuttingWordsClient } from '../../../../core/characters/cutting-words';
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

  function setup(own: Combatant, windowOpen = false) {
    set = vi.fn().mockResolvedValue(undefined);
    TestBed.configureTestingModule({
      providers: [{ provide: CuttingWordsClient, useValue: { set } }],
    });
    fixture = TestBed.createComponent(CuttingWordsRow);
    fixture.componentRef.setInput('own', own);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('windowOpen', windowOpen);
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
    ['no use left', bard({}, { usesLeft: 0 }), 'Sem usos de Inspiração de Bardo'],
    ['the reaction used', bard({ reactionUsed: true }), 'Reação já usada'],
    ['0 PV', bard({ state: CombatantState.DOWN }), 'Você está com 0 PV'],
  ])(
    'goes unavailable with its reason with %s and keeps the settings button live',
    (_n, own, why) => {
      const el = setup(own);
      expect(el.querySelector('.row__why')!.textContent).toContain(why);
      expect(gear(el).getAttribute('aria-disabled')).toBeNull();
      expect(gear(el).getAttribute('aria-describedby')).toBeNull();
      gear(el).click();
      fixture.detectChanges();
      expect(gear(el).getAttribute('aria-expanded')).toBe('true');
    },
  );

  it("keeps a dead bard's row with a dashed, aria-disabled button that says why and opens nothing", () => {
    const el = setup(bard({ state: CombatantState.DEAD }));
    const why = el.querySelector('.row__why')!;
    expect(why.textContent).toContain('Brisa morreu: os ajustes não mudam.');
    expect(gear(el).getAttribute('aria-disabled')).toBe('true');
    expect(gear(el).getAttribute('aria-describedby')).toBe(why.id);
    expect(gear(el).classList).toContain('row__gear--dead');
    gear(el).click();
    fixture.detectChanges();
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(gear(el).getAttribute('aria-expanded')).toBe('false');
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
});
