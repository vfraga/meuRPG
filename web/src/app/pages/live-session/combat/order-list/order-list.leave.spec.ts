import { TestBed } from '@angular/core/testing';
import { create, type MessageInitShape } from '@bufbuild/protobuf';

import {
  CombatantKind,
  EncounterStatus,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { textOf } from '../../../../core/format/text-testing';
import { OrderList } from './order-list';
import { openAllRows } from './order-list-testing';

const player = (id: string, label: string, over = {}) =>
  combatant({ id, label, kind: CombatantKind.PLAYER, characterId: `${id}-c`, ...over });
const wolf = (id: string, label: string, initiative: number) =>
  combatant({ id, label, kind: CombatantKind.CREATURE, ownerCharacterId: 'folha-c', initiative });
const npc = (id: string, label: string, initiative: number) => combatant({ id, label, initiative });
const rows = [
  player('folha', 'Folha', { concentrationSpell: 'spell:conjure-animals', initiative: 18 }),
  wolf('w1', 'Lobo Sombrio 1', 17),
  wolf('w2', 'Lobo Sombrio 2', 17),
  wolf('w3', 'Lobo Sombrio 3', 17),
  npc('g1', 'Goblin 1', 12),
  player('brisa', 'Brisa', { initiative: 10 }),
  player('toren', 'Toren', { initiative: 8 }),
];

const damage = (over: MessageInitShape<typeof PendingDamageSchema>): PendingDamage =>
  create(PendingDamageSchema, { id: 'd', status: PendingDamageStatus.ROLLED, ...over });

describe("OrderList, a player's character leaves the fight (#1662)", () => {
  function setup(over: Parameters<typeof encounter>[0] = {}, pending: PendingDamage[] = []) {
    const fixture = TestBed.createComponent(OrderList);
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: rows, currentCombatantId: 'g1', ...over }),
    );
    fixture.componentRef.setInput('pendingDamages', pending);
    const removed: string[] = [];
    fixture.componentInstance.remove.subscribe((id) => removed.push(id));
    fixture.detectChanges();
    openAllRows(fixture);
    const el = fixture.nativeElement as HTMLElement;
    return { fixture, el, removed };
  }

  const items = () =>
    Array.from(
      document.querySelectorAll<HTMLButtonElement>('.mat-mdc-menu-panel [role="menuitem"]'),
    );

  function ask(s: ReturnType<typeof setup>, id: string): HTMLElement {
    s.el.querySelector<HTMLButtonElement>(`[data-more="${id}"]`)!.click();
    s.fixture.detectChanges();
    const last = items().at(-1)!;
    expect(textOf(last)).toContain('Remover do combate');
    last.click();
    s.fixture.detectChanges();
    return s.el.querySelector<HTMLElement>('[role="alertdialog"]')!;
  }

  const said = (q: HTMLElement) => Array.from(q.querySelectorAll('.ask__text'), textOf);
  const remove = (q: HTMLElement) =>
    Array.from(q.querySelectorAll('button')).find((b) => textOf(b) === 'Remover')!;

  afterEach(() => document.querySelectorAll('.cdk-overlay-container').forEach((n) => n.remove()));

  it('asks who leaves, what goes with them and how to come back', () => {
    const s = setup();
    const q = ask(s, 'toren');
    expect(q.getAttribute('aria-label')).toBe('Remover Toren do combate?');
    expect(said(q)).toEqual([
      'Toren leva os PV e os efeitos.',
      'Para voltar como estava: “Desfazer”. Mais tarde: “Adicionar combatentes”, com nova iniciativa.',
    ]);
    expect(document.activeElement?.textContent?.trim()).toBe('Voltar');
    remove(q).click();
    expect(s.removed).toEqual(['toren']);
  });

  it('counts the creatures and says the concentration and who is next without them all', () => {
    const q = ask(setup({ currentCombatantId: 'folha' }), 'folha');
    expect(q.getAttribute('aria-label')).toBe('Remover Folha e os 3 Lobos Sombrios do combate?');
    expect(said(q).slice(0, 2)).toEqual([
      'Folha leva os PV, os efeitos e a concentração.',
      'O turno passa para o Goblin 1.',
    ]);
  });

  it('says who stays in a joint turn, and the turn does not pass', () => {
    const q = ask(
      setup({ currentCombatantId: 'brisa', turnGroupIds: ['brisa', 'toren'] }),
      'toren',
    );
    expect(said(q)).toContain('Brisa continua na vez.');
    expect(said(q).join(' ')).not.toContain('O turno passa');
  });

  it('waits for a rolled damage that names a creature of the leaver, and says it in place', () => {
    const s = setup();
    const q = ask(s, 'folha');
    const status = q.querySelector('[role="status"]')!;
    s.fixture.componentRef.setInput('pendingDamages', [
      damage({ attackerId: 'g1', targetId: 'w2', amount: 5 }),
    ]);
    s.fixture.detectChanges();
    expect(q.querySelector('[role="status"]')).toBe(status);
    expect(textOf(status.querySelector('strong'))).toBe(
      'Falta aplicar 5 de dano no Lobo Sombrio 2.',
    );
    expect(textOf(status)).toContain('Aplique ou descarte em “Turno” primeiro.');
    const b = remove(q);
    expect(b.getAttribute('aria-disabled')).toBe('true');
    expect(b.classList).toContain('mr-button--off');
    expect(q.querySelector(`#${b.getAttribute('aria-describedby')}`)).not.toBeNull();
    b.click();
    expect(s.removed).toEqual([]);

    // Settled: "Remover" is back on in the same question.
    s.fixture.componentRef.setInput('pendingDamages', []);
    s.fixture.detectChanges();
    expect(q.querySelector('[role="status"]')).toBe(status);
    expect(remove(q)).toBe(b);
    expect(b.getAttribute('aria-disabled')).toBeNull();
    expect(b.classList).not.toContain('mr-button--off');
    b.click();
    expect(s.removed).toEqual(['folha']);
  });

  it('waits for a damage that is still to roll', () => {
    const open = damage({
      attackerId: 'toren',
      targetId: 'g1',
      status: PendingDamageStatus.AWAITING_ROLL,
    });
    const q = ask(setup({}, [open]), 'toren');
    expect(said(q)).toEqual([
      'Falta rolar o dano de Toren no Goblin 1. Role e aplique em “Turno” primeiro.',
    ]);
    // Off from the first drawing: MatButton's own binding must not take the attribute back.
    expect(remove(q).getAttribute('aria-disabled')).toBe('true');
  });

  it.each([
    [PendingDamageStatus.AWAITING_REACTION, false, 'o dano'],
    [PendingDamageStatus.AWAITING_GROUP_SUM, false, 'o dano'],
    [PendingDamageStatus.AWAITING_GROUP_SUM, true, 'a cura'],
  ])(
    'says to resolve a damage that is not to be rolled (%s, healing %s)',
    (status, healing, what) => {
      const open = damage({ attackerId: 'toren', targetId: 'g1', status, healing });
      expect(said(ask(setup({}, [open]), 'toren'))).toEqual([
        `Falta resolver ${what} de Toren no Goblin 1. Resolva em “Turno” primeiro.`,
      ]);
    },
  );

  it('does not keep a defeated member of a joint turn on turn', () => {
    const combatants = rows.map((c) => (c.id === 'g1' ? { ...c, defeated: true } : c));
    const q = ask(
      setup({ combatants, currentCombatantId: 'toren', turnGroupIds: ['g1', 'toren'] }),
      'toren',
    );
    expect(said(q)).toContain('O turno passa para Folha.');
    expect(said(q).join(' ')).not.toContain('na vez');
  });

  it('skips a combatant that has not rolled initiative when it says who is next', () => {
    const combatants = [...rows, player('late', 'Tardio')];
    const q = ask(setup({ combatants, currentCombatantId: 'toren' }), 'toren');
    expect(said(q)).toContain('O turno passa para Folha.');
  });

  it.each([
    ['copies', [npc('a', 'Goblin 1', 5), npc('b', 'Goblin 2', 5)], 'os Goblins'],
    ['two NPCs', [npc('a', 'Goblin 1', 5), npc('b', 'Orc 1', 5)], 'o Goblin 1 e o Orc 1'],
    [
      'a player and an NPC',
      [player('a', 'Brisa', { initiative: 5 }), npc('b', 'Goblin 1', 5)],
      'Brisa e o Goblin 1',
    ],
    [
      'two players',
      [player('a', 'Brisa', { initiative: 5 }), player('b', 'Pensantus', { initiative: 5 })],
      'Brisa e Pensantus',
    ],
  ])('names the next group: %s', (_name, next, words) => {
    const combatants = [player('toren', 'Toren', { initiative: 20 }), ...next];
    const q = ask(setup({ combatants, currentCombatantId: 'toren' }), 'toren');
    expect(said(q)).toContain(`O turno passa para ${words}.`);
  });

  it('keeps the bare question for an NPC', () => {
    const q = ask(setup(), 'g1');
    expect(textOf(q.querySelector('p'))).toBe('Remover Goblin 1 do combate?');
    expect(q.querySelector('app-lose-question')).toBeNull();
  });

  // jsdom has no Material CSS, whose `display: flex` beats `[hidden]`: the class the sheet's rule names is what is checked.
  it.each([
    ['a creature', 'w1', {}],
    ['a character before the fight runs', 'toren', { status: EncounterStatus.SETUP }],
  ])('does not show "Remover do combate" on %s', (_name, id, over) => {
    const s = setup(over);
    s.el.querySelector<HTMLButtonElement>(`[data-more="${id}"]`)!.click();
    s.fixture.detectChanges();
    const item = items().at(-1)!;
    expect(textOf(item)).toContain('Remover do combate');
    expect(item.hidden).toBe(true);
    expect(item.classList).toContain('row__remove');
  });
});
