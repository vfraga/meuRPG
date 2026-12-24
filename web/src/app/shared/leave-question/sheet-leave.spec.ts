import { Location } from '@angular/common';
import { provideLocationMocks } from '@angular/common/testing';
import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatDialog } from '@angular/material/dialog';
import { Router, provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { firstValueFrom } from 'rxjs';

import { nextTurn } from '../../../test-settle';
import { CreaturesClient } from '../../core/creatures/creatures-client';
import {
  FakeCreaturesClient,
  familiarSpell,
  raven,
  summonAnswer,
} from '../../core/creatures/creatures-testing';
import { ImageGenClient } from '../../core/images/imagegen-client';
import { FakeImageGenClient, done, reference } from '../../core/images/imagegen-testing';
import { ImageRun } from '../../core/images/imagegen-run';
import { ShownImageClient } from '../../core/images/shown-client';
import { MapsClient } from '../../core/maps/maps-client';
import { RosterClient } from '../../core/maps/roster-client';
import { OpenSessionLookup } from '../../core/play/open-session';
import type { ConsumableVm } from '../../core/characters/consumable-vm';
import { openLastCharge } from '../../pages/character-sheet/charges/last-charge-sheet';
import { ImageGenerationKind } from '../../../gen/meurpg/maps/v1/imagegen_pb';
import { openImageGenerate } from '../image-generate/open-image-generate';
import { openSheet } from '../sheet/sheet-host';
import { openUseConsumable } from '../consumable-use/use-consumable-sheet';
import { SummonSheet, type SummonSheetData } from '../summon-sheet/summon-sheet';
import { askBeforeLeaving } from './leave-guard';
import { LeaveDialog } from './leave-dialog';
import { LeaveQuestion, typedIn } from './leave-question';

@Component({
  selector: 'app-probe-page',
  template: '',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
class Page {
  confirmLeave(): boolean {
    return true;
  }
}

/** A page with a form of its own, under a sheet: it holds typed text too. */
@Component({
  selector: 'app-typed-page',
  imports: [LeaveDialog],
  template: `<input class="diary" [value]="diary()" (input)="type($event)" />
    <app-leave-question [leave]="leave" />`,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
class TypedPage {
  readonly diary = signal('');
  readonly leave = new LeaveQuestion(() => (this.diary() ? typedIn('nas notas') : null));
  type(event: Event): void {
    this.diary.set((event.target as HTMLInputElement).value);
  }
  confirmLeave(): boolean | Promise<boolean> {
    return this.leave.confirm();
  }
}

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

/** What each sheet is, how it opens over the page, and what is typed in it. */
const sheets = [
  {
    tag: 'app-image-generate-dialog',
    where: 'no pedido de imagem',
    field: 'textarea',
    typed: 'Uma ponte de corda',
    open: () =>
      openImageGenerate(TestBed.inject(MatDialog), TestBed.inject(MatBottomSheet), {
        campaignId: 'camp-1',
        origin: { kind: 'map', mapId: 'map-1', name: 'Porão', hasGrid: true, revealed: true },
      }),
  },
  {
    tag: 'app-last-charge-sheet',
    where: 'em “Última carga”',
    field: 'input',
    typed: '7',
    open: () =>
      openLastCharge(TestBed.inject(MatDialog), TestBed.inject(MatBottomSheet), {
        itemName: 'Varinha de teia',
        max: 7,
        canApp: true,
        canType: true,
        preferApp: false,
        roll: () => new Promise(() => undefined),
      }),
  },
  {
    tag: 'app-summon-sheet',
    where: `em “${familiarSpell().namePt}”`,
    field: 'input[name=name]',
    typed: 'Nanquim',
    open: () =>
      openSheet<SummonSheet, SummonSheetData, unknown>(
        TestBed.inject(MatDialog),
        TestBed.inject(MatBottomSheet),
        SummonSheet,
        {
          data: { campaignId: 'camp-1', characterId: 'char-1', spellKey: familiarSpell().spellKey },
          ariaLabel: familiarSpell().namePt,
          labelledBy: 'summon-t',
          ...({ closeOnNavigation: false } as object),
        },
      ),
  },
  {
    tag: 'app-use-consumable-sheet',
    where: 'em “Usar · Poção de cura”',
    field: 'input[id=use-consumable-face-0]',
    typed: '3',
    open: () =>
      openUseConsumable(TestBed.inject(MatDialog), TestBed.inject(MatBottomSheet), {
        itemName: 'Poção de cura',
        kind: 'potion',
        consumable: {
          kind: 'potion',
          costsAction: true,
          heal: { count: 2, sides: 4, modifier: 2, text: '2d4 + 2' },
        } satisfies ConsumableVm,
        effectPt: 'Cura 2d4 + 2',
        left: 2,
        actingFor: null,
        inCombat: null,
        blockedBy: null,
        canApp: true,
        canType: true,
        preferApp: false,
        loadTargets: async () => ({ targets: [], inCombat: false, error: null }),
        reread: async () => ({}),
        use: () => new Promise(() => undefined),
      }),
  },
];

describe('a sheet over a page that holds something typed asks before a navigation (#1641)', () => {
  beforeEach(() => {
    const creatures = new FakeCreaturesClient();
    creatures.options = summonAnswer([familiarSpell()]);
    creatures.blocks.set('monster:raven', raven());
    const images = new FakeImageGenClient();
    images.references.set(ImageGenerationKind.MAP_SCENE, reference({}));
    images.references.set(ImageGenerationKind.TEXTURED_MAP, reference({}));
    ImageRun.retryDelayMs = 0;
    TestBed.configureTestingModule({
      providers: [
        provideRouter([
          { path: 'antes', component: Page },
          { path: 'escrita', component: TypedPage, canDeactivate: [askBeforeLeaving] },
          { path: 'pagina', component: Page, canDeactivate: [askBeforeLeaving] },
          { path: 'livre', component: Page },
          { path: 'outra', component: Page },
        ]),
        provideLocationMocks(),
        { provide: CreaturesClient, useValue: creatures },
        { provide: ImageGenClient, useValue: images },
        { provide: ShownImageClient, useValue: {} },
        { provide: OpenSessionLookup, useValue: { currentMap: async () => null } },
        { provide: RosterClient, useValue: { list: async () => [] } },
        { provide: MapsClient, useValue: { get: async () => ({ tokens: [] }) } },
      ],
    });
  });

  afterEach(async () => {
    ImageRun.retryDelayMs = 1000;
    TestBed.inject(MatDialog).closeAll();
    await turns();
  });

  const turns = async () => {
    for (let i = 0; i < 8; i++) {
      TestBed.tick();
      await nextTurn();
    }
    TestBed.tick();
  };

  async function onPage(open: () => unknown, url = '/pagina') {
    const router = TestBed.inject(Router);
    // With an outlet, so the route's guard is handed the page.
    const harness = await RouterTestingHarness.create();
    router.initialNavigation();
    await harness.navigateByUrl('/antes');
    await harness.navigateByUrl(url);
    let closed = false;
    let answer: unknown;
    void firstValueFrom(open() as ReturnType<typeof openImageGenerate>, {
      defaultValue: undefined,
    }).then((value) => {
      closed = true;
      answer = value;
    });
    await turns();
    return { router, closed: () => closed, answer: () => answer };
  }

  const back = async () => {
    TestBed.inject(Location).back();
    await turns();
  };
  const type = async (selector: string, value: string) => {
    const field = document.querySelector<HTMLInputElement>(
      `:is(mat-dialog-container, mat-bottom-sheet-container) ${selector}`,
    )!;
    field.value = value;
    field.dispatchEvent(new Event('input'));
    await turns();
    return field;
  };
  const question = () => document.querySelector('app-leave-question dialog');
  const press = async (label: string) => {
    Array.from(document.querySelectorAll<HTMLButtonElement>('app-leave-question button'))
      .find((b) => plain(b.textContent) === label)!
      .click();
    await turns();
  };
  const click = async (tag: string, label: string) => {
    Array.from(document.querySelectorAll<HTMLButtonElement>(`${tag} button`))
      .find((b) => plain(b.textContent).includes(label))!
      .click();
    await turns();
  };

  for (const sheet of sheets) {
    describe(sheet.tag, () => {
      it('asks inside itself, and "Continuar editando" keeps the sheet and the text', async () => {
        const s = await onPage(sheet.open);
        await type(sheet.field, sheet.typed);
        await back();
        expect(question()?.closest(sheet.tag)).toBeTruthy();
        expect(plain(question()!.textContent)).toContain(
          `O que você escreveu ${sheet.where} ainda não foi salvo.`,
        );
        await press('Continuar editando');
        expect(question()).toBeNull();
        expect(s.router.url).toBe('/pagina');
        expect(s.closed()).toBe(false);
        expect(document.querySelector<HTMLInputElement>(`${sheet.tag} ${sheet.field}`)!.value).toBe(
          sheet.typed,
        );
      });

      it('leaves on "Sair e descartar", and the sheet is gone', async () => {
        const s = await onPage(sheet.open);
        await type(sheet.field, sheet.typed);
        await back();
        await press('Sair e descartar');
        expect(s.router.url).toBe('/antes');
        expect(s.closed()).toBe(true);
        expect(document.querySelector(sheet.tag)).toBeNull();
      });

      it('asks nothing when only opened, and closes with the navigation', async () => {
        const s = await onPage(sheet.open);
        await back();
        expect(question()).toBeNull();
        expect(s.router.url).toBe('/antes');
        expect(s.closed()).toBe(true);
      });

      // No guard on the route: only the sheet's own watch of the navigation closes it.
      it('closes when a page with no guard goes to another path', async () => {
        const s = await onPage(sheet.open, '/livre');
        await s.router.navigateByUrl('/outra');
        await turns();
        expect(s.closed()).toBe(true);
        expect(document.querySelector(sheet.tag)).toBeNull();
      });

      it('stays open when only the query of a page with no guard changes', async () => {
        const s = await onPage(sheet.open, '/livre');
        await s.router.navigateByUrl('/livre?aba=2');
        await turns();
        expect(s.router.url).toBe('/livre?aba=2');
        expect(s.closed()).toBe(false);
        expect(document.querySelector(sheet.tag)).toBeTruthy();
      });
    });
  }

  describe('the last charge, after a typed 20 that asks for the regain die', () => {
    const tag = 'app-last-charge-sheet';

    /** The sheet with a roll the test answers by hand, and the 20 sent. */
    async function twentySent() {
      const answers: ((out: unknown) => void)[] = [];
      const s = await onPage(() =>
        openLastCharge(TestBed.inject(MatDialog), TestBed.inject(MatBottomSheet), {
          itemName: 'Varinha de teia',
          max: 7,
          canApp: true,
          canType: true,
          preferApp: false,
          roll: () => new Promise<never>((resolve) => answers.push(resolve as never)),
        }),
      );
      await type('input', '20');
      await click(tag, 'Confirmar');
      const answer = async (out: unknown) => {
        answers.shift()!(out);
        await turns();
      };
      return { ...s, answer };
    }

    it('keeps asking when the server wants the die while the question is open', async () => {
      const s = await twentySent();
      await back();
      expect(question()?.closest(tag)).toBeTruthy();
      await s.answer({ kind: 'regain', faces: 6 });
      expect(question()?.closest(tag)).toBeTruthy();
      expect(s.router.url).toBe('/pagina');
      expect(s.closed()).toBe(false);
    });

    it('asks at the regain step with the field still empty', async () => {
      const s = await twentySent();
      await s.answer({ kind: 'regain', faces: 6 });
      await back();
      expect(question()?.closest(tag)).toBeTruthy();
      expect(s.router.url).toBe('/pagina');
    });

    it('asks nothing once the charge is settled', async () => {
      const s = await twentySent();
      await s.answer({ kind: 'regain', faces: 6 });
      await type('input', '4');
      await click(tag, 'Confirmar');
      await s.answer({ kind: 'done', d20: 20 });
      expect(s.closed()).toBe(true);
      await back();
      expect(question()).toBeNull();
      expect(s.router.url).toBe('/antes');
    });
  });

  describe('the image sheet closed by a navigation answers as its own close does', () => {
    it('tells the opener what was made when the page then keeps the person', async () => {
      (TestBed.inject(ImageGenClient) as unknown as FakeImageGenClient).polls = [done('img-1', 1)];
      const s = await onPage(() => {
        const diary = document.querySelector<HTMLInputElement>('input.diary')!;
        diary.value = 'A ponte caiu';
        diary.dispatchEvent(new Event('input'));
        return sheets[0].open();
      }, '/escrita');
      await type('textarea', 'Uma cripta úmida');
      await click(sheets[0].tag, 'Gerar imagem');
      await back();
      expect(s.closed()).toBe(true);
      expect(s.answer()).toMatchObject({ generated: 1, lastImageId: 'img-1' });
      await press('Continuar editando');
      expect(s.router.url).toBe('/escrita');
    });
  });

  describe('the sheet and the page both hold typed text', () => {
    const lastCharge = sheets[1];
    const diary = () => document.querySelector<HTMLInputElement>('input.diary')!;

    /** The page's text written, then the sheet opened over it. */
    const both = () =>
      onPage(() => {
        diary().value = 'A ponte caiu';
        diary().dispatchEvent(new Event('input'));
        return lastCharge.open();
      }, '/escrita');

    it('closes the sheet before the page asks, and "Continuar editando" keeps the page', async () => {
      const s = await both();
      await type(lastCharge.field, '7');
      await back();
      expect(question()?.closest(lastCharge.tag)).toBeTruthy();
      await press('Sair e descartar');
      expect(document.querySelector(lastCharge.tag)).toBeNull();
      expect(s.closed()).toBe(true);
      expect(plain(question()?.textContent)).toContain('O que você escreveu nas notas');
      expect(question()!.closest('[aria-hidden="true"]')).toBeNull();
      await press('Continuar editando');
      expect(question()).toBeNull();
      expect(s.router.url).toBe('/escrita');
      expect(diary().value).toBe('A ponte caiu');
    });

    it('leaves once both are discarded', async () => {
      const s = await both();
      await type(lastCharge.field, '7');
      await back();
      await press('Sair e descartar');
      await press('Sair e descartar');
      expect(s.router.url).toBe('/antes');
    });

    it('closes a sheet with nothing typed before the page asks', async () => {
      await both();
      await back();
      expect(document.querySelector(lastCharge.tag)).toBeNull();
      expect(plain(question()?.textContent)).toContain('O que você escreveu nas notas');
    });
  });

  it('keeps the sheet under the question when Esc answers it', async () => {
    const s = await onPage(sheets[1].open);
    await type(sheets[1].field, '7');
    await back();
    question()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await turns();
    expect(s.closed()).toBe(false);
  });

  it('asks in the phone’s bottom sheet too', async () => {
    const none = () => undefined;
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('max-width'),
      media: query,
      addListener: none,
      removeListener: none,
      addEventListener: none,
      removeEventListener: none,
    }));
    try {
      const s = await onPage(sheets[1].open);
      await type(sheets[1].field, '7');
      await back();
      expect(question()?.closest('mat-bottom-sheet-container')).toBeTruthy();
      await press('Sair e descartar');
      expect(s.router.url).toBe('/antes');
      expect(s.closed()).toBe(true);
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
