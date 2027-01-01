import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, effect, input, model, output, signal } from '@angular/core';
import type { MapAim } from '../../../../core/combat/target-side';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import {
  CombatantKind,
  type Encounter,
  SunlightScope,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { MoveMode } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { WayChoice } from '../../../../core/combat/move-ways';
import { MasterWay } from './master-way';
import { PHONE_QUERY, mediaQuery } from '../../../../shared/map-view/media-query';
import { currentCombatant, ownCombatant } from '../../../../core/combat/combat-view';
import { metersFixed } from '../../../../core/units';
import { fullscreenOfHost } from '../../../../core/ui/fullscreen';
import { type DoorSquare, type MapLayers, NO_LAYERS } from '../../../../core/maps/layers';
import {
  CombatMap,
  type CombatMapImage,
  type OfferMark,
  type PickMark,
  type PickNote,
  type Reach,
  type TokenDrop,
  type DragRules,
} from '../../../../shared/combat-map/combat-map';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import { ZoneLayer } from '../../../../shared/combat-map/zone-layer/zone-layer';
import { SunlightLayer } from '../../../../shared/combat-map/sunlight-layer/sunlight-layer';
import { isTheatre } from '../../../../core/combat/theatre';
import { turnHolder } from '../../../../core/combat/turn-stand';
import type { PaintTool, SunChange } from '../../../../core/combat/sunlight-paint';
import { SunlightControls } from './sunlight-controls';
import { zoneViews } from '../../../../core/combat/zones';
import { AreaOverlay } from '../../../../shared/area-picker/area-overlay';
import { AreaWindow } from '../../../../shared/area-picker/area-window';
import { lastArea } from '../../../../core/combat/hidden-reveal';
import { MapLayersLegend } from '../../../../shared/map-layers/map-layers-legend';
import { pickWindow, turnWindow } from './pick-window';
import {
  type Vision,
  fightWindow,
  tileProgress,
  tileRects,
  visionLegend,
} from '../../../../core/maps/vision';
import type { SpaceHeld } from '../../../../shared/combat-map/combat-map';
import type { RefusedDrop } from '../move-space';
import { MapLines } from '../map-lines/map-lines';

/**
 * The map panel of a running combat or of its setup (E6-04, E6-05, E6-11):
 * the battle map with its legend. The master drags any token ("O mestre anda
 * sem limite"); a player drags their own on their turn, which opens the "Mover" page on that square (the page asks, with its warnings; a drop never moves).
 * The legend names every shape the map uses, so no meaning is colour alone: the
 * layer marks the map has (`app-map-layers-legend`), then the tokens and, when
 * they are drawn, the movement marks and the square of an opportunity attack's
 * reactor. The master can turn the reach of whoever is on turn on and off
 * ("Mostrar o alcance do Toren no mapa", E9-05): the server's `GetMoveOptions`
 * answer, drawn as it comes. "Movimento forçado" (a teleport, a push or a pull)
 * is a box under it that makes the next drag skip the opportunity attacks.
 */
@Component({
  selector: 'app-combat-map-card',
  imports: [
    MasterWay,
    AreaOverlay,
    AreaWindow,
    CombatMap,
    CombatantToken,
    MapLayersLegend,
    MatButtonModule,
    MatIconModule,
    SunlightControls,
    SunlightLayer,
    ZoneLayer,
    MapLines,
    NgTemplateOutlet,
  ],
  templateUrl: './combat-map-card.html',
  styleUrl: './combat-map-card.scss',
})
export class CombatMapCard {
  readonly encounter = input.required<Encounter>();
  readonly image = input.required<CombatMapImage>();
  readonly mapName = input('');
  readonly isMaster = input(false);
  /** The panel's title: "Mapa" for the master, the map's name for a player. */
  readonly title = input('Mapa');
  readonly reach = input<Reach | null>(null);
  /** The map's painted layers, once read. */
  readonly layers = input<MapLayers | null>(null);
  /** What the player sees of the map with the fog on (MR-036): the same drawing as the session's, with the combatants over it. */
  readonly fog = input<Vision | null>(null);
  /** The reactors of pending opportunity offers the caller answers or waits on (E9-13). */
  readonly offers = input<readonly OfferMark[]>([]);
  /** The master's switch for the reach of whoever is on turn: its name, and whether it is on. */
  readonly reachSwitch = input<{ readonly name: string; readonly on: boolean } | null>(null);
  /** "A pé ou voando" of the creature on turn, when the server offers it (the master's map only). */
  readonly wayChoices = input<
    readonly (WayChoice & { readonly id: string; readonly name: string })[]
  >([]);
  readonly wayChange = output<{ readonly id: string; readonly mode: MoveMode }>();
  /** The master's "Movimento forçado" box is offered (a running combat on a map): the next drag skips the opportunity attacks. */
  readonly forcedSwitch = input(false);
  /** The grapples in force: a drag that walks takes the held creature along. */
  readonly grapples = input<DragRules['grapples']>([]);
  /** The box is on: the next drag is forced. */
  readonly forced = input(false);
  /** What the last forced drag did, in words, for the live region. */
  readonly forcedNote = input('');
  /** An NPC dragged past its movement: "Mover mesmo assim?" with how much is missing; `null` when nothing is asked. */
  readonly overAsk = input<{ readonly label: string; readonly missing: string } | null>(null);
  /** The player's own combatant may be dragged to pick a square (their turn, desktop): the drop opens "Mover" there. */
  readonly ownMovable = input(false);
  /** The legend of the shapes; the setup's small map says it in a note. */
  readonly legend = input(true);
  /** A line under the map instead of the legend. */
  readonly note = input('');
  /** On a phone the master gets a zoomed, cropped preview centered on whoever
   * is on turn, and "Ver mapa" for the whole map (E6-12). */
  readonly cropOnPhone = input(false);
  /** The player's own turn (C4-03, C6-07): no head and no "Tela cheia"; the map's name is a chip and "Ver mapa" an icon over the map's top on a phone (a row above it from 768px), and what the page projects as `mapFoot` (the movement row) closes the card. */
  readonly compact = input(false);
  /** The player chooses a target on the map (C7-04, C7-05), or the master ringed the candidates of an opportunity offer (`mode: 'offer'`): the creatures offered are ringed buttons, the card has the accent border and, on a phone, the map is the part of it that holds them. */
  readonly pick = input<readonly PickMark[] | null>(null);
  /** Why the creature just tapped cannot be the target. */
  readonly pickNote = input<PickNote | null>(null);
  /** Who the monster on turn reaches, as "Alvo" shows it (the master's map). */
  readonly aim = input<MapAim | null>(null);
  /** The master acts for this character (C8-01): the head says whose target is asked ("Toque no alvo · por Pensantus"), and "Mover" is in it while no target is. */
  readonly actingFor = input('');

  /** The master taps a door of the map (E10-05 10): the page opens the door's sheet. Not on the phone's cropped preview. */
  readonly doorPick = output<DoorSquare>();
  /** Paint mode of the sun (#704): the page keeps it so the bar's "Próximo turno" waits until "Pronto". */
  readonly painting = model(false);
  /** The master asked for another scope, or painted or erased squares: the page sends it. */
  readonly sunlightChange = output<{
    scope?: SunlightScope;
    addSquares?: readonly { col: number; row: number }[];
    removeSquares?: readonly { col: number; row: number }[];
  }>();
  readonly doorTaps = input(false);
  readonly tokenDrop = output<TokenDrop>();
  /** A big creature's drop the server turned down, until the next touch on the map. */
  readonly refused = input<RefusedDrop | null>(null);
  /** The name of the creature the last drop left squeezed. */
  readonly squeezed = input('');
  /** A touch or a key on the map: what was said of the last drop is over. */
  readonly mapTouched = output<void>();
  /** What the map says of the big creature held. */
  protected readonly heldSpace = signal<SpaceHeld | null>(null);
  /** The server walks the master's drag unless "Movimento forçado" is on: before the start too. */
  protected readonly dragRules = computed<DragRules>(() => ({
    walks: !(this.forcedSwitch() && this.forced()),
    grapples: this.grapples(),
  }));
  protected readonly hasSqueezed = computed(() =>
    this.encounter().combatants.some((c) => c.placed && c.squeezed),
  );
  /** The master turned the reach on or off. */
  readonly reachChange = output<boolean>();
  /** The master turned "Movimento forçado" on or off. */
  readonly forcedChange = output<boolean>();
  readonly overAskConfirm = output<void>();
  readonly overAskCancel = output<void>();
  /** The master's running combat: whether the fight is in full screen. `null`: the card is its own full-screen element. */
  readonly fightFull = input<boolean | null>(null);
  /** "Ver mapa" under 1024 px: the whole map with no head and no legend, and the switches under it. */
  readonly split = input(false);
  /** "Ver mapa": the player's full-screen, read-only map, or the way into and out of the master's fight. */
  readonly openMap = output<void>();
  /** A creature offered as a target was tapped. */
  readonly pickTap = output<string>();
  /** "Mover" in the master's head, while he acts for a character. */
  readonly move = output<void>();

  private readonly phone = mediaQuery(PHONE_QUERY);
  private readonly settled = signal<ReadonlySet<string>>(new Set());
  protected readonly fogProgress = computed(() => {
    const v = this.fog();
    return v ? tileProgress(tileRects(v), this.settled()) : { total: 0, done: 0 };
  });
  protected readonly fogLoading = signal(false);
  protected readonly fogLegend = computed(() => {
    const v = this.fog();
    const l = v && visionLegend(v);
    return l && { ...l, unseen: l.unseen || this.view() !== null };
  });
  constructor() {
    // Paint mode ends with the sun, with the scope "Todo o mapa" or when the controls go.
    effect(() => {
      if (this.painting() && !this.sunSquares()) {
        this.painting.set(false);
      }
    });
  }

  protected onFogLoading(loading: boolean): void {
    this.fogLoading.set(loading);
  }

  protected onFogSettled(set: ReadonlySet<string>): void {
    this.settled.set(set);
  }
  /** "Tela cheia": the browser's full screen for the card (the map with its switches), for a table that shows the
   * combat on a big screen. */
  protected readonly fullscreen = fullscreenOfHost();
  protected readonly isFull = computed(() => this.fightFull() ?? this.fullscreen.active());
  /** Who is on turn: the square a zoomed window starts on. */
  protected readonly focus = computed(() => currentCombatant(this.encounter()));
  /** A player on a map with fog: the window that stands for the map (`app-combat-map`'s `view`). */
  protected readonly view = computed(() =>
    fightWindow(this.fog(), this.encounter().combatants, this.isMaster()),
  );
  /** The map's width over its height, so on full screen the map is as wide as the screen's height lets it be. */
  protected readonly mapAspect = computed(() => {
    const ratio = this.crop()?.ratio;
    if (ratio) {
      const [w, h] = ratio.split('/').map(Number);
      return w / Math.max(h, 1);
    }
    const view = this.view();
    const { width, height } = view ? { width: view.cols, height: view.rows } : this.image();
    return width / Math.max(1, height);
  });
  /** The part of the map a phone shows while a target is chosen, or on the player's own turn; none in a window. */
  protected readonly crop = computed(() => {
    const e = this.encounter();
    const [columns, rows] = [e.gridColumns, e.gridRows];
    const win = this.view() || this.split() ? null : this.cropWindow(columns, rows);
    if (!win) {
      return null;
    }
    const { width, height } = this.image();
    // The window is as wide as it is tall at least (a tall strip of corridor would be a tall card), and never wider than the grid.
    const cols = Math.min(columns, Math.max(win.cols, win.rows));
    const col = Math.min(Math.max(0, win.col - Math.floor((cols - win.cols) / 2)), columns - cols);
    return {
      // The inner map is `columns / cols` times the card's width; the shift is a share of the inner map.
      width: (columns / cols) * 100,
      shift: `translate(${(-col / columns) * 100}%, ${(-win.row / rows) * 100}%)`,
      ratio: `${(cols * width) / columns} / ${(win.rows * height) / rows}`,
    };
  });

  /** The squares the card shows while a player chooses a target on a phone (the part of the map that holds them and the
   * creatures offered), or on their own turn. */
  private cropWindow(columns: number, rows: number) {
    const e = this.encounter();
    const offered = new Set((this.pick() ?? []).map((m) => m.id));
    const mine = this.own()?.id;
    const own = e.combatants.find((c) => c.id === mine && c.placed);
    if (this.phone() && this.compact() && offered.size === 0 && own) {
      // The player's own turn view: wide and short, around their token (C4-03).
      return turnWindow(
        own,
        e.combatants.filter((c) => c.placed && c.id !== mine),
        columns,
        rows,
      );
    }
    if (!this.phone() || offered.size === 0) {
      return null;
    }
    return pickWindow(
      // The master's offer rings the candidates: whoever can be the mover (the one on turn, never "own" for the master,
      // and their commanded creatures) must stay in the window.
      e.combatants.filter(
        (c) =>
          c.placed &&
          (offered.has(c.id) ||
            c.id === mine ||
            (this.offerRing() && turnHolder(e, c).id === e.currentCombatantId)),
      ),
      columns,
      rows,
    );
  }

  /** The ringed ones are the master's candidates for an opportunity offer: the legend names the ring. */
  protected readonly offerRing = computed(() =>
    (this.pick() ?? []).some((m) => m.mode === 'offer'),
  );
  /** The legend's entry of the turn's ring goes while the monster's aim is on: nobody wears that ring then. */
  protected readonly turnEntry = computed(() => (this.aim() ? 'none' : null));
  /** The legend's rows of the ring: whom the monster reaches, and who can take the offer. */
  protected readonly ringedRows = computed(() =>
    [
      { words: this.aim()?.legend, aim: true },
      { words: this.offerRing() ? 'Pode receber a oferta' : '', aim: false },
    ].filter((row) => row.words),
  );

  /** The phone's cropped preview; painting the sun needs the whole map, so the preview gives way while the master paints. */
  protected readonly preview = computed(
    () =>
      this.cropOnPhone() &&
      this.isMaster() &&
      this.phone() &&
      !this.split() &&
      !this.pick() &&
      !this.painting(),
  );

  /** Where the 2x map sits inside the preview frame, so that the one on turn
   * is in the middle (clamped, so no empty edge shows). The frame is 326 x 224
   * like the artboard: its height over the map's is `frameOverMap`. */
  protected readonly shift = computed(() => {
    const e = this.encounter();
    const focus =
      e.combatants.find((c) => c.id === e.currentCombatantId && c.placed) ??
      e.combatants.find((c) => c.placed);
    const fx = focus ? (focus.col + 0.5) / e.gridColumns : 0.5;
    const fy = focus ? (focus.row + 0.5) / e.gridRows : 0.5;
    const ratio = this.image().width / Math.max(1, this.image().height);
    const frameOverMap = ratio / 2 / (326 / 224);
    const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));
    const x = clamp(-(fx - 0.25), -0.5, 0);
    const y = frameOverMap >= 1 ? 0 : clamp(-(fy - frameOverMap / 2), -(1 - frameOverMap), 0);
    return `translate(${x * 100}%, ${y * 100}%)`;
  });

  protected readonly own = computed(() => ownCombatant(this.encounter()));
  protected readonly size = computed(() => {
    const e = this.encounter();
    // The master's head is one line (C7-02): "24 × 16 · 1,5 m".
    return this.isMaster()
      ? `${e.gridColumns} × ${e.gridRows} · 1,5 m`
      : `${e.gridColumns} × ${e.gridRows} quadrados de 1,5 m`;
  });
  /** "Área da última magia": the area a player's spell reached, while its question waits (the master's map only). */
  protected readonly lastArea = computed(() =>
    this.isMaster() ? lastArea(this.encounter()) : null,
  );
  /** The zones the spells keep, as the server sent them for whoever looks (RN-37): drawn under the tokens and named in the legend. */
  protected readonly zones = computed(() => zoneViews(this.encounter(), this.isMaster()));
  /** The sun controls: the sun is on, the viewer is the master and the combat has a map (on the phone's cropped preview they are there too: "Pintar" swaps the preview for the whole map). */
  protected readonly sunControls = computed(
    () =>
      this.isMaster() &&
      this.encounter().sunlightOn &&
      !isTheatre(this.encounter()) &&
      !this.compact(),
  );
  protected readonly sunSquares = computed(
    () => this.sunControls() && this.encounter().sunlightScope === SunlightScope.SQUARES,
  );
  protected readonly sunWhole = computed(
    () => this.isMaster() && this.encounter().sunlightOn && !this.sunSquares(),
  );
  protected readonly tool = signal<PaintTool>('paint');
  protected paint(change: SunChange): void {
    this.sunlightChange.emit(change);
  }
  protected readonly emptyLayers = NO_LAYERS;
  protected readonly reachMeters = computed(() => metersFixed((this.reach()?.leftDft ?? 0) / 10));
  protected readonly hasHidden = computed(() => this.encounter().combatants.some((c) => c.hidden));
  /** A player's creature has a square on the map: the legend names the dashed round token. */
  protected readonly hasCreatures = computed(() =>
    this.encounter().combatants.some((c) => c.kind === CombatantKind.CREATURE && c.placed),
  );
  protected readonly hasDefeated = computed(() =>
    this.encounter().combatants.some((c) => c.defeated),
  );
}
