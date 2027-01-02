import { type Encounter, EncounterMode } from '../../../gen/meurpg/play/v1/combat_pb';
import { ownHitOf } from '../../core/combat/own-hit';
import { actingIds } from '../../core/combat/joint-turn';
import { moveNeedsRead } from '../../core/combat/space';
import { LiveStream, type LiveStreamHandlers } from '../../core/play/live-stream';
import type { ShownImageVm } from '../../core/play/live-session.types';
import { applyVitals } from '../../core/play/vitals';
import type { LiveSessionLoader } from './live-session-loader';
import { type LiveSessionParts, type LiveSessionServices, signedOut } from './live-session-deps';
import type { LiveSessionState } from './live-session-state';
import type { LiveSessionView } from './live-session-view';
import { changeVitals, readSavesAgain } from './zero-hit-points';

const isOwn = (state: LiveSessionState, characterId: string) =>
  state.ownVitals()?.characterId === characterId;

const movedOnTurn = (e: Encounter | null, id: string) => !!e && actingIds(e).includes(id);

/** The squares of one walk come close together: they are waited for before the one read. */
const WALK_DEBOUNCE_MS = 120;
/** How long a hint's read that has not answered stands for the read of a walk. */
const HINT_WAIT_MS = 2_000;

/** How long "O mestre está chamando você." stays on the page if the player does not dismiss it, in ms. */
export const CALLING_NOTICE_MS = 10_000;

/** The stream of the session page: opens it, and does what each of its news asks of the page. */
export class LiveSessionEvents {
  /** Counts the stream's news of the current map and of the shown image: a snapshot that began before one of them
   * does not overwrite it. */
  private mapEvents = 0;
  private imageEvents = 0;
  private callingTimer: ReturnType<typeof setTimeout> | undefined;

  private walkTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(
    private readonly services: LiveSessionServices,
    private readonly state: LiveSessionState,
    private readonly parts: LiveSessionParts,
    private readonly view: LiveSessionView,
    private readonly loader: LiveSessionLoader,
  ) {}

  /** Reads of the combat a hint asked for that still stand for the read of a walk: unanswered, asked under 2 s ago. */
  private hintReads = 0;
  private hintAskedAt = 0;

  /** Clears the timers: the "chamando você" line and the read after a walk. */
  dispose(): void {
    clearTimeout(this.callingTimer);
    clearTimeout(this.walkTimer);
    this.parts.conversation.dispose();
  }

  open(campaignId: string, generation: number): void {
    const stream = new LiveStream({
      open: (signal) => this.services.source.watch(campaignId, signal),
      classify: (err) => this.services.source.classifyError(err),
      document: this.services.document,
      handlers: {
        ...this.sessionHandlers(campaignId, generation),
        ...this.mapHandlers(generation),
        ...this.combatHandlers(generation),
        ...this.tableHandlers(),
      },
    });
    this.state.stream.set(stream);
    stream.start();
  }

