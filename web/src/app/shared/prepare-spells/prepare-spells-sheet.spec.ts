import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';
import { of } from 'rxjs';

import {
  CharacterBlockedReason,
  CharacterBlockedSchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';

import { type PreparedSheetVm, PreparedSpellsClient } from '../../core/characters/prepared-spells';
import { PREPARED_SAVED, PrepareSpellsSheet, openPrepareSpells } from './prepare-spells-sheet';

const option = (key: string, namePt: string, level: number, concentration = false) => ({
  key: `spell:${key}`,
  namePt,
  level,
  schoolPt: 'Evocação',
  concentration,
});

const OPTIONS = [
  option('a', 'Alarme', 1),
  option('b', 'Bom Fruto', 1),
  option('c', 'Curar Ferimentos', 1),
  option('d', 'Detectar Magia', 1, true),
  option('e', 'Enfeitiçar Pessoa', 1),
  option('f', 'Falar com Animais', 1),
  option('r', 'Restauração Menor', 2),
  option('m', 'Raio Lunar', 2, true),
];

function vm(over: Partial<PreparedSheetVm> = {}): PreparedSheetVm {
  return {
    characterName: 'Bruna',
    classLine: 'Druida 5',
    revision: 7,
    canEdit: false,
    limit: 3,
    counted: 3,
    stored: ['spell:a', 'spell:c', 'spell:m'],
    options: OPTIONS,
    always: [{ ...option('k', 'Pele de Árvore', 2, true), sourcePt: 'Círculo da Terra' }],
    book: null,
    ...over,
  };
}

async function setup(
  over: Partial<PreparedSheetVm> = {},
  opts: {
    master?: boolean;
    concentrating?: string;
    save?: () => Promise<void>;
    failLoads?: number;
  } = {},
) {
  const close = vi.fn();
  const save = vi.fn(opts.save ?? (() => Promise.resolve()));
  const load = vi.fn().mockResolvedValue(vm(over));
  for (let i = 0; i < (opts.failLoads ?? 0); i++) {
    load.mockRejectedValueOnce(new ConnectError('x', Code.Unavailable));
  }
  TestBed.configureTestingModule({
    providers: [
      {
        provide: MAT_DIALOG_DATA,
        useValue: {
          campaignId: 'camp',
          characterId: 'c1',
          characterName: 'Bruna',
          isMaster: opts.master ?? false,
        },
      },
      { provide: MatDialogRef, useValue: { close, disableClose: false } },
      {
        provide: PreparedSpellsClient,
        useValue: { load, save, concentrating: () => Promise.resolve(opts.concentrating ?? '') },
      },
    ],
  });
  const fixture = TestBed.createComponent(PrepareSpellsSheet);
  const settle = async () => {
    await fixture.whenStable();
    fixture.detectChanges();
  };
  await settle();
  const el = fixture.nativeElement as HTMLElement;
  const text = () => el.textContent?.replace(/\s+/g, ' ') ?? '';
  const names = () =>
    Array.from(el.querySelectorAll('.row__name')).map((n) => n.firstChild?.textContent?.trim());
  const box = (name: string) =>
    Array.from(el.querySelectorAll('.row'))
      .find((r) => r.querySelector('.row__name')?.textContent?.includes(name))!
      .querySelector<HTMLInputElement>('input')!;
  const toggle = async (name: string) => {
    box(name).dispatchEvent(new Event('change', { bubbles: true }));
    await settle();
  };
  const button = (label: string) =>
    Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.replace(/\s+/g, ' ').includes(label),
    )!;
  const press = async (label: string) => {
    button(label).click();
    await settle();
  };
  const search = async (q: string) => {
    const input = el.querySelector<HTMLInputElement>('input[type=search]')!;
    input.value = q;
    input.dispatchEvent(new Event('input'));
    await settle();
  };
  return { el, text, names, box, toggle, button, press, search, close, save, load };
}

