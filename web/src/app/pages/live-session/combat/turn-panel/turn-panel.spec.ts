import { TestBed } from '@angular/core/testing';

import { textOf } from '../../../../core/format/text-testing';

import {
  CombatantKind,
  CombatantState,
  ReadiedKind,
  ReadiedStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { create } from '@bufbuild/protobuf';
import { CuttingWordsAsk } from '../../../../../gen/meurpg/characters/v1/characters_pb';
import { CombatantCuttingWordsSchema } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { expectPartWaits } from '../joint-turn/end-part-testing';
import { TurnPanel } from './turn-panel';
import { wolfTurn } from './turn-panel-testing';

/** A phone: no `min-width` query matches, so the page has no rail and the card keeps the whole turn (jsdom answers for 1024px). */
function onPhone() {
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: !query.includes('min-width'),
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
}

describe('TurnPanel', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });
  beforeEach(onPhone);
  const order = [
    combatant({ id: 'brisa', label: 'Brisa', kind: CombatantKind.PLAYER }),
    combatant({ id: 'cap', label: 'Capitão Goblin', state: CombatantState.HURT }),
    combatant({
      id: 'pen',
      label: 'Pensantus',
      kind: CombatantKind.PLAYER,
      mine: true,
      speedFt: 25,
      movementLeftFt: 25,
      speedDft: 250,
      movementLeftDft: 250,
      initiative: 12,
    }),
    combatant({ id: 'g1', label: 'Goblin 1', defeated: true, state: CombatantState.DEFEATED }),
  ];

  function text(over: Parameters<typeof encounter>[0]): HTMLElement {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput('encounter', encounter({ combatants: order, ...over }));
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('in a joint turn says what is still to make before what is left of the part', () => {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        combatants: order,
        currentCombatantId: 'brisa',
        turnGroupIds: ['brisa', 'pen'],
      }),
    );
    fixture.componentRef.setInput('stillToMake', 'Ainda falta 1 raio de Rajada Mística.');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    fixture.detectChanges();
    expect(textOf(el.querySelector('app-end-part .ask__text'))).toContain(
      'Ainda falta 1 raio de Rajada Mística. Ainda sobram',
    );
  });

  it.each([
    ['the banner', false],
    ['the phone card', true],
  ])('in a joint turn %s says the attack still to make', (_, phone) => {
    if (phone) {
      onPhone();
    }
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        combatants: order.map((c) => (c.id === 'pen' ? { ...c, actionUsed: true } : c)),
        currentCombatantId: 'brisa',
        turnGroupIds: ['brisa', 'pen'],
      }),
    );
    fixture.componentRef.setInput('attacksLeft', 1);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    fixture.detectChanges();
    expect(textOf(el.querySelector('app-end-part .ask__text'))).toContain(
      'Ainda falta 1 ataque desta ação.',
    );
    vi.unstubAllGlobals();
  });

  it.each([
    ['the banner', false, 2, 1],
    ['the banner', false, 1, 0],
    ['the phone card', true, 2, 1],
    ['the phone card', true, 1, 0],
  ] as const)(
    'the part on %s waits for the options (phone: %s, %i then %i)',
    (_, phone, before, after) => {
      if (phone) {
        onPhone();
      }
      const fixture = TestBed.createComponent(TurnPanel);
      fixture.componentRef.setInput(
        'encounter',
        encounter({
          combatants: order.map((c) => (c.id === 'pen' ? { ...c, actionUsed: true } : c)),
          currentCombatantId: 'brisa',
          turnGroupIds: ['brisa', 'pen'],
        }),
      );
      expectPartWaits(fixture, 'optionsSettling', [before, after]);
      vi.unstubAllGlobals();
    },
  );

  it('says a spent reaction stays spent until the start of the next turn', () => {
    const spent = order.map((c) => (c.id === 'pen' ? { ...c, reactionUsed: true } : c));
    const el = text({ currentCombatantId: 'cap', combatants: spent });
    expect(el.textContent).toContain('Sua reação: Usada até o começo do seu próximo turno.');
  });

  it('shows the reaction of a living player, and none for a dead one', () => {
    const living = text({ currentCombatantId: 'cap' });
    expect(living.textContent).toContain('Sua reação: Disponível.');
    const dead = [
      ...order.filter((c) => c.id !== 'pen'),
      combatant({
        id: 'pen',
        label: 'Pensantus',
        kind: CombatantKind.PLAYER,
        mine: true,
        state: CombatantState.DEAD,
        defeated: true,
      }),
    ];
    const el = text({ currentCombatantId: 'cap', combatants: dead });
    expect(el.textContent).not.toContain('Sua reação');
    expect(el.textContent).not.toContain('Ataque de oportunidade');
  });

  const readied = (status = ReadiedStatus.WAITING) => ({
    id: 'r1',
    triggerText: 'Quando o zumbi passar pela porta',
    kind: ReadiedKind.ATTACK,
    actionNamePt: 'Espada longa',
    targetCombatantId: 'g1',
    status,
  });

  it('shows the readied action off the turn as a card with no button, and says the reaction is free (#582)', () => {
    const held = order.map((c) => (c.id === 'pen' ? { ...c, readied: readied() } : c));
    const el = text({ currentCombatantId: 'cap', combatants: held as never });
    const card = el.querySelector('app-readied-card')!;
    expect(card).toBeTruthy();
    expect(card.textContent).toContain('Espada longa no Goblin 1');
    expect(card.textContent).toContain('“Quando o zumbi passar pela porta”');
    expect(card.textContent).toContain('Esperando o gatilho · reação livre');
    expect(card.querySelector('button')).toBeNull();
  });

  it('shows no card when the readied action is over (#582)', () => {
    const lost = order.map((c) =>
      c.id === 'pen' ? { ...c, readied: readied(ReadiedStatus.LOST) } : c,
    );
    expect(
      text({ currentCombatantId: 'cap', combatants: lost as never }).querySelector(
        'app-readied-card',
      ),
    ).toBeNull();
    expect(text({ currentCombatantId: 'cap' }).querySelector('app-readied-card')).toBeNull();
  });

  it('names another one on turn and says the player is next', () => {
    const el = text({ currentCombatantId: 'cap' });
    expect(el.querySelector('h2')?.textContent).toBe('Vez do Capitão Goblin');
    expect(el.textContent).toContain('Você é o próximo: depois dele, Pensantus.');
    expect(el.textContent).not.toContain('Mover');
  });

  it('shows state words for NPCs and never numbers', () => {
    const el = text({ currentCombatantId: 'cap' });
    const chips = Array.from(el.querySelectorAll('.chip'), (c) =>
      c.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(chips.join('|')).toContain('Capitão GoblinFerido');
    expect(chips.join('|')).toContain('Goblin 1Derrotado');
    expect(el.textContent).not.toMatch(/PV|\d+ de \d+/);
  });

  it('says "Vez do mestre" when the turn is hidden, with no one highlighted', () => {
    const el = text({ currentCombatantId: '', masterTurn: true });
    expect(el.querySelector('h2')?.textContent).toBe('Vez do mestre');
    expect(el.querySelector('.chip--turn')).toBeNull();
    expect(el.textContent).not.toContain('Você é o próximo');
  });

  it("is the card of the player's own turn: whose it is, who is next, no shapes and no movement tile (they are the first row of 'Ações')", () => {
    const el = text({ currentCombatantId: 'pen' });
    expect(el.querySelector('h2')?.textContent).toBe('Sua vez, Pensantus');
    expect(el.textContent).toContain('em seguida: Brisa');
    // The movement is the row under the map, and "Mover" is not in the card: it is in "O que você pode fazer".
    const buttons = Array.from(el.querySelectorAll('button'), (b) => b.textContent?.trim());
    expect(buttons.some((b) => b?.endsWith('Mover'))).toBe(false);
    expect(buttons.some((b) => b?.endsWith('Encerrar turno'))).toBe(true);
    expect(el.querySelector('.eco')).toBeNull();
  });

  it('asks about the beams still to fire', () => {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: order, currentCombatantId: 'pen' }),
    );
    fixture.componentRef.setInput(
      'stillToMake',
      'Ainda faltam 2 raios de Rajada Mística. Encerrar mesmo?',
    );
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    el.querySelector<HTMLButtonElement>('app-end-turn button')!.click();
    fixture.detectChanges();
    expect(el.querySelector('[role="alertdialog"]')?.textContent).toContain(
      'Ainda faltam 2 raios de Rajada Mística. Encerrar mesmo?',
    );
  });

  it('keeps the order strip in the card, unless the page draws it under the actions on the own turn', () => {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: order, currentCombatantId: 'pen' }),
    );
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('app-order-strip')).not.toBeNull();

    fixture.componentRef.setInput('orderBelow', true);
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('app-order-strip')).toBeNull();

    // Off turn there are no actions under the card, so the strip stays in it.
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: order, currentCombatantId: 'cap' }),
    );
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('app-order-strip')).not.toBeNull();
  });

  it('says the turn waits for an opportunity attack, and what stopped a move short', () => {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: order, currentCombatantId: 'pen' }),
    );
    fixture.componentRef.setInput('waiting', {
      title: 'Esperando a reação do mestre',
      detail: 'Seu movimento já valeu; a sua vez continua quando ele responder.',
    });
    fixture.componentRef.setInput('moveNote', 'Você parou antes: algo bloqueou o caminho.');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const notices = Array.from(el.querySelectorAll('.turn__notice'), (n) =>
      n.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(notices[0]).toContain(
      'Esperando a reação do mestre. Seu movimento já valeu; a sua vez continua quando ele responder.',
    );
    expect(notices[1]).toContain('Você parou antes: algo bloqueou o caminho.');
    expect(el.querySelectorAll('.turn__notice[role="status"]').length).toBe(2);
  });

  it("says the player is blind while looking through the familiar's eyes, and offers no attack (MR-036, E9-04)", () => {
    const blindOrder = order.map((c) =>
      c.id === 'pen' ? { ...c, familiarSightCreatureId: 'nanquim' } : c,
    );
    const el = text({ combatants: blindOrder, currentCombatantId: 'pen' });
    expect(textOf(el.querySelector('[data-testid="familiar-blind"]'))).toBe(
      'visibility_off Cego: para atacar, fale com o mestre.',
    );
    // Without the sight there is no such line.
    expect(
      text({ currentCombatantId: 'pen' }).querySelector('[data-testid="familiar-blind"]'),
    ).toBeNull();
  });

  describe("a bard's Palavras de Interrupção row off turn", () => {
    const words = create(CombatantCuttingWordsSchema, {
      ask: CuttingWordsAsk.ONLY_ATTACKS,
      allies: true,
      usesLeft: 2,
    });
    const asBard = (over: Record<string, unknown> = {}) =>
      order.map((c) => (c.id === 'pen' ? { ...c, cuttingWords: words, ...over } : c));

    it('stands under the reaction line, drawn with the economy mark, a phone having no rail', () => {
      const el = text({ currentCombatantId: 'cap', combatants: asBard() });
      const react = el.querySelector('.turn__react')!;
      expect(react.querySelector('app-economy-mark')).not.toBeNull();
      expect(react.textContent).not.toContain('radio_button_unchecked');
      const row = el.querySelector('app-cutting-words-row')!;
      expect(row.textContent).toContain('Pergunta só em ataques · aliados também');
      expect(react.compareDocumentPosition(row) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    });

    it('is kept for a dead bard and absent for a character without the feature', () => {
      const dead = text({
        currentCombatantId: 'cap',
        combatants: asBard({ state: CombatantState.DEAD, defeated: true }),
      });
      expect(dead.querySelector('app-cutting-words-row')!.textContent).toContain(
        'Pensantus morreu: os ajustes não mudam.',
      );
      const plain = text({ currentCombatantId: 'cap' });
      expect(plain.querySelector('app-cutting-words-row app-action-row')).toBeNull();
    });
  });
});

