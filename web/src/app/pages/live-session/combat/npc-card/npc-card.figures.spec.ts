import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import {
  AttackOutcome,
  GetTurnOptionsResponseSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  AttackSchema,
  DamageFigureKind,
  DamageFigureSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { settle } from '../../../../../test-settle';
import { NpcCard } from './npc-card';

const figure = (kind: DamageFigureKind, damage: string) =>
  create(DamageFigureSchema, { kind, damage });
const first = figure(DamageFigureKind.UNSPECIFIED, '1d8+2');
const two = figure(DamageFigureKind.TWO_HANDS, '1d10+2');
const sword = {
  key: 'sword',
  namePt: 'Espada longa',
  attackBonus: 4,
  damage: '1d8+2',
  damageTypePt: 'cortante',
  rangeFt: 5,
};
const choosable = { ...sword, figures: [first, two], figureInForce: first };

const options = (attacks: Record<string, unknown>[]) =>
  create(GetTurnOptionsResponseSchema, {
    options: {
      attacks: attacks.map((a) => ({
        enabled: true,
        attack: create(AttackSchema, { ...a, thrown: false }),
      })),
    },
    attackTargets: attacks.map((a) => ({
      attackKey: a['key'] as string,
      targets: [{ combatantId: 't', label: 'Vex', thrownFigure: a['thrown'] === true }],
    })),
  });

function render(attacks: Record<string, unknown>[]) {
  TestBed.resetTestingModule();
  const e = encounter({ combatants: [combatant({ id: 'npc', label: 'Wight' })] });
  const rollAttack = vi.fn(async (..._: unknown[]) => ({
    roll: { outcome: AttackOutcome.MISS, targetId: 't' },
    encounter: e,
  }));
  TestBed.configureTestingModule({
    providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
  });
  const fixture = TestBed.createComponent(NpcCard);
  fixture.componentRef.setInput('campaignId', 'c');
  fixture.componentRef.setInput('encounter', e);
  fixture.componentRef.setInput('subject', e.combatants[0]);
  const state = new CombatState();
  state.apply(e);
  fixture.componentRef.setInput('state', state);
  fixture.componentRef.setInput('options', options(attacks));
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const plain = (n: Element | null | undefined) =>
    (n?.textContent ?? '').replace(/\u00a0/g, ' ').trim();
  const strip = () => el.querySelector('app-attack-figure [role="radiogroup"]');
  const chips = () =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('app-attack-figure [role="radio"]'));
  const roll = async () => {
    await (fixture.componentInstance as unknown as { rollApp(): Promise<void> }).rollApp();
    await settle(fixture);
  };
  const give = (next: Record<string, unknown>[]) => {
    fixture.componentRef.setInput('options', options(next));
    fixture.detectChanges();
  };
  const choose = (key: string) => {
    (fixture.componentInstance as unknown as { pickAttack(k: string): void }).pickAttack(key);
    fixture.detectChanges();
  };
  const tap = (i: number) => {
    chips()[i].click();
    fixture.detectChanges();
  };
  const checked = () => chips().map((c) => c.getAttribute('aria-checked'));
  const detail = () => plain(el.querySelector('.atk__detail'));
  return { fixture, el, plain, strip, chips, roll, rollAttack, give, choose, tap, checked, detail };
}

/** The `effects` of a `rollAttack` call. */
const effectsOf = (call: unknown[]) => call[11] as { figure?: DamageFigureKind } | undefined;

