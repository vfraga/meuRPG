import { Injectable, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';

import { OpenSessions } from '../../../core/play/open-sessions';
import type { OpenSessionVm } from '../../../core/play/open-sessions.types';
import { CampaignSessions } from './campaign-sessions';
import { GameSessionCard } from './game-session-card';
import {
  GameSessionSource,
  GameSessionVm,
  OpenChoicesVm,
  StartGameSessionResultVm,
} from '../../../core/play/game-session-card.types';
import type { OpenFightVm } from '../../../core/play/session-end-warning';
import { nextTurn, settle } from '../../../../test-settle';
import { endPhone, startPhone } from '../phone-testing';

@Injectable()
class FakeGameSessionSource {
  getCurrentSessionResult: Promise<GameSessionVm | null> = Promise.resolve(null);
  readonly startGameSession = vi.fn();
  readonly endGameSession = vi.fn();
  openChoices: Promise<readonly OpenChoicesVm[]> = Promise.resolve([]);
  readonly openFight = vi.fn((): Promise<OpenFightVm> => Promise.resolve('none'));

  listOpenChoices(): Promise<readonly OpenChoicesVm[]> {
    return this.openChoices;
  }

  listSessions(): Promise<readonly GameSessionVm[]> {
    return this.getCurrentSessionResult.then((open) => (open ? [open] : []));
  }
}

function session(sessionNumber: number, id = `sess-${sessionNumber}`): GameSessionVm {
  return { id, sessionNumber, startedAt: new Date('2026-09-29T12:00:00Z'), endedAt: null };
}

function startResult(sessionNumber: number, lockedSheetCount: number): StartGameSessionResultVm {
  return { session: session(sessionNumber), lockedSheetCount };
}

describe('GameSessionCard', () => {
  let fake: FakeGameSessionSource;
  const polled = signal<readonly OpenSessionVm[]>([]);
  const openSessions = { sessions: polled, refresh: vi.fn(() => Promise.resolve()) };
  const polledSession: OpenSessionVm = {
    sessionId: 'sess-2',
    campaignId: 'camp-1',
    campaignName: 'Mirathel',
    sessionNumber: 2,
    startedAt: new Date('2026-09-29T12:00:00Z'),
    isMaster: false,
  };

  beforeEach(() => {
    openSessions.refresh.mockClear();
    polled.set([]);
    TestBed.configureTestingModule({
      imports: [GameSessionCard],
      providers: [
        provideRouter([]),
        CampaignSessions,
        { provide: GameSessionSource, useClass: FakeGameSessionSource },
        { provide: OpenSessions, useValue: openSessions },
      ],
    });
    fake = TestBed.inject(GameSessionSource) as unknown as FakeGameSessionSource;
  });

  async function render(isMaster = true): Promise<{
    el: HTMLElement;
    fixture: ComponentFixture<GameSessionCard>;
  }> {
    const fixture = TestBed.createComponent(GameSessionCard);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('isMaster', isMaster);
    fixture.detectChanges();
    await fixture.whenStable();
    // The list of sessions comes through the shared store, a few promises deep.
    await nextTurn();
    fixture.detectChanges();
    return { el: fixture.nativeElement as HTMLElement, fixture };
  }

  it('shows "Iniciar sessão" when no session is open', async () => {
    fake.getCurrentSessionResult = Promise.resolve(null);
    const { el } = await render();
    expect(el.textContent).toContain('Iniciar sessão');
    expect(el.textContent).not.toContain('Encerrar sessão');
  });

  it('shows "Sessão N em andamento" and "Encerrar sessão" when one is open', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(3));
    const { el } = await render();
    expect(el.textContent).toContain('Sessão 3 em andamento');
    expect(el.textContent).toContain('Encerrar sessão');
    expect(el.textContent).not.toContain('Iniciar sessão');
  });

  it('starts a session, switches to "em andamento", and shows the locked-sheet count', async () => {
    fake.getCurrentSessionResult = Promise.resolve(null);
    fake.startGameSession.mockResolvedValue(startResult(1, 4));
    const { el, fixture } = await render();

    const button = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Iniciar sessão'),
    ) as HTMLButtonElement;
    button.click();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(fake.startGameSession).toHaveBeenCalledWith('camp-1', expect.any(String));
    expect(el.textContent).toContain('Sessão 1 em andamento');
    expect(el.textContent).toContain('4 fichas travadas.');
  });

  describe('a sheet with choices still open', () => {
    const ilaria: OpenChoicesVm = {
      characterId: 'char-1',
      name: 'Ilaria',
      choices: [
        { kind: 'skills', missing: 1 },
        { kind: 'spellsPrepared', missing: 3 },
      ],
    };

    it('lists the sheets with choices open and asks before starting, without starting', async () => {
      fake.openChoices = Promise.resolve([ilaria]);
      const { el, fixture } = await render();

      buttonNamed(el, 'Iniciar sessão').click();
      await fixture.whenStable();
      fixture.detectChanges();

      expect(el.textContent).toContain('Ilaria: faltam 1 perícia e 3 magias preparadas');
      expect(el.textContent).toContain('Iniciar mesmo assim?');
      expect(fake.startGameSession).not.toHaveBeenCalled();
    });

    it('counts the points an ability score increase still lacks (#1704)', async () => {
      fake.openChoices = Promise.resolve([
        { ...ilaria, choices: [{ kind: 'abilityIncrease', missing: 2 }] },
      ]);
      const { el, fixture } = await render();

      buttonNamed(el, 'Iniciar sessão').click();
      await fixture.whenStable();
      fixture.detectChanges();

      expect(el.textContent).toContain('Ilaria: faltam 2 pontos de incremento de habilidade');
    });

    it('starts when the master confirms', async () => {
      fake.openChoices = Promise.resolve([ilaria]);
      fake.startGameSession.mockResolvedValue(startResult(1, 2));
      const { el, fixture } = await render();

      buttonNamed(el, 'Iniciar sessão').click();
      await fixture.whenStable();
      fixture.detectChanges();
      buttonNamed(el, 'Iniciar mesmo assim').click();
      await fixture.whenStable();
      fixture.detectChanges();

      expect(fake.startGameSession).toHaveBeenCalledTimes(1);
      expect(el.textContent).toContain('Sessão 1 em andamento');
    });

    it('goes back to "Iniciar sessão" when the master cancels', async () => {
      fake.openChoices = Promise.resolve([ilaria]);
      const { el, fixture } = await render();

      buttonNamed(el, 'Iniciar sessão').click();
      await fixture.whenStable();
      fixture.detectChanges();
      buttonNamed(el, 'Cancelar').click();
      fixture.detectChanges();

      expect(fake.startGameSession).not.toHaveBeenCalled();
      expect(el.textContent).not.toContain('Iniciar mesmo assim?');
      expect(buttonNamed(el, 'Iniciar sessão')).toBeTruthy();
    });
  });

  it('says "1 ficha travada." — singular, not "1 fichas travadas." (integrator fix)', async () => {
    fake.getCurrentSessionResult = Promise.resolve(null);
    fake.startGameSession.mockResolvedValue(startResult(1, 1));
    const { el, fixture } = await render();

    const button = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Iniciar sessão'),
    ) as HTMLButtonElement;
    button.click();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(el.textContent).toContain('1 ficha travada.');
    expect(el.textContent).not.toContain('1 fichas travadas.');
  });

  it('says "0 fichas travadas." for zero — plural, still sensible', async () => {
    fake.getCurrentSessionResult = Promise.resolve(null);
    fake.startGameSession.mockResolvedValue(startResult(1, 0));
    const { el, fixture } = await render();

    const button = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Iniciar sessão'),
    ) as HTMLButtonElement;
    button.click();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(el.textContent).toContain('0 fichas travadas.');
  });

  it('shows a clear message when starting fails because one is already open', async () => {
    fake.getCurrentSessionResult = Promise.resolve(null);
    fake.startGameSession.mockRejectedValue(new ConnectError('open', Code.FailedPrecondition));
    const { el, fixture } = await render();

    const button = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Iniciar sessão'),
    ) as HTMLButtonElement;
    button.click();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(el.textContent).toContain('Já existe uma sessão em andamento nesta campanha.');
  });

  it('ends a session (by its id) after the in-place confirmation, and switches back to the "nenhuma sessão" state', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(2, 'sess-2'));
    fake.endGameSession.mockResolvedValue({ ...session(2, 'sess-2'), endedAt: new Date() });
    const { el, fixture } = await render();

    buttonNamed(el, 'Encerrar sessão').click();
    await fixture.whenStable();
    fixture.detectChanges();
    // Can't be undone: it asks first, in place (docs/design/README.md).
    expect(fake.endGameSession).not.toHaveBeenCalled();
    expect(el.textContent).toContain('Encerrar a sessão 2? Ela não reabre depois.');

    buttonNamed(el, 'Confirmar encerramento').click();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(fake.endGameSession).toHaveBeenCalledWith('camp-1', 'sess-2');
    expect(el.textContent).toContain('Nenhuma sessão em andamento');
    // The app bar's "Ao vivo" link goes away now, not at the next poll.
    expect(openSessions.refresh).toHaveBeenCalled();
  });

  it('"Cancelar" goes back to "Encerrar sessão" without ending anything', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(2, 'sess-2'));
    const { el, fixture } = await render();

    buttonNamed(el, 'Encerrar sessão').click();
    await fixture.whenStable();
    fixture.detectChanges();
    buttonNamed(el, 'Cancelar').click();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(fake.endGameSession).not.toHaveBeenCalled();
    expect(el.textContent).not.toContain('Confirmar encerramento');
    expect(el.textContent).toContain('Encerrar sessão');
  });

  it('links "Entrar na sessão" to the session page (E5-09)', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(4));
    const { el } = await render();
    const link = Array.from(el.querySelectorAll('a')).find((a) =>
      a.textContent?.includes('Entrar na sessão'),
    );
    expect(link?.getAttribute('href')).toBe('/campaigns/camp-1/session');
    expect(el.textContent).toContain('Ao vivo');
  });

  it('copies the session link and says "Link copiado"', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(4));
    const writeText = vi.fn(() => Promise.resolve());
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } });
    try {
      const { el, fixture } = await render();
      buttonNamed(el, 'Copiar link da sessão').click();
      await fixture.whenStable();
      fixture.detectChanges();

      expect(writeText).toHaveBeenCalledWith(`${location.origin}/campaigns/camp-1/session`);
      expect(el.textContent).toContain('Link copiado');
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('shows the link in a read-only field when the browser refuses to copy', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(4));
    vi.stubGlobal('navigator', {
      ...navigator,
      clipboard: { writeText: () => Promise.reject(new Error('denied')) },
    });
    try {
      const { el, fixture } = await render();
      buttonNamed(el, 'Copiar link da sessão').click();
      await fixture.whenStable();
      fixture.detectChanges();

      const field = el.querySelector<HTMLInputElement>('input[readonly]');
      expect(field?.value).toBe(`${location.origin}/campaigns/camp-1/session`);
      expect(el.textContent).not.toContain('Link copiado');
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('shows a player the open session with "Entrar na sessão", and nothing to manage', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(3));
    const { el } = await render(false);
    expect(el.textContent).toContain('Sessão 3 em andamento');
    expect(el.textContent).toContain('Entrar na sessão');
    expect(el.textContent).not.toContain('Encerrar sessão');
    expect(el.textContent).not.toContain('Copiar link da sessão');
  });

  it('shows a player nothing at all while no session is open', async () => {
    fake.getCurrentSessionResult = Promise.resolve(null);
    const { el } = await render(false);
    expect(el.textContent?.trim()).toBe('');
    expect(el.classList).toContain('is-empty');
  });

  it('shows a player "Entrar na sessão" when the master starts a session while the page is open', async () => {
    const { el, fixture } = await render(false);
    expect(el.textContent?.trim()).toBe('');

    fake.getCurrentSessionResult = Promise.resolve(session(2));
    polled.set([polledSession]);
    fixture.detectChanges();
    await fixture.whenStable();
    await nextTurn();
    fixture.detectChanges();

    expect(el.textContent).toContain('Entrar na sessão');
  });

  it('takes "Entrar na sessão" from a player when the master ends the session while the page is open', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(2));
    polled.set([polledSession]);
    const { el, fixture } = await render(false);
    expect(el.textContent).toContain('Entrar na sessão');

    fake.getCurrentSessionResult = Promise.resolve(null);
    polled.set([]);
    fixture.detectChanges();
    await fixture.whenStable();
    await nextTurn();
    fixture.detectChanges();

    expect(el.textContent).not.toContain('Entrar na sessão');
  });

  it('sends the same idempotency key when the start is tried again after a failure', async () => {
    fake.getCurrentSessionResult = Promise.resolve(null);
    fake.startGameSession.mockRejectedValueOnce(new ConnectError('down', Code.Unavailable));
    fake.startGameSession.mockResolvedValue(startResult(1, 1));
    const { el, fixture } = await render();

    buttonNamed(el, 'Iniciar sessão').click();
    await fixture.whenStable();
    fixture.detectChanges();
    buttonNamed(el, 'Iniciar sessão').click();
    await fixture.whenStable();

    const [first, retry] = fake.startGameSession.mock.calls.map((c) => c[1] as string);
    expect(retry).toBe(first);
  });

  it('says when the session started as the boards do: "20:12" for today, on one line on a phone', async () => {
    const startedAt = new Date();
    startedAt.setHours(20, 12, 0, 0);
    fake.getCurrentSessionResult = Promise.resolve({ ...session(4), startedAt });
    const desktop = await render();
    expect(
      desktop.el.querySelector('.session__text')?.textContent?.replace(/\s+/g, ' ').trim(),
    ).toBe('Sessão 4 em andamento, desde 20:12.');
  });

  it('lays the master\'s three actions out as the board draws them: "Encerrar sessão", "Copiar link da sessão", "Entrar na sessão"', async () => {
    fake.getCurrentSessionResult = Promise.resolve(session(4));
    const { el } = await render();
    const actions = Array.from(
      el.querySelectorAll('.session__actions > a, .session__actions > button'),
      (a) => a.textContent?.replace(/content_copy/, '').trim(),
    );
    expect(actions).toEqual(['Encerrar sessão', 'Copiar link da sessão', 'Entrar na sessão']);
    // One filled button: "Entrar na sessão".
    expect(el.querySelectorAll('.mat-mdc-unelevated-button')).toHaveLength(1);
  });

  describe('ending the session during a combat (#1626)', () => {
    const running =
      'O combate acaba com a sessão e não volta na próxima. Para dar o XP, encerre antes com "Encerrar combate".';
    const settingUp = 'O combate que você está montando acaba com a sessão e não volta na próxima.';
    const unsure = 'Se houver um combate aberto, ele acaba junto com a sessão.';
    const question = 'Encerrar a sessão 2? Ela não reabre depois.';

    async function ask(open = session(2, 'sess-2')) {
      fake.getCurrentSessionResult = Promise.resolve(open);
      const rendered = await render();
      buttonNamed(rendered.el, 'Encerrar sessão').click();
      await settle(rendered.fixture);
      return rendered;
    }

    function said(el: HTMLElement): string {
      const group = el.querySelector('[role="group"]')!;
      const label = el.querySelector(`#${group.getAttribute('aria-labelledby')}`)!;
      return label.textContent!.replace(/\s+/g, ' ').trim();
    }

    const confirm = (el: HTMLElement) => buttonNamed(el, 'Confirmar encerramento');

    it.each([
      ['a running fight', 'active', `${running} ${question}`],
      ['a fight in setup', 'setup', `${settingUp} ${question}`],
      ['no fight, or an ended one', 'none', question],
    ] as const)("says it first, in the group's name, with %s", async (_name, fight, words) => {
      fake.openFight.mockResolvedValue(fight);
      const { el } = await ask();
      expect(fake.openFight).toHaveBeenCalledWith('camp-1');
      expect(said(el)).toBe(words);
      expect(confirm(el).getAttribute('aria-disabled')).not.toBe('true');
    });

    it('says the unsure sentence when the read of the combat fails, and can be confirmed', async () => {
      fake.openFight.mockRejectedValue(new ConnectError('down', Code.Unavailable));
      fake.endGameSession.mockResolvedValue({ ...session(2, 'sess-2'), endedAt: new Date() });
      const { el, fixture } = await ask();
      expect(said(el)).toBe(`${unsure} ${question}`);
      confirm(el).click();
      await settle(fixture);
      expect(fake.endGameSession).toHaveBeenCalledWith('camp-1', 'sess-2');
    });

    it('opens at once and keeps the confirm waiting until the read answers', async () => {
      let answer!: (fight: OpenFightVm) => void;
      fake.openFight.mockReturnValue(new Promise<OpenFightVm>((resolve) => (answer = resolve)));
      const { el, fixture } = await ask();
      expect(said(el)).toBe(question);
      expect(confirm(el).getAttribute('aria-disabled')).toBe('true');
      expect(document.activeElement).toBe(confirm(el));
      confirm(el).click();
      await settle(fixture);
      expect(fake.endGameSession).not.toHaveBeenCalled();

      answer('active');
      await settle(fixture);
      expect(said(el)).toBe(`${running} ${question}`);
      expect(confirm(el).getAttribute('aria-disabled')).not.toBe('true');
      // A screen reader on the confirm button hears the sentence that arrives.
      expect(el.querySelector('#confirm-end-text [aria-live="polite"]')?.textContent).toBe(running);
    });

    it('ignores the answer of a read asked before "Cancelar"', async () => {
      let first!: (fight: OpenFightVm) => void;
      fake.openFight.mockReturnValueOnce(new Promise<OpenFightVm>((resolve) => (first = resolve)));
      fake.openFight.mockReturnValueOnce(new Promise<OpenFightVm>(() => undefined));
      const { el, fixture } = await ask();
      buttonNamed(el, 'Cancelar').click();
      await settle(fixture);
      buttonNamed(el, 'Encerrar sessão').click();
      await settle(fixture);
      first('active');
      await settle(fixture);
      expect(said(el)).toBe(question);
      expect(confirm(el).getAttribute('aria-disabled')).toBe('true');
    });

    it('ignores the answer of a read asked for another session', async () => {
      let answer!: (fight: OpenFightVm) => void;
      fake.openFight.mockReturnValue(new Promise<OpenFightVm>((resolve) => (answer = resolve)));
      const { el, fixture } = await ask();
      TestBed.inject(CampaignSessions).put(session(3, 'sess-3'));
      TestBed.inject(CampaignSessions).put({ ...session(2, 'sess-2'), endedAt: new Date() });
      await settle(fixture);
      answer('active');
      await settle(fixture);
      expect(el.textContent).not.toContain(running);
    });
  });

  describe('on a phone', () => {
    beforeEach(() => startPhone());
    afterEach(() => endPhone());

    it('says "Sessão 4 desde 20:12", with no "em andamento" and no full stop', async () => {
      const startedAt = new Date();
      startedAt.setHours(20, 12, 0, 0);
      fake.getCurrentSessionResult = Promise.resolve({ ...session(4), startedAt });
      const { el } = await render();
      expect(el.querySelector('.session__text')?.textContent?.replace(/\s+/g, ' ').trim()).toBe(
        'Sessão 4 desde 20:12',
      );
    });

    it('keeps "Entrar na sessão" and a "Mais ações da sessão" menu with the other two', async () => {
      fake.getCurrentSessionResult = Promise.resolve(session(4));
      const { el, fixture } = await render();
      expect(el.textContent).toContain('Sessão 4');
      expect(el.textContent).not.toContain('em andamento');
      expect(el.textContent).not.toContain('Encerrar sessão');
      expect(el.textContent).toContain('Entrar na sessão');

      const more = el.querySelector<HTMLButtonElement>(
        'button[aria-label="Mais ações da sessão"]',
      )!;
      more.click();
      await settle(fixture);
      expect(more.getAttribute('aria-haspopup')).toBe('menu');
      expect(more.getAttribute('aria-expanded')).toBe('true');
      const items = Array.from(document.querySelectorAll('[role="menuitem"]'), (i) =>
        i.textContent?.replace(/content_copy|flag/, '').trim(),
      );
      expect(items).toEqual(['Copiar link da sessão', 'Encerrar sessão']);
    });

    it('closes the menu with Escape and gives the focus back to its button', async () => {
      fake.getCurrentSessionResult = Promise.resolve(session(4));
      const { el, fixture } = await render();
      const more = el.querySelector<HTMLButtonElement>(
        'button[aria-label="Mais ações da sessão"]',
      )!;
      more.focus();
      more.click();
      await settle(fixture);
      const escape = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true });
      // The menu reads the key code, as the CDK does.
      Object.defineProperty(escape, 'keyCode', { value: 27 });
      document.querySelector('[role="menu"]')!.dispatchEvent(escape);
      await settle(fixture);
      expect(document.querySelector('[role="menu"]')).toBeNull();
      expect(document.activeElement).toBe(more);
    });

    it('asks to end the session in place when "Encerrar sessão" is picked from the menu', async () => {
      fake.getCurrentSessionResult = Promise.resolve(session(4));
      const { el, fixture } = await render();
      el.querySelector<HTMLButtonElement>('button[aria-label="Mais ações da sessão"]')!.click();
      await settle(fixture);
      const end = Array.from(document.querySelectorAll<HTMLElement>('[role="menuitem"]')).find(
        (i) => i.textContent?.includes('Encerrar sessão'),
      )!;
      end.click();
      await settle(fixture);
      expect(el.textContent).toContain('Encerrar a sessão 4? Ela não reabre depois.');
      expect(document.activeElement?.textContent).toContain('Confirmar encerramento');
    });

    it('warns of a running combat on the menu road too (#1626)', async () => {
      fake.getCurrentSessionResult = Promise.resolve(session(4));
      fake.openFight.mockResolvedValue('active');
      const { el, fixture } = await render();
      el.querySelector<HTMLButtonElement>('button[aria-label="Mais ações da sessão"]')!.click();
      await settle(fixture);
      Array.from(document.querySelectorAll<HTMLElement>('[role="menuitem"]'))
        .find((i) => i.textContent?.includes('Encerrar sessão'))!
        .click();
      await settle(fixture);
      expect(el.textContent).toContain('O combate acaba com a sessão e não volta na próxima.');
    });
  });
});

function buttonNamed(el: HTMLElement, name: string): HTMLButtonElement {
  return Array.from(el.querySelectorAll('button')).find((b) =>
    b.textContent?.includes(name),
  ) as HTMLButtonElement;
}
