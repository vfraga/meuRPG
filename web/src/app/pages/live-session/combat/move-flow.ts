import { Injector, computed, effect, inject, signal, untracked } from '@angular/core';

import {
  type Combatant,
  type Encounter,
  type GetTurnOptionsResponse,
  MoveMode,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatCalls } from '../../../core/combat/combat-calls';
import { type CombatClient } from '../../../core/combat/combat-client';
import { type MoveResult } from '../../../core/combat/combat-client-types';
import { combatErrorMessage } from '../../../core/combat/combat-errors';
import type { Square } from '../../../core/combat/combat-grid';
import { masterReach } from '../../../core/combat/combat-derived';
import type { CombatState } from '../../../core/combat/combat-state';
import { currentCombatant } from '../../../core/combat/combat-view';
import { article } from '../../../core/combat/combat-log';
import { acts } from '../../../core/combat/joint-turn';
import { MoveOptionsState } from '../../../core/combat/move-options-state';
import { ActionKey } from '../../../core/connect/idempotency';
import { MoveSaves } from '../../../core/maps/move-saves';
import type { Reach, TokenDrop } from '../../../shared/combat-map/combat-map';
import type { JumpRequest } from './move-page/move-page';
import { FlowLanding } from './move-flow-landing';
import { headFlyer, jumpsOf, moveSubject, reachSwitchOf } from './move-flow-subject';
import { FlowWays } from './move-flow-ways';
import {
  OverAsk,
  dragCall,
  forcedText,
  jumpCall,
  jumpedText,
  stoppedText,
  walkCall,
} from './move-jump';
import { MoveSpace } from './move-space';
import { MoveReleaseFlow, RELEASE_BLOCKED_TEXT } from './move-release-flow';

/** What `MoveFlow` reads from the screen it serves. */
export interface MoveFlowContext {
  readonly api: Pick<CombatClient, 'moves'> & Partial<Pick<CombatClient, 'attacks'>>;
  readonly calls: Pick<CombatCalls, 'busy' | 'error' | 'refreshAfter'>;
  readonly campaignId: () => string;
  readonly encounter: () => Encounter | null;
  readonly state: () => CombatState;
  readonly own: () => Combatant | null;
  readonly isMaster: () => boolean;
  readonly active: () => boolean;
  /** The combat is played without a map: moving is "Gastar movimento", a sheet that asks how far. */
  readonly theatre: () => boolean;
  /** The player's `GetTurnOptions` and each creature's, for the jumps a mover has. */
  readonly options: () => GetTurnOptionsResponse | null;
  readonly creatureOptions: () => ReadonlyMap<string, GetTurnOptionsResponse>;
  /** Spends a standard action of a combatant of the player's (the "Mover" page's Disengage). */
  readonly takeAction: (id: string, key: string) => Promise<boolean>;
  /** "Gastar movimento": the sheet for the player's character (no id) or one of their creatures. */
  readonly openSpend: (id?: string) => void;
  /** Shows the readied window again (the player went back from the map of a release). */
  readonly reopenWindow?: (windowId: string) => void;
}

/**
 * Moving on the combat screen: the player's "Mover" page (for the character or one of its creatures: the options the server
 * reads, the confirm, the jump with its key, the notes), the master's drag of a token and the reach it shows. One flow
 * for all of it because they share the page's state (`moving`, the mover, the notes) and the call that sends a move.
 * Build it in an injection context (a field initializer): it keeps two effects, the page closing with the turn and the
 * options asked again whenever the combat changes.
 */
