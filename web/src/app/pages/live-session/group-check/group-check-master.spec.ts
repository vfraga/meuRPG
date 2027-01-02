import { TestBed } from '@angular/core/testing';
import { Code, ConnectError } from '@connectrpc/connect';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CheckOptionSchema,
  GroupCheckMemberViewSchema,
  RollModeKind,
} from '../../../../gen/meurpg/play/v1/contest_types_pb';
import { ContestClient } from '../../../core/combat/contest-client';
import {
  FakeContestClient,
  checkRoll,
  groupCheck,
  textOf,
} from '../../../core/combat/contest-testing';
import { GroupCheckMaster } from './group-check-master';

const member = (over: object) =>
  create(GroupCheckMemberViewSchema, { characterId: 'x', name: 'X', ...over });

const answered = (id: string, name: string, total: number, passed: boolean) =>
  member({
    characterId: id,
    name,
    answered: true,
    roll: checkRoll({ total, modifier: 1 }),
    passedKnown: true,
    passed,
  });

const openCheck = () =>
  groupCheck({
    dc: 13,
    needed: 2,
    passedCount: 1,
    members: [
      answered('b', 'Brisa', 19, true),
      answered('t', 'Toren', 8, false),
      member({ characterId: 'r', name: 'Ragna' }),
    ],
  });

const PEOPLE = [
  { id: 'b', name: 'Brisa', sub: 'de Bia' },
  { id: 't', name: 'Toren', sub: 'de Caio' },
  { id: 'r', name: 'Ragna', sub: 'de Rui' },
];

function setup(view: ReturnType<typeof groupCheck> | null = null) {
  const api = new FakeContestClient();
  api.group = view;
  TestBed.configureTestingModule({ providers: [{ provide: ContestClient, useValue: api.as() }] });
  const fixture = TestBed.createComponent(GroupCheckMaster);
  const ref = fixture.componentRef;
  ref.setInput('campaignId', 'camp');
  ref.setInput('tick', 0);
  ref.setInput('diceMode', DiceMode.PLAYERS_CHOOSE);
  ref.setInput('preference', DicePreference.APP);
  ref.setInput('people', PEOPLE);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const settle = async () => {
    for (let i = 0; i < 4; i++) {
      await fixture.whenStable();
      fixture.detectChanges();
    }
  };
  const button = (name: string) =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
      textOf(b).includes(name),
    );
  const type = (selector: string, value: string) => {
    const field = el.querySelector<HTMLInputElement>(selector)!;
    field.value = value;
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  return { api, fixture, el, settle, button, type };
}

