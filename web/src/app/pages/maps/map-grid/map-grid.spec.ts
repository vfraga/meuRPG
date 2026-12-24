import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { of } from 'rxjs';

import { Role } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { CampaignsService } from '../../../core/campaigns/campaigns.service';
import { FakeMapsClient, mapMessage, mapResponse } from '../../../core/maps/maps-testing';
import { MapsClient } from '../../../core/maps/maps-client';
import { MapGrid } from './map-grid';
import { nextTurn } from '../../../../test-settle';

describe('MapGrid, the older grid page, on a calibrated map (RN-25)', () => {
  async function setup(map: ReturnType<typeof mapMessage>) {
    const api = new FakeMapsClient();
    api.responses.set(map.id, mapResponse(map));
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: api },
        {
          provide: CampaignsService,
          useValue: {
            getCampaign: () =>
              Promise.resolve({
                campaign: {
                  id: 'camp-1',
                  name: 'Mirathel',
                  myRole: Role.MASTER,
                  awaitingApproval: false,
                },
              }),
          },
        },
        {
          provide: ActivatedRoute,
          useValue: {
            paramMap: of(convertToParamMap({ id: 'camp-1', mapId: map.id })),
            queryParamMap: of(convertToParamMap({})),
          },
        },
      ],
    });
    const fixture = TestBed.createComponent(MapGrid);
    fixture.detectChanges();
    for (let i = 0; i < 3; i++) {
      await nextTurn();
      await fixture.whenStable();
      fixture.detectChanges();
    }
    return { fixture, el: fixture.nativeElement as HTMLElement, api };
  }
  const text = (el: HTMLElement) =>
    (el.textContent ?? '').replace(/\u00a0/g, ' ').replace(/\s+/g, ' ');

  it('says what the marked square is worth, caps the columns at what 200 rules columns allow, and keeps the factor on save', async () => {
    // Factor 4 (6 m): the drawing has at most 50 columns, and each square of it is 6 m.
    const { fixture, el, api } = await setup(
      mapMessage('map-4', 'Torre', {
        gridColumns: 80,
        gridRows: 52,
        drawnColumns: 20,
        drawnRows: 13,
        squareFactor: 4,
      }),
    );
    expect(text(el)).toContain('O quadrado marcado tem 6 m.');
    expect(text(el)).toContain('De 4 a 50.');
    const input = el.querySelector<HTMLInputElement>('input')!;
    expect(input.value).toBe('20');
    input.value = '51';
    input.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(text(el)).toContain('Use um número inteiro de 4 a 50.');
    input.value = '30';
    input.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    // The rules' grid is the drawing's times 4: 120 × 80 squares.
    expect(text(el)).toContain('120 × 80');
    Array.from(el.querySelectorAll('button'))
      .find((b) => b.textContent?.includes('Salvar'))
      ?.click();
    await fixture.whenStable();
    expect(api.calls.some((c) => c === 'setGrid map-4 30 x4')).toBe(true);
  });

  it('a map never calibrated still says 1,5 m', async () => {
    const { el } = await setup(
      mapMessage('map-1', 'Caverna', {
        gridColumns: 24,
        gridRows: 16,
        drawnColumns: 24,
        drawnRows: 16,
        squareFactor: 1,
      }),
    );
    expect(text(el)).toContain('O quadrado marcado tem 1,5 m.');
    expect(text(el)).toContain('De 4 a 200.');
  });

  it('takes the whole range the server and the map editor take: 4 to 200 columns', async () => {
    const { fixture, el } = await setup(
      mapMessage('map-1', 'Caverna', {
        gridColumns: 120,
        gridRows: 80,
        drawnColumns: 120,
        drawnRows: 80,
        squareFactor: 1,
      }),
    );
    const input = el.querySelector<HTMLInputElement>('input')!;
    const type = (value: string) => {
      input.value = value;
      input.dispatchEvent(new Event('input'));
      fixture.detectChanges();
    };
    for (const ok of ['4', '120', '200']) {
      type(ok);
      expect(text(el)).not.toContain('Use um número inteiro');
    }
    for (const bad of ['3', '201']) {
      type(bad);
      expect(text(el)).toContain('Use um número inteiro de 4 a 200.');
    }
  });

  it('does not send the factor it read when the page opened after another tab recalibrated the map', async () => {
    const { fixture, el, api } = await setup(
      mapMessage('map-4', 'Torre', {
        gridColumns: 80,
        gridRows: 52,
        drawnColumns: 20,
        drawnRows: 13,
        squareFactor: 4,
      }),
    );
    // Another tab calibrates the map to 6 (9 m) while this page is open.
    api.responses.set(
      'map-4',
      mapResponse(
        mapMessage('map-4', 'Torre', {
          gridColumns: 120,
          gridRows: 78,
          drawnColumns: 20,
          drawnRows: 13,
          squareFactor: 6,
        }),
      ),
    );
    Array.from(el.querySelectorAll('button'))
      .find((b) => b.textContent?.includes('Salvar'))
      ?.click();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(api.calls.some((c) => c.startsWith('setGrid'))).toBe(false);
    // The page now shows the map as it is, and asks to be checked again.
    expect(text(el)).toContain('O quadrado marcado tem 9 m.');
    expect(text(el)).toContain('A calibração do mapa mudou em outra janela');
    Array.from(el.querySelectorAll('button'))
      .find((b) => b.textContent?.includes('Salvar'))
      ?.click();
    await nextTurn();
    await fixture.whenStable();
    expect(api.calls.some((c) => c === 'setGrid map-4 20 x6')).toBe(true);
  });

  describe('a grid change that would erase asks first (#1639)', () => {
    const painted = () => {
      const wall = new Uint8Array(48);
      wall[0] = 1;
      return wall;
    };
    const gridMap = (over: Parameters<typeof mapMessage>[2] = {}) =>
      mapMessage('map-1', 'Caverna', {
        gridColumns: 24,
        gridRows: 16,
        drawnColumns: 24,
        drawnRows: 16,
        squareFactor: 1,
        fogEnabled: false,
        ...over,
      });
    const layers = (wall: Uint8Array) => ({
      $typeName: 'meurpg.maps.v1.GetMapLayersResponse' as const,
      gridColumns: 24,
      gridRows: 16,
      layersRevision: 1,
      difficultTerrain: new Uint8Array(),
      wall,
      cover: new Uint8Array(),
      light: new Uint8Array(),
      doors: new Uint8Array(),
      noPass: new Uint8Array(),
      surface: new Uint8Array(),
      fogWithheld: false,
    });
    const press = async (s: Awaited<ReturnType<typeof setup>>, label: string): Promise<void> => {
      Array.from(s.el.querySelectorAll('button'))
        .find((b) => b.textContent?.trim() === label)!
        .click();
      for (let i = 0; i < 3; i++) {
        await nextTurn();
        await s.fixture.whenStable();
        s.fixture.detectChanges();
      }
    };
    const type = (s: Awaited<ReturnType<typeof setup>>, value: string) => {
      const input = s.el.querySelector<HTMLInputElement>('input')!;
      input.value = value;
      input.dispatchEvent(new Event('input'));
      s.fixture.detectChanges();
    };
    const writes = (s: Awaited<ReturnType<typeof setup>>) =>
      s.api.calls.filter((c) => c.startsWith('setGrid'));
    const warning =
      'Mudar a grade apaga o terreno, as paredes, a cobertura, a luz e as portas pintados, e o que os jogadores já viram.';

    async function paintedPage() {
      const s = await setup(gridMap());
      s.api.layersResponse = layers(painted());
      type(s, '25');
      return s;
    }

    it('writes nothing until the question is answered, then writes', async () => {
      const s = await paintedPage();
      await press(s, 'Salvar grade');
      expect(writes(s)).toEqual([]);
      expect(text(s.el)).toContain('Mudar a grade?');
      expect(text(s.el)).toContain(warning);
      await press(s, 'Apagar e mudar a grade');
      expect(writes(s)).toEqual(['setGrid map-1 25']);
    });

    it('"Voltar" writes nothing and keeps the typed number', async () => {
      const s = await paintedPage();
      await press(s, 'Salvar grade');
      await press(s, 'Voltar');
      expect(writes(s)).toEqual([]);
      expect(text(s.el)).not.toContain('Mudar a grade?');
      expect(s.el.querySelector<HTMLInputElement>('input')!.value).toBe('25');
    });

    it('asks on a map with fog on and nothing painted', async () => {
      const s = await setup(gridMap({ fogEnabled: true }));
      type(s, '25');
      await press(s, 'Salvar grade');
      expect(writes(s)).toEqual([]);
      expect(text(s.el)).toContain('Mudar a grade?');
    });

    it('saves at once with nothing painted, with the same columns, and without a grid', async () => {
      const empty = await setup(gridMap());
      type(empty, '25');
      await press(empty, 'Salvar grade');
      expect(writes(empty)).toEqual(['setGrid map-1 25']);

      TestBed.resetTestingModule();
      const same = await setup(gridMap());
      same.api.layersResponse = layers(painted());
      await press(same, 'Salvar grade');
      expect(writes(same)).toEqual(['setGrid map-1 24']);

      TestBed.resetTestingModule();
      const none = await setup(gridMap({ gridColumns: 0, gridRows: 0, drawnColumns: 0 }));
      await press(none, 'Salvar grade');
      expect(writes(none)).toEqual(['setGrid map-1 20']);
    });

    it('writes nothing and says so when what is painted cannot be read', async () => {
      const s = await setup(gridMap());
      s.api.layers = () => Promise.reject(new Error('down'));
      type(s, '25');
      await press(s, 'Salvar grade');
      expect(writes(s)).toEqual([]);
      expect(text(s.el)).toContain(
        'Não deu para ler o que está pintado no mapa. A grade não foi salva.',
      );
    });

    it('"Voltar" is off while the confirmed write is on its way', async () => {
      const s = await paintedPage();
      await press(s, 'Salvar grade');
      vi.spyOn(s.api, 'setGrid').mockReturnValue(new Promise<never>(() => undefined));
      await press(s, 'Apagar e mudar a grade');
      const back = Array.from(s.el.querySelectorAll('button')).find(
        (b) => b.textContent?.trim() === 'Voltar',
      )!;
      expect(back.getAttribute('aria-disabled')).toBe('true');
      back.click();
      s.fixture.detectChanges();
      expect(text(s.el)).toContain('Mudar a grade?');
    });

    it('checks the calibration again after the answer', async () => {
      const s = await paintedPage();
      await press(s, 'Salvar grade');
      s.api.responses.set('map-1', mapResponse(gridMap({ gridColumns: 48, squareFactor: 2 })));
      await press(s, 'Apagar e mudar a grade');
      expect(writes(s)).toEqual([]);
      expect(text(s.el)).toContain('A calibração do mapa mudou em outra janela');
    });
  });
});