export class MoveFlow {
  /** The creature whose "Mover" page is open (`''`: the character's own). */
  readonly moverId = signal('');
  /** Where the player dropped their token on the main map: the "Mover" page starts there (the drop never moves). */
  readonly dropStart = signal<Square | null>(null);
  /** A refusal of the move on the "Mover" page (TOO_FAR, SQUARE_OCCUPIED). */
  readonly moveError = signal('');
  /** "Você parou antes: algo bloqueou o caminho.": what the last move said when it stopped short. */
  readonly moveNote = signal('');
  /** The last move was a readied release that stopped before its first square: nothing was spent, and the release stays open. */
  private blocked = false;
  /** The last move stopped before a locked door: the "Mover" page stays open and says so (RN-26). */
  readonly lockedDoor = signal(false);
  /** The master's "Movimento forçado" box: it is for one drag, and goes off when the drag is taken. */
  readonly forcedMove = signal(false);
  /** What the last forced drag did, for the live region; cleared by the next drag. */
  readonly forcedNote = signal('');
  private readonly over = new OverAsk();
  /** What the master's last drag left to say of a big creature's space. */
  readonly space = new MoveSpace();
  /** "Mover mesmo assim?", with how much is missing (the master decides: a dash, a push). */
  readonly overAsk = this.over.ask.asReadonly();
  /** The "Saltar" page's "Distância" is on: the options are the long jump's (and its warning), not the walk's. */
  readonly jump = signal<{ readonly runningStart: boolean } | null>(null);
  /** A legendary move the master armed: the next drag of this creature's token on the map walks it with that option, at
   * its cost in legendary actions. It goes off once the move worked, or with "Cancelar". */
  readonly legendaryMove = signal<{
    readonly combatantId: string;
    readonly optionKey: string;
  } | null>(null);
  /** The master's "Mostrar o alcance": the reach of whoever is on turn, drawn on the map. */
  readonly reachOn = signal(false);
  /** Where the combatant of the move page can go (`GetMoveOptions`): the player's own, or whoever the master's reach is on for. */
  readonly options = new MoveOptionsState();

  /** "Mover" for a creature in the air with nothing left, which may still land. */
  readonly landing: FlowLanding;

  /** "A pé" or "Voando": the choice of the "Mover" page and of the master's map head (#1229). */
  readonly ways: FlowWays;

  /** Whoever the "Mover" page is for: one of the creatures, or the character. */
  readonly mover = computed(() => {
    const e = this.ctx.encounter();
    const id = this.moverId();
    // A creature that left the combat is not the character: nothing moves, and the page closes (the effect below says so).
    return e ? (id ? (e.combatants.find((c) => c.id === id) ?? null) : this.ctx.own()) : null;
  });
  /** The page of a readied move, off the readier's turn (#856): the window it releases, the wait mark and the words (`MoveReleaseFlow`). */
  readonly release: MoveReleaseFlow;
  private readonly moverActs = computed(() => {
    const e = this.ctx.encounter();
    const who = this.mover();
    // A readied move is made off the turn: the page stays for the release, whatever the turn says.
    return !!e && !!who && (acts(e, who) || this.release.current()?.reactorId === who.id);
  });
  /** "Desengajar" can still be taken here: the action is free and it was not (a readied move is a walk: no Disengage). */
  readonly canDisengage = computed(() => {
    const who = this.mover();
    return !!who && !who.actionUsed && !who.disengaged && !this.release.current();
  });
  /** How far and how high the mover can jump. */
  readonly jumps = computed(() => {
    const { own, options, creatureOptions } = this.ctx;
    return jumpsOf(this.moverId(), own()?.id, options(), creatureOptions());
  });
  /** The reach the master's map draws, as the server said it. */
  readonly masterReach = computed<Reach | null>(() => {
    const e = this.ctx.encounter();
    const who = e ? currentCombatant(e) : null;
    return this.ctx.isMaster() ? masterReach(who, this.reachOn(), this.options.data()) : null;
  });
  readonly reachSwitch = computed(() =>
    reachSwitchOf(this.ctx.encounter(), this.ctx.isMaster(), this.reachOn()),
  );
  /** Whose reach the server is asked for: the player's own on the "Mover" page; the master's on turn with the reach on,
   * or with a drag that is paid and a fly speed (`moveSubject`). */
  private readonly subject = computed(() =>
    moveSubject({
      encounter: this.ctx.encounter(),
      isMaster: this.ctx.isMaster(),
      mover: this.mover(),
      moving: this.ctx.state().moving(),
      moverActs: this.moverActs(),
      reachOn: this.reachOn(),
    }),
  );