describe('GroupCheckMaster, the master asks the party for a check', () => {
  describe('asking', () => {
    it('lists the skills, a DC that may be empty and "Mostrar a CD aos jogadores"', async () => {
      const { el, settle } = setup();
      await settle();
      const text = textOf(el);
      expect(text).toContain('Pedir um teste');
      expect(text).toContain('Quem rola');
      expect(text).toContain('CD (1 a 40; vazio: sem CD)');
      expect(text).toContain('Mostrar a CD aos jogadores');
      expect(Array.from(el.querySelectorAll('option')).map((o) => o.textContent?.trim())).toContain(
        'Furtividade',
      );
    });

    it('groups the tests: Perícias, Habilidades and Testes de resistência', async () => {
      const { el, settle } = setup();
      await settle();
      const groups = Array.from(el.querySelectorAll('optgroup'));
      expect(groups.map((g) => g.label)).toEqual([
        'Perícias',
        'Habilidades',
        'Testes de resistência',
      ]);
      const saves = Array.from(groups[2].querySelectorAll('option')).map((o) =>
        o.textContent?.trim(),
      );
      expect(saves).toContain('Teste de resistência de Constituição');
      expect(saves).toHaveLength(6);
    });

    it('asks everyone as a group check by default', async () => {
      const { api, settle, button } = setup();
      await settle();
      button('Pedir o teste')!.click();
      await settle();
      expect(api.groupRequests[0].request).toMatchObject({
        skillKey: 'skill:acrobatics',
        characterIds: [],
        group: true,
      });
    });

    it('asks one ticked character for a saving throw, with no group verdict, and hides the group box', async () => {
      const { api, el, fixture, settle, button } = setup();
      await settle();
      expect(textOf(el)).toContain('Teste em grupo (passa se ao menos metade passar)');
      const boxes = Array.from(
        el.querySelectorAll<HTMLInputElement>('fieldset input[type="checkbox"]'),
      );
      boxes[2].click(); // Toren
      fixture.detectChanges();
      expect(textOf(el)).not.toContain('Teste em grupo (passa se ao menos metade passar)');
      const select = el.querySelector<HTMLSelectElement>('select')!;
      select.value = 'save:con';
      select.dispatchEvent(new Event('change'));
      button('Pedir o teste')!.click();
      await settle();
      expect(api.groupRequests[0].request).toMatchObject({
        skillKey: 'save:con',
        characterIds: ['t'],
        group: false,
      });
    });

    it('keeps the group box for a ticked subset of two or more, and "Todos" clears the ticks', async () => {
      const { api, el, fixture, settle, button } = setup();
      await settle();
      const boxes = () =>
        Array.from(el.querySelectorAll<HTMLInputElement>('fieldset input[type="checkbox"]'));
      boxes()[1].click();
      boxes()[3].click();
      fixture.detectChanges();
      expect(textOf(el)).toContain('Teste em grupo (passa se ao menos metade passar)');
      button('Pedir o teste')!.click();
      await settle();
      expect(api.groupRequests[0].request).toMatchObject({ characterIds: ['b', 'r'], group: true });
    });

    it('asks with the skill, the DC and show_dc, once', async () => {
      const { api, el, settle, button, type, fixture } = setup();
      await settle();
      const select = el.querySelector<HTMLSelectElement>('select')!;
      select.value = 'skill:stealth';
      select.dispatchEvent(new Event('change'));
      type('input[type="text"]', '13');
      // "Mostrar a CD" by its words: the first boxes are now "Quem rola".
      [...el.querySelectorAll('label')]
        .find((l) => l.textContent?.includes('Mostrar a CD aos jogadores'))!
        .querySelector('input')!
        .click();
      fixture.detectChanges();
      api.group = openCheck();
      button('Pedir o teste')!.click();
      await settle();
      expect(api.groupRequests).toHaveLength(1);
      expect(api.groupRequests[0].request).toEqual({
        skillKey: 'skill:stealth',
        dc: 13,
        showDc: true,
        characterIds: [],
        group: true,
      });
      expect(api.groupRequests[0].key).toEqual(expect.any(String));
      expect(textOf(el)).toContain('Teste em grupo pedido: Furtividade.');
      expect(el.querySelector('[data-testid="group-open"]')).toBeTruthy();
    });

    it('with no DC nothing is shown to the players and a bad DC cannot be sent', async () => {
      const { api, settle, button, type } = setup();
      await settle();
      type('input[type="text"]', '99');
      expect(button('Pedir o teste')!.disabled).toBe(true);
      type('input[type="text"]', '');
      button('Pedir o teste')!.click();
      await settle();
      expect(api.groupRequests[0].request).toMatchObject({ dc: 0, showDc: false });
    });

    it('tells the refusal of a second open check', async () => {
      const { api, el, settle, button } = setup();
      await settle();
      api.error = new ConnectError('open', Code.FailedPrecondition);
      button('Pedir o teste')!.click();
      await settle();
      expect(el.querySelector('[role="alert"]')).toBeTruthy();
    });
  });

  it('tells the board how many answered the check, once it was read', async () => {
    const { api, fixture, settle } = setup();
    const told: { id: string; count: number }[] = [];
    fixture.componentInstance.answered.subscribe((a) => told.push(a));
    await settle();
    expect(told).toEqual([{ id: '', count: 0 }]);
    api.group = openCheck();
    fixture.componentRef.setInput('tick', 1);
    await settle();
    expect(told.at(-1)).toEqual({ id: 'gc1', count: 2 });
  });

  describe('"Pela audição ou pelo olfato"', () => {
    const pickTest = (el: HTMLElement, key: string) => {
      const select = el.querySelector<HTMLSelectElement>('select')!;
      select.value = key;
      select.dispatchEvent(new Event('change'));
    };
    const tick = (el: HTMLElement) =>
      el.querySelector<HTMLInputElement>('[data-testid="not-by-sight"] input');

    it('shows only for Percepção and is sent with the request', async () => {
      const { api, el, fixture, settle, button } = setup();
      await settle();
      expect(tick(el)).toBeNull();
      pickTest(el, 'skill:perception');
      fixture.detectChanges();
      expect(textOf(el.querySelector('[data-testid="not-by-sight"]')!)).toContain(
        'Pela audição ou pelo olfato A luz não conta neste teste.',
      );
      tick(el)!.click();
      button('Pedir o teste')!.click();
      await settle();
      expect(api.groupRequests[0].request).toMatchObject({
        skillKey: 'skill:perception',
        notBySight: true,
      });
    });

    it('is taken off by another test', async () => {
      const { api, el, fixture, settle, button } = setup();
      await settle();
      pickTest(el, 'skill:perception');
      fixture.detectChanges();
      tick(el)!.click();
      fixture.detectChanges();
      pickTest(el, 'skill:stealth');
      fixture.detectChanges();
      expect(tick(el)).toBeNull();
      pickTest(el, 'skill:perception');
      fixture.detectChanges();
      expect(tick(el)!.checked).toBe(false);
      button('Pedir o teste')!.click();
      await settle();
      expect(api.groupRequests[0].request).not.toHaveProperty('notBySight');
    });
  });

  describe('rolling for a player with the mode of the check', () => {
    const inDim = () => {
      const view = openCheck();
      view.members[2].masterOption = create(CheckOptionSchema, {
        mode: RollModeKind.DISADVANTAGE,
        notes: [{ kind: 'other', labelPt: 'Outra fonte', advantage: false }],
      });
      return view;
    };

    it('asks for two d20, says why, and sends both', async () => {
      const { api, el, settle, button, type } = setup(inDim());
      await settle();
      button('Rolar por Ragna')!.click();
      await settle();
      const form = () => el.querySelector('.row__form')!;
      expect(textOf(form())).toContain('Desvantagem: Outra fonte');
      button('Digitar o resultado')!.click();
      await settle();
      const fields = form().querySelectorAll('input');
      expect(fields).toHaveLength(2);
      const ids = Array.from(fields, (f) => `#${f.id}`);
      type(ids[0], '12');
      type(ids[1], '5');
      button('Confirmar')!.click();
      await settle();
      expect(api.masterRolls[0].die).toEqual({ faces: [12, 5] });
    });
  });

  describe('waiting', () => {
    it('shows who answered, each total and verdict, and who did not', async () => {
      const { el, settle } = setup(openCheck());
      await settle();
      const text = textOf(el);
      expect(textOf(el.querySelector('h2')!)).toBe('Teste em grupo: Furtividade, CD 13');
      expect(text).toContain(
        '2 de 3 responderam. O grupo passa se ao menos metade dos convocados passar.',
      );
      expect(Array.from(el.querySelectorAll('.row')).map((r) => textOf(r))).toEqual([
        'Brisa Furtividade +1 19 Passou',
        'Toren Furtividade +1 8 Falhou',
        'Ragna Furtividade Não respondeu Rolar por Ragna',
      ]);
    });

    it('rolls for the one who did not answer, in the app, with its own key', async () => {
      const { api, el, settle, button } = setup(openCheck());
      await settle();
      button('Rolar por Ragna')!.click();
      await settle();
      el.querySelector<HTMLButtonElement>('.row__form button')!.click();
      await settle();
      expect(api.masterRolls).toEqual([
        { characterId: 'r', die: { inApp: true }, key: expect.any(String) },
      ]);
    });

    it('closes the check: whoever did not answer fails', async () => {
      const { api, el, settle, button } = setup(openCheck());
      await settle();
      api.group = groupCheck({
        open: false,
        dc: 13,
        needed: 2,
        passedCount: 1,
        verdictKnown: true,
        groupPassed: false,
        members: openCheck().members,
      });
      button('Encerrar o teste')!.click();
      await settle();
      expect(api.groupCloses).toEqual([{ id: 'gc1', key: expect.any(String) }]);
      expect(textOf(el)).toContain('1 de 3 passaram; precisa de 2. O grupo falhou.');
      button('Dispensar')!.click();
      await settle();
      expect(el.querySelector('[data-testid="group-last"]')).toBeNull();
    });

    it('says "Teste encerrado." when a one-person request closes, and "Teste em grupo encerrado." for a group', async () => {
      const one = groupCheck({ ...openCheck(), group: false, members: [openCheck().members[0]] });
      const { api, el, settle, button } = setup(one);
      await settle();
      api.group = groupCheck({ ...one, open: false });
      button('Encerrar o teste')!.click();
      await settle();
      const said = () => textOf(el.querySelector('[role="status"]')!);
      expect(said()).toBe('Teste encerrado.');
      TestBed.resetTestingModule();
      const group = setup(openCheck());
      await group.settle();
      group.api.group = groupCheck({ ...openCheck(), open: false });
      group.button('Encerrar o teste')!.click();
      await group.settle();
      expect(textOf(group.el.querySelector('[role="status"]')!)).toBe('Teste em grupo encerrado.');
    });

    it('calls the count "O grupo até agora" while there is no verdict', async () => {
      const { el, settle } = setup(openCheck());
      await settle();
      expect(textOf(el)).toContain(
        'O grupo até agora (só o mestre): 1 de 3 passaram; precisa de 2.',
      );
      expect(textOf(el)).not.toContain('Veredito');
    });

    it('says the verdict is his until the DC is shown, and reads it again on each tick', async () => {
      const view = groupCheck({
        ...openCheck(),
        verdictKnown: true,
        groupPassed: false,
        showDc: false,
        members: openCheck().members,
      } as never);
      const { api, fixture, el, settle } = setup(view);
      await settle();
      expect(textOf(el)).toContain('Veredito do grupo (só o mestre):');
      expect(textOf(el)).toContain('Os jogadores veem passou ou falhou só se você mostrar a CD.');
      const before = api.calls.filter((c) => c === 'groupCheck').length;
      fixture.componentRef.setInput('tick', 1);
      await settle();
      expect(api.calls.filter((c) => c === 'groupCheck').length).toBe(before + 1);
    });
  });
});