describe('NpcCard: the damage figure of the chosen attack', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('asks nothing of an attack with one figure', async () => {
    const t = render([sword]);
    expect(t.strip()).toBeNull();
    await t.roll();
    expect(effectsOf(t.rollAttack.mock.calls[0])?.figure).toBeUndefined();
  });

  it('says under the list that the text says more, outside the radio row', () => {
    const t = render([{ ...sword, textSaysMore: true }]);
    const note = t.el.querySelector('app-attack-says-more')!;
    expect(t.plain(note)).toContain('O texto diz algo que o app não calcula: leia o lembrete.');
    expect(note.closest('[role="radiogroup"]')).toBeNull();
    expect(render([sword]).el.querySelector('app-attack-says-more')).toBeNull();
  });

  it('offers the grip in a strip, the first the default, and the row says its dice', async () => {
    const t = render([choosable]);
    expect(t.strip()!.getAttribute('aria-label')).toBe('Como o Wight segura a Espada longa');
    expect(t.chips().map((c) => t.plain(c).replace('check', ''))).toEqual([
      'Uma mão · 1d8 + 2',
      'Duas mãos · 1d10 + 2',
    ]);
    expect(t.chips()[0].getAttribute('aria-checked')).toBe('true');

    t.chips()[1].click();
    t.fixture.detectChanges();
    expect(t.rollAttack).not.toHaveBeenCalled();
    expect(t.plain(t.el.querySelector('.atk__detail'))).toContain('1d10 + 2 cortante');
    await t.roll();
    expect(effectsOf(t.rollAttack.mock.calls[0])?.figure).toBe(DamageFigureKind.TWO_HANDS);
  });

  it('sends nothing without a tap, and shows the choice the server kept', async () => {
    const t = render([choosable]);
    await t.roll();
    expect(effectsOf(t.rollAttack.mock.calls[0])?.figure).toBeUndefined();
    t.give([{ ...choosable, figureInForce: two }]);
    expect(t.checked()).toEqual(['false', 'true']);
    expect(t.detail()).toContain('1d10 + 2 cortante');
  });

  it('drops a tap for good once the roll is answered, or the figure of the server changes', async () => {
    const t = render([choosable]);
    t.tap(1);
    await t.roll();
    await t.roll();
    expect(effectsOf(t.rollAttack.mock.calls[1])?.figure).toBeUndefined();

    t.tap(1);
    t.give([{ ...choosable, figureInForce: two }]);
    t.give([choosable]);
    expect(t.checked()).toEqual(['true', 'false']);
    await t.roll();
    expect(effectsOf(t.rollAttack.mock.calls[2])?.figure).toBeUndefined();
  });

  it('keeps a size for every attack of the creature that has it, a grip for its own', async () => {
    const big = figure(DamageFigureKind.ENLARGED, '2d8+2');
    const size = (key: string) => ({
      ...sword,
      key,
      figures: [first, big],
      figureInForce: first,
    });
    const t = render([size('pick'), size('javelin')]);
    t.tap(1);
    t.choose('javelin');
    expect(t.checked()).toEqual(['false', 'true']);
    expect(Array.from(t.el.querySelectorAll('.atk__detail')).map((d) => t.plain(d))).toEqual([
      expect.stringContaining('2d8 + 2'),
      expect.stringContaining('2d8 + 2'),
    ]);
    await t.roll();
    expect(effectsOf(t.rollAttack.mock.calls[0])?.figure).toBe(DamageFigureKind.ENLARGED);

    const g = render([choosable, { ...choosable, key: 'spear' }]);
    g.tap(1);
    g.choose('spear');
    expect(g.checked()).toEqual(['true', 'false']);
  });

  it('says the dice of a throw for a marked target, and keeps the grip', () => {
    const thrown = figure(DamageFigureKind.THROWN, '1d8+2');
    const spear = { ...choosable, figureInForce: two, appFigure: thrown };
    const t = render([{ ...spear, thrown: true }]);
    expect(t.detail()).toContain('1d8 + 2 cortante');
    expect(t.checked()).toEqual(['false', 'true']);
    expect(t.plain(t.el.querySelector('app-attack-figure .fig__pick'))).toContain(
      'Arremessada: 1d8 + 2 no lugar de 1d10 + 2.',
    );
    t.give([spear]);
    expect(t.el.querySelector('app-attack-figure .fig__pick')).toBeNull();
    expect(t.detail()).toContain('1d10 + 2 cortante');
  });

  it('words the form', () => {
    const t = render([
      {
        ...sword,
        figures: [first, figure(DamageFigureKind.SMALL_OR_MEDIUM_FORM, '1d10+4')],
        figureInForce: first,
      },
    ]);
    expect(t.strip()!.getAttribute('aria-label')).toBe('Forma do Wight');
    expect(t.chips().map((c) => t.plain(c).replace('check', ''))).toEqual([
      'Forma grande · 1d8 + 2',
      'Forma pequena ou média · 1d10 + 4',
    ]);
  });

  it('words the size', () => {
    const t = render([
      {
        ...sword,
        figures: [first, figure(DamageFigureKind.ENLARGED, '2d8+2')],
        figureInForce: first,
      },
    ]);
    expect(t.chips().map((c) => t.plain(c).replace('check', ''))).toEqual([
      'Tamanho normal · 1d8 + 2',
      'Aumentado · 2d8 + 2',
    ]);
    expect(t.strip()!.getAttribute('aria-label')).toBe('Tamanho do Wight');
  });

  it('says the pick of the app for a swarm only while it counts', () => {
    const bites = { ...sword, namePt: 'Mordidas', damage: '2d6', damageTypePt: 'perfurante' };
    const half = figure(DamageFigureKind.HALF_HIT_POINTS, '1d6');
    const whole = figure(DamageFigureKind.UNSPECIFIED, '2d6');
    const t = render([{ ...bites, figureInForce: whole, appFigure: whole }]);
    const line = () => t.plain(t.el.querySelector('app-attack-figure .fig__pick'));
    expect(line()).toBe('');
    t.fixture.componentRef.setInput(
      'options',
      options([{ ...bites, figureInForce: half, appFigure: half }]),
    );
    t.fixture.detectChanges();
    expect(line()).toContain('Com metade dos PV ou menos: 1d6 no lugar de 2d6.');
    expect(t.plain(t.el.querySelector('.atk__detail'))).toContain('1d6 perfurante');
    expect(t.strip()).toBeNull();
  });
});
