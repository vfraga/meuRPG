import { DOCUMENT } from '@angular/common';
import {
  Component,
  DestroyRef,
  HostListener,
  Injector,
  computed,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';

import { Role } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type { Map as MapMessage } from '../../../../gen/meurpg/maps/v1/maps_pb';
import { CampaignsService } from '../../../core/campaigns/campaigns.service';
import { CombatOnMap } from '../../../core/maps/combat-on-map';
import { editorErrorMessage, mapErrorMessage } from '../../../core/maps/map-errors';
import { MapState } from '../../../core/maps/map-state';
import { MapsClient } from '../../../core/maps/maps-client';
import { OpenSessionLookup } from '../../../core/play/open-session';
import { openImagePicker } from '../../../shared/gallery-picker/image-picker-dialog/image-picker-dialog';
import { PHONE_QUERY, mediaQuery } from '../../../shared/map-view/media-query';
import type { GenerateOutcome } from '../../../shared/image-generate/image-generate.types';
import { MapEditor } from '../map-editor/map-editor';
import { MapHead } from '../map-head/map-head';
import { MapManage } from '../map-manage/map-manage';
import { PlayerMap } from '../player-map/player-map';
import { MapLive, MapLiveClient } from './map-live';
import { askOnSignOut } from '../../../shared/leave-question/ask-on-sign-out';
import { LeaveDialog } from '../../../shared/leave-question/leave-dialog';
import { LeaveQuestion, typedIn } from '../../../shared/leave-question/leave-question';
import { UnsavedForms } from '../../../shared/leave-question/unsaved-forms';

type Phase = 'loading' | 'ready' | 'gone' | 'error';

/** The phase a map state that is not ready lands the page on (a map that is open leaves it `undefined`). */
const PHASE_OF_STATUS: Partial<Record<string, Phase>> = { gone: 'gone', error: 'error' };

/**
 * `/campaigns/:id/maps/:mapId` (MR-008, MR-009): one map, in the form that
 * fits who is looking and where.
 *
 * - The master on a computer gets the editor (E5-23).
 * - The master on a phone gets the pan-and-zoom map with the reveal lists
 *   (E5-24).
 * - A player gets the viewer (E5-25, E5-26): revealed points and visible
 *   tokens only. A map the player may not see is `not_found`, the same
 *   answer as a map that does not exist.
 *
 * The page loads the campaign (to know the role), the map and the campaign's
 * maps, and runs the header's calls ("Esconder", "Trocar imagem",
 * "Renomear", "Apagar mapa"). For the master it also asks whether the open
 * session is on this map, so deleting it warns about that (E6-27).
 */
@Component({
  selector: 'app-map-page',
  imports: [
    LeaveDialog,
    MapEditor,
    MapHead,
    MapManage,
    MatIconModule,
    MatProgressSpinnerModule,
    PlayerMap,
    RouterLink,
  ],
  providers: [UnsavedForms],
  templateUrl: './map-page.html',
  styleUrl: './map-page.scss',
})
export class MapPage {
  private readonly api = inject(MapsClient);
  private readonly campaigns = inject(CampaignsService);
  private readonly liveClient = inject(MapLiveClient);
  private readonly document = inject(DOCUMENT);
  private readonly combat = inject(CombatOnMap);
  private readonly dialog = inject(MatDialog);
  private readonly injector = inject(Injector);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly sessions = inject(OpenSessionLookup);

  protected readonly phone = mediaQuery(PHONE_QUERY);
  protected readonly campaignId = signal('');
  protected readonly phase = signal<Phase>('loading');
  protected readonly isMaster = signal(false);
  protected readonly maps = signal<readonly MapMessage[]>([]);
  protected readonly busy = signal(false);
  protected readonly notice = signal<string | null>(null);
  protected readonly fromSession = signal(false);
  /** The open session's number when it is on this map (the master only). */
  protected readonly currentSession = signal<number | null>(null);
  /** The open session's number, on any map (a treasure marked found counts in its summary). */
  protected readonly sessionNumber = signal<number | null>(null);
  /** A combat that has not ended runs on this map: the grid and the image cannot change. */
  protected readonly combatRunning = signal(false);
  /** A treasure of this map is marked found, or was turned into XP: the server refuses to delete the map. */
  protected readonly treasureFound = computed(() =>
    this.state.points().some((p) => p.treasureFoundAt !== undefined),
  );
  protected readonly treasureConverted = computed(() =>
    this.state.points().some((p) => p.treasureConverted),
  );
  /** A new grid or a new image would erase painting or what the players saw (the editor tells). */
  protected readonly erases = signal(false);

  protected readonly state = new MapState((mapId) => this.api.get(this.campaignId(), mapId));
  protected readonly map = this.state.map;
  protected readonly others = computed(() => this.maps().map((m) => ({ id: m.id, name: m.name })));
  /** The player's list: revealed maps, and the one open. */
  protected readonly playerMaps = computed(() => this.maps());

  /** Goes up when the live stream says what a player sees of the map may have changed (the fog is read again). */
  protected readonly visionTick = signal(0);
  private generation = 0;
  private mapId = '';
  /** "Apagar mapa" worked: there is nothing left to lose on it. */
  private deleted = false;
  /** The campaign's live stream while it has an open session: the map, its tokens and the fog follow the table. */
  private readonly live = new MapLive({
    open: (campaignId, signal) => this.liveClient.watch(campaignId, signal),
    classify: (err) => this.liveClient.classifyError(err),
    document: this.document,
    host: {
      mapId: () => (this.phase() === 'ready' ? this.mapId : null),
      isMaster: () => this.isMaster(),
      refresh: () => void this.state.refresh(),
      visionChanged: () => this.visionTick.update((n) => n + 1),
      moveToken: (mapId, characterId, xBp, yBp) =>
        this.state.moveToken(mapId, characterId, xBp, yBp),
      flagsChanged: () => this.reloadFlags(),
      mapsChanged: () => void this.reloadMaps(),
    },
  });
  private readonly editor = viewChild(MapEditor);
  private readonly forms = inject(UnsavedForms);
  /** "Sair sem salvar?" while there is no editor to ask it (a phone): the name typed in "Renomear". */
  protected readonly leave = new LeaveQuestion(
    () => {
      const where = this.editor() ? null : this.forms.where();
      return where === null ? null : typedIn(where);
    },
    { browser: true },
  );

  constructor() {
    askOnSignOut(() => this.confirmLeave());
    inject(DestroyRef).onDestroy(() => this.live.stop());
    this.route.paramMap.pipe(takeUntilDestroyed(inject(DestroyRef))).subscribe((params) => {
      const id = params.get('id');
      const mapId = params.get('mapId');
      if (id && mapId) {
        void this.load(id, mapId);
      }
    });
    this.route.queryParamMap.pipe(takeUntilDestroyed(inject(DestroyRef))).subscribe((q) => {
      this.fromSession.set(q.get('from') === 'session');
    });
  }

  private async load(campaignId: string, mapId: string): Promise<void> {
    const generation = ++this.generation;
    const campaignChanged = campaignId !== this.campaignId();
    this.mapId = mapId;
    this.deleted = false;
    this.campaignId.set(campaignId);
    this.notice.set(null);
    if (campaignChanged || this.phase() !== 'ready') {
      this.phase.set('loading');
    }
    try {
      if ((campaignChanged || !this.isMaster()) && !(await this.readRole(campaignId, generation))) {
        return;
      }
      await this.state.open(mapId);
      if (generation !== this.generation) {
        return;
      }
      const landed = PHASE_OF_STATUS[this.state.status()];
      if (landed) {
        this.phase.set(landed);
        return;
      }
      this.phase.set('ready');
      this.followTable(campaignId, mapId, generation);
    } catch (err) {
      if (generation !== this.generation) {
        return;
      }
      this.phase.set(ConnectError.from(err).code === Code.NotFound ? 'gone' : 'error');
    }
  }

  /** Reads the campaign for the role; `false` when the page must stop there (a newer load took over, or the campaign awaits approval). */
  private async readRole(campaignId: string, generation: number): Promise<boolean> {
    const res = await this.campaigns.getCampaign(campaignId);
    if (generation !== this.generation) {
      return false;
    }
    if (res.campaign?.awaitingApproval) {
      this.phase.set('gone');
      return false;
    }
    this.isMaster.set(res.campaign?.myRole === Role.MASTER);
    return true;
  }

  /** What a ready page keeps up: the players' live stream, the maps list and, for the master, the open session. */
  private followTable(campaignId: string, mapId: string, generation: number): void {
    // The players' view follows the table live; the master's page is the editor, whose own strokes echo back as
    // map_changed: it keeps reading on its own actions and on focus (a live master page is a later step).
    if (this.isMaster()) {
      this.live.stop();
    } else {
      this.live.start(campaignId);
    }
    void this.reloadMaps();
    if (this.isMaster()) {
      void this.loadSession(mapId, generation);
    }
  }

  /** The combat on this map and the open session change under the page: read them again when asked and when the window gets the focus. */
  @HostListener('window:focus')
  protected reloadFlags(): void {
    const mapId = this.route.snapshot.paramMap.get('mapId');
    // A session that began while the window was away: the stream ended with "no session" before.
    if (this.phase() === 'ready' && !this.isMaster()) {
      this.live.ensure();
    }
    if (this.isMaster() && mapId && this.phase() === 'ready') {
      void this.loadSession(mapId, this.generation);
    }
  }

  /** For the route guard and "Sair": the editor sends or asks about the strokes that wait, then asks its own question. */
  confirmLeave(): boolean | Promise<boolean> {
    return this.deleted || (this.editor()?.confirmLeave() ?? this.leave.confirm());
  }

  protected retry(): void {
    const mapId = this.route.snapshot.paramMap.get('mapId');
    if (mapId) {
      void this.load(this.campaignId(), mapId);
    }
  }

  protected async reloadMaps(): Promise<void> {
    try {
      this.maps.set(await this.api.list(this.campaignId()));
    } catch {
      // The list is a convenience (targets, the player's other maps).
    }
  }

  private async loadSession(mapId: string, generation: number): Promise<void> {
    const [session, running] = await Promise.all([
      this.sessions.currentMap(this.campaignId()),
      this.combat.running(this.campaignId(), mapId),
    ]);
    if (generation === this.generation) {
      this.currentSession.set(session?.mapId === mapId ? session.sessionNumber : null);
      this.sessionNumber.set(session?.sessionNumber ?? null);
      this.combatRunning.set(running);
    }
  }

  /** "Salvar nome" (E6-27): the header shows the message of a refusal. */
  protected readonly saveName = async (name: string): Promise<void> => {
    const map = this.map();
    if (!map) {
      return;
    }
    try {
      this.state.setMap(await this.api.update(this.campaignId(), map.id, map.revision, { name }));
    } catch (err) {
      throw new Error(mapErrorMessage(err, 'renomear o mapa'), { cause: err });
    }
    void this.reloadMaps();
  };

  /** "Apagar mapa", confirmed: the map is gone, so the page goes back to the
   * campaign, whose "Mapas" panel no longer lists it. */
  protected readonly deleteMap = async (): Promise<void> => {
    const map = this.map();
    if (!map) {
      return;
    }
    try {
      await this.api.delete(this.campaignId(), map.id);
    } catch (err) {
      throw new Error(editorErrorMessage(err, 'delete', 'apagar o mapa'), { cause: err });
    }
    this.deleted = true;
    await this.router.navigate(['/campaigns', this.campaignId()]);
  };

  protected async toggleReveal(): Promise<void> {
    const map = this.map();
    if (!map || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.notice.set(null);
    try {
      this.state.setMap(await this.api.setRevealed(this.campaignId(), map.id, !map.revealed));
      void this.reloadMaps();
    } catch (err) {
      this.notice.set(mapErrorMessage(err, 'mudar o mapa'));
    } finally {
      this.busy.set(false);
    }
  }

  /** "Gerar imagem" made the textured map the map's image (the layers stay): show it, and read the map again for the rest. */
  protected imageGenerated(outcome: GenerateOutcome): void {
    if (outcome.map) {
      this.state.setMap(outcome.map);
      void this.state.refresh();
    }
  }

  protected changeImage(): void {
    const map = this.map();
    if (!map) {
      return;
    }
    const current = map.image ? { id: map.image.id, name: map.image.name } : null;
    openImagePicker(
      this.dialog,
      {
        campaignId: this.campaignId(),
        title: 'Trocar a imagem do mapa',
        confirmLabel: 'Usar esta imagem',
        current,
        currentTag: 'Imagem do mapa',
        currentNote: 'Essa já é a imagem do mapa.',
        note: () =>
          'Os pontos e tokens ficam onde estão: as posições são relativas ao tamanho da imagem.',
        hiddenMapImages: new Map(),
        emptyError: 'Escolha uma imagem para o mapa.',
        submit: async (image) => {
          const saved = await this.api.update(this.campaignId(), map.id, map.revision, {
            imageId: image.id,
          });
          this.state.setMap(saved);
        },
        errorMessage: (err) => {
          // A combat that started meanwhile: the page's flag was stale.
          this.reloadFlags();
          return editorErrorMessage(err, 'image', 'trocar a imagem');
        },
      },
      this.injector,
      this.phone(),
    );
  }
}