describe('TurnPanel as a beast (MR-037, E9-11 state 3)', () => {
  it('says the form and what changes (the two reserves and the armor class are on the vitals card)', () => {
    const druid = combatant({
      id: 'sal',
      label: 'Sálvia',
      kind: CombatantKind.PLAYER,
      mine: true,
      speedDft: 400,
      speedFt: 40,
      movementLeftDft: 400,
      movementLeftFt: 40,
      wildShapeBeastKey: 'monster:wolf',
      wildShapeBeastNamePt: 'Lobo',
      wildShapeHitPointsCurrent: 11,
      wildShapeHitPointsMax: 11,
    });
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [druid], currentCombatantId: 'sal' }),
    );
    fixture.componentRef.setInput('hitPointsMax', 38);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const flatText = (n: Element | null) => n?.textContent?.replace(/\s+/g, ' ').trim();
    expect(flatText(el.querySelector('app-form-chip'))).toContain('Na forma de Lobo');
    // The details ("Sem magias · 12,0 m") moved to the form's row in "Ações"; one armor class on the page, the vitals card's.
    expect(el.querySelector('app-wild-band')).toBeNull();
    expect(flatText(el.querySelector('app-form-chip'))).not.toContain('CA');
    expect(el.querySelector('app-wild-pools')).toBeNull();
  });
});