describe('PrepareSpellsSheet', () => {
  it('names the player’s sheet, counts the full list and shows only the prepared rows', async () => {
    const t = await setup();
    expect(t.text()).toContain('Preparar magias');
    expect(t.text()).toContain('Bruna · Druida 5 · depois do descanso longo');
    expect(t.text()).toContain('3 de 3 preparadas. Limite de 3: desmarque uma para pôr outra.');
    expect(t.names()).toEqual(['Alarme', 'Curar Ferimentos', 'Raio Lunar']);
    expect(t.text()).toContain('1º nível 2 preparadas');
    expect(t.text()).toContain('2º nível 1 preparada');
    expect(t.text()).toContain('Ver as outras 4 magias de 1º nível');
    expect(t.text()).toContain('Ver a outra magia de 2º nível');
    expect(t.text()).toContain('Depois de salvar, só no próximo descanso longo.');
  });

  it('opens a level whole, the unmarked dashed with the limit', async () => {
    const t = await setup();
    await t.press('Ver as outras 4 magias de 1º nível');
    expect(t.names()).toContain('Falar com Animais');
    expect(t.box('Bom Fruto').disabled).toBe(true);
    expect(t.text()).toContain('Limite de 3 preparadas');
  });

  it('says how many are missing, shows the first rows, and saves with fewer', async () => {
    const t = await setup({ stored: ['spell:a'], counted: 1 });
    expect(t.text()).toContain('1 de 3 preparadas. Faltam 2.');
    expect(t.names()).toEqual([
      'Alarme',
      'Bom Fruto',
      'Curar Ferimentos',
      'Detectar Magia',
      'Restauração Menor',
      'Raio Lunar',
    ]);
    await t.press('Salvar magias');
    expect(t.save).toHaveBeenCalledWith('camp', 'c1', ['spell:a'], 7);
    expect(t.close).toHaveBeenCalledWith('saved');
    expect(PREPARED_SAVED).toBe('Magias preparadas salvas.');
  });

  it('saves the same list too', async () => {
    const t = await setup();
    await t.press('Salvar magias');
    expect(t.save).toHaveBeenCalledWith('camp', 'c1', ['spell:a', 'spell:c', 'spell:m'], 7);
    expect(t.close).toHaveBeenCalledWith('saved');
  });

  it('keeps the unmarked row, offers others and saves the new list in order', async () => {
    const t = await setup();
    await t.toggle('Curar Ferimentos');
    expect(t.text()).toContain('2 de 3 preparadas. Falta 1.');
    expect(t.names()).toContain('Curar Ferimentos');
    await t.toggle('Bom Fruto');
    await t.press('Salvar magias');
    expect(t.save).toHaveBeenCalledWith('camp', 'c1', ['spell:a', 'spell:m', 'spell:b'], 7);
  });

  it('finds spells of every level and says the level of each row', async () => {
    const t = await setup();
    await t.search('rest');
    expect(t.names()).toEqual(['Restauração Menor']);
    expect(t.el.querySelector('.row__sub')?.textContent).toContain('Limite de 3 preparadas');
    await t.search('rai');
    expect(t.el.querySelector('.row__sub')?.textContent).toBe('2º nível · Evocação · concentração');
    expect(t.el.querySelector('.level__title')).toBeNull();
  });

  it('keeps the always-prepared ones folded, locked, tagged and out of the count', async () => {
    const t = await setup();
    expect(t.text()).toContain('Sempre preparadas · 1');
    expect(t.text()).toContain('Do Círculo da Terra. Não contam no limite.');
    expect(t.names()).not.toContain('Pele de Árvore');
    await t.press('Sempre preparadas');
    expect(t.box('Pele de Árvore').disabled).toBe(true);
    expect(t.box('Pele de Árvore').checked).toBe(true);
    expect(t.text()).toContain('Sempre preparada');
    expect(t.el.querySelector('[aria-label="Descrição de Pele de Árvore"]')).not.toBeNull();
  });

  it('has no always row without one', async () => {
    const t = await setup({ always: [] });
    expect(t.text()).not.toContain('Sempre preparadas');
  });

  it('tags the concentration under way and says it goes on when unmarked', async () => {
    const t = await setup({}, { concentrating: 'spell:m' });
    expect(t.text()).toContain('Concentrando');
    expect(t.text()).not.toContain('continua até');
    await t.toggle('Raio Lunar');
    expect(t.text()).toContain('Raio Lunar continua até a concentração acabar.');
  });

  it('reads right with a limit of 1: a check box, one at a time', async () => {
    const t = await setup({ limit: 1, stored: ['spell:a'], counted: 1 });
    expect(t.text()).toContain('1 de 1 preparada. Limite de 1: desmarque uma para pôr outra.');
    expect(t.box('Alarme').type).toBe('checkbox');
    await t.press('Ver as outras 5 magias de 1º nível');
    expect(t.box('Bom Fruto').disabled).toBe(true);
    expect(t.text()).toContain('Limite de 1 preparada');
  });

  it('says the wizard’s book', async () => {
    const t = await setup({ classLine: 'Mago 5', book: 14 });
    expect(t.text()).toContain('Só as magias do grimório: 14.');
  });

  it('says nothing about a rest to who can edit the sheet, whose list changes at any time', async () => {
    const t = await setup({ canEdit: true });
    expect(t.el.querySelector('h2')).not.toBeNull();
    expect(t.text()).toContain('Bruna · Druida 5');
    expect(t.text()).not.toContain('descanso longo');
  });

  it('gives the master their own title and foot', async () => {
    const t = await setup({}, { master: true });
    expect(t.text()).toContain('Preparar magias · Bruna');
    expect(t.text()).toContain('Druida 5 · o mestre troca a qualquer momento');
    expect(t.text()).toContain('Não gasta a troca de Bruna depois do descanso longo.');
    expect(t.text()).not.toContain('próximo descanso longo');
  });

  it('says "Salvando…" while the request is in the air', async () => {
    const t = await setup({}, { save: () => new Promise<void>(() => undefined) });
    await t.press('Salvar magias');
    expect(t.button('Salvando…').disabled).toBe(true);
    expect(t.button('Cancelar').disabled).toBe(true);
  });

  it('stays open on a stale revision, says nothing was saved and reads the sheet again', async () => {
    const t = await setup(
      {},
      { save: () => Promise.reject(new ConnectError('old', Code.Aborted)) },
    );
    await t.toggle('Curar Ferimentos');
    t.load.mockResolvedValueOnce(vm({ revision: 8 }));
    await t.press('Salvar magias');
    expect(t.el.querySelector('[role=alert]')?.textContent).toContain(
      'Nada foi salvo: confira a lista',
    );
    expect(t.close).not.toHaveBeenCalled();
    expect(t.box('Curar Ferimentos').checked).toBe(false);
    await t.press('Salvar magias');
    expect(t.save).toHaveBeenLastCalledWith('camp', 'c1', ['spell:a', 'spell:m'], 8);
  });

  it('stays open offline, with the choices', async () => {
    const t = await setup(
      {},
      { save: () => Promise.reject(new ConnectError('x', Code.Unavailable)) },
    );
    await t.press('Salvar magias');
    expect(t.el.querySelector('[role=alert]')?.textContent).toContain('A resposta não chegou');
    expect(t.close).not.toHaveBeenCalled();
  });

  it('closes on "Cancelar" without saving', async () => {
    const t = await setup();
    await t.press('Cancelar');
    expect(t.close).toHaveBeenCalledWith(undefined);
    expect(t.save).not.toHaveBeenCalled();
  });

  it('shows a spell stored meanwhile in its level after a stale refusal, unmarked, marks kept', async () => {
    const t = await setup(
      {},
      { save: () => Promise.reject(new ConnectError('old', Code.Aborted)) },
    );
    t.load.mockResolvedValueOnce(vm({ revision: 8, stored: ['spell:a', 'spell:c', 'spell:e'] }));
    await t.press('Salvar magias');
    expect(t.names()).toContain('Enfeitiçar Pessoa');
    expect(t.box('Enfeitiçar Pessoa').checked).toBe(false);
    expect(t.box('Raio Lunar').checked).toBe(true);
    expect(t.text()).toContain('Ver as outras 3 magias de 1º nível');
  });

  it('keeps the master’s "·" with the word before it', async () => {
    const t = await setup({}, { master: true });
    expect(t.el.querySelector('h2')!.textContent).toBe('Preparar magias\u00a0· Bruna');
  });

  it('keeps its height while there is a search', async () => {
    const t = await setup();
    const frame = t.el.querySelector<HTMLElement>('.frame')!;
    Object.defineProperty(frame, 'offsetHeight', { configurable: true, value: 500 });
    await t.search('rai');
    expect(frame.style.height).toBe('500px');
    await t.search('');
    expect(frame.style.height).toBe('');
  });

  it('searches without accents and says how many it found', async () => {
    const t = await setup();
    const said = () => t.el.querySelector('.found[role=status]')!.textContent!.trim();
    await t.search('restauracao');
    expect(t.names()).toEqual(['Restauração Menor']);
    expect(said()).toBe('1 magia encontrada.');
    await t.search('a');
    expect(said()).toMatch(/^\d+ magias encontradas\.$/);
    await t.search('zzz');
    expect(said()).toBe('Nenhuma magia encontrada.');
  });

  it('keeps the tapped row in place when rows come in above it', async () => {
    const t = await setup();
    const body = t.el.querySelector<HTMLElement>('.frame__body')!;
    Object.defineProperty(body, 'scrollTop', { writable: true, value: 40 });
    const row = t.box('Raio Lunar').closest<HTMLElement>('.row')!;
    const tops = [100, 300];
    row.getBoundingClientRect = () => ({ top: tops.shift() ?? 300 }) as DOMRect;
    await t.toggle('Raio Lunar');
    expect(body.scrollTop).toBe(240);
  });

  it('says the window already used in the neutral box', async () => {
    const t = await setup(
      {},
      {
        save: () =>
          Promise.reject(
            new ConnectError('no', Code.FailedPrecondition, undefined, [
              {
                desc: CharacterBlockedSchema,
                value: { reason: CharacterBlockedReason.PREPARE_NEEDS_LONG_REST },
              },
            ]),
          ),
      },
    );
    await t.press('Salvar magias');
    const alert = t.el.querySelector('[role=alert]')!;
    expect(alert.classList).toContain('mr-notice--neutral');
    expect(alert.textContent).toContain('Você já trocou as magias');
  });

  it('says a failed read, tries again and leaves the focus on the title', async () => {
    const t = await setup({}, { failLoads: 1 });
    expect(t.el.querySelector('[role=alert]')?.textContent).toContain('Não foi possível falar');
    expect(t.button('Salvar magias').disabled).toBe(true);
    await t.press('Tentar de novo');
    expect(t.names()).toContain('Alarme');
    expect(document.activeElement).toBe(t.el.querySelector('h2'));
  });

  it('opens on a phone with the panel that keeps the footer in view', () => {
    const before = window.matchMedia;
    window.matchMedia = (() => ({ matches: true })) as unknown as typeof window.matchMedia;
    const configs: { panelClass?: string }[] = [];
    const bottomSheet = {
      open: (_c: unknown, config: { panelClass?: string }) => {
        configs.push(config);
        return { afterDismissed: () => of(undefined) };
      },
    };
    openPrepareSpells({} as never, bottomSheet as never, {
      campaignId: 'c',
      characterId: 'x',
      characterName: 'Bruna',
      isMaster: false,
    });
    window.matchMedia = before;
    expect(configs[0].panelClass).toBe('mr-sheet-fit');
  });
});

