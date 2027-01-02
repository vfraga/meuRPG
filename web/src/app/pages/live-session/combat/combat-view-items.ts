import {
  afterNextRender,
  computed,
  Directive,
  effect,
  untracked,
  type WritableSignal,
} from '@angular/core';

import { turnBlockOf } from '../../../core/characters/consumables';
import { focusWithRing } from '../../../core/creatures/focus-ring';
import { ChargesClient } from '../../../core/play/charges-client';
import { openUseConsumable } from '../../../shared/consumable-use/use-consumable-sheet';
import { tabId } from '../../../shared/tab-list/tab-list';
import {
  type CombatantSide,
  CombatLogKind,
  type CoverDegree,
  type PendingDamage,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import type { MineTab } from '../../../core/combat/mine';
import { endLossLine } from '../../../core/combat/end-loss';
import { removeErrorWords } from '../../../core/combat/take-out-errors';
import { focusOpenTab } from './area-turn-notice/area-turn-notice';
import { CombatItems } from './combat-items';
import { FeatureRiderFlow } from './hit-rider/feature-rider-flow';
import { focusAfterRider, focusLost } from './hit-rider/rider-focus';
import { actionName } from './combat-take';
import { creatureRefusal, creatureRefusalFor } from '../../../core/combat/commanded-words';
import { textActionWarned, standUpWarned } from './commanded-warned';
import { CombatViewPartsDirective } from './combat-view-parts';
import type { RevealAnswer } from './hidden-reveal/hidden-reveal-card';
import type { RiderPick } from './hit-rider/hit-rider-card';

/**
 * The combat's "Itens" tab: the potions and scrolls of the character on turn and the "Usar" sheet.
 * It also holds what the children use of the view (`childReads`: its signals, holders and the actions they call).
 */
@Directive()
export abstract class CombatViewItemsDirective extends CombatViewPartsDirective {
  /** The offers of a push, a pull or a lasting effect (#869): their answers, and the ones that left without one. */
  protected readonly featureRiders = new FeatureRiderFlow({
    api: this.api,
    calls: this.calls,
    campaignId: () => this.campaignId(),
    encounter: () => this.encounter(),
    state: () => this.state(),
    note: (text) => this.actionNote.set(text),
    onTurnPanel: () => !this.isMaster() && this.myTurn() && !this.ownDown() && !this.creatureTab(),
  });
  /** "Entendi" on a rider's notice: its button leaves with it, and the focus goes on. */
  protected dismissGone(id: string): void {
    this.featureRiders.dismiss(id);
    afterNextRender(
      () => {
        if (focusLost(document)) {
          focusAfterRider(document);
        }
      },
      { injector: this.injector },
    );
  }

  /** "Entendi" on what an area did: its button leaves with it, and the focus goes into the open tab. */
  protected dismissArea(): void {
    this.notices.dismissArea();
    afterNextRender(
      () => {
        if (focusLost(document)) {
          focusOpenTab(this.host.nativeElement);
        }
      },
      { injector: this.injector },
    );
  }

  /** The potions and scrolls of the character on turn: the "Itens" tab and the "Usar" sheet of the combat (`CombatItems`). */
  protected readonly items = new CombatItems({
    client: () => this.injector.get(ChargesClient),
    campaignId: () => this.campaignId(),
    // The own combatant: the player's character, or the one the master acts for.
    characterId: () => this.own()?.characterId ?? '',
    name: () => this.own()?.label ?? '',
    byMaster: () => this.isMaster(),
    enabled: () => this.myTurn() && !this.ownDown(),
    signature: () => {
      const o = this.own();
      return o ? `${this.encounter()?.currentCombatantId}|${o.actionUsed}` : '';
    },
    // The Action of the turn is spent (the row sits folded under "Ação · Usada"), or the turn is not the character's: the sheet says so.
    turnBlock: () =>
      turnBlockOf({ myTurn: this.myTurn(), actionUsed: this.own()?.actionUsed ?? false }),
    dice: () => Promise.resolve({ mode: this.diceMode(), preference: this.dicePreference() }),
    openUse: (data) => openUseConsumable(this.dialog, this.bottomSheet, data),
    // The row of the potion is folded or gone once the Action is spent: the tab takes the focus then.
    focusItem: (key) =>
      afterNextRender(
        () => {
          const root = this.host.nativeElement;
          focusWithRing(
            root.querySelector<HTMLElement>(`[data-item-row="${key}"] .row__btn`) ??
              root.querySelector<HTMLElement>(`#${tabId('acts', 'items')}`),
          );
        },
        { injector: this.injector },
      ),
  });

  // Declared on the view itself (combat-view.ts, at its line cap): the entries of `childReads` call them.
  protected abstract readonly effectsCount: WritableSignal<number>;
  protected abstract answerRider(pick: RiderPick): Promise<boolean>;
  /** A commanded creature of the player's: its order undone, or its end at 0 hit points (#874). */
  protected readonly commandWatching = effect(() => {
    const e = this.encounter();
    const rounds = this.log.rounds();
    const actingId = this.actingId();
    if (e && (!this.isMaster() || actingId)) {
      untracked(() => this.notices.command.read(e, rounds, actingId));
    }
  });

  /** "Levantar-se": the combatant (the player's own, a creature of theirs, or the one on the master's card) stands up from Prone. */
  protected standUp(id?: string): Promise<boolean> {
    const who = id ?? this.own()?.id;
    return who
      ? this.calls.run(
          (e) => standUpWarned(this.warning, this.api.moves, this.campaignId(), e, who),
          creatureRefusalFor(this.encounter(), who),
        )
      : Promise.resolve(false);
  }

  /** "Usar" of a commanded creature's action that the app does not roll (#874): it only spends and logs. */
  protected useTextAction(id: string, key: string): Promise<boolean> {
    const name = actionName(this.creatureOptions.data().get(id)?.options, key);
    const creature = this.encounter()?.combatants.find((c) => c.id === id);
    return this.calls.run(
      (e) => textActionWarned(this.warning, this.api.casts, this.campaignId(), e, id, key, name),
      (err) => creatureRefusal(err, creature),
    );
  }

  /** It attacked this turn: a hit still waits for its damage, or the log has its attack of this round. */
  protected creatureAttacked(id: string): boolean {
    const round = this.encounter()?.round;
    return (
      !!this.creaturePending(id) ||
      !!this.log
        .rounds()
        .find((r) => r.round === round)
        ?.entries.some((x) => x.actorId === id && x.kind === CombatLogKind.ATTACK)
    );
  }

  protected abstract endTab(tab: MineTab): Promise<void>;
  protected abstract settled(): void;
  protected abstract endCombat(): Promise<boolean>;
  protected abstract reveal(change: { id: string; hidden: boolean }): Promise<boolean>;
  protected abstract loseConcentration(id: string): Promise<boolean>;
  protected abstract endAid(id: string): Promise<boolean>;
  protected remove(id: string): Promise<boolean> {
    return this.calls.run(
      (e) => this.api.moves.remove(this.campaignId(), e.id, id),
      removeErrorWords,
    );
  }
  protected abstract adjustFor(characterId: string): void;
  protected abstract addCombatants(): void;
  protected abstract undoMove(): Promise<boolean>;
  protected abstract setSide(change: { id: string; side: CombatantSide }): Promise<boolean>;
  protected abstract setCover(change: { id: string; cover: CoverDegree }): Promise<boolean>;
  protected abstract place(id: string): Promise<void>;
  protected abstract askFamiliarEyes(): void;
  protected abstract leave(): void;

  /** What the children read of the view, the very same instances, and the actions they trigger: one object, so an OnPush child sees the same input until the view is gone. */
  protected readonly childReads = {
    campaignId: this.campaignId,
    state: this.state,
    diceMode: this.diceMode,
    dicePreference: this.dicePreference,
    info: this.info,
    adjustable: this.adjustable,
    formTimes: this.formTimes,
    busy: this.busy,
    deathsHidden: this.deathsHidden,
    theatre: this.theatre,
    wideLayout: this.wideLayout,
    laptop: this.laptop,
    coverRequest: this.coverRequest,
    coverAgainst: this.coverAgainst,
    turnLabel: this.turnLabel,
    turnSide: this.turnSide,
    options: this.options,
    carried: this.turn.carried,
    reactionStopped: this.actorLog.reactionStopped,
    rechargeRolls: this.actorLog.rechargeRolls,
    attacksLogged: this.actorLog.attacksLogged,
    npcCardOn: this.npcCardOn,
    image: this.image,
    mapName: this.mapName,
    layers: this.layers,
    offerMarks: this.offerMarks,
    acting: this.acting,
    sunPainting: this.sunPainting,
    unplaced: this.unplaced,
    creatureTab: this.creatureTab,
    creatureLocked: this.creatureLocked,
    creaturePending: (id: string) => this.creaturePending(id),
    creatureTrapNotes: this.creatureTrapNotes,
    myTurn: this.myTurn,
    own: this.own,
    ownDown: this.ownDown,
    cuttingWindow: this.cuttingWindow,
    attacksLeft: this.attacksLeft,
    stillToMake: this.stillToMake,
    actingStillToMake: this.actingStillToMake,
    actingSettling: this.actingSettling,
    attacksPerAction: this.attacksPerAction,
    ownSlots: this.ownSlots,
    spellDetails: this.spellDetails,
    actionNote: this.actionNote,
    ownPendingRoll: this.ownPendingRoll,
    waiting: this.waiting,
    familiar: this.familiar,
    wild: this.wild,
    ownVitals: this.ownVitals,
    stay: this.stay,
    contestAttacks: this.contestAttacks,
    contestFacts: this.contestFacts,
    beastBlock: this.beastBlock,
    offRail: this.offRail,
    offReaction: this.offReaction,
    sheets: this.sheets,
    deaths: this.deaths,
    offers: this.offers,
    rage: this.rage,
    moves: this.moves,
    targeting: this.targeting,
    sunFlow: this.sunFlow,
    log: this.log,
    legendary: this.legendary,
    creatureOptions: this.creatureOptions,
    gearFlow: this.gearFlow,
    items: this.items,
    contest: this.contest,
    actCard: this.actCard,
    actCardTitle: this.actCardTitle,
    actCardHitPoints: this.actCardHitPoints,
    actFor: this.actFor,
    actingShapes: this.actingShapes,
    ownHitPoints: this.ownHitPoints,
    queueFirst: this.queueFirst,
    held: this.held,
    heldCanType: this.heldCanType,
    autoLeft: this.autoLeft,
    offerLeft: this.offerLeft,
    revealSpellNames: this.revealSpellNames,
    canUndoMove: this.canUndoMove,
    deathDue: this.deathDue,
    dying: this.dying,
    vitals: this.vitals,
    zoneFlow: this.zoneFlow,
    coverTargets: this.coverTargets,
    everyone: this.everyone,
    owed: this.owed,
    owesReactionOnly: this.owesReactionOnly,
    otherOwed: this.otherOwed,
    endLoss: computed(() => endLossLine(this.encounter(), this.damages().all)),
    offturnDamages: this.offturnDamages,
    waitNote: this.waitNote,
    waitWhy: this.waitWhy,
    legendaryLeft: this.legendaryLeft,
    turnKey: this.turnKey,
    idleOnTurn: this.idleOnTurn,
    joint: this.joint,
    phone: this.phone,
    heldCanRoll: this.heldCanRoll,
    initiative: this.initiative,
    refreshed: this.refreshed,
    sessionNumber: this.sessionNumber,
    traps: this.traps,
    chat: this.chat,
    stickyTurn: this.stickyTurn,
    turnAlert: this.turnAlert,
    showTabs: this.showTabs,
    tabs: this.tabs,
    tab: this.tab,
    tabId: this.tabId,
    partAsking: this.partAsking,
    turn: this.turn,
    ownMaxHp: this.ownMaxHp,
    opportunities: this.opportunities,
    trapNote: this.trapNote,
    ownConcentration: this.ownConcentration,
    orderBelow: this.orderBelow,
    armorClass: this.armorClass,
    notices: this.notices,
    railOn: this.railOn,
    railTab: this.railTab,
    railTabItems: this.railTabItems,
    moveRowOn: this.moveRowOn,
    jointOthers: this.jointOthers,
    deathNote: this.deathNote,
    fogVision: this.fogVision,
    // What the children do through the view: each entry calls the view's method with the arguments the template has always passed.
    answerReveal: (a: RevealAnswer) => this.answerReveal(a),
    focusOrder: () => this.focusOrder(),
    dismissArea: () => this.dismissArea(),
    undoMove: () => this.undoMove(),
    answerRider: (pick: RiderPick) => this.answerRider(pick),
    featureRiders: this.featureRiders,
    endPart: (id: string) => this.endPart(id),
    settled: () => this.settled(),
    nextTurn: (discard?: boolean) => this.nextTurn(discard),
    endTab: (tab: MineTab) => this.endTab(tab),
    rollCreatureDamage: (id: string) => this.rollCreatureDamage(id),
    openCreatureAttack: (id: string, key: string) => this.openCreatureAttack(id, key),
    openCreatureReaction: (id: string, key: string) => this.openCreatureAttack(id, key, true),
    creatureAction: (id: string, key: string) => this.creatureAction(id, key),
    useTextAction: (id: string, key: string) => this.useTextAction(id, key),
    creatureAttacked: (id: string) => this.creatureAttacked(id),
    creatureAttacksLeft: (tab: MineTab) => this.creatureAttacksLeft(tab),
    surprisedCreatures: this.surprisedCreatures,
    standUp: () => this.standUp(),
    standUpCreature: (id: string) => this.standUp(id),
    openAttack: (key: string) => this.openAttack(key),
    openOpportunity: (key: string) => this.openAttack(key, true),
    openExtraAttack: (key: string) => this.openAttack(key, false, true),
    takeExtra: (key: string) => this.takeExtra(key),
    askFamiliarEyes: () => this.askFamiliarEyes(),
    useFeature: (key: string) => this.useFeature(key),
    useRage: (key: string, frenzy: boolean) => this.useFeature(key, frenzy),
    standardAction: (key: string) => this.standardAction(key),
    rollPendingDamage: () => this.rollPendingDamage(),
    rollOwed: (damage: PendingDamage) =>
      damage.attackerId === this.own()?.id
        ? this.rollPendingDamage(damage)
        : this.rollCreatureDamage(damage.attackerId, damage),
    leaveForm: () => this.leaveForm(),
    stayForm: () => this.stayForm(),
    adjustFor: (id: string) => this.adjustFor(id),
    reveal: (change: { id: string; hidden: boolean }) => this.reveal(change),
    remove: (id: string) => this.remove(id),
    loseConcentration: (id: string) => this.loseConcentration(id),
    endAid: (id: string) => this.endAid(id),
    addCombatants: () => this.addCombatants(),
    setSide: (change: { id: string; side: CombatantSide }) => this.setSide(change),
    setCover: (change: { id: string; cover: CoverDegree }) => this.setCover(change),
    setConcentrationNameSeen: (id: string, seen: boolean) =>
      this.calls.answered((e) =>
        this.api.moves.setConcentrationNameSeen(this.campaignId(), e.id, id, seen),
      ),
    setParryAsk: (change: { id: string; ask: boolean }) => this.setParryAsk(change),
    setSunlight: (on: boolean) => this.setSunlight(on),
    endCombat: () => this.endCombat(),
    place: (id: string) => this.place(id),
    counted: (n: number) => this.effectsCount.set(n),
    begin: () => this.begin(),
    leave: () => this.leave(),
  };

  private readonly turnOf = computed(() => this.encounter()?.currentCombatantId ?? '');

  constructor() {
    super();
    // What a use said is not carried into the next turn.
    effect(() => {
      this.turnOf();
      untracked(() => this.items.forgetNotice());
    });
  }
}