describe('TurnPanel, the wait line (PM-04)', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });
  beforeEach(onPhone);
  const order = [
    combatant({ id: 'cap', label: 'Capitão Goblin' }),
    combatant({ id: 'pen', label: 'Pensantus', kind: CombatantKind.PLAYER, mine: true }),
    combatant({ id: 'brisa', label: 'Brisa', kind: CombatantKind.PLAYER }),
  ];
  const wait = { title: 'Esperando o mestre', detail: 'O turno continua quando ele responder.' };

  function panel(over: Parameters<typeof encounter>[0]) {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput('encounter', encounter({ combatants: order, ...over }));
    fixture.componentRef.setInput('waiting', wait);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('says it, in a status line, in the turn of someone else', () => {
    const el = panel({ currentCombatantId: 'cap' });
    const line = el.querySelector('[data-testid="reaction-wait"]');
    expect(line?.getAttribute('role')).toBe('status');
    expect(line?.textContent?.replace(/\s+/g, ' ')).toContain(
      'Esperando o mestre. O turno continua quando ele responder.',
    );
    expect(line?.tagName.toLowerCase()).toBe('app-master-wait');
    expect(el.querySelector('h2')?.textContent).toBe('Vez do Capitão Goblin');
  });

  it('says it once in the turn of someone else', () => {
    const waits = (el: HTMLElement) =>
      Array.from(el.querySelectorAll('.mr-notice, app-master-wait')).filter((n) =>
        n.textContent?.includes('Esperando o mestre.'),
      ).length;
    expect(waits(panel({ currentCombatantId: 'cap' }))).toBe(1);
    expect(waits(panel({ currentCombatantId: 'brisa' }))).toBe(1);
  });

  it('says it in the player\'s own turn, and "Encerrar turno" stays reachable with the reason', () => {
    const el = panel({ currentCombatantId: 'pen' });
    const status = Array.from(el.querySelectorAll('[role="status"]')).find((s) =>
      s.textContent?.includes('Esperando o mestre.'),
    );
    expect(status).toBeDefined();
    const end = Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
      b.textContent?.includes('Encerrar turno'),
    )!;
    expect(end.getAttribute('aria-disabled')).toBe('true');
    expect(end.getAttribute('aria-describedby')).toBeTruthy();
  });

  it('draws nothing when nothing waits', () => {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: order, currentCombatantId: 'cap' }),
    );
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('[data-testid="reaction-wait"]')).toBeNull();
  });

  it('keeps the condition tags in the card\u2019s second line, and no row of their own when there are none', () => {
    const fixture = TestBed.createComponent(TurnPanel);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        combatants: [
          combatant({ id: 'pen', label: 'Pensantus', kind: CombatantKind.PLAYER, mine: true }),
        ],
        currentCombatantId: 'pen',
      }),
    );
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('.turn__who .turn__states')).not.toBeNull();
    expect(el.querySelector('.turn > .turn__states')).toBeNull();
  });
});