  /** The name of the creature the page was opened for, to say it left. */
  private moverName = '';
  /** One save in flight per combatant (see `MoveSaves`). */
  private readonly saves = new MoveSaves();
  /** The key of a jump: the same jump again is a retry of it. */
  private readonly jumpKey = new ActionKey();

  constructor(private readonly ctx: MoveFlowContext) {
    this.release = new MoveReleaseFlow(ctx, inject(Injector));
    this.landing = new FlowLanding(ctx);
    this.ways = new FlowWays({
      api: ctx.api,
      campaignId: ctx.campaignId,
      subject: () => this.subject(),
      options: this.options,
      encounter: ctx.encounter,
      isMaster: ctx.isMaster,
      mover: () => this.mover(),
      noJump: () => this.jump.set(null),
    });
    // "Mover" belongs to the player's turn: when it ends, the page closes.
    effect(() => {
      if (!this.moverActs() || !this.ctx.active()) {
        untracked(() => this.closeWithTurn());
      }
      if (!this.ctx.active()) {
        this.ctx.state().mapOpen.set(false);
      }
    });
    // Where the one on the "Mover" page (or the master's reach) can go: asked again whenever the combat changes.
    effect(() => {
      const e = this.ctx.encounter();
      const who = this.subject();
      if (!e || !who) {
        untracked(() => this.options.clear());
        return;
      }
      void e.revision;
      // Only while the "Saltar" page is the one open: the master's reach and a closed page read the walk's.
      const jump = this.ctx.state().moving() ? this.jump() : null;
      const mode = this.ways.chosen(who);
      untracked(() => this.ways.load(this.options, e.id, who, mode, jump ?? undefined));
    });
  }

  /** The page closes with the turn; a creature that left the combat is told. */
  private closeWithTurn(): void {
    if (this.moverId() && this.ctx.active() && !this.mover() && this.moverName) {
      this.moveNote.set(
        `${article(this.moverName) === 'a' ? 'A' : 'O'} ${this.moverName} saiu do combate.`,
      );
    }
    this.release.end();
    this.ctx.state().moving.set(false);
    this.moverId.set('');
  }

  /** A token dropped on a square (the master's drag, or a player's inside their reach). The token is where it was dropped at
   * once; if the server refuses, it goes back and says why. */
  async drop(drop: TokenDrop): Promise<void> {
    const e = this.ctx.encounter();
    const c = e?.combatants.find((x) => x.id === drop.id);
    if (!e || !c) {
      return;
    }
    const plain = !this.forcedMove() && this.legendaryMove()?.combatantId !== c.id;
    if (this.ways.dropsInVain(e, c, drop, plain)) {
      return;
    }
    // A player's drop picks the square on the "Mover" page: the same warnings, the same
    // question about a trap, the same confirm. It never moves by itself.
    if (!this.ctx.isMaster()) {
      this.moveError.set('');
      this.dropStart.set({ col: drop.col, row: drop.row });
      this.ctx.state().moving.set(true);
      return;
    }
    await this.dragToken(e, c, drop);
  }