describe('GroupCheckMaster, the natural mark (information only)', () => {
  const withFaces = (faces: number[], mode?: RollModeKind) =>
    groupCheck({
      dc: 13,
      needed: 1,
      members: [
        member({
          characterId: 'b',
          name: 'Brisa',
          answered: true,
          roll: checkRoll({ faces, mode, modifier: 1, total: 14 }),
          passedKnown: true,
          passed: true,
        }),
      ],
    });
  const marks = async (view: ReturnType<typeof groupCheck>) => {
    const { el, settle } = setup(view);
    await settle();
    return Array.from(el.querySelectorAll('[data-testid="natural-mark"]'), (m) => textOf(m));
  };

  it.each([
    ['a natural 20', [20], undefined, ['20 natural']],
    ['a natural 1', [1], undefined, ['1 natural']],
    ['another face', [12], undefined, []],
    ['advantage keeping the 20', [20, 4], RollModeKind.ADVANTAGE, ['20 natural']],
    ['disadvantage dropping the 20', [20, 4], RollModeKind.DISADVANTAGE, []],
  ])('%s', async (_name, faces, mode, expected) => {
    expect(await marks(withFaces(faces, mode))).toEqual(expected);
  });

  it('has no tag for a member who has not answered', async () => {
    expect(await marks(openCheck())).toEqual([]);
  });

  it('says "Sortudo: 1 → 14" beside a halfling whose d20 of 1 was rolled again', async () => {
    const view = groupCheck({
      dc: 13,
      needed: 1,
      members: [
        member({
          characterId: 'p',
          name: 'Pipo',
          answered: true,
          roll: checkRoll({
            faces: [14],
            modifier: 1,
            total: 15,
            rerolled: [{ index: 0, from: 1, to: 14, sourceKey: 'trait:lucky' }],
          }),
          passedKnown: true,
          passed: true,
        }),
      ],
    });
    const { el, settle } = setup(view);
    await settle();
    expect(textOf(el.querySelector('[data-testid="lucky"]')!)).toBe('Sortudo: 1 → 14');
  });
  describe('collapsible, as a button of the open scene', () => {
    it('shows one "Pedir teste em grupo" button, then the form with "Cancelar"', async () => {
      const api = new FakeContestClient();
      api.group = null;
      TestBed.configureTestingModule({
        providers: [{ provide: ContestClient, useValue: api.as() }],
      });
      const fixture = TestBed.createComponent(GroupCheckMaster);
      const ref = fixture.componentRef;
      ref.setInput('campaignId', 'camp');
      ref.setInput('tick', 0);
      ref.setInput('diceMode', DiceMode.PLAYERS_CHOOSE);
      ref.setInput('preference', DicePreference.APP);
      ref.setInput('people', PEOPLE);
      ref.setInput('collapsible', true);
      for (let i = 0; i < 4; i++) {
        fixture.detectChanges();
        await fixture.whenStable();
      }
      const el = fixture.nativeElement as HTMLElement;
      const find = (name: string) =>
        Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
          textOf(b).includes(name),
        );
      expect(el.querySelector('[data-testid="group-ask"]')).toBeNull();
      find('Pedir teste em grupo')!.click();
      fixture.detectChanges();
      expect(el.querySelector('[data-testid="group-ask"]')).not.toBeNull();
      find('Cancelar')!.click();
      fixture.detectChanges();
      expect(el.querySelector('[data-testid="group-ask"]')).toBeNull();
    });
  });
});

