// The master's line of a concentration: the name, the eye and its hint.
import { TestBed } from '@angular/core/testing';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  type Combatant,
  CombatantKind,
  CombatantSide,
  ReadiedKind,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { OrderList } from './order-list';
import { openAllRows } from './order-list-testing';
import type { SendNameSeen } from './row-concentration';

const acolyte = (over: Partial<Combatant> = {}) =>
  combatant({
    id: 'a',
    label: 'Acólito',
    concentrating: true,
    concentrationSpell: 'spell:bless',
    concentrationSpellNamePt: 'Bênção',
    concentrationNameSeen: false,
    ...over,
  } as never);

function setup(c: Combatant, send?: SendNameSeen, others: Combatant[] = []) {
  const fixture = TestBed.createComponent(OrderList);
  const show = (next: Combatant) => {
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [next, ...others], currentCombatantId: next.id }),
    );
    fixture.detectChanges();
  };
  if (send) {
    fixture.componentRef.setInput('nameSeen', send);
  }
  show(c);
  document.body.appendChild(fixture.nativeElement);
  openAllRows(fixture);
  const el = fixture.nativeElement as HTMLElement;
  const eye = () => el.querySelector<HTMLButtonElement>('.eye');
  const hint = () => el.querySelector('.hint')?.textContent?.trim();
  return { fixture, el, eye, hint, show };
}

