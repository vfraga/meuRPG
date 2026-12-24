import { create } from '@bufbuild/protobuf';
import { NO_ERRORS_SCHEMA } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, convertToParamMap } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';
import { BehaviorSubject } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  MapBlockedReason,
  MapBlockedSchema,
  MapSchema,
} from '../../../../gen/meurpg/maps/v1/maps_pb';
import { AuthService } from '../../../core/auth/auth.service';
import { CampaignsService } from '../../../core/campaigns/campaigns.service';
import { CombatOnMap } from '../../../core/maps/combat-on-map';
import { MapsClient } from '../../../core/maps/maps-client';
import { OpenSessionLookup } from '../../../core/play/open-session';
import { fakeSession, stubAssign } from '../../../shared/leave-question/sign-out-testing';
import { MapManage } from '../map-manage/map-manage';
import { MapLiveClient } from './map-live';
import { MapPage } from './map-page';

describe('MapPage, "Apagar mapa"', () => {
  /** The refusal exactly as DeleteMap sends it: failed_precondition + MapBlocked detail. */
  function refusal(reason: MapBlockedReason): ConnectError {
    return new ConnectError('refused', Code.FailedPrecondition, undefined, [
      { desc: MapBlockedSchema, value: create(MapBlockedSchema, { reason }) },
    ]);
  }

  async function deleteMessage(reason: MapBlockedReason): Promise<string> {
    const api = { delete: vi.fn().mockRejectedValue(refusal(reason)), get: vi.fn() };
    TestBed.configureTestingModule({
      providers: [
        { provide: MapsClient, useValue: api },
        { provide: CampaignsService, useValue: {} },
        { provide: CombatOnMap, useValue: {} },
        { provide: OpenSessionLookup, useValue: {} },
        { provide: MapLiveClient, useValue: {} },
        { provide: Router, useValue: { navigate: vi.fn() } },
        {
          provide: ActivatedRoute,
          useValue: {
            paramMap: new BehaviorSubject(convertToParamMap({})),
            queryParamMap: new BehaviorSubject(convertToParamMap({})),
          },
        },
      ],
    });
    const page = TestBed.createComponent(MapPage).componentInstance as unknown as {
      state: { setMap(m: unknown): void };
      campaignId: { set(v: string): void };
      deleteMap: () => Promise<void>;
    };
    page.campaignId.set('c1');
    page.state.setMap(create(MapSchema, { id: 'm1', name: 'Cripta' }));
    try {
      await page.deleteMap();
    } catch (e) {
      return (e as Error).message;
    }
    return '';
  }

  for (const [name, reason, words] of [
    ['COMBAT_RUNNING', MapBlockedReason.COMBAT_RUNNING, 'Há um combate neste mapa'],
    ['TREASURE_CONVERTED', MapBlockedReason.TREASURE_CONVERTED, 'virou XP'],
    ['TREASURE_FOUND', MapBlockedReason.TREASURE_FOUND, 'Desmarque-o antes de apagar o mapa'],
  ] as const) {
    it(`says why a refusal for ${name} cannot be done, not that the server is unreachable`, async () => {
      const message = await deleteMessage(reason);
      expect(message).toContain(words);
      expect(message).not.toMatch(/falar com o servidor/);
    });
  }
});

describe('MapPage, leaving (#1641)', () => {
  let location: ReturnType<typeof stubAssign>;
  beforeEach(() => (location = stubAssign()));
  afterEach(() => location.restore());

  for (const [button, leave] of [
    ['Continuar editando', false],
    ['Sair e descartar', true],
  ] as const) {
    it(`asks its "may I go?" before "Sair": "${button}"`, async () => {
      const session = fakeSession();
      TestBed.configureTestingModule({
        providers: [
          session.provider,
          { provide: MapsClient, useValue: {} },
          { provide: CampaignsService, useValue: {} },
          { provide: CombatOnMap, useValue: {} },
          { provide: OpenSessionLookup, useValue: {} },
          { provide: MapLiveClient, useValue: {} },
          { provide: Router, useValue: {} },
          {
            provide: ActivatedRoute,
            useValue: {
              paramMap: new BehaviorSubject(convertToParamMap({})),
              queryParamMap: new BehaviorSubject(convertToParamMap({})),
            },
          },
        ],
      });
      const auth = TestBed.inject(AuthService);
      await auth.refresh();
      const page = TestBed.createComponent(MapPage).componentInstance;
      const ask = vi.spyOn(page, 'confirmLeave').mockResolvedValue(leave);
      await auth.signOut();
      expect(ask).toHaveBeenCalledTimes(1);
      expect(session.calls.includes('SignOut')).toBe(leave);
    });
  }
});

describe('MapPage, the name typed in "Renomear" on a phone (#1641)', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('asks before leaving', async () => {
    const none = () => undefined;
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('max-width'),
      media: query,
      addListener: none,
      removeListener: none,
      addEventListener: none,
      removeEventListener: none,
    }));
    TestBed.configureTestingModule({
      providers: [
        fakeSession().provider,
        { provide: MapsClient, useValue: {} },
        { provide: CampaignsService, useValue: {} },
        { provide: CombatOnMap, useValue: {} },
        { provide: OpenSessionLookup, useValue: {} },
        { provide: MapLiveClient, useValue: {} },
        { provide: Router, useValue: {} },
        {
          provide: ActivatedRoute,
          useValue: {
            paramMap: new BehaviorSubject(convertToParamMap({})),
            queryParamMap: new BehaviorSubject(convertToParamMap({})),
          },
        },
      ],
    });
    // The head alone: the lists under it read the server.
    TestBed.overrideComponent(MapPage, {
      remove: { imports: [MapManage] },
      add: { schemas: [NO_ERRORS_SCHEMA] },
    });
    const fixture = TestBed.createComponent(MapPage);
    const page = fixture.componentInstance as unknown as {
      state: { setMap(m: unknown): void };
      campaignId: { set(v: string): void };
      phase: { set(v: string): void };
      isMaster: { set(v: boolean): void };
      confirmLeave(): boolean | Promise<boolean>;
    };
    page.campaignId.set('c1');
    page.state.setMap(create(MapSchema, { id: 'm1', name: 'Cripta' }));
    page.isMaster.set(true);
    page.phase.set('ready');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    el.querySelector<HTMLButtonElement>('.title__rename')!.click();
    fixture.detectChanges();
    const field = el.querySelector('input')!;
    field.value = 'Cripta funda';
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    void page.confirmLeave();
    fixture.detectChanges();
    expect(el.querySelector('app-leave-question')?.textContent).toContain(
      'O que você escreveu no nome do mapa ainda não foi salvo.',
    );
  });
});