  /** The master's drag: the token moves on the screen at once and the server decides (reach, walls, creatures). */
  private async dragToken(
    e: Encounter,
    c: Combatant,
    drop: TokenDrop,
    forceNow = false,
  ): Promise<void> {
    const { calls } = this.ctx;
    const from: Square = { col: c.col, row: c.row };
    calls.error.set('');
    this.over.take();
    // The box is for this drag only; a refusal gives it back. "Mover mesmo assim" forces this one drag too.
    // A legendary move is a walk, never a forced one: the armed option is taken now (a second drop before the answer finds
    // nothing armed and cannot charge it twice) and given back if the server refuses; the "Movimento forçado" box waits.
    const armed = this.legendaryMove();
    const legendary = !forceNow && armed?.combatantId === c.id ? armed.optionKey : '';
    if (legendary) {
      this.legendaryMove.set(null);
    }
    const forced = !legendary && (forceNow || this.forcedMove());
    if (!legendary) {
      this.forcedMove.set(false);
    }
    this.forcedNote.set('');
    this.space.clear();
    const put = ({ col, row }: Square) =>
      this.ctx.state().applyMove({ encounterId: e.id, combatantId: c.id, col, row });
    put(drop);
    // The drag of a creature the head has a choice for goes in the way chosen; a forced move and any other token are as before.
    const way =
      !forced && !legendary && headFlyer(e, c) ? this.ways.sent(c.id) : MoveMode.UNSPECIFIED;
    // One save at a time per combatant: `MoveSaves` is about positions, and
    // here a square's column and row stand in for x and y.
    await this.saves.move(
      `${e.id}/${c.id}`,
      { xBp: from.col, yBp: from.row },
      { xBp: drop.col, yBp: drop.row },
      {
        // The server decides every move (reach, walls, creatures): a refusal puts the token back.
        save: async (to) => {
          const res = await dragCall(
            this.ctx.api,
            this.ctx.campaignId(),
            e.id,
            c.id,
            { col: to.xBp, row: to.yBp },
            { forced, legendary, way },
          );
          this.ctx.state().apply(res.encounter);
          this.space.landed(res.encounter, c.id);
          // "Espremido" is said first and alone: the forced note is not kept for later.
          if (forced && !this.space.squeezed()) {
            this.forcedNote.set(forcedText(c.label));
          }
          const said = stoppedText(res);
          if (said) {
            calls.error.set(said);
          }
        },
        failed: (saved, err) => {
          if (legendary) {
            this.legendaryMove.set({ combatantId: c.id, optionKey: legendary });
          }
          if (forced && !forceNow) {
            this.forcedMove.set(true);
          }
          put({ col: saved.xBp, row: saved.yBp });
          if (!forced && !legendary && this.over.offer(c, drop, err)) {
            return;
          }
          if (!this.space.refuse(e, c, drop, err)) {
            calls.error.set(combatErrorMessage(err, 'mover o token'));
          }
          void calls.refreshAfter(err);
        },
      },
    );
  }

  /** "Mover mesmo assim": the same drag, forced (free, no limit, no offers of an opportunity attack). */
  async moveAnyway(): Promise<void> {
    const pending = this.over.take();
    const e = this.ctx.encounter();
    const c = e?.combatants.find((x) => x.id === pending?.combatantId);
    if (!pending || !e || !c) {
      return;
    }
    await this.dragToken(e, c, { id: c.id, ...pending.drop }, true);
  }

  /** "Cancelar" on the question: the token stays where it was. */
  dropOverAsk(): void {
    this.over.take();
  }

  /** "Mover para cá" on the "Mover" page. */
  async confirmMove(to: Square): Promise<void> {
    const own = this.mover();
    if (!own) {
      return;
    }
    this.moveError.set('');
    const way = this.ways.sent(own.id);
    const ok = await this.runMove((e) =>
      walkCall(
        this.ctx.api,
        this.ctx.campaignId(),
        e,
        own,
        to,
        !!this.release.current()?.master,
        way,
      ),
    );
    this.afterMove(ok);
  }

  /** "Saltar para cá" or "Saltar 1,8 m para cima": the same call, as a jump. The new movement
   * used, less what was used before, is what the jump cost: the server's own numbers. */
  async confirmJump(req: JumpRequest): Promise<void> {
    const own = this.mover();
    if (!own) {
      return;
    }
    const before = own.movementUsedDft;
    this.moveError.set('');
    // "Saltar e desengajar": the action is spent first, so the jump leaves the reach with no opportunity attack.
    if (req.kind === 'long' && req.disengage && !(await this.disengage())) {
      return;
    }
    const way = this.ways.onFoot(own.id);
    const ok = await this.runMove((e) =>
      jumpCall(
        this.ctx.api,
        this.ctx.campaignId(),
        e,
        own,
        req,
        this.jumpKey.keyFor([e.id, own.id, req, way]),
        way,
      ),
    );
    if (ok) {
      this.jumpKey.renew();
    }
    // A jump that stopped short already said so (runMove's note): that is not "saltou".
    if (ok && !this.moveNote()) {
      const spent = (this.mover()?.movementUsedDft ?? before) - before;
      this.moveNote.set(jumpedText(req.kind, spent));
    }
    this.afterMove(ok);
  }