  /** The stream's own life and what the player sees of the character: ready, vitals, the casts, the end. */
  private sessionHandlers(campaignId: string, generation: number) {
    const { services, state, parts, loader } = this;
    // What a `ready` reads, and what a heartbeat ahead of the stream's number reads again (a lost hint): the same path.
    const readAll = (): Promise<boolean> => {
      // A missed `xp_changed` while reconnecting leaves nothing stale.
      services.xpChanges.bump();
      // A `content_changed` missed while reconnecting leaves the spells the page read before out of date.
      services.spellCatalog.forget(campaignId);
      void parts.trapBoard.refresh();
      // Who has the master's Inspiração (RN-43): a reconnection or a lost hint reads it again, like the rest.
      services.favor.follow(campaignId);
      // The first `ready` reads the conversation; a reconnection reads the lines that came meanwhile.
      void parts.conversation.sync();
      return loader.readSnapshot(campaignId, generation, () => ({
        map: this.mapEvents,
        image: this.imageEvents,
      }));
    };
    return {
      onReady: () => void readAll(),
      onBehind: readAll,
      onContentChanged: () => {
        services.spellCatalog.forget(campaignId);
        // The sheet the trap skills come from may have changed with the table's content.
        loader.loadPlayerSheet(campaignId, generation);
      },
      onVitals: (v) => {
        // Looking through a familiar's eyes, or coming back, changes what the player sees.
        const before =
          state.vitals().find((x) => x.characterId === v.characterId)?.familiarSight?.creatureId ??
          '';
        const seen = state.vitals().find((x) => x.characterId === v.characterId);
        changeVitals(state, parts, (list) => applyVitals(list, v));
        // The window to prepare spells closed, or the hint moves nothing on their own vitals (the master saved their list):
        // what the sheet says of the prepared spells (Revivificar) is read again.
        if (
          (seen?.prepareOpen && !v.prepareOpen) ||
          (seen && JSON.stringify(seen) === JSON.stringify(v) && isOwn(state, v.characterId))
        ) {
          loader.loadPlayerSheet(campaignId, generation);
        }
        // A grant tells nothing but this hint (the vitals carry nothing of it): read who has it again.
        void services.favor.refresh();
        if ((v.familiarSight?.creatureId ?? '') !== before) {
          this.loader.scheduleVision();
        }
      },
      onCreaturesChanged: () => state.creaturesTick.update((n) => n + 1),
      onCallingYou: () => this.callingYou(),
      onRevivifyChanged: () => state.revivifyTick.update((n) => n + 1),
      // A dead character lives again: its vitals are back (the character's page reads itself, on its own stream).
      onCharacterRevived: (characterId) => {
        void loader.readVitals(campaignId, generation);
        void loader.characterRevived(campaignId, generation, characterId);
      },
      onSpellCastsChanged: () => {
        state.castsTick.update((n) => n + 1);
        loader.loadMageArmor(campaignId, generation);
        // An effect that ended or started moves what a waiting trap damage lands.
        void parts.trapBoard.refreshDamages();
        // Outside a combat this is the hint of a condition put on or taken off.
        readSavesAgain(state, parts);
      },
      onGroupCheckChanged: () => state.groupCheckTick.update((n) => n + 1),
      onSessionMessage: (message) => void parts.conversation.receive(message),
      onMasterTyping: (seconds) => parts.conversation.masterTyping(seconds),
      // The sheet says the damage as the attack's, even when the attacker is hidden and has no line in the log.
      onAttackHit: (hit) => parts.combat.ownHit.set(ownHitOf(hit)),
      onHeldRollsChanged: () => state.heldRollsTick.update((n) => n + 1),
      // Someone at the table rolled (never a secret roll): the log gets it and the dice tumble.
      onFreeRollRolled: (roll) => parts.freeDice.heard(roll),
      onTableScreenChanged: (change) => parts.tableScreen.heard(change),
      onEnded: () => loader.ended(),
      onFatal: (kind) => {
        if (kind === 'signed-out') {
          signedOut(services, state.phase());
        } else {
          state.phase.set('no-access');
        }
      },
    } satisfies Partial<LiveStreamHandlers>;
  }

  /** The map, the fog and the image on show. */
  private mapHandlers(generation: number) {
    const { state, parts, loader, view } = this;
    return {
      onCurrentMap: (mapId) => this.showMap(mapId),
      onMapChanged: (mapId) => this.mapChanged(mapId, generation),
      onVisionChanged: (mapId) => {
        // On a fog map a token hidden reaches the players only as a vision hint.
        this.heldRollsMayHaveChanged();
        // The fog map's tokens, points and squares come from reads: read them again.
        if (mapId === state.currentMapId()) {
          void parts.mapState.refresh();
          this.loader.scheduleVision();
          // What a player sees changed: so may the log lines they read (a log is only read in an open combat).
          if (parts.combat.encounter()) {
            parts.combat.touchLog(true);
          }
          // In a combat the NPCs come with the combat, not with the map: a player whose sight changed (their own move, an
          // ally's, a light, a door) may now see one the last read left out. Only the combat read carries it (RN-10).
          if (!state.isMaster() && parts.combat.encounter() && !view.inTheatre()) {
            void loader.loadCombat(generation);
          }
        }
      },
      onTokenMoved: (move) => {
        this.loader.scheduleVision();
        void parts.trapBoard.tokensMoved();
        // A token the page doesn't know (a missed `map_changed`): read again.
        if (!parts.mapState.moveToken(move.mapId, move.characterId, move.xBp, move.yBp)) {
          void parts.mapState.refresh();
        }
      },
      onTrapNoticed: (notice) => void this.trapNoticed(notice.mapId, notice.pointId),
      onShownImage: (image) => this.shownImageChanged(image),
      onLeftImages: () => void loader.reloadLeftImages(),
    } satisfies Partial<LiveStreamHandlers>;
  }