describe('TurnPanel: the own creature squeezed (#973)', () => {
  beforeEach(onPhone);
  afterEach(() => vi.unstubAllGlobals());

  it('shows "Espremido" in the turn of the player, and none of the other effect labels', () => {
    const fixture = TestBed.createComponent(TurnPanel);
    const own = combatant({
      id: 'me',
      label: 'Cinza',
      kind: CombatantKind.PLAYER,
      mine: true,
      effectLabels: [
        { effectId: 'bless', textPt: 'Abençoado' },
        { effectId: 'squeezed', textPt: 'Espremido' },
      ] as never,
    });
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [own], currentCombatantId: 'me', turnGroupIds: ['me'] }),
    );
    fixture.detectChanges();
    const states = (fixture.nativeElement as HTMLElement).querySelector('.turn__states')!;
    expect(states.querySelector('mat-icon')?.textContent).toBe('compress');
    expect(states.textContent).toContain('Espremido');
    expect(states.textContent).not.toContain('Abençoado');
  });
});

describe('TurnPanel: a creature of the player’s on their own turn, on a phone', () => {
  beforeEach(onPhone);
  afterEach(() => vi.unstubAllGlobals());

  it('says a creature’s damage on the own turn and emits it', () => {
    const { el, emitted } = wolfTurn();
    expect(el.querySelector('.turn [data-testid="owed-damage"] p')?.textContent).toContain(
      'Lobo 1: Mordida em Goblin',
    );
    el.querySelector<HTMLButtonElement>('[data-testid="owed-damage"] button')!.click();
    expect(emitted().map((p) => p.id)).toEqual(['c']);
  });
});
