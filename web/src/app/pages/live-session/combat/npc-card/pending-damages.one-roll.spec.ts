import { OverlayContainer } from '@angular/cdk/overlay';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { TestBed } from '@angular/core/testing';
import { onTestFinished } from 'vitest';

import {
  CombatantKind,
  PendingDamageSchema,
  PendingDamageStatus,
  ReactionKind,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { DamageStepKind } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { pendingNote } from '../../../../core/combat/attack-flow';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { PendingDamages } from './pending-damages';

const hp = { hitPointsCurrent: 33, hitPointsMax: 33, hitPointsTemporary: 0 };
const enc = encounter({
  currentCombatantId: 'ogro',
  combatants: [
    combatant({ id: 'ogro', label: 'Ogro' }),
    combatant({ id: 'brisa', label: 'Brisa', kind: CombatantKind.PLAYER, ...hp } as never),
    combatant({ id: 'folha', label: 'Folha', kind: CombatantKind.PLAYER, ...hp } as never),
    combatant({ id: 'toren', label: 'Toren', kind: CombatantKind.PLAYER, ...hp } as never),
    combatant({ id: 'gob', label: 'Goblin 1', ...hp } as never),
  ],
} as never);

const damage = (id: string, targetId: string, over: object = {}) =>
  create(PendingDamageSchema, {
    id,
    targetId,
    attackerId: 'ogro',
    attackKey: 'spell:cone-of-cold',
    actionNamePt: 'Cone de Frio',
    castId: 'cone',
    damageTypeKey: 'damage-type:cold',
    damageTypePt: 'frio',
    diceCount: 8,
    diceSides: 8,
    status: PendingDamageStatus.ROLLED,
    roll: { diceCount: 8, diceSides: 8, faces: [6, 3, 8, 5, 2, 7, 4, 4], total: 39 },
    amount: 39,
    ...over,
  } as never);

const resisted = {
  half: true,
  amount: 19,
  amountAfterSteps: 9,
  steps: [{ labelPt: 'Resistência a frio (draconato)', before: 19, after: 9 }],
};
const cone = () => [
  damage('t', 'toren', resisted),
  damage('b', 'brisa'),
  damage('f', 'folha', { half: true, amount: 19 }),
];

describe('PendingDamages: one card for one roll', () => {
  const api = { rollDamage: vi.fn(), applyDamage: vi.fn(), discardDamage: vi.fn() };

  beforeEach(() => {
    api.rollDamage.mockReset();
    api.applyDamage.mockReset();
    api.discardDamage.mockReset();
  });

  function setup(pendings: unknown[]) {
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient(api) }],
    });
    const fixture = TestBed.createComponent(PendingDamages);
    let list = pendings as ReturnType<typeof damage>[];
    const set = (next: ReturnType<typeof damage>[]) => {
      list = next;
      fixture.componentRef.setInput('pendings', list);
    };
    set(list);
    fixture.componentRef.setInput('encounter', enc);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('state', new CombatState());
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const overlay = TestBed.inject(OverlayContainer).getContainerElement();
    const flat = (n: Element) => n.textContent!.replace(/\s+/g, ' ').trim();
    const settle = async () => {
      await fixture.whenStable();
      fixture.detectChanges();
      await fixture.whenStable();
    };
    const button = (name: string, root: Element = el) =>
      Array.from(root.querySelectorAll('button')).find((b) => flat(b).includes(name))!;
    const emitted = vi.fn();
    fixture.componentInstance.settledNote.subscribe(emitted);
    return {
      emitted,
      setEncounter: (e: typeof enc) => fixture.componentRef.setInput('encounter', e),
      el,
      overlay,
      settle,
      button,
      text: () => flat(el),
      cards: () => Array.from(el.querySelectorAll('.dmg')),
      rows: () => Array.from(el.querySelectorAll('.who > li')).map(flat),
      more: (id: string) => el.querySelector<HTMLButtonElement>(`[data-row-menu="${id}"]`)!,
      /** The server's answer: the damage of `id` leaves the list. */
      answers: (mock: { mockImplementation: (f: (...args: string[]) => unknown) => unknown }) =>
        mock.mockImplementation(async (_c, _e, id) => {
          const gone = list.find((p) => p.id === id)!;
          set(list.filter((p) => p.id !== id));
          return { encounter: enc, pending: gone, cast: [] };
        }),
      set,
    };
  }

  it('shows one card with a row for each target, in the order of the fight, the half counted once', () => {
    const s = setup(cone());
    expect(s.cards()).toHaveLength(1);
    expect(s.text()).toContain('Cone de Frio do Ogro');
    expect(s.text()).toContain('= 39 de frio');
    expect(s.button('Aplicar nos 3')).toBeTruthy();
    const [brisa, folha, toren] = s.rows();
    expect(brisa).toContain('Brisa · dano inteiro');
    expect(brisa).toContain('33 de 33 PV, depois 0');
    expect(brisa).toContain('39');
    expect(folha).toContain('Folha · metade');
    expect(folha).toContain('33 de 33 PV, depois 14');
    expect(toren).toContain('Resistência a frio (draconato): 19 → 9');
    expect(toren).toContain('33 de 33 PV, depois 24');
  });

  it('gives two cards to two damage types of one cast, each with its dice and who takes what', () => {
    const ice = (id: string, target: string, type: string, count: number, sides: number) =>
      damage(id, target, {
        castId: 'storm',
        actionNamePt: 'Tempestade de Gelo',
        attackerId: 'folha',
        damageTypeKey: type,
        damageTypePt: type === 'damage-type:cold' ? 'frio' : 'concussão',
        diceCount: count,
        diceSides: sides,
        status: PendingDamageStatus.AWAITING_ROLL,
        half: target === 'toren',
        roll: undefined,
        amount: 0,
      });
    const s = setup(
      ['brisa', 'toren'].flatMap((t) => [
        ice(`${t}-b`, t, 'damage-type:bludgeoning', 2, 8),
        ice(`${t}-c`, t, 'damage-type:cold', 4, 6),
      ]),
    );
    const [bludgeoning, cold] = s.cards().map((c) => c.textContent!.replace(/\s+/g, ' '));
    expect(s.cards()).toHaveLength(2);
    expect(bludgeoning).toContain('Tempestade de Gelo de Folha');
    expect(bludgeoning).toContain('2d8 de concussão');
    expect(cold).toContain('4d6 de frio');
    expect(cold).toContain('uma rolagem só, para os 2');
    expect(cold).toContain('Dano inteiroBrisa');
    expect(cold).toContain('MetadeToren');
  });

  it('rolls once, and ends in one line when the roll lands on creatures of the master alone', async () => {
    const waiting = { status: PendingDamageStatus.AWAITING_ROLL, roll: undefined, amount: 0 };
    const s = setup([damage('g', 'gob', waiting), damage('o', 'ogro', waiting)]);
    const landed = (id: string, target: string) =>
      damage(id, target, { status: PendingDamageStatus.APPLIED });
    api.rollDamage.mockImplementation(async () => {
      s.set([]);
      return { encounter: enc, pending: landed('o', 'ogro'), cast: [landed('g', 'gob')] };
    });
    s.button('Rolar dano').click();
    await s.settle();
    expect(api.rollDamage).toHaveBeenCalledTimes(1);
    expect(s.cards()).toHaveLength(0);
    expect(s.text()).toContain('Dano aplicado em Ogro e Goblin 1.');
  });

  it('applies in the order of the fight, once for a double press, and stops at a failure', async () => {
    const s = setup(cone());
    const [card, toren] = [s.cards()[0], s.more('t')];
    s.answers(api.applyDamage);
    const answer = api.applyDamage.getMockImplementation() as (...args: unknown[]) => void;
    api.applyDamage.mockImplementationOnce(answer);
    api.applyDamage.mockImplementationOnce(async () => {
      throw new ConnectError('no', Code.Internal);
    });
    const all = s.button('Aplicar nos 3');
    all.click();
    all.click();
    await s.settle();
    expect(api.applyDamage.mock.calls.map((c) => c[2])).toEqual(['b', 'f']);
    expect(s.cards()[0]).toBe(card);
    expect(s.more('t')).toBe(toren);
    expect(s.rows()[0]).toContain('39 aplicado');
    expect(s.el.querySelector('.dmg [role=alert]')).toBeTruthy();
    expect(s.button('Aplicar nos outros 2')).toBeTruthy();
    s.button('Aplicar nos outros 2').click();
    await s.settle();
    expect(api.applyDamage.mock.calls.map((c) => c[2])).toEqual(['b', 'f', 'f', 't']);
    expect(s.cards()).toHaveLength(0);
    expect(s.text()).toContain('Dano aplicado em Brisa, Folha e Toren.');
  });

  it('applies one from its row, keeps the card for the one left and moves the focus', async () => {
    const s = setup([damage('b', 'brisa'), damage('f', 'folha')]);
    const card = s.cards()[0];
    s.answers(api.applyDamage);
    s.more('b').click();
    await s.settle();
    s.button('Aplicar só em Brisa', s.overlay).click();
    await s.settle();
    await s.settle();
    expect(s.cards()[0]).toBe(card);
    expect(s.rows()[0]).toContain('39 aplicado');
    expect(s.button('Aplicar em Folha')).toBeTruthy();
    expect(document.activeElement).toBe(s.more('f'));
  });

  it('asks in place before it applies the damage to nobody', async () => {
    const s = setup(cone());
    s.answers(api.discardDamage);
    s.el.querySelector<HTMLButtonElement>('[aria-label="Mais ações de Cone de Frio"]')!.click();
    await s.settle();
    s.button('Não aplicar em ninguém', s.overlay).click();
    await s.settle();
    expect(s.text()).toContain('Descartar o dano em 3?');
    expect(api.discardDamage).not.toHaveBeenCalled();
    s.button('Descartar').click();
    await s.settle();
    expect(api.discardDamage.mock.calls.map((c) => c[2])).toEqual(['b', 'f', 't']);
    expect(s.text()).toContain('Dano não aplicado.');
  });

  it('groups the breath of a creature, and heals with the words of a healing', () => {
    const breath = (id: string, target: string) =>
      damage(id, target, { attackKey: 'monster:red-dragon#breath', actionNamePt: 'Sopro de Fogo' });
    const s = setup([breath('b', 'brisa'), breath('f', 'folha')]);
    expect(s.cards()).toHaveLength(1);
    expect(s.text()).toContain('Sopro de Fogo do Ogro');
    const heal = {
      healing: true,
      status: PendingDamageStatus.AWAITING_ROLL,
      roll: undefined,
      damageTypeKey: '',
      damageTypePt: '',
    };
    s.set([damage('b', 'brisa', heal), damage('f', 'folha', heal)]);
    TestBed.tick();
    expect(s.button('Rolar cura')).toBeTruthy();
    expect(s.text()).toContain('CuraBrisa e Folha');
  });

  it('keeps apart the damages rolled apart, each titled with its target, and one target as today', () => {
    const dart = (id: string, target: string) =>
      damage(id, target, {
        castId: '',
        attackerId: 'folha',
        actionNamePt: 'Mísseis Mágicos',
        status: PendingDamageStatus.AWAITING_ROLL,
        roll: undefined,
      });
    const s = setup([dart('b', 'brisa'), dart('t', 'toren')]);
    expect(s.cards()).toHaveLength(2);
    expect(s.text()).toContain('Mísseis Mágicos de Folha em Brisa');
    expect(s.text()).toContain('Mísseis Mágicos de Folha em Toren');
    s.set([damage('b', 'brisa')]);
    TestBed.tick();
    expect(s.text()).toContain('Cone de Frio do Ogro em Brisa');
    expect(s.button('Aplicar 39 de dano')).toBeTruthy();
  });

  const waiting = { status: PendingDamageStatus.AWAITING_ROLL, roll: undefined, amount: 0 };
  const line = (s: ReturnType<typeof setup>) => s.el.querySelector<HTMLElement>('.settled');
  const live = (s: ReturnType<typeof setup>) =>
    s.el.querySelector('span[role=status]')!.textContent!.trim();

  /** Presses a button and reads the answer: the menu's items are in the overlay. */
  async function press(s: ReturnType<typeof setup>, b: HTMLElement) {
    b.click();
    await s.settle();
    await s.settle();
  }

  it('lets a damage that waits again leave the done ones, and names only who was applied', async () => {
    const s = setup(cone());
    s.answers(api.applyDamage);
    await press(s, s.button('Aplicar nos 3'));
    s.set([damage('f', 'folha'), damage('t', 'toren')]); // "Desfazer" twice
    await s.settle();
    expect(line(s)).toBeNull();
    await press(s, s.more('f'));
    await press(s, s.button('Aplicar só em Folha', s.overlay));
    expect(s.text()).not.toContain('aplicado em');
    expect(s.rows()).toHaveLength(2);
    expect(document.activeElement).toBe(s.more('t'));
    await press(s, s.button('Aplicar em Toren'));
    expect(line(s)!.textContent).toContain('Dano aplicado em Folha e Toren.');
  });

  it('finishes when no damage waits, whoever else left, and focuses only rows that exist', async () => {
    const s = setup([
      damage('g', 'gob', waiting),
      damage('b', 'brisa', waiting),
      damage('f', 'folha', waiting),
    ]);
    s.set([damage('b', 'brisa'), damage('f', 'folha')]); // the player rolled; the goblin took it
    await s.settle();
    s.answers(api.applyDamage);
    await press(s, s.more('f'));
    await press(s, s.button('Aplicar só em Folha', s.overlay));
    expect(document.activeElement).toBe(s.more('b'));
    await press(s, s.button('Aplicar em Brisa'));
    expect(line(s)!.textContent).toContain('Dano aplicado em Brisa e Folha.');
    expect(s.text()).not.toContain('Goblin');
    expect(document.activeElement).toBe(line(s));
  });

  it('rolls with a member that still waits, and keeps a refusal until the next press', async () => {
    const s = setup(['b', 'f'].map((id) => damage(id, id === 'b' ? 'brisa' : 'folha', waiting)));
    s.answers(api.discardDamage);
    const first = api.discardDamage.getMockImplementation() as (...args: unknown[]) => void;
    api.discardDamage.mockImplementationOnce(first);
    api.discardDamage.mockImplementationOnce(async () => {
      throw new ConnectError('no', Code.Internal);
    });
    await press(s, s.el.querySelector<HTMLButtonElement>('.top button')!);
    await press(s, s.button('Não aplicar em ninguém', s.overlay));
    await press(s, s.button('Descartar'));
    expect(s.el.querySelector('.dmg [role=alert]')).toBeTruthy();
    api.rollDamage.mockImplementation(async () => ({
      encounter: enc,
      pending: damage('f', 'folha'),
      cast: [],
    }));
    await press(s, s.button('Rolar dano'));
    expect(api.rollDamage.mock.calls[0][2]).toBe('f');
    expect(s.el.querySelector('.dmg [role=alert]')).toBeNull();
  });

  it('keeps the concentration reminders over the calls of the card, until each is answered', async () => {
    const holds = { concentrationSpellNamePt: 'Teia' };
    const asks = (...who: string[]) =>
      encounter({
        currentCombatantId: 'ogro',
        combatants: enc.combatants.map((c) => ({ ...c, ...holds })),
        reactionWindows: who.map((reactorId) => ({
          reactorId,
          prompt: { case: 'concentrationSave', value: { dc: 15, damageTaken: 39 } },
        })),
      } as never);
    const s = setup(cone());
    s.setEncounter(asks());
    const who: Record<string, string> = { b: 'brisa', f: 'folha', t: 'toren' };
    let left = cone();
    let fail = false;
    api.applyDamage.mockImplementation(async (_c, _e, id: string) => {
      if (fail) {
        fail = false;
        throw new ConnectError('no', Code.Internal);
      }
      fail = id === 'b';
      left = left.filter((p) => p.id !== id);
      s.set(left);
      s.setEncounter(asks());
      const pending = damage(id, who[id], { concentrationDc: 15 });
      return { encounter: asks(), pending, cast: [] };
    });
    await press(s, s.button('Aplicar nos 3'));
    await press(s, s.button('Aplicar nos outros 2'));
    const reminders = () =>
      Array.from(s.el.querySelectorAll('.mr-notice--warning')).map((n) => n.textContent!);
    expect(reminders().join()).toContain('Brisa está concentrada');
    expect(reminders()).toHaveLength(3);
    s.setEncounter(asks('brisa')); // the server's question about Brisa is open
    await s.settle();
    expect(reminders()).toHaveLength(3);
    s.setEncounter(asks()); // and answered
    await s.settle();
    expect(reminders()).toHaveLength(2);
    expect(reminders().join()).not.toContain('Brisa');
  });

  it('sends the note of a settled roll when the roll leaves nobody waiting', async () => {
    const s = setup([damage('g', 'gob', waiting), damage('o', 'ogro', waiting)]);
    const landed = (id: string, target: string) =>
      damage(id, target, { status: PendingDamageStatus.APPLIED });
    api.rollDamage.mockImplementation(async () => {
      s.set([]);
      return { encounter: enc, pending: landed('o', 'ogro'), cast: [landed('g', 'gob')] };
    });
    await press(s, s.button('Rolar dano'));
    expect(s.emitted).toHaveBeenCalledTimes(1);
  });

  it('returns the focus to the button that opened the form on "Voltar"', async () => {
    const s = setup(cone());
    await press(s, s.more('f'));
    await press(s, s.button('Aplicar outro valor em Folha', s.overlay));
    await press(s, s.button('Voltar'));
    expect(document.activeElement).toBe(s.more('f'));
    const title = s.el.querySelector<HTMLButtonElement>('.top button')!;
    await press(s, title);
    await press(s, s.button('Não aplicar em ninguém', s.overlay));
    await press(s, s.button('Voltar'));
    expect(document.activeElement).toBe(title);
  });

  it('focuses a closing line that is read once, not hidden and not announced besides', async () => {
    const s = setup(cone());
    s.answers(api.applyDamage);
    await press(s, s.button('Aplicar nos 3'));
    expect(document.activeElement).toBe(line(s));
    expect(line(s)!.getAttribute('aria-hidden')).toBeNull();
    expect(live(s)).toBe('');
  });

  /** A button outside the card takes the focus while the call is on its way, as a question that opens does. */
  function focusGoesElsewhere(s: ReturnType<typeof setup>) {
    s.answers(api.applyDamage);
    const answer = api.applyDamage.getMockImplementation() as (...args: unknown[]) => unknown;
    const outside = document.body.appendChild(document.createElement('button'));
    onTestFinished(() => outside.remove());
    api.applyDamage.mockImplementation(async (...args: unknown[]) => {
      await Promise.resolve(); // after the menu gave the focus back to its trigger
      outside.focus();
      return answer(...args);
    });
    return outside;
  }

  it('leaves the focus outside the card where it is and announces the closing line', async () => {
    const s = setup(cone());
    const outside = focusGoesElsewhere(s);
    await press(s, s.button('Aplicar nos 3'));
    expect(document.activeElement).toBe(outside);
    expect(live(s)).toBe('Dano aplicado em Brisa, Folha e Toren.');
    expect(line(s)!.getAttribute('aria-hidden')).toBe('true');
  });

  it('leaves the focus outside the card where it is when a row is left waiting', async () => {
    const s = setup([damage('b', 'brisa'), damage('f', 'folha')]);
    const outside = focusGoesElsewhere(s);
    await press(s, s.more('b'));
    await press(s, s.button('Aplicar só em Brisa', s.overlay));
    expect(s.rows()[0]).toContain('39 aplicado');
    expect(document.activeElement).toBe(outside);
  });

  it('does nothing on a press of "Aplicar nos N" while it gives a reason for being off', async () => {
    const s = setup(cone());
    s.setEncounter(
      encounter({
        currentCombatantId: 'ogro',
        combatants: enc.combatants,
        reactionWindows: [
          {
            kind: ReactionKind.CONCENTRATION_SAVE,
            reactorId: 'toren',
            trigger: { actorId: 'ogro', actionKey: 'spell:cone-of-cold' },
          },
        ],
      } as never),
    );
    await s.settle();
    const all = s.button('Aplicar nos 3');
    expect(all.getAttribute('aria-disabled')).toBe('true');
    await press(s, all);
    expect(api.applyDamage).not.toHaveBeenCalled();
  });

  it('turns the other value off, with the reason, when a wait arrives while its field is open', async () => {
    const s = setup(cone());
    await press(s, s.more('t'));
    await press(s, s.button('Aplicar outro valor em Toren', s.overlay));
    const other = s.button('Aplicar 9 de dano');
    expect(other.getAttribute('aria-disabled')).not.toBe('true');
    s.setEncounter(
      encounter({
        currentCombatantId: 'ogro',
        combatants: enc.combatants,
        reactionWindows: [
          {
            kind: ReactionKind.CONCENTRATION_SAVE,
            reactorId: 'toren',
            trigger: { actorId: 'ogro', actionKey: 'spell:cone-of-cold' },
          },
        ],
      } as never),
    );
    await s.settle();
    expect(other.getAttribute('aria-disabled')).toBe('true');
    const why = s.el.querySelector(`#${other.getAttribute('aria-describedby')}`);
    expect(why?.textContent).toContain('block');
    await press(s, other);
    s.el
      .querySelector('.who__other input')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
    await s.settle();
    expect(api.applyDamage).not.toHaveBeenCalled();
  });

  const hurt = (healing: object) =>
    encounter({
      currentCombatantId: 'ogro',
      combatants: enc.combatants.map((c) => ({ ...c, ...healing, hitPointsCurrent: 10 })),
    } as never);
  const cure = (id: string, target: string) =>
    damage(id, target, {
      healing: true,
      damageTypeKey: '',
      damageTypePt: '',
      amount: 7,
      roll: { diceCount: 1, diceSides: 8, faces: [7], total: 7 },
    });

  it('speaks of a healing in every sentence of its card, and adds the points back', async () => {
    const s = setup([cure('b', 'brisa'), cure('f', 'folha'), cure('t', 'toren')]);
    s.setEncounter(hurt({}));
    await s.settle();
    const seen: string[] = [];
    const read = () => seen.push(s.text(), s.overlay.textContent ?? '');
    const labels = () =>
      [s.el, s.overlay].flatMap((root) =>
        Array.from(root.querySelectorAll('[aria-label]'), (n) => n.getAttribute('aria-label')!),
      );
    expect(s.rows()[0]).toContain('10 de 33 PV, depois 17');
    await press(s, s.el.querySelector<HTMLButtonElement>('.top button')!);
    await press(s, s.button('Não aplicar em ninguém', s.overlay));
    expect(s.text()).toContain('Descartar a cura em 3?');
    seen.push(...labels());
    await press(s, s.button('Voltar'));
    await press(s, s.more('b'));
    await press(s, s.button('Aplicar outro valor em Brisa', s.overlay));
    expect(s.text()).toContain('Cura a aplicar em Brisa');
    expect(s.button('Aplicar 7 de cura')).toBeTruthy();
    read();
    seen.push(...labels());
    await press(s, s.button('Voltar'));
    s.answers(api.applyDamage);
    await press(s, s.more('b'));
    await press(s, s.button('Aplicar só em Brisa', s.overlay));
    expect(s.rows()[0]).toContain('7 aplicada');
    read();
    api.discardDamage.mockImplementation(async (_c, _e, id: string) => {
      s.set([cure('t', 'toren')]);
      return { encounter: enc, pending: cure(id, 'folha') };
    });
    await press(s, s.more('f'));
    await press(s, s.button('Não aplicar em Folha', s.overlay));
    expect(s.rows()[1]).toContain('não aplicada');
    read();
    expect(seen.join(' ').toLowerCase()).not.toMatch(/dano|aplicado/);
  });

  it('says "cura" when the healing of a card is gone', async () => {
    const s = setup([cure('b', 'brisa'), cure('f', 'folha')]);
    s.setEncounter(hurt({}));
    await s.settle();
    api.applyDamage.mockRejectedValue(new ConnectError('gone', Code.NotFound));
    await press(s, s.button('Aplicar nos 2'));
    expect(s.el.querySelector('.dmg [role=alert]')!.textContent).toContain(
      'Essa cura não existe mais.',
    );
  });

  it('speaks of a healing for one target too', async () => {
    const s = setup([cure('b', 'brisa')]);
    s.setEncounter(hurt({}));
    await s.settle();
    expect(s.text()).toContain('Brisa: 10 de 33 PV, depois 17');
    await press(s, s.button('Aplicar outro valor'));
    expect(s.text()).toContain('Cura a aplicar');
    await press(s, s.button('Voltar'));
    await press(s, s.button('Não aplicar'));
    expect(s.text()).toContain('Descartar a cura de 7?');
    await press(s, s.button('Voltar'));
    s.answers(api.applyDamage);
    await press(s, s.button('Aplicar 7 de cura'));
    expect(s.text()).toContain('Cura de 7 aplicada.');
    expect(s.text().toLowerCase()).not.toContain('dano');
  });

  it("says a spell zone's name once", () => {
    const s = setup([
      damage('b', 'brisa', {
        castId: '',
        attackKey: 'spell:cloud-of-daggers',
        actionNamePt: 'Nuvem de Adagas',
      }),
    ]);
    s.setEncounter(
      encounter({
        currentCombatantId: 'ogro',
        combatants: enc.combatants,
        zones: [
          {
            spellKey: 'spell:cloud-of-daggers',
            ownerCombatantId: 'ogro',
            spellNamePt: 'Nuvem de Adagas',
          },
        ],
      } as never),
    );
    TestBed.tick();
    expect(s.text().split('Nuvem de Adagas')).toHaveLength(2);
    expect(s.text()).toContain('Zona de magia: Nuvem de Adagas');
  });

  const step = (
    kind: DamageStepKind,
    before: number,
    after: number,
    type = 'damage-type:cold',
  ) => ({
    half: true,
    amount: 19,
    amountAfterSteps: after,
    steps: [{ kind, before, after, labelPt: 'Traço', sourceKeys: ['race:x'], damageTypeKey: type }],
  });
  const tickOf = (s: ReturnType<typeof setup>, who: string) =>
    s.el.querySelector<HTMLInputElement>(`input[aria-label$=": ${who}"]`)!;
  const sent = () => api.applyDamage.mock.calls.map((c) => [c[2], c[5]]);

  it('gives each row that resists its own tick, for that target alone', async () => {
    const half = step(DamageStepKind.RESISTANCE, 19, 9);
    const s = setup([damage('f', 'folha', half), damage('t', 'toren', half)]);
    expect(s.el.querySelectorAll('.who .step__toggle')).toHaveLength(2);
    expect(s.el.querySelector('.after')).toBeNull();
    expect(tickOf(s, 'Toren').parentElement!.textContent!.trim()).toBe('Ignorar a resistência');
    await press(s, tickOf(s, 'Toren'));
    const [folha, toren] = s.rows();
    expect(folha).toContain('33 de 33 PV, depois 24 9');
    expect(toren).toContain('33 de 33 PV, depois 14 19');
    expect(tickOf(s, 'Folha').checked).toBe(false);
    s.answers(api.applyDamage);
    await press(s, s.button('Aplicar nos 2'));
    expect(sent()).toEqual([
      ['f', []],
      ['t', ['race:x']],
    ]);
  });

  it.each([
    ['a vulnerabilidade', step(DamageStepKind.VULNERABILITY, 19, 38), 38],
    ['a imunidade', step(DamageStepKind.IMMUNITY, 19, 0), 0],
    ['a redução', step(DamageStepKind.REDUCTION, 19, 14, ''), 14],
  ])('ignores %s from the row, and "Aplicar só em" sends it', async (word, over, counted) => {
    const s = setup([damage('b', 'brisa'), damage('t', 'toren', over)]);
    expect(s.rows()[1]).toContain(`depois ${33 - Math.min(counted, 33)} ${counted}`);
    expect(s.rows()[1]).toContain(`Ignorar ${word}`);
    await press(s, tickOf(s, 'Toren'));
    expect(s.rows()[1]).toContain('depois 14 19');
    s.answers(api.applyDamage);
    await press(s, s.more('t'));
    await press(s, s.button('Aplicar só em Toren', s.overlay));
    expect(sent()).toEqual([['t', ['race:x']]]);
  });

  const dying = { fromAmount: 19, hitPointsMax: 15 };
  const allDown = encounter({
    currentCombatantId: 'ogro',
    combatants: enc.combatants.map((c) => ({ ...c, hitPointsCurrent: 0 })),
  } as never);

  it("says in the row's instant death mark that the character is at 0 already", async () => {
    const s = setup([damage('b', 'brisa', { instantDeath: dying }), damage('f', 'folha')]);
    s.setEncounter(allDown);
    await s.settle();
    expect(s.rows()[0]).toContain('Ao aplicar, Brisa fica com três falhas');
  });

  it("brings the instant death mark with the row's tick", async () => {
    const over = { ...step(DamageStepKind.RESISTANCE, 19, 9), instantDeath: dying };
    const s = setup([damage('b', 'brisa'), damage('t', 'toren', over)]);
    expect(s.rows()[1]).not.toContain('Morte instantânea');
    await press(s, tickOf(s, 'Toren'));
    expect(s.rows()[1]).toContain('Morte instantânea');
  });

  it('leaves the ignored step out of the settled row, as the applied number does', async () => {
    const s = setup([
      damage('b', 'brisa'),
      damage('t', 'toren', step(DamageStepKind.RESISTANCE, 19, 9)),
    ]);
    await press(s, tickOf(s, 'Toren'));
    s.answers(api.applyDamage);
    await press(s, s.more('t'));
    await press(s, s.button('Aplicar só em Toren', s.overlay));
    expect(s.rows()[1]).toContain('19 aplicado');
    expect(s.rows()[1]).not.toContain('19 → 9');
  });

  const partRoll = (partKey: string, labelPt: string, diceCount: number, flat: number) => ({
    partKey,
    labelPt,
    diceCount,
    diceSides: 8,
    faces: diceCount ? [6, 3, 8, 5, 2, 7, 4, 4] : [],
    flat,
    sum: diceCount ? 39 : 0,
    counted: true,
    damageTypeKey: 'damage-type:cold',
  });
  const extra = {
    parts: [{ key: 'own' }, { key: 'cast-die:aura', auto: true }],
    partRolls: [
      partRoll('own', 'Cone de Frio', 8, 0),
      partRoll('cast-die:aura', 'Aura do Inverno', 0, 3),
    ],
  };

  it('shows the table by part of the roll once over the rows, also after its damage is applied', async () => {
    const s = setup([damage('b', 'brisa', extra), damage('f', 'folha')]);
    const table = () => s.el.querySelectorAll('[aria-label="Dano por parte"]');
    const check = () => {
      expect(table()).toHaveLength(1);
      expect(table()[0].textContent).toContain('Aura do Inverno');
      expect(table()[0].textContent).toContain('automático');
      expect(table()[0].querySelector('button')).toBeNull();
      expect(s.el.querySelector('.who [aria-label="Dano por parte"]')).toBeNull();
    };
    check();
    s.answers(api.applyDamage);
    await press(s, s.more('b'));
    await press(s, s.button('Aplicar só em Brisa', s.overlay));
    check();
  });

  it('keeps the number the bar says while a resistance is ticked', async () => {
    const pendings = [damage('t', 'toren', step(DamageStepKind.RESISTANCE, 19, 9))];
    const s = setup(pendings);
    expect(pendingNote(pendings)).toBe('Falta aplicar 9 de dano');
    await press(s, s.el.querySelector<HTMLInputElement>('.step__toggle input')!);
    expect(s.button('Aplicar 19 de dano')).toBeTruthy();
    expect(pendingNote(pendings)).toBe('Falta aplicar 9 de dano');
  });

  it('sends the ignored source with another value typed on a ticked row', async () => {
    const s = setup([
      damage('b', 'brisa'),
      damage('t', 'toren', step(DamageStepKind.RESISTANCE, 19, 9)),
    ]);
    await press(s, tickOf(s, 'Toren'));
    await press(s, s.more('t'));
    await press(s, s.button('Aplicar outro valor em Toren', s.overlay));
    s.answers(api.applyDamage);
    await press(s, s.button('Aplicar 19 de dano'));
    expect(api.applyDamage.mock.calls.map((c) => [c[2], c[3], c[5]])).toEqual([
      ['t', 19, ['race:x']],
    ]);
  });

  it('uses a new key for a retry made after another tick', async () => {
    const s = setup([
      damage('b', 'brisa'),
      damage('t', 'toren', step(DamageStepKind.RESISTANCE, 19, 9)),
    ]);
    api.applyDamage.mockRejectedValue(new ConnectError('no', Code.Internal));
    const apply = async () => {
      await press(s, s.more('t'));
      await press(s, s.button('Aplicar só em Toren', s.overlay));
    };
    await apply();
    await press(s, tickOf(s, 'Toren'));
    await apply();
    const [first, second] = api.applyDamage.mock.calls;
    expect(second[4]).not.toBe(first[4]);
    expect([first[5], second[5]]).toEqual([[], ['race:x']]);
  });
});