describe("the master's line of a concentration", () => {
  afterEach(() => document.body.replaceChildren());

  it('draws the eye crossed out, with the hint of a hidden name, when the server says not seen', () => {
    const { el, eye, hint } = setup(acolyte());
    expect(eye()?.getAttribute('aria-label')).toBe('Mostrar Bênção aos jogadores');
    expect(eye()?.textContent?.trim()).toBe('visibility_off');
    expect(eye()?.hasAttribute('aria-pressed')).toBe(false);
    expect(el.querySelector('.row__conc--seen')).toBeNull();
    expect(hint()).toBe('Só você vê o nome da magia.');
    expect(el.querySelector('.hint')?.getAttribute('role')).toBe('status');
  });

  it('draws the eye from what the server says the players read', () => {
    const { el, eye, hint, show } = setup(acolyte({ concentrationNameSeen: true }));
    expect(eye()?.getAttribute('aria-label')).toBe('Esconder Bênção dos jogadores');
    expect(eye()?.textContent?.trim()).toBe('visibility');
    expect(el.querySelector('.row__conc--seen')).not.toBeNull();
    expect(hint()).toBe('Os jogadores veem o nome da magia.');

    show(acolyte({ side: CombatantSide.PARTY, concentrationNameSeen: false }));
    expect(hint()).toBe('Só você vê o nome da magia.');
  });

  it('draws the eye crossed out for an ally whose name the players do not read', () => {
    const { el, eye, hint } = setup(acolyte({ side: CombatantSide.PARTY }));
    expect(eye()?.textContent?.trim()).toBe('visibility_off');
    expect(eye()?.getAttribute('aria-label')).toBe('Mostrar Bênção aos jogadores');
    expect(el.querySelector('.row__conc--seen')).toBeNull();
    expect(hint()).toBe('Só você vê o nome da magia.');
  });

  it('draws the eye crossed out for an ally when the server says nothing of who reads the name', () => {
    const { eye, hint } = setup(
      acolyte({ side: CombatantSide.PARTY, concentrationNameSeen: undefined }),
    );
    expect(eye()?.textContent?.trim()).toBe('visibility_off');
    expect(hint()).toBe('Só você vê o nome da magia.');
  });

  it("says who else reads it for a player's own character", () => {
    const { hint } = setup(
      acolyte({
        kind: CombatantKind.PLAYER,
        side: CombatantSide.PARTY,
        concentrationNameSeen: false,
      }),
    );
    expect(hint()).toBe('Só você e quem conjura veem o nome da magia.');
  });

  it('changes when the server answers, keeps the focus, and sends nothing on a second press', async () => {
    let answer!: () => void;
    const send = vi.fn(() => new Promise<void>((done) => (answer = done)));
    const { fixture, eye, hint, show } = setup(acolyte(), send);
    eye()!.focus();
    eye()!.click();
    fixture.detectChanges();
    expect(send).toHaveBeenCalledWith('a', true);
    expect(eye()?.getAttribute('aria-disabled')).toBe('true');
    expect(eye()?.hasAttribute('disabled')).toBe(false);
    expect(eye()?.classList).toContain('eye--busy');
    expect(eye()?.getAttribute('aria-label')).toBe('Mostrar Bênção aos jogadores');
    expect(hint()).toBe('Só você vê o nome da magia.');
    eye()!.click();
    expect(send).toHaveBeenCalledTimes(1);

    show(acolyte({ concentrationNameSeen: true }));
    answer();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(hint()).toBe('Os jogadores veem o nome da magia.');
    expect(eye()?.getAttribute('aria-disabled')).toBe('false');
    expect(document.activeElement).toBe(eye());
  });

  it.each([
    [
      'no answer',
      new ConnectError('', Code.Unavailable),
      'O que os jogadores veem não mudou. O servidor não respondeu: tente de novo.',
    ],
    [
      'another refusal',
      new ConnectError('', Code.PermissionDenied),
      'Você não pode fazer isso agora.',
    ],
  ])('warns when the change is refused: %s', async (_name, error, words) => {
    const { fixture, el, eye, hint } = setup(acolyte(), () => Promise.reject(error));
    eye()!.click();
    await fixture.whenStable();
    fixture.detectChanges();
    const notice = el.querySelector('[role="alert"]');
    expect(notice?.textContent?.trim()).toBe(words);
    expect(notice?.classList).toContain('mr-notice--warning');
    expect(hint()).toBe('Só você vê o nome da magia.');
  });

  it('does not warn when the combat read again already says what was asked', async () => {
    const view: ReturnType<typeof setup> = setup(acolyte(), () => {
      view.show(acolyte({ concentrationNameSeen: true }));
      return Promise.reject(new ConnectError('', Code.Unavailable));
    });
    view.eye()!.click();
    await view.fixture.whenStable();
    view.fixture.detectChanges();
    expect(view.hint()).toBe('Os jogadores veem o nome da magia.');
    expect(view.el.querySelector('[role="alert"]')).toBeNull();
  });

  it.each([
    ['what the players read changes', { concentrationNameSeen: true }],
    [
      'the concentration is another spell',
      { concentrationSpell: 'spell:bane', concentrationSpellNamePt: 'Perdição' },
    ],
  ])('drops the warning when %s', async (_name, over) => {
    const { fixture, el, eye, show } = setup(acolyte(), () =>
      Promise.reject(new ConnectError('', Code.Unavailable)),
    );
    eye()!.click();
    await fixture.whenStable();
    show(acolyte());
    expect(el.querySelector('[role="alert"]')).not.toBeNull();

    show(acolyte(over));
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it("says who else reads it for a player's creature", () => {
    const { hint } = setup(
      acolyte({
        kind: CombatantKind.CREATURE,
        side: CombatantSide.PARTY,
        ownerCharacterId: 'sc',
        concentrationNameSeen: false,
      }),
    );
    expect(hint()).toBe('Só você e quem conjura veem o nome da magia.');
  });

  it('keeps the eye still while the screen is busy with another change', () => {
    const send = vi.fn(() => Promise.resolve());
    const { fixture, eye } = setup(acolyte(), send);
    fixture.componentRef.setInput('busy', true);
    fixture.detectChanges();
    expect(eye()?.getAttribute('aria-disabled')).toBe('true');
    eye()!.click();
    expect(send).not.toHaveBeenCalled();
  });

  it('dims the eye while the screen is busy with another change, and not otherwise', () => {
    const { fixture, eye } = setup(acolyte());
    expect(eye()?.getAttribute('aria-disabled')).toBe('false');
    expect(eye()?.classList).not.toContain('eye--busy');
    fixture.componentRef.setInput('busy', true);
    fixture.detectChanges();
    expect(eye()?.getAttribute('aria-disabled')).toBe('true');
    expect(eye()?.classList).toContain('eye--busy');
  });

  it('drops the warning on the next press', async () => {
    const send = vi
      .fn<SendNameSeen>()
      .mockRejectedValueOnce(new ConnectError('', Code.Unavailable))
      .mockReturnValue(new Promise<void>(() => undefined));
    const { fixture, el, eye } = setup(acolyte(), send);
    eye()!.click();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(el.querySelector('[role="alert"]')).not.toBeNull();

    eye()!.click();
    fixture.detectChanges();
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it.each([
    ['a hidden combatant', { hidden: true }],
    ['a readied spell', { readied: { kind: ReadiedKind.SPELL } }],
  ])('has no eye and no hint for %s', (_name, over) => {
    const { el, eye, hint } = setup(acolyte(over as never));
    expect(el.querySelector('.row__conc')?.textContent).toContain('Concentração: Bênção');
    expect(eye()).toBeNull();
    expect(hint()).toBeUndefined();
  });

  it('puts what the spell keeps after the eye, then the hint, then the way to lose it', () => {
    const druid = acolyte({
      id: 's',
      label: 'Dandara',
      kind: CombatantKind.PLAYER,
      side: CombatantSide.PARTY,
      characterId: 'sc',
      concentrationSpellNamePt: 'Conjurar Animais',
      concentrationNameSeen: true,
    } as never);
    const wolf = (id: string, label: string) =>
      combatant({
        id,
        label,
        kind: CombatantKind.CREATURE,
        ownerCharacterId: 'sc',
        summonGroupId: 'cast',
        monsterKey: 'monster:dire-wolf',
        monsterNamePt: 'Lobo atroz',
      });
    const { el } = setup(druid, undefined, [
      wolf('w1', 'Lobo atroz 1'),
      wolf('w2', 'Lobo atroz 2'),
    ]);
    const block = el.querySelector('.row__holding')!;
    const text = block.textContent!.replace(/\s+/g, ' ');
    expect(text).toMatch(
      /Conjurar Animais ?visibility · 2 Lobos atrozes ?Os jogadores veem o nome da magia\. ?Perdeu a concentração/,
    );
  });
});