  /** The combat on screen: the news is applied in place, or the combat is read again. */
  private combatHandlers(generation: number) {
    const { state, parts, loader, view } = this;
    return {
      onEncounterChanged: (change) => {
        // A combat without a map has no fog and no traps (RN-25): the hint says the mode, and nothing of the map is read for it.
        const noMap = change.mode === EncounterMode.THEATRE || (!change.mode && view.inTheatre());
        // Any change of the combat may change who sees whom (revision 0 is a hint with no number): read the vision too.
        if (!noMap) {
          this.loader.scheduleVision();
        }
        // A hint with no revision may mean a visibility change (a combatant shown or hidden): read the whole log.
        if (change.revision === 0 && parts.combat.encounter()) {
          parts.combat.touchLog(true);
        }
        // Read again only when the news is newer than the copy on screen. A hint with no revision
        // (0) is the server telling a player "read again" without counting: an opportunity offer
        // made to them, or any change on a fog map, where each player has a revision of their own
        // (ADR-0007). It is always read.
        const current = parts.combat.encounter();
        if (
          !current ||
          current.id !== change.encounterId ||
          change.revision === 0 ||
          change.revision > current.revision
        ) {
          this.readForHint(generation);
        }
        // A trap that fired in the combat leaves damage that waits for the master. Without a map none fires in it, but a
        // change of the combat (a rage that starts or ends) moves what a damage that waits lands.
        void (noMap ? parts.trapBoard.refreshWaitingDamages() : parts.trapBoard.refreshDamages());
      },
      // A window opened for this person: its prompt comes with the combat, read again like `encounter_changed`.
      onReactionWindowOpened: (opened) => {
        parts.combat.noteReactionOpened(opened.windowId);
        parts.combat.notePassedAlone(opened.windowId, false);
        void loader.loadCombat(generation);
      },
      onReactionWindowClosed: (closed) => {
        parts.combat.notePassedAlone(closed.windowId, closed.passedAlone);
        // Closed by itself: the reason, in a status line, written for this person; the combat is read again.
        if (closed.closedByItself) {
          parts.combat.noteReactionClosed(closed.windowId, closed.text);
        }
        void loader.loadCombat(generation);
      },
      onTurnChanged: (turn) => {
        if (!parts.combat.applyTurn(turn)) {
          void loader.loadCombat(generation);
        }
      },
      onCombatantMoved: (move) => {
        if (!view.inTheatre()) {
          this.loader.scheduleVision();
          void parts.trapBoard.tokensMoved();
        }
        // A move says only the square: what a big creature squeezes at its new place comes with the combat.
        const shown = parts.combat.encounter()?.combatants ?? [];
        if (
          moveNeedsRead(shown, move.combatantId) ||
          !parts.combat.applyMove(move, state.isMaster())
        ) {
          void loader.loadCombat(generation);
        } else if (state.isMaster() && movedOnTurn(parts.combat.encounter(), move.combatantId)) {
          // The master's page asks before it passes the turn of who has not moved, so it reads the movement spent.
          this.readAfterWalk(generation);
        }
      },
      onCombatLogChanged: (full) => {
        parts.combat.touchLog(full);
        if (!view.inTheatre()) {
          void parts.trapBoard.refreshDamages();
        }
      },
    } satisfies Partial<LiveStreamHandlers>;
  }

  /** The table's other news: XP, the scene, the notes, the puzzles. */
  private tableHandlers() {
    const { services, state, parts } = this;
    return {
      onPuzzleChanged: (id) => void parts.puzzles.changed(id),
      onXpChanged: () => {
        services.xpChanges.bump();
        // Converting a treasure to XP (and undoing it) changes its point on the map, with no map event.
        if (state.isMaster()) {
          void parts.mapState.refresh();
        }
      },
      onSceneChanged: () => {
        void parts.scene.refresh();
        this.heldRollsMayHaveChanged();
      },
      onNotesChanged: () => {
        void parts.notes.refresh(true);
        // A cipher's key is a clue in the notes: the open puzzle reads its run again to learn the player found it.
        void parts.puzzles.refresh();
      },
      // The stage is part of the open scene: read it again (it names nobody).
      onStageChanged: () => {
        void parts.scene.refresh();
        this.heldRollsMayHaveChanged();
      },
    } satisfies Partial<LiveStreamHandlers>;
  }