  private afterMove(ok: boolean): void {
    if (ok && this.blocked) {
      // A readied move that stopped before its first square is not used (the server keeps the window open): the page stays, so the player
      // picks another square or lets it pass.
      this.moveError.set(RELEASE_BLOCKED_TEXT);
      return;
    }
    if (ok && this.lockedDoor()) {
      // A locked door stopped the move: the page stays, with the notice (E10-05 9). The token already stands where it stopped.
      return;
    }
    if (ok) {
      this.ctx.state().moving.set(false);
      this.release.finish();
    } else {
      // The refusal's own words, next to the map where the person looks.
      this.moveError.set(this.ctx.calls.error());
      this.ctx.calls.error.set('');
    }
  }

  /** Runs a move: applies the combat it answers, and says when it stopped short. */
  private async runMove(call: (e: Encounter) => Promise<MoveResult>): Promise<boolean> {
    const e = this.ctx.encounter();
    const { calls } = this.ctx;
    if (!e || calls.busy()) {
      return false;
    }
    calls.busy.set(true);
    calls.error.set('');
    this.moveNote.set('');
    this.lockedDoor.set(false);
    this.blocked = false;
    const from = this.mover();
    try {
      const res = await call(e);
      this.ctx.state().apply(res.encounter);
      this.blocked = this.release.blocked(res, from, this.mover());
      if (res.lockedDoor) {
        this.lockedDoor.set(true);
      } else if (res.stoppedEarly && !this.blocked) {
        // Never what stopped it: the player did not see it.
        this.moveNote.set('Você parou antes: algo bloqueou o caminho.');
      }
      return true;
    } catch (err) {
      calls.error.set(this.release.refusedAsClosed(err) ? '' : this.release.refusal(err));
      await calls.refreshAfter(err);
      return false;
    } finally {
      calls.busy.set(false);
    }
  }

  /** "Desengajar (gasta a ação)" on the "Mover" page: the warning goes once it is taken. */
  disengage(): Promise<boolean> {
    const who = this.mover();
    return who ? this.ctx.takeAction(who.id, 'standard:disengage') : Promise.resolve(false);
  }

  closeFullPage(): void {
    if (this.release.current()) {
      // "Voltar" on the page of a readied move: the mark comes off and the window shows again, then the page closes.
      void this.release.back().then(() => this.closeFullPage());
      return;
    }
    this.lockedDoor.set(false);
    this.moverId.set('');
    this.dropStart.set(null);
    this.ctx.state().moving.set(false);
    this.ctx.state().mapOpen.set(false);
  }

  /** "Mover agora" and "Mover por Tor": the page of the readied move the window holds, for the reactor (the master moves for the player). */
  openRelease(windowId: string): void {
    const release = this.release.open(windowId);
    if (release) {
      // The player's own page is the character's (no id); the master's is told whose it is.
      const mine = !this.ctx.isMaster() && release.reactorId === this.ctx.own()?.id;
      this.show(mine ? '' : release.reactorId);
    }
  }

  /** "Mover": the page of the player's character, or "Gastar movimento" in a combat without a map. */
  open(): void {
    if (this.ctx.theatre()) {
      this.ctx.openSpend();
      return;
    }
    // The master moves the character he acts for: the page is told whose it is.
    this.show(this.ctx.isMaster() ? (this.ctx.own()?.id ?? '') : '');
  }

  /** "Mover o Lobo atroz 1": the same page, for the creature. */
  openCreature(id: string): void {
    if (this.ctx.theatre()) {
      this.ctx.openSpend(id);
      return;
    }
    this.moverName = this.ctx.encounter()?.combatants.find((c) => c.id === id)?.label ?? '';
    this.show(id);
  }

  /** The "Mover" page for `moverId` (`''`: the player's own), with nothing left of the last one. */
  private show(moverId: string): void {
    this.ways.reset();
    this.lockedDoor.set(false);
    this.moverId.set(moverId);
    this.dropStart.set(null);
    this.moveError.set('');
    this.ctx.state().moving.set(true);
  }
}
