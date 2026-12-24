import { signal, untracked } from '@angular/core';
import {
  type Combatant,
  type Encounter,
  type GetTurnOptionsResponse,
  HeldRollKind,
  type HeldRollOffer,
  type OpportunityOffer,
  type ReactionWindow,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { ReleaseAsking } from '../../../core/combat/release-question';
import { reactorAttacks } from '../../../core/combat/opportunity';
import { tradesOf } from '../../../core/combat/power-attack-trade';
import { isPlayer, playerLabels } from '../../../core/combat/combat-view';
import { openWindows, promptView, sheetWindow } from '../../../core/combat/reactions';
import { featureWindowView, isFeatureWindow } from '../../../core/combat/reaction-feature';
import {
  isReadiedWindow,
  readiedOfWindow,
  readiedPrompt,
} from '../../../core/combat/reaction-readied';
import { zoneCasterLabel, zoneSaveTitle } from '../../../core/effects/zone-save';
import { openSheet, trackOpen } from '../../../shared/sheet/sheet-host';
import {
  EffectSaveSheet,
  type EffectSaveSheetData,
} from '../effects/effect-save-sheet/effect-save-sheet';
import {
  FeatureWindowSheet,
  type FeatureWindowSheetData,
} from './feature-window-sheet/feature-window-sheet';
import {
  ReadiedWindowSheet,
  type ReadiedWindowSheetData,
} from './readied-window-sheet/readied-window-sheet';
import { AttackSheet, type AttackSheetData } from './attack-sheet/attack-sheet';
import { THROW_BACK_KEY, maneuverDiceOf, throwBackAttack } from './attack-sheet/attack-sheet-data';
import {
  OpportunitySheet,
  type OpportunityAnswer,
  type OpportunitySheetData,
} from './opportunity/opportunity-sheet';
import {
  ReactionSheet,
  type ReactionSheetData,
  type ReactionSheetResult,
} from './reaction-sheet/reaction-sheet';
import type { AttackOpen, CombatSheetsContext } from './combat-sheets-context';

/**
 * The sheets that answer a question the combat asks: the reactions (Escudo, Contramágica... and the saving throw of an
 * effect), the missile the monk caught, and the opportunity attacks. It keeps what the screen must know about them: the
 * reaction sheet that is on screen (no second one opens over it) and the windows whose sheet already opened by itself.
 */
export class ReactionSheets {
  /** The reaction sheet is on screen: no second one opens over it. */
  readonly reactionOpen = signal(false);
  /** The reaction windows whose sheet already opened by itself: it opens once for each, never again after it closed. */
  readonly reactionHandled = new Set<string>();

  /** Another sheet the reopening waited for has closed. */
  private readonly otherClosed = signal(0);
  private waitingForOther = false;

  /** The readier of the readied window's sheet and what it asks, while it is the one on screen. */
  private releasing: { readonly reactorId: string; readonly asking: ReleaseAsking } | null = null;

  constructor(
    private readonly ctx: CombatSheetsContext,
    /** The attack sheet of the screen (the throw-back attack opens it). */
    private readonly openAttack: (req: AttackOpen) => void,
    /** "Soltar no mapa" and "Mover agora": the map opens for the readied action the window holds (#857, #856). */
    private readonly openRelease: (windowId: string) => void = () => undefined,
  ) {}

  /** The first window the player answers opens its sheet by itself, once. A held spell's question that comes after its
   * window's sheet was closed brings the sheet back, once and over no other sheet: no other place asks it. Call it from
   * an effect. */
  openOwn(e: Encounter, own: Combatant): void {
    this.otherClosed();
    const window = sheetWindow(e);
    if (!window) {
      return;
    }
    const spell = this.releaseSpellHold(e, own, window);
    if (this.reactionHandled.has(window.id)) {
      if (!spell || this.reactionHandled.has(spell) || this.anotherSheetOpen()) {
        return;
      }
    }
    this.reactionHandled.add(window.id);
    if (spell) {
      this.reactionHandled.add(spell);
    }
    untracked(() => this.reaction(window));
  }

  /** The held spell's question of the release the window of the player's own character holds, if one waits. */
  private releaseSpellHold(e: Encounter, own: Combatant, window: ReactionWindow): string | null {
    const held = own.heldRollOffer;
    if (
      held?.kind !== HeldRollKind.SPELL_ATTACK ||
      !isReadiedWindow(window) ||
      window.reactorId !== own.id
    ) {
      return null;
    }
    const readied = readiedOfWindow(e, window);
    return new ReleaseAsking(readied, window).owns(held, e) ? held.holdId : null;
  }

  /** A dialog or a bottom sheet is on screen; `openOwn` runs again once it closes. */
  private anotherSheetOpen(): boolean {
    const closed =
      this.ctx.dialog.openDialogs?.at(-1)?.afterClosed() ??
      this.ctx.bottomSheet._openedBottomSheetRef?.afterDismissed();
    if (!closed) {
      return false;
    }
    if (!this.waitingForOther) {
      this.waitingForOther = true;
      closed.subscribe({
        complete: () => {
          this.waitingForOther = false;
          this.otherClosed.update((n) => n + 1);
        },
      });
    }
    return true;
  }

  /** "Você foi atingido: usar Escudo?" and the other reactions: opens by itself, and has to be answered. */
  reaction(window: ReactionWindow): void {
    const e = this.ctx.encounter();
    const own = this.ctx.own();
    const vitals = this.ctx.vitals().find((v) => v.characterId === own?.characterId);
    if (!e) {
      return;
    }
    this.releasing = null;
    if (window.prompt.case === 'effectSave') {
      this.effectSave(window);
      return;
    }
    if (isFeatureWindow(window)) {
      this.featureWindow(window, e.id, e.round);
      return;
    }
    if (isReadiedWindow(window)) {
      this.readiedWindow(window, e);
      return;
    }
    const reactor = e.combatants.find((c) => c.id === window.reactorId);
    const data: ReactionSheetData = {
      campaignId: this.ctx.campaignId(),
      encounterId: e.id,
      window,
      round: e.round,
      usage: vitals?.spellSlots ?? [],
      pact: vitals?.pactSlots ?? null,
      state: this.ctx.state(),
      armorClass: this.ctx.armorClass(),
      armorClassMin: reactor?.armorClassMin,
      armorClassBonus: reactor?.armorClassBonus,
      diceMode: this.ctx.diceMode(),
      preference: this.ctx.preference(),
      rollDice: this.ctx.rollDice?.() ?? [],
    };
    trackOpen(
      this.reactionOpen,
      openSheet<ReactionSheet, ReactionSheetData, ReactionSheetResult>(
        this.ctx.dialog,
        this.ctx.bottomSheet,
        ReactionSheet,
        {
          data,
          ariaLabel: promptView(window, e.round, playerLabels(e))?.ariaLabel ?? 'Reação',
          alert: true,
        },
      ),
      {
        next: (result) => {
          if (result?.throwWindowId) {
            this.reactionHandled.add(result.throwWindowId);
            this.throwBack(result.throwWindowId);
          }
        },
      },
    );
  }

  /** The prompt of a reaction feature whose trigger happened (#743): "O Zumbi 1 chegou a 1,5 m de você. Usar o Halo de esporos?". Opens by itself, and has to be answered. */
  private featureWindow(window: ReactionWindow, encounterId: string, round: number): void {
    const data: FeatureWindowSheetData = {
      campaignId: this.ctx.campaignId(),
      encounterId,
      window,
      round,
      load: () =>
        this.ctx.api.moves.turnOptions(this.ctx.campaignId(), encounterId, window.reactorId),
      state: this.ctx.state(),
    };
    const view = featureWindowView(window, round);
    trackOpen(
      this.reactionOpen,
      openSheet<FeatureWindowSheet, FeatureWindowSheetData, void>(
        this.ctx.dialog,
        this.ctx.bottomSheet,
        FeatureWindowSheet,
        { data, ariaLabel: view.ariaLabel, alert: true },
      ),
    );
  }

  /** A held roll a sheet of this class asks itself; the page does not open the attack sheet at it. */
  onHeld: (holdId: string) => void = () => undefined;

  /** The prompt of a readied action the master fired (#582): "O mestre disse que o gatilho aconteceu: ... Atacar com a Espada longa agora?". Opens by itself, and has to be answered. */
  private readiedWindow(window: ReactionWindow, e: Encounter): void {
    const readied = readiedOfWindow(e, window);
    const asking = new ReleaseAsking(readied, window);
    const data: ReadiedWindowSheetData = {
      campaignId: this.ctx.campaignId(),
      encounterId: e.id,
      window,
      round: e.round,
      readied,
      reactorLabel: window.reactorLabel,
      state: this.ctx.state(),
      toMap: () => this.openRelease(window.id),
      diceMode: this.ctx.diceMode(),
      preference: this.ctx.preference(),
      onHeld: (holdId) => this.onHeld(holdId),
      asking,
    };
    this.releasing = { reactorId: window.reactorId, asking };
    trackOpen(
      this.reactionOpen,
      openSheet<ReadiedWindowSheet, ReadiedWindowSheetData, void>(
        this.ctx.dialog,
        this.ctx.bottomSheet,
        ReadiedWindowSheet,
        {
          data,
          ariaLabel: readiedPrompt(data.readied, e.round, window.reactorLabel).ariaLabel,
          alert: true,
        },
      ),
    );
  }

  /** The readied window's sheet is on screen and the question is its release's, or its own call is in the air and the answer
   * will say: no attack sheet opens over it. It reads `reactionOpen`, so an effect that asks runs again when the sheet closes. */
  asksHeld(reactorId: string, offer: HeldRollOffer): boolean {
    const releasing = this.releasing;
    if (!this.reactionOpen() || releasing?.reactorId !== reactorId) {
      return false;
    }
    return releasing.asking.inAir() || releasing.asking.owns(offer, this.ctx.encounter());
  }

  /** The player went back from the map of a release: the window of the readied action shows again, if it is still open. */
  reopenReadied(windowId: string): void {
    const e = this.ctx.encounter();
    const window = e?.reactionWindows.find((w) => w.id === windowId);
    if (e && window && isReadiedWindow(window) && !this.reactionOpen()) {
      this.readiedWindow(window, e);
    }
  }

  /** The saving throw an effect asks at the end or the start of this player's turn (RN-22): opens by itself, and again from "Rolar o teste". */
  effectSave(window: ReactionWindow): void {
    const e = this.ctx.encounter();
    if (!e || this.reactionOpen()) {
      return;
    }
    const data: EffectSaveSheetData = {
      campaignId: this.ctx.campaignId(),
      encounterId: e.id,
      window,
      round: e.round,
      state: this.ctx.state(),
      diceMode: this.ctx.diceMode(),
      preference: this.ctx.preference(),
      rollDice: this.ctx.rollDice?.() ?? [],
    };
    // A dialog is named by its title; the phone's bottom sheet by this label, so a zone's save reads the same on both.
    const prompt = window.prompt.case === 'effectSave' ? window.prompt.value : null;
    const ariaLabel = prompt?.zoneId
      ? zoneSaveTitle(prompt, zoneCasterLabel(e, prompt.zoneId))
      : 'Teste de resistência do fim do turno';
    trackOpen(
      this.reactionOpen,
      openSheet<EffectSaveSheet, EffectSaveSheetData, void>(
        this.ctx.dialog,
        this.ctx.bottomSheet,
        EffectSaveSheet,
        { data, ariaLabel, labelledBy: 'sheet-t' },
      ),
    );
  }

  /**
   * "Devolver (1 de chi)": the ranged attack with the missile the monk caught, part of the same reaction (see
   * `throwBackAttack`). Closing the sheet without the roll keeps the missile (the window is passed), so the combat never
   * waits on it.
   */
  private throwBack(windowId: string): void {
    const window = this.ctx.encounter()?.reactionWindows.find((x) => x.id === windowId);
    const thrown = throwBackAttack(window, this.ctx.options());
    if (thrown) {
      this.openAttack({
        key: THROW_BACK_KEY,
        asReaction: true,
        catchWindowId: windowId,
        thrown,
      });
    }
  }

  /** The throw-back sheet closed without a roll: the missile is kept, so the window does not hang. */
  keepMissile(windowId: string): void {
    const e = this.ctx.encounter();
    if (!e || !openWindows(e).some((w) => w.id === windowId)) {
      return;
    }
    const answer = { use: false };
    void this.ctx.api.attacks
      .answerReaction(this.ctx.campaignId(), e.id, windowId, answer, `keep-${windowId}`)
      .then((r) => this.ctx.state().apply(r.encounter))
      .catch(() => undefined);
  }

  /** The player's prompt: "O Goblin 2 está saindo do seu alcance. Ataque de oportunidade?" It reads the
   * reactor's attacks itself (its buttons are off until they are in), so an offer is never stuck on a failed read. */
  opportunity(offer: OpportunityOffer): void {
    const e = this.ctx.encounter();
    if (!e) {
      return;
    }
    const data: OpportunitySheetData = {
      campaignId: this.ctx.campaignId(),
      encounterId: e.id,
      offer,
      round: e.round,
      load: async () => {
        const options = await this.ctx.api.moves.turnOptions(
          this.ctx.campaignId(),
          e.id,
          offer.reactorId,
        );
        return {
          options,
          attacks: reactorAttacks(
            offer,
            (options.options?.attacks ?? []).flatMap((a) => (a.attack ? [a.attack] : [])),
          ),
        };
      },
      state: this.ctx.state(),
    };
    openSheet<OpportunitySheet, OpportunitySheetData, OpportunityAnswer>(
      this.ctx.dialog,
      this.ctx.bottomSheet,
      OpportunitySheet,
      {
        data,
        ariaLabel: 'Ataque de oportunidade',
        alert: true,
      },
    ).subscribe((answer) => {
      if (answer) {
        this.opportunityAttack(offer, answer.attackKey, answer.options, false);
      }
    });
  }

  /** The offer is still pending after the attack sheet closed (nobody rolled): ask again, it must be answered. */
  private rearm(offer: OpportunityOffer): void {
    const still =
      this.ctx.encounter()?.opportunityOffers.some((o) => o.id === offer.id && o.forYou) ?? false;
    if (still && !this.ctx.isMaster()) {
      untracked(() => this.opportunity(offer));
    }
  }

  /** "Atacar com <arma>": the attack sheet, with the mover as its target. */
  opportunityAttack(
    offer: OpportunityOffer,
    key: string,
    options: GetTurnOptionsResponse | null | undefined,
    byMaster: boolean,
  ): void {
    const e = this.ctx.encounter();
    const option = options?.options?.attacks.find((a) => a.attack?.key === key);
    const attack = option?.attack;
    if (!e || !attack) {
      return;
    }
    const reactor = e.combatants.find((c) => c.id === offer.reactorId);
    const data: AttackSheetData = {
      campaignId: this.ctx.campaignId(),
      encounterId: e.id,
      attackerId: offer.reactorId,
      master: byMaster && !!reactor && !isPlayer(reactor),
      round: e.round,
      attack,
      // The mover's own row of this attack: its duplicates (Reflexos) are known from the start.
      targets:
        options?.attackTargets
          .find((t) => t.attackKey === key)
          ?.targets.filter((t) => t.combatantId === offer.moverId) ?? [],
      diceMode: this.ctx.diceMode(),
      preference: this.ctx.preference(),
      state: this.ctx.state(),
      asReaction: true,
      maneuverDice: maneuverDiceOf(options, attack, !byMaster),
      powerAttacks: tradesOf(option),
      opportunity: {
        offerId: offer.id,
        targetId: offer.moverId,
        targetLabel: offer.moverLabel,
        byMaster,
      },
    };
    openSheet<AttackSheet, AttackSheetData, boolean>(
      this.ctx.dialog,
      this.ctx.bottomSheet,
      AttackSheet,
      {
        data,
        ariaLabel: `Ataque de oportunidade com ${attack.namePt || attack.name}`,
        labelledBy: 'sheet-t',
      },
    ).subscribe(() => this.rearm(offer));
  }
}