  /** The master's nudge: the same alert as a turn that comes, plus the line, which goes away by itself. */
  private callingYou(): void {
    const { state } = this;
    if (state.isMaster()) {
      return;
    }
    this.services.turnAlert.nudge('master');
    state.calling.set(true);
    clearTimeout(this.callingTimer);
    this.callingTimer = setTimeout(() => state.calling.set(false), CALLING_NOTICE_MS);
  }

  /** `current_map_changed`, or the master's own choice. */
  showMap(mapId: string | null): void {
    const { state } = this;
    this.mapEvents++;
    state.currentMapId.set(mapId);
    void this.parts.mapState.open(mapId);
    if (state.isMaster()) {
      void this.loader.reloadMaps();
    }
  }

  /**
   * The server judges a check that waits again when its held rolls are read (the token the creature was rolled on, the stage, who
   * is in the scene) and sends no hint of its own for it. A map, a vision, a stage or a scene that changed moves `heldRollsRecheck`:
   * the master's card (while the check waits) and the bard's question (while it is asked) read again, and nothing else does.
   */
  private heldRollsMayHaveChanged(): void {
    this.state.heldRollsRecheck.update((n) => n + 1);
  }

  private mapChanged(mapId: string, generation: number): void {
    const { state, parts } = this;
    this.heldRollsMayHaveChanged();
    // The damage that waits covers the whole campaign (ListTrapDamages): a trap on another map may have fired.
    void parts.trapBoard.refreshDamages();
    if (mapId === state.currentMapId()) {
      void parts.mapState.refresh();
      // Something about the traps may have changed: a firing, a notice, a damage that waits.
      void parts.trapBoard.refresh();
      this.loader.scheduleVision();
    }
    if (state.isMaster()) {
      void this.loader.reloadMaps();
    } else if (parts.combat.encounter()?.mapId === mapId) {
      // The fog of the fight's map may have gone off: the player's copy counted by itself, and may be ahead.
      void this.loader.loadCombat(generation);
    }
  }

  /** `trap_noticed` (E9-08 G): this player's character noticed a trap. The map is read again (the trap is on it now,
   * for them alone) and the toast names it. */
  private async trapNoticed(mapId: string, pointId: string): Promise<void> {
    const { state, parts } = this;
    if (mapId === state.currentMapId()) {
      await parts.mapState.refresh();
    }
    const name = parts.mapState.points().find((p) => p.id === pointId)?.name;
    parts.toasts.push(
      'visibility',
      'Você notou uma armadilha.',
      name ? `${name}, no mapa.` : 'Ela já aparece no seu mapa.',
    );
    void parts.trapBoard.refreshActivity();
  }

  /** `shown_image_changed`: the block appears, changes or goes away. */
  private shownImageChanged(image: ShownImageVm | null): void {
    const { state } = this;
    this.imageEvents++;
    if (!state.isMaster()) {
      const previous = state.shownImage();
      if (image) {
        state.shownNotice.set(`O mestre está mostrando ${image.name}.`);
      } else if (previous) {
        state.shownNotice.set('O mestre parou de mostrar a imagem.');
      }
    }
    // The switch is per image: a new image, or none, starts with it off.
    state.shownKeep.set(false);
    state.shownImage.set(image);
  }

  /** The read an `encounter_changed` asks for. It stands for the read of a walk that waits. */
  private readForHint(generation: number): void {
    clearTimeout(this.walkTimer);
    this.hintReads++;
    this.hintAskedAt = Date.now();
    let counted = true;
    const uncount = () => {
      if (counted) {
        counted = false;
        this.hintReads--;
      }
    };
    const wait = setTimeout(uncount, HINT_WAIT_MS);
    void Promise.resolve(this.loader.loadCombat(generation)).finally(() => {
      clearTimeout(wait);
      // A read still standing for a walk takes the walk's own read with it.
      if (counted) {
        clearTimeout(this.walkTimer);
      }
      uncount();
    });
  }

  /** One read of the combat for the squares of one walk: a move says only the square, not the movement it spent.
   * While a hint's read asked less than 2 s ago is out, it waits until that read is 2 s old: answered or failed, that read
   * stands for the walk, as a square applied meanwhile makes it start again. */
  private readAfterWalk(generation: number): void {
    clearTimeout(this.walkTimer);
    const left = this.hintReads ? this.hintAskedAt + HINT_WAIT_MS - Date.now() : 0;
    this.walkTimer = setTimeout(
      () => void this.loader.loadCombat(generation),
      Math.max(WALK_DEBOUNCE_MS, left),
    );
  }
}