describe('PrepareSpellsSheet: a save whose answer was lost', () => {
  const LOST = 'A resposta não chegou. Toque em “Salvar magias” para conferir.';
  const UNKNOWN =
    'Não deu para saber se a lista foi salva. Toque em “Salvar magias” para conferir.';
  const HALF = 'A lista que você salvou antes foi guardada; a mudança de agora, não.';
  const unanswered = () => new ConnectError('x', Code.Unavailable);
  const stale = () => new ConnectError('old', Code.Aborted);
  const used = () =>
    new ConnectError('no', Code.FailedPrecondition, undefined, [
      {
        desc: CharacterBlockedSchema,
        value: { reason: CharacterBlockedReason.PREPARE_NEEDS_LONG_REST },
      },
    ]);
  // "Curar Ferimentos" out and "Bom Fruto" in: what the first tap sends.
  const SENT = ['spell:a', 'spell:m', 'spell:b'];
  type Sheet = Awaited<ReturnType<typeof setup>>;
  const alert = (t: Sheet) => t.el.querySelector('[role=alert]')?.textContent?.trim() ?? '';

  async function lost(err: ConnectError = unanswered()) {
    const t = await setup();
    await t.toggle('Curar Ferimentos');
    await t.toggle('Bom Fruto');
    t.save.mockRejectedValueOnce(err);
    await t.press('Salvar magias');
    return t;
  }
  /** The next tap is refused, and the sheet read again holds `stored`. */
  async function tapAgain(t: Sheet, err: ConnectError, stored: string[], over = {}) {
    t.save.mockRejectedValueOnce(err);
    t.load.mockResolvedValueOnce(vm({ revision: 8, stored, ...over }));
    await t.press('Salvar magias');
  }

  for (const code of [
    Code.Unavailable,
    Code.DeadlineExceeded,
    Code.Unknown,
    Code.Internal,
    Code.Canceled,
  ]) {
    it(`does not say that nothing was saved (${Code[code]})`, async () => {
      const t = await lost(new ConnectError('x', code));
      expect(alert(t)).toContain(LOST);
      expect(t.text()).not.toContain('foi salvo');
      expect(t.close).not.toHaveBeenCalled();
    });
  }

  for (const [name, refusal] of [
    ['a stale revision', stale],
    ['the change already used', used],
  ] as const) {
    it(`closes as saved when ${name} hides the list it sent`, async () => {
      const t = await lost();
      await tapAgain(t, refusal(), ['spell:b', 'spell:m', 'spell:a', 'spell:k']);
      expect(t.close).toHaveBeenCalledWith('saved');
    });
  }

  it('says to wait after a save refused for speed, which the server did not store', async () => {
    const t = await lost(
      new ConnectError('slow', Code.Unavailable, new Headers({ 'Retry-After': '3' })),
    );
    expect(alert(t)).toContain('Espere 3 segundos');
    expect(t.text()).not.toContain('A resposta não chegou');
    t.save.mockRejectedValueOnce(stale());
    t.load.mockRejectedValueOnce(unanswered());
    await t.press('Salvar magias');
    expect(t.text()).not.toContain('Não deu para saber');
  });

  it('reads an always-prepared spell in either list as no difference', async () => {
    const t = await lost();
    // "Enfeitiçar Pessoa" became always prepared meanwhile, and is stored.
    const always = [{ ...option('e', 'Enfeitiçar Pessoa', 1), sourcePt: 'Círculo da Terra' }];
    await tapAgain(t, stale(), [...SENT, 'spell:e', 'spell:k'], { always });
    expect(t.close).toHaveBeenCalledWith('saved');
  });

  it('says the earlier list stayed and the change of now did not, with the marks kept', async () => {
    const t = await lost();
    await t.toggle('Alarme');
    await tapAgain(t, stale(), SENT);
    expect(alert(t)).toContain(HALF);
    expect(t.close).not.toHaveBeenCalled();
    expect(t.box('Alarme').checked).toBe(false);
    t.save.mockRejectedValueOnce(used());
    await t.press('Salvar magias');
    expect(t.save).toHaveBeenLastCalledWith('camp', 'c1', ['spell:m', 'spell:b'], 8);
    expect(alert(t)).toContain('Você já trocou as magias');
  });

  it('keeps its words when the stored list is another one', async () => {
    const t = await lost();
    await tapAgain(t, stale(), ['spell:a', 'spell:e']);
    expect(alert(t)).toContain('Nada foi salvo: confira a lista');
    expect(t.close).not.toHaveBeenCalled();
  });

  it('keeps its words for a list that was never unanswered', async () => {
    const t = await setup();
    await tapAgain(t, stale(), ['spell:a', 'spell:c', 'spell:m']);
    expect(alert(t)).toContain('Nada foi salvo: confira a lista');
    expect(t.close).not.toHaveBeenCalled();
  });

  for (const [name, refusal] of [
    ['a stale revision', stale],
    ['the change already used', used],
  ] as const) {
    it(`says it does not know when ${name} comes and the sheet cannot be read`, async () => {
      const t = await lost();
      t.save.mockRejectedValueOnce(refusal());
      t.load.mockRejectedValueOnce(unanswered());
      await t.press('Salvar magias');
      expect(alert(t)).toContain(UNKNOWN);
      expect(t.text()).not.toContain('Nada foi salvo');
      expect(t.close).not.toHaveBeenCalled();
    });
  }
});
