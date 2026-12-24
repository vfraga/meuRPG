import { ComponentFixture, TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';

import {
  type ChoiceGroup,
  ChoiceGroupSchema,
  ChoiceKind,
  ChoiceOptionSchema,
  ChoiceOrigin,
  ChoiceSchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import { AbilityIncreases } from './ability-increases';
import {
  type IncreasePick,
  increasePoints,
  keepLaidPicks,
  missingIncreaseSentence,
  openIncreaseSentence,
  splitIncreases,
} from './increase-picks';

const NAMES = ['Força', 'Destreza', 'Constituição', 'Inteligência', 'Sabedoria', 'Carisma'];
const KEYS = ['str', 'dex', 'con', 'int', 'wis', 'cha'];

interface Fake {
  key?: string;
  level?: number;
  cls?: string;
  picks?: number;
  picked?: string[];
  missing?: number;
  paid?: string;
  /** By ability key: score, room and reason. */
  abilities?: Record<string, { score?: number; room?: number; reason?: string }>;
}

function group(f: Fake = {}): ChoiceGroup {
  const picks = f.picks ?? 2;
  return create(ChoiceGroupSchema, {
    origin: ChoiceOrigin.CLASS,
    sourceNamePt: f.cls ?? 'Druida',
    classNamePt: f.cls ?? 'Druida',
    level: f.level ?? 4,
    choices: [
      create(ChoiceSchema, {
        key: f.key ?? 'feature:asi-4',
        kind: ChoiceKind.ABILITY_SCORE_IMPROVEMENT,
        level: f.level ?? 4,
        picks,
        picked: f.picked ?? [],
        missing: f.missing ?? (f.picked?.length ? 0 : picks),
        paidPt: f.paid ?? '',
        options:
          picks === 0
            ? []
            : KEYS.map((k, i) => {
                const a = f.abilities?.[k] ?? {};
                const score = a.score ?? 10 + i;
                const mod = Math.floor((score - 10) / 2);
                return create(ChoiceOptionSchema, {
                  key: `ability:${k}`,
                  namePt: NAMES[i],
                  score,
                  room: a.room ?? picks,
                  reasonPt: a.reason ?? '',
                  scoreModifiers: [mod, Math.floor((score - 9) / 2), Math.floor((score - 8) / 2)],
                });
              }),
      }),
    ],
  });
}

const pick = (key: string, options: string[]): [string, IncreasePick] => [
  key,
  { choiceKey: key, options },
];

describe('the increase helpers', () => {
  it('splits the increases from the other choices', () => {
    const other = create(ChoiceGroupSchema, {
      choices: [create(ChoiceSchema, { key: 'x', kind: ChoiceKind.OPTIONS, picks: 1, missing: 1 })],
    });
    const out = splitIncreases([group(), other]);

    expect(out.increases.map((b) => b.choice.key)).toEqual(['feature:asi-4']);
    expect(out.others).toEqual([other]);
  });

  it('adds up the points of each pick by what the answer asks', () => {
    const groups = [
      group({ key: 'a', picked: ['ability:wis'] }),
      group({ key: 'b', picked: ['ability:wis', 'ability:con'] }),
      group({ key: 'c', picks: 1, picked: ['ability:cha'] }),
    ];
    const picks = new Map([
      pick('a', ['ability:wis']),
      pick('b', ['ability:wis', 'ability:con']),
      pick('c', ['ability:cha']),
    ]);

    expect(increasePoints(picks, groups)).toEqual({
      str: 0,
      dex: 0,
      con: 1,
      int: 0,
      wis: 3,
      cha: 1,
    });
  });

  it('drops a pick the answer did not lay, and leaves the rest alone', () => {
    const picks = new Map([pick('feature:asi-4', ['ability:wis'])]);

    expect(keepLaidPicks(picks, [group({ picked: ['ability:wis'] })])).toBeNull();
    expect(keepLaidPicks(picks, [group()])?.size).toBe(0);
    expect(keepLaidPicks(picks, [])?.size).toBe(0);
  });

  it('says which increases are missing, by level or by class and level', () => {
    const four = group();
    const eight = group({ key: 'b', level: 8 });
    const fighter = group({ key: 'c', cls: 'Guerreiro' });

    expect(missingIncreaseSentence([four])).toBe('Habilidades: falta o incremento do nível 4.');
    expect(missingIncreaseSentence([four, eight])).toBe(
      'Habilidades: faltam os incrementos dos níveis 4 e 8.',
    );
    expect(missingIncreaseSentence([fighter, four])).toBe(
      'Habilidades: faltam os incrementos de Guerreiro 4 e Druida 4.',
    );
    expect(missingIncreaseSentence([group({ picked: ['ability:wis'] })])).toBe('');
  });

  it('tells the master what stays open', () => {
    expect(openIncreaseSentence([group()], 'criar')).toBe(
      'O incremento do nível 4 ficou sem escolha: dá para criar assim e completar depois.',
    );
    expect(openIncreaseSentence([group(), group({ key: 'b', level: 8 })], 'salvar')).toBe(
      'Os incrementos dos níveis 4 e 8 ficaram sem escolha: dá para salvar assim e completar depois.',
    );
  });
});

describe('AbilityIncreases', () => {
  let fixture: ComponentFixture<AbilityIncreases>;
  let el: HTMLElement;
  let sent: IncreasePick[];
  let selection: Map<string, IncreasePick>;

  function render(groups: ChoiceGroup[], inputs: Record<string, unknown> = {}): void {
    fixture = TestBed.createComponent(AbilityIncreases);
    el = fixture.nativeElement as HTMLElement;
    sent = [];
    selection = new Map();
    fixture.componentInstance.picked.subscribe((p) => {
      sent.push(p);
      selection = new Map(selection);
      if (p.options.length > 0) selection.set(p.choiceKey, p);
      else selection.delete(p.choiceKey);
      fixture.componentRef.setInput('selection', selection);
    });
    fixture.componentRef.setInput('groups', groups);
    for (const [k, v] of Object.entries(inputs)) fixture.componentRef.setInput(k, v);
    fixture.detectChanges();
  }

  const text = () => el.textContent!.replace(/\s+/g, ' ');
  const rows = (block = 0) => [
    ...el.querySelectorAll('.block')[block].querySelectorAll<HTMLInputElement>('.row input'),
  ];
  const mode = (label: string) =>
    [...el.querySelectorAll<HTMLLabelElement>('.mode__opt')]
      .find((l) => l.textContent!.trim() === label)!
      .querySelector('input')!;
  function click(input: HTMLElement): void {
    input.click();
    fixture.detectChanges();
  }

  it('shows the block with its class and level, the server numbers and that it is missing', () => {
    render([group()]);

    const section = el.querySelector('section')!;
    expect(section.getAttribute('aria-label')).toBe(
      'Incremento no Valor de Habilidade, Druida · nível 4',
    );
    expect(text()).toContain('Falta escolher');
    expect(rows()).toHaveLength(6);
    expect(rows()[0].type).toBe('radio');
    expect(text()).toContain('Valores já com os bônus de raça. Nenhum passa de 20.');
  });

  it('takes +2 on one ability at once, with the new score and modifier', () => {
    render([group({ abilities: { wis: { score: 16 } } })]);

    click(rows()[4]);

    expect(sent.at(-1)).toEqual({
      choiceKey: 'feature:asi-4',
      options: ['ability:wis'],
    });
    expect(text()).toContain('16 → 18');
    expect(text()).toContain('+3 → +4');
    expect(text()).toContain('Feito');
  });

  it('sends "+1 em duas" only when two are ticked, and no third can be', () => {
    render([group()]);
    click(mode('+1 em duas'));
    expect(rows()[0].type).toBe('checkbox');
    expect(text()).toContain('Marque duas.');

    click(rows()[2]);
    expect(sent.at(-1)!.options).toEqual([]);
    expect(text()).toContain('Falta escolher');

    click(rows()[4]);
    expect(sent.at(-1)).toEqual({
      choiceKey: 'feature:asi-4',
      options: ['ability:con', 'ability:wis'],
    });

    expect(rows()[0].getAttribute('aria-disabled')).toBe('true');
    click(rows()[0]);
    expect(rows()[0].checked).toBe(false);
    expect(sent.at(-1)!.options).toEqual(['ability:con', 'ability:wis']);
  });

  it('offers no choice of form when one point is owed', () => {
    render([group({ picks: 1 })]);

    expect(el.querySelector('.mode')).toBeNull();
    expect(text()).toContain('+1 em uma habilidade');
    click(rows()[1]);
    expect(sent.at(-1)).toEqual({ choiceKey: 'feature:asi-4', options: ['ability:dex'] });
  });

  it('turns off what has no room, with the server reason or "Só cabe +1."', () => {
    render([
      group({
        abilities: {
          str: { score: 20, room: 0, reason: 'Já está em 20.' },
          dex: { score: 19, room: 1 },
        },
      }),
    ]);

    expect(rows()[0].getAttribute('aria-disabled')).toBe('true');
    expect(text()).toContain('Já está em 20.');
    expect(rows()[1].getAttribute('aria-disabled')).toBe('true');
    expect(text()).toContain('Só cabe +1.');
    const described = rows()[0].getAttribute('aria-describedby')!;
    expect(el.querySelector(`#${described}`)!.textContent).toContain('Já está em 20.');
    click(rows()[0]);
    expect(sent).toEqual([]);

    click(mode('+1 em duas'));
    expect(rows()[1].getAttribute('aria-disabled')).toBeNull();
  });

  it('waits for the six values', () => {
    render([group()], { incomplete: true });

    expect(text()).toContain('Preencha os seis valores primeiro.');
    expect(rows.bind(null)()).toEqual([]);
  });

  it('says what "Bônus manuais" already pays, with nothing to choose', () => {
    render([group({ picks: 0, missing: 0, paid: 'Sabedoria +2' })]);

    expect(text()).toContain('Já feito em “Bônus manuais”: Sabedoria +2.');
    expect(text()).toContain('Feito');
    expect(el.querySelector('input')).toBeNull();
  });

  it('folds a made block when the step is left, and "Mudar" opens it again', () => {
    render([group({ abilities: { wis: { score: 16 } } })]);
    click(rows()[4]);

    fixture.componentRef.setInput('active', false);
    fixture.detectChanges();
    fixture.componentRef.setInput('active', true);
    fixture.detectChanges();

    expect(el.querySelector('input')).toBeNull();
    expect(text()).toContain('Sabedoria 16 → 18');
    const change = el.querySelector<HTMLButtonElement>('button')!;
    expect(change.getAttribute('aria-label')).toBe('Mudar o incremento de Druida · nível 4');
    click(change);
    expect(rows()[4].checked).toBe(true);
  });

  it('announces what the server answered and focuses the first block that is missing', () => {
    const done = group({ picked: ['ability:wis'] });
    done.choices[0].resultPt = 'Sabedoria 14 → 16.';
    render([done, group({ key: 'b', level: 8 })]);
    document.body.appendChild(el);

    expect(el.querySelector('[role="status"].mr-visually-hidden')!.textContent).toContain(
      'Sabedoria 14 → 16.',
    );
    expect(fixture.componentInstance.focusFirstPending()).toBe(true);
    expect(document.activeElement!.closest('section')!.textContent).toContain('nível 8');
    el.remove();
  });
});

describe('the block after "Mudar", and a row that says why', () => {
  async function render(g: ChoiceGroup, selection: ReadonlyMap<string, IncreasePick>) {
    const fixture = TestBed.createComponent(AbilityIncreases);
    fixture.componentRef.setInput('groups', [g]);
    fixture.componentRef.setInput('selection', selection);
    await fixture.whenStable();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  it('moves the focus to the title of the block it opens', async () => {
    const { fixture, el } = await render(
      group({ picked: ['ability:wis'] }),
      new Map([pick('feature:asi-4', ['ability:wis'])]),
    );
    document.body.appendChild(el);
    try {
      fixture.componentRef.setInput('active', false);
      await fixture.whenStable();
      el.querySelector<HTMLButtonElement>('.done__change')!.click();
      await fixture.whenStable();

      expect(document.activeElement).toBe(el.querySelector('.block__title'));
    } finally {
      el.remove();
    }
  });

  it('marks the rows that show a reason, for the layout to give it the full width', async () => {
    const { el } = await render(
      group({ abilities: { str: { room: 0, reason: 'Já está em 20.' } } }),
      new Map(),
    );

    const rows = Array.from(el.querySelectorAll('.row'));
    expect(rows.map((r) => r.classList.contains('row--why'))).toEqual([
      true,
      false,
      false,
      false,
      false,
      false,
    ]);
  });
});
