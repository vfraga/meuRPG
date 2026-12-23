import { TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { Subject, of } from 'rxjs';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { SceneState } from '../../../../core/play/scene-state';
import { SceneRollSheet } from '../scene-roll-sheet/scene-roll-sheet';
import { SceneClient } from '../../../../core/play/scene-client';
import {
  FakeSceneClient,
  joinableScene,
  playerScene,
  sceneAction,
  sceneRoll,
} from '../../../../core/play/scene-testing';
import { ScenePlayer } from './scene-player';

describe('ScenePlayer', () => {
  /** The scene's actions with one at no attempts left, as the server sends it after the roll. */
  const exhausted = (id: string) =>
    playerScene().actions.map((a) => (a.id === id ? { ...a, attemptsLeft: 0 } : a));
  function setup(scene = playerScene()) {
    const state = new SceneState(
      () => Promise.resolve(scene),
      () => false,
    );
    state.apply(scene);
    const fixture = TestBed.createComponent(ScenePlayer);
    fixture.componentRef.setInput('campaignId', 'c1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('diceMode', DiceMode.PLAYERS_CHOOSE);
    fixture.componentRef.setInput('dicePreference', DicePreference.APP);
    fixture.detectChanges();
    return { fixture, state, el: fixture.nativeElement as HTMLElement };
  }

  const rows = (el: HTMLElement) => Array.from(el.querySelectorAll<HTMLElement>('.sc__row'));
  const flat = (e: Element | null | undefined) =>
    e?.textContent
      ?.replace(/\u00a0/g, ' ')
      .replace(/\s+/g, ' ')
      .trim();
  /** The words of an element, without its icons' ligature names. */
  const words = (e: Element | null | undefined) => {
    if (!e) {
      return undefined;
    }
    const copy = e.cloneNode(true) as Element;
    copy.querySelectorAll('mat-icon').forEach((i) => i.remove());
    return flat(copy);
  };

  describe('a scene the player may join (C7-06)', () => {
    function entry(failWith: unknown = null) {
      const api = new FakeSceneClient();
      api.failWith = failWith;
      TestBed.configureTestingModule({ providers: [{ provide: SceneClient, useValue: api }] });
      const state = new SceneState(
        () => Promise.resolve(joinableScene()),
        () => false,
      );
      state.apply(joinableScene());
      const fixture = TestBed.createComponent(ScenePlayer);
      fixture.componentRef.setInput('campaignId', 'c1');
      fixture.componentRef.setInput('state', state);
      fixture.componentRef.setInput('diceMode', DiceMode.PLAYERS_CHOOSE);
      fixture.componentRef.setInput('dicePreference', DicePreference.APP);
      fixture.detectChanges();
      const el = fixture.nativeElement as HTMLElement;
      const button = () => el.querySelector('button.sc__join') as HTMLButtonElement | null;
      return { api, state, fixture, el, button };
    }

    it('is a compact card: "Há uma cena aberta", the name, one filled "Entrar na cena", and nothing else of the scene', () => {
      const { el, button } = entry();
      expect(words(el.querySelector('.sc__eyebrow'))).toBe('Há uma cena aberta');
      expect(flat(el.querySelector('h2'))).toBe('A taverna do Javali Cego');
      expect(el.textContent).toContain('Você ainda não está nela. Entre para ver e participar.');
      expect(words(button())).toBe('Entrar na cena');
      expect(el.querySelectorAll('button').length).toBe(1);
      expect(
        el.querySelector('app-stage-player, .sc__list, .sc__row, [role="tablist"]'),
      ).toBeNull();
    });

    it('enters with one call, and the card gives way to the scene, titled "Você entrou na cena"', async () => {
      const { api, el, fixture, button } = entry();
      button()!.click();
      await fixture.whenStable();
      fixture.detectChanges();
      expect(api.calls).toEqual(['join']);
      expect(el.querySelector('button.sc__join')).toBeNull();
      expect(words(el.querySelector('.sc__eyebrow'))).toBe('Você entrou na cena');
      expect(rows(el)).toHaveLength(5);
    });

    it('says why it did not enter, and keeps the button', async () => {
      const { el, fixture, button } = entry(new Error('boom'));
      button()!.click();
      await fixture.whenStable();
      fixture.detectChanges();
      expect(el.querySelector('[role="alert"]')).not.toBeNull();
      expect(button()).not.toBeNull();
      expect(button()!.hasAttribute('disabled')).toBe(false);
    });
  });

  describe('in tabs, on a phone (C7-07)', () => {
    function tabbed(inputs: Record<string, unknown> = {}) {
      const made = setup();
      made.fixture.componentRef.setInput('tabs', true);
      for (const [k, v] of Object.entries(inputs)) {
        made.fixture.componentRef.setInput(k, v);
      }
      made.fixture.detectChanges();
      return made;
    }
    const tabs = (el: HTMLElement) => Array.from(el.querySelectorAll<HTMLElement>('[role="tab"]'));
    const panels = (el: HTMLElement) =>
      Array.from(el.querySelectorAll<HTMLElement>('[role="tabpanel"]'));

    it('keeps "Você entrou na cena" over the title when the player has just entered', () => {
      const made = tabbed();
      made.state.apply(joinableScene());
      made.state.apply(playerScene());
      made.fixture.detectChanges();
      expect(words(made.el.querySelector('.sc__eyebrow'))).toBe('Você entrou na cena');
    });

    it('has "Ações", "Mapa" and "Imagens" with the count, under the title, and no eyebrow', () => {
      const { el } = tabbed({ imagesCount: 2 });
      expect(tabs(el).map((t) => flat(t))).toEqual(['casinoAções', 'mapMapa', 'imageImagens 2']);
      expect(el.querySelector('.sc__eyebrow')).toBeNull();
      expect(el.querySelector('[role="tablist"]')?.getAttribute('aria-label')).toBe(
        'Seções da cena',
      );
    });

    it('has no "Imagens" tab while the master left none', () => {
      const { el } = tabbed({ imagesCount: 0 });
      expect(tabs(el).map((t) => words(t))).toEqual(['Ações', 'Mapa']);
    });

    it('opens on "Ações" (the stage and the rolls), the other panels mounted and hidden', () => {
      const { el } = tabbed({ imagesCount: 1 });
      expect(panels(el).map((p) => p.hasAttribute('hidden'))).toEqual([false, true, true]);
      expect(panels(el)[0].querySelectorAll('.sc__row')).toHaveLength(5);
    });

    it('shows the map panel when "Mapa" is chosen, and the rolls hide but stay', () => {
      const { fixture, el } = tabbed({ imagesCount: 1 });
      tabs(el)[1].click();
      fixture.detectChanges();
      expect(panels(el).map((p) => p.hasAttribute('hidden'))).toEqual([true, false, true]);
      expect(panels(el)[0].querySelectorAll('.sc__row')).toHaveLength(5);
    });

    it('lights "Ações" amber with "1" when a group check waits, in words in its name', () => {
      const { el } = tabbed({ waiting: true });
      const actions = tabs(el)[0];
      expect(actions.querySelector('.tl__badge--wait')?.textContent?.trim()).toBe('1');
      expect(actions.getAttribute('aria-label')).toBe('Ações 1, um teste em grupo espera você');
    });

    it('falls back to "Ações" when the open tab goes (the last image is taken back)', () => {
      const { fixture, el } = tabbed({ imagesCount: 1 });
      tabs(el)[2].click();
      fixture.detectChanges();
      fixture.componentRef.setInput('imagesCount', 0);
      fixture.detectChanges();
      expect(panels(el)[0].hasAttribute('hidden')).toBe(false);
    });

    it('is the plain block (no tabs) when `tabs` is off', () => {
      const { el } = setup();
      expect(el.querySelector('[role="tablist"]')).toBeNull();
      expect(el.querySelector('.sc__eyebrow')).not.toBeNull();
    });
  });

  it('shows nothing while no scene is open', () => {
    const state = new SceneState(
      () => Promise.resolve(null),
      () => false,
    );
    const fixture = TestBed.createComponent(ScenePlayer);
    fixture.componentRef.setInput('campaignId', 'c1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('diceMode', DiceMode.PLAYERS_CHOOSE);
    fixture.componentRef.setInput('dicePreference', DicePreference.APP);
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).textContent?.trim()).toBe('');
  });

  it('shows the title, the description and one row per action with the own bonus and "Rolar"', () => {
    const { el } = setup();
    expect(el.querySelector('h2')?.textContent).toBe('Cena: A\u00a0carroça tombada');
    expect(el.textContent).toContain('Uma carroça de mercador tombada na estrada.');
    expect(rows(el)).toHaveLength(5);
    expect(flat(rows(el)[0])).toContain('Procurar pistas na carroça');
    expect(flat(rows(el)[0])).toContain('+6');
    expect(rows(el).map((r) => r.querySelector('.sc__bonus')?.textContent)).toEqual([
      '+6',
      '+1',
      '+1',
      '+1',
      '+3',
    ]);
    expect(
      rows(el).every((r) =>
        r.querySelector('button')?.getAttribute('aria-label')?.startsWith('Rolar '),
      ),
    ).toBe(true);
    expect(rows(el)[0].querySelector('button')?.getAttribute('aria-label')).toBe(
      'Rolar Procurar pistas na carroça',
    );
    expect(el.textContent).toContain('O mestre vê cada resultado. Você vê só os seus.');
  });

  it('names an action with no name by its check, with the kind under it', () => {
    const { el } = setup();
    expect(rows(el)[3].querySelector('.sc__name')?.textContent).toBe('Percepção');
    expect(rows(el)[3].querySelector('.sc__check')?.textContent).toBe('Perícia');
    expect(rows(el)[4].querySelector('.sc__check')?.textContent).toBe(
      'Teste de resistência de Constituição',
    );
  });

  it('draws no passive line, though the server sends the value (it is not on the board)', () => {
    const { el } = setup();
    expect(el.querySelector('.sc__passive')).toBeNull();
    expect(el.textContent).not.toContain('passiva');
  });

  it('never shows a DC, "passou" or the word "CD"', () => {
    const { el } = setup(playerScene([sceneRoll('r1', 'a1', 'Pensantus', 17)]));
    expect(el.textContent).not.toMatch(/\bCD\b|passou|Passou/);
  });

  it('turns a rolled action into the result and "Rolada", and keeps "Rolar" on the others', () => {
    const roll = sceneRoll('r1', 'a1', 'Pensantus', 17, {
      roll: { diceCount: 1, diceSides: 20, faces: [11], modifier: 6, total: 17 },
    });
    const { el } = setup(playerScene([roll], [], { actions: exhausted('a1') }));
    const first = rows(el)[0];
    expect(first.querySelector('.sc__total')?.textContent).toBe('17');
    expect(flat(first.querySelector('.sc__formula'))).toBe('1d20 (11) + 6 = 17');
    // The result sits where the bonus sits, with the width of "Rolar" kept empty after it.
    expect(first.querySelector('.sc__slot')).not.toBeNull();
    expect(flat(first.querySelector('.sc__done'))).toContain('Rolada');
    expect(first.querySelector('button')).toBeNull();
    expect(first.querySelector('.sc__bonus')).toBeNull();
    expect(
      rows(el)
        .slice(1)
        .every((r) => r.querySelector('button') !== null),
    ).toBe(true);
  });

  it('has no "Rolar" for a player with no living character (no bonus)', () => {
    const scene = playerScene();
    const noBonus = sceneAction('a1', 'Investigação', { name: 'Procurar' });
    const { el } = setup({ ...scene, actions: [noBonus] });
    expect(rows(el)).toHaveLength(1);
    expect(el.querySelector('button')).toBeNull();
  });

  it("opens the roll sheet for the action, with the campaign's dice choice", () => {
    const open = vi.fn(() => ({ afterClosed: () => of(true) }));
    TestBed.overrideProvider(MatDialog, { useValue: { open } });
    const { el } = setup();
    rows(el)[1].querySelector('button')!.click();
    expect(open).toHaveBeenCalledTimes(1);
    const config = (open.mock.calls[0] as unknown[])[1] as {
      data: { action: { id: string }; diceMode: number };
    };
    expect(config.data.action.id).toBe('a2');
    expect(config.data.diceMode).toBe(DiceMode.PLAYERS_CHOOSE);
  });

  it('closes the roll sheet it opened when the block leaves the page (a combat starts) (R2-09)', () => {
    // The roll sheet and another dialog of the page: only the roll sheet is this block's to close.
    const rollSheet = {
      componentInstance: Object.create(SceneRollSheet.prototype) as SceneRollSheet,
      close: vi.fn(),
    };
    const other = { componentInstance: {}, close: vi.fn() };
    const open = vi.fn(() => ({ afterClosed: () => new Subject<boolean>() }));
    TestBed.overrideProvider(MatDialog, { useValue: { open, openDialogs: [rollSheet, other] } });
    const { fixture, el } = setup();
    rows(el)[1].querySelector('button')!.click();
    expect(rollSheet.close).not.toHaveBeenCalled();
    fixture.destroy();
    expect(rollSheet.close).toHaveBeenCalledTimes(1);
    expect(other.close).not.toHaveBeenCalled();
  });

  it('closes nothing on leaving when its roll sheet is already closed', () => {
    const rollSheet = {
      componentInstance: Object.create(SceneRollSheet.prototype) as SceneRollSheet,
      close: vi.fn(),
    };
    const open = vi.fn(() => ({ afterClosed: () => of(true) }));
    TestBed.overrideProvider(MatDialog, { useValue: { open, openDialogs: [rollSheet] } });
    const { fixture, el } = setup();
    rows(el)[1].querySelector('button')!.click();
    fixture.destroy();
    expect(rollSheet.close).not.toHaveBeenCalled();
  });

  describe('the DC and the attempts (E8-13)', () => {
    const roll = (passed?: boolean) =>
      sceneRoll('r1', 'a1', 'Pensantus', 17, {
        passed,
        roll: { diceCount: 1, diceSides: 20, faces: [11], modifier: 6, total: 17 },
      });
    const withActions = (
      change: (a: ReturnType<typeof playerScene>['actions'][number]) => object,
    ) => playerScene().actions.map((a) => ({ ...a, ...change(a) }));
    const tags = (el: HTMLElement) =>
      rows(el).map((r) => words(r.querySelector('.mr-tag')) ?? null);
    const attempts = (el: HTMLElement) =>
      rows(el).map((r) => words(r.querySelector('.sc__attempts')) ?? null);

    it('shows the "CD 12" pill only when the master shows the DC, and only on an action that has one', () => {
      const shown = playerScene([], [], {
        showDc: true,
        actions: withActions((a) => (a.id === 'a1' ? { dc: 12 } : a.id === 'a2' ? { dc: 13 } : {})),
      });
      const { el } = setup(shown);
      expect(tags(el)).toEqual(['CD 12', 'CD 13', null, null, null]);
      // The DC hidden: the server sends 0 and the row shows nothing.
      expect(tags(setup().el)).toEqual([null, null, null, null, null]);
    });

    it('turns the pill into "Passou · CD 12" with a check, or "Não passou · CD 10" with a cross', () => {
      const scene = playerScene(
        [roll(true), sceneRoll('r2', 'a5', 'Pensantus', 7, { passed: false })],
        [],
        {
          showDc: true,
          actions: withActions((a) =>
            a.id === 'a1'
              ? { dc: 12, attemptsLeft: 0 }
              : a.id === 'a5'
                ? { dc: 10, attemptsLeft: 0 }
                : {},
          ),
        },
      );
      const { el } = setup(scene);
      const [first, , , , last] = rows(el);
      expect(words(first.querySelector('.mr-tag'))).toBe('Passou · CD 12');
      expect(first.querySelector('.mr-tag--success mat-icon')?.textContent).toBe('check');
      expect(words(last.querySelector('.mr-tag'))).toBe('Não passou · CD 10');
      expect(last.querySelector('.mr-tag--danger mat-icon')?.textContent).toBe('close');
      // The pill says how it went, so there is no "Rolada" line beside it.
      expect(first.querySelector('.sc__done')).toBeNull();
    });

    it('writes the attempts: "1 tentativa", "Restam 2 de 3 tentativas", "Restam N" over the limit, "Sem mais tentativas", and nothing when unlimited', () => {
      const scene = playerScene([roll()], [], {
        actions: withActions((a) =>
          a.id === 'a1'
            ? { attemptsLeft: 0 }
            : a.id === 'a4'
              ? { attemptsLeft: 2 }
              : a.id === 'a5'
                ? { attemptsLeft: 2 }
                : {},
        ),
      });
      const { el } = setup(scene);
      expect(attempts(el)).toEqual([
        'Sem mais tentativas',
        '1 tentativa',
        null,
        'Restam 2 de 3 tentativas',
        // maxAttempts 1 and a grant: above the limit, so no "de M".
        'Restam 2 tentativas',
      ]);
      expect(rows(el)[1].querySelector('.sc__attempts--left')).toBeNull();
      expect(rows(el)[3].querySelector('.sc__attempts--left')).not.toBeNull();
      expect(rows(el)[0].querySelector('.sc__attempts mat-icon')?.textContent).toBe('block');
    });

    it('keeps "Rolar" on an action with attempts left (and the last result), and drops it at none', () => {
      const scene = playerScene([sceneRoll('r1', 'a4', 'Pensantus', 9)], [], {
        actions: withActions((a) =>
          a.id === 'a4' ? { attemptsLeft: 2 } : a.id === 'a1' ? { attemptsLeft: 0 } : {},
        ),
      });
      const { el } = setup(scene);
      const perception = rows(el)[3];
      expect(perception.querySelector('.sc__total')?.textContent).toBe('9');
      expect(perception.querySelector('button')?.getAttribute('aria-label')).toBe(
        'Rolar Percepção',
      );
      expect(perception.querySelector('.sc__done')).toBeNull();
      expect(rows(el)[0].querySelector('button')).toBeNull();
      // Every row keeps the slot or the button at its end: "Rolar" never moves.
      expect(
        rows(el).every((r) =>
          r.querySelector('.sc__last')?.lastElementChild?.matches('button, .sc__slot'),
        ),
      ).toBe(true);
    });

    it('says "Rolada às 21:14" when it was rolled out of attempts and no pill says how it went', () => {
      const { el } = setup(playerScene([roll()], [], { actions: exhausted('a1') }));
      expect(words(rows(el)[0].querySelector('.sc__done'))).toBe('Rolada às 21:14');
    });

    it('shows the last roll of an unlimited action and still offers "Rolar", with no counter', () => {
      const { el } = setup(playerScene([sceneRoll('r1', 'a3', 'Pensantus', 8)]));
      const row = rows(el)[2];
      expect(row.querySelector('.sc__total')?.textContent).toBe('8');
      expect(row.querySelector('.sc__attempts')).toBeNull();
      expect(row.querySelector('button')).not.toBeNull();
    });
  });

  it('says "Sem rolagem." on the row of a save that failed with no die', () => {
    const roll = sceneRoll('r1', 'a1', 'Pensantus', 0, {
      roll: undefined,
      autoFailed: true,
      autoFailReasonPt: 'Paralisado',
    });
    const { el } = setup({ ...playerScene(), rolls: [roll] });
    expect(flat(rows(el)[0].querySelector('.sc__formula'))).toBe('Sem rolagem.');
    expect(flat(rows(el)[0].querySelector('.sc__total'))).toBe('');
  });
});