describe('GroupCheckMaster, a member whose save fails by itself', () => {
  const save = (toren: object) =>
    groupCheck({
      skillKey: 'save:dex',
      skillNamePt: 'Teste de resistência de Destreza',
      dc: 13,
      members: [
        answered('b', 'Brisa', 17, true),
        member({ characterId: 't', name: 'Toren', ...toren }),
        member({ characterId: 'r', name: 'Ragna' }),
      ],
    });
  const failing = { autoFail: true, autoFailReasonPt: 'Paralisado' };
  const row = (el: HTMLElement) => el.querySelectorAll<HTMLElement>('.row')[1];
  const said = (el: HTMLElement) => textOf(el.querySelector('[data-testid="auto-fail-said"]')!);

  it('reads the reason and "Falha automática", counts as answered and has no "Rolar por"', async () => {
    const { el, settle, button } = setup(save(failing));
    await settle();
    expect(textOf(row(el).querySelector('.row__sub')!)).toBe('Paralisado · sem rolagem');
    expect(textOf(row(el).querySelector('.tag--bad')!)).toBe('Falha automática');
    expect(row(el).querySelector('.tag--bad mat-icon')?.textContent).toBe('block');
    expect(el.textContent).toContain('2 de 3 responderam.');
    expect(button('Rolar por Toren')).toBeUndefined();
    expect(button('Rolar por Ragna')).toBeTruthy();
    expect(said(el)).toBe('Toren: falha automática, Paralisado.');
  });

  it('reads the same once the player wrote the failure', async () => {
    const { el, settle } = setup(
      save({
        answered: true,
        passedKnown: true,
        roll: checkRoll({
          faces: [],
          total: 0,
          autoFailed: true,
          autoFailReasonPt: 'Paralisado',
        }),
      }),
    );
    await settle();
    expect(textOf(row(el).querySelector('.row__sub')!)).toBe('Paralisado · sem rolagem');
    expect(textOf(row(el).querySelector('.tag--bad')!)).toBe('Falha automática');
  });

  it('goes back to "Não respondeu" when the condition ends, in a region that was there from the start', async () => {
    const { el, settle, api, fixture, button } = setup(save(failing));
    await settle();
    const region = el.querySelector('[data-testid="auto-fail-said"]');
    api.group = save({});
    fixture.componentRef.setInput('tick', 1);
    await settle();
    expect(textOf(row(el).querySelector('.tag')!)).toBe('Não respondeu');
    expect(button('Rolar por Toren')).toBeTruthy();
    expect(el.querySelector('[data-testid="auto-fail-said"]')).toBe(region);
    expect(said(el)).toBe('');
  });
});
