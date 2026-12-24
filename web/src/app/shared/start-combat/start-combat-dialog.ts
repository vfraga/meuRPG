import { Component, computed, effect, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { RouterLink } from '@angular/router';

import { CharacterKind } from '../../../gen/meurpg/characters/v1/characters_pb';
import {
  type Encounter,
  EncounterBlockedReason,
  EncounterMode,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { TableRulesClient } from '../../core/campaigns/table-rules';
import { THEATRE_WHY, THEATRE_WHY_DIALOG } from '../../core/combat/theatre';
import { DiceChoice } from '../dice-choice/dice-choice';
import { CampaignsService } from '../../core/campaigns/campaigns.service';
import { CombatClient } from '../../core/combat/combat-client';
import { type JoinSpec, type MonsterHp } from '../../core/combat/combat-client-types';
import { ActionKey } from '../../core/connect/idempotency';
import type { CreatureSummary } from '../../../gen/meurpg/rules/v1/rules_pb';
import { CountStepper } from '../count-stepper/count-stepper';
import { CreaturePick } from '../creature-pick/creature-pick';
import { becomesText } from '../../core/combat/monsters';
import { HiddenSwitch } from '../hidden-switch/hidden-switch';
import { Segmented } from '../segmented/segmented';
import { combatErrorMessage, encounterBlocked } from '../../core/combat/combat-errors';
import { formatMeters, squaresToMeters } from '../../core/units';
import { combatantInitial, npcKindLabel } from '../../core/combat/combat-view';
import { type RosterEntry, RosterClient } from '../../core/maps/roster-client';
import { CombatMap } from '../combat-map/combat-map';
import { NpcRow } from './npc-row';
import {
  PICK_MAX,
  addLabel,
  blockedReason,
  enteringText,
  joinSpecs,
  npcRowSub,
  playerSub,
  rollText,
  startMonsters,
  tableDice,
  type TableDice,
  withPicked,
} from './start-combat-plan';
import type { PickedMonster, StartCombatData } from './start-combat.types';
import { SavedMonstersList } from './saved-monsters';
import { PlayerRow } from './player-row';
import { COMBAT_MODE_OPTIONS, HP_SEGMENTS } from './combat-mode-options';
import {
  type Entrances,
  FightAdder,
  countsLeft,
  pickedLeft,
  refusalText,
  wasRefused,
  withoutEntered,
} from './add-to-fight';

export type {
  CombatMapInfo,
  PickedMonster,
  SavedMonsters,
  SavedStart,
  StartCombatData,
} from './start-combat.types';

/** Why the checkbox of a reserved character (imported, not claimed by a player yet) is off: the server refuses it at the start. */
export const RESERVED_WHY = 'Reservado: ainda sem jogador';

/**
 * "Iniciar combate" (E6-01) and "Adicionar combatentes" (the same dialog,
 * with the group's characters that are out of the fight, unchecked, and the
 * NPCs): the master names the combat, sees the map it is on
 * (a map without a grid cannot start one: "Definir a grade"), checks who of
 * the party joins and how each rolls, and says how many copies of each NPC
 * fight. An NPC starts hidden unless the master says otherwise (question 31).
 * A phone gets it full screen, with the footer pinned so "Iniciar combate"
 * is always in reach. It calls `CombatService` itself and closes with the
 * combat, so a refusal shows here with its reason.
 */
@Component({
  selector: 'app-start-combat-dialog',
  imports: [
    CombatMap,
    CountStepper,
    CreaturePick,
    DiceChoice,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    HiddenSwitch,
    NpcRow,
    PlayerRow,
    RouterLink,
    SavedMonstersList,
    Segmented,
  ],
  templateUrl: './start-combat-dialog.html',
  styleUrl: './start-combat-dialog.scss',
})
export class StartCombatDialog {
  protected readonly data = inject<StartCombatData>(MAT_DIALOG_DATA);
  private readonly ref = inject<MatDialogRef<StartCombatDialog, Encounter>>(MatDialogRef);
  private readonly combat = inject(CombatClient);
  private readonly roster = inject(RosterClient);
  private readonly campaigns = inject(CampaignsService);
  private readonly tableRules = inject(TableRulesClient);
  /** "Adicionar": its calls and their keys. */
  private readonly adder = new FightAdder(
    this.combat,
    this.data.campaignId,
    this.data.encounterId ?? '',
  );

  protected readonly adding = this.data.mode === 'add';
  /** How the combat is played (RN-25), fixed once it starts: with the table's "combate com mapa" rule as the default, and "Sem mapa" when the session has no map. */
  protected readonly playMode = signal<EncounterMode>(
    this.data.map && this.data.map.columns > 0 ? EncounterMode.GRID : EncounterMode.THEATRE,
  );
  /** The person chose: the table's rule, read a moment later, no longer moves the choice. */
  private modeTouched = false;
  protected readonly theatre = computed(() => this.playMode() === EncounterMode.THEATRE);
  protected readonly modeOptions = COMBAT_MODE_OPTIONS;
  /** "Com mapa" waits when the session has no map: dashed, with the reason where its line is. */
  protected readonly modeInert = computed<readonly EncounterMode[]>(() =>
    this.mapReady() ? [] : [EncounterMode.GRID],
  );
  protected readonly modeNotes = computed<Partial<Record<number, string>>>(() =>
    this.mapReady()
      ? {}
      : {
          [EncounterMode.GRID]: this.data.map
            ? 'O mapa atual não tem grade.'
            : 'A sessão não tem um mapa atual.',
        },
  );
  /** A map with a grid: a map without one counts as no map for "Com mapa". */
  private readonly mapReady = computed(
    () => !!this.data.map && this.data.map.columns > 0 && !this.noGridMap(),
  );
  protected readonly why = THEATRE_WHY;
  protected readonly whyMore = THEATRE_WHY_DIALOG;
  protected readonly state = signal<'loading' | 'ready' | 'error'>('loading');
  protected readonly saved = this.data.saved ?? null;
  // Without a map to name it after, the combat starts as "Combate": the master renames it.
  protected readonly name = signal(this.saved?.pointName ?? this.data.map?.name ?? 'Combate');
  /** The monsters' hit points and whether they start hidden: the encounter's choice, the master's to change here. */
  protected readonly monsterHp = signal<MonsterHp>(this.saved?.hp ?? 'average');
  protected readonly monstersHidden = signal(this.saved?.hidden ?? true);
  protected readonly hpSegments = HP_SEGMENTS;
  protected readonly monsterRows = (this.saved?.groups ?? []).map((g) => ({
    ...g,
    becomes: becomesText(g.name || g.namePt, g.count),
  }));
  private readonly savedTotal = (this.saved?.groups ?? []).reduce((sum, g) => sum + g.count, 0);
  /** Monsters the master picked from the bestiary in this dialog ("Adicionar monstro do Bestiário"), kept here so the dialog is never left. */
  protected readonly picked = signal<readonly PickedMonster[]>([]);
  protected readonly monsterTotal = computed(
    () => this.savedTotal + this.picked().reduce((sum, m) => sum + m.count, 0),
  );
  /** The monsters' HP and hiding show for a saved encounter and as soon as one monster is picked. */
  protected readonly hasMonsters = computed(() => this.saved !== null || this.picked().length > 0);
  private readonly startKey = new ActionKey();
  protected readonly busy = signal(false);
  /** The start is in the air: Esc and the backdrop do not close the dialog under it. */
  protected readonly lockWhileBusy = effect(() => (this.ref.disableClose = this.busy()));
  protected readonly error = signal('');
  /** The server said the map has no grid (it may have been cleared meanwhile). */
  protected readonly noGridMap = signal<string | null>(null);

  protected readonly entries = signal<readonly RosterEntry[]>([]);
  /** The table's dice mode and each player's preference: how a character rolls, listed at first or by a later read. */
  private readonly dice = signal<TableDice | null>(null);
  protected readonly included = signal<ReadonlySet<string>>(new Set());
  protected readonly counts = signal<ReadonlyMap<string, number>>(new Map());
  protected readonly hiddenAt = signal<ReadonlyMap<string, boolean>>(new Map());

  /** Add mode: the characters already in the fight, and how many combatants it has; read again after a refusal. */
  private readonly inFight = signal<ReadonlySet<string>>(new Set(this.data.inFight));
  private readonly existing = signal(this.data.existing ?? 0);
  /** The party the group lists: when adding, only who is out of the fight. */
  protected readonly players = computed(() =>
    this.entries().filter(
      (e) => e.kind === CharacterKind.PLAYER && !(this.adding && this.inFight().has(e.id)),
    ),
  );
  protected readonly RESERVED_WHY = RESERVED_WHY;
  /** The party members that can fight: a reserved character cannot. */
  protected readonly fighters = computed(() => this.players().filter((p) => !p.reserved));
  protected readonly npcs = computed(() =>
    this.entries().filter((e) => e.kind !== CharacterKind.PLAYER),
  );
  protected readonly npcTotal = computed(() =>
    this.npcs().reduce((sum, n) => sum + (this.counts().get(n.id) ?? 0), 0),
  );
  protected readonly npcKinds = computed(
    () => this.npcs().filter((n) => (this.counts().get(n.id) ?? 0) > 0).length,
  );
  protected readonly total = computed(
    () => this.included().size + this.npcTotal() + this.monsterTotal() + this.existing(),
  );
  /** "1 de 2 entra no combate", or nothing while there is nobody to count. */
  protected readonly groupCount = computed(() => {
    const chosen = this.included().size;
    if (!this.adding) {
      return `${chosen} de ${this.fighters().length} no combate`;
    }
    return this.players().length > 0 ? enteringText(chosen, this.fighters().length) : '';
  });
  protected readonly emptyGroup = this.adding
    ? 'Nenhum personagem do grupo para entrar.'
    : 'Nenhum personagem de jogador vivo nesta campanha.';
  protected readonly title = this.data.mode === 'add' ? 'Adicionar combatentes' : 'Iniciar combate';
  protected readonly goLabel = computed(() =>
    this.adding
      ? addLabel(this.included().size, this.npcTotal() + this.monsterTotal())
      : 'Iniciar combate',
  );
  protected readonly hasGrid = computed(() => this.adding || (this.data.map?.columns ?? 0) > 0);
  protected readonly gridMapId = computed(() => this.noGridMap() ?? this.data.map?.id ?? null);
  protected readonly size = computed(() => {
    const map = this.data.map;
    return map && map.columns > 0
      ? {
          squares: `${map.columns} × ${map.rows} quadrados de 1,5 m`,
          meters: `${formatMeters(squaresToMeters(map.columns))} × ${formatMeters(squaresToMeters(map.rows))}`,
        }
      : null;
  });
  protected readonly nameOk = computed(
    () => this.name().trim().length >= 1 && this.name().trim().length <= 80,
  );
  /** Why the main button waits, or `null` when it can go. */
  protected readonly blocked = computed(() =>
    blockedReason({
      ready: this.state() === 'ready',
      adding: this.adding,
      theatre: this.theatre(),
      hasMap: !!this.data.map,
      hasGrid: this.hasGrid(),
      noGridMap: !!this.noGridMap(),
      nameOk: this.nameOk(),
      included: this.included().size,
      npcTotal: this.npcTotal(),
      monsterTotal: this.monsterTotal(),
      picked: this.picked().length,
      total: this.total(),
    }),
  );

  constructor() {
    void this.load();
  }

  /** The table's rule is only the default the dialog offers (RN-24): read apart, so a failure leaves the dialog as it is. The dialog
   * waits for it before it is ready, so the radio never flips under the master's hand. */
  private async readRule(): Promise<void> {
    // From a battle point on a map with a grid the combat is a map combat: the table's rule does not flip it (the master can still
    // choose "Sem mapa").
    if (this.adding || !this.mapReady() || this.saved) {
      return;
    }
    try {
      const rules = await this.tableRules.get(this.data.campaignId);
      if (!this.modeTouched && !rules.saved.combatStartsWithMap) {
        this.playMode.set(EncounterMode.THEATRE);
      }
    } catch {
      // Without the rule the combat starts the way it always did: with a map.
    }
  }

  protected readonly PICK_MAX = PICK_MAX;

  protected pickMonster(c: CreatureSummary): void {
    this.picked.update((list) => withPicked(list, c));
    this.error.set('');
  }

  protected setPickedCount(key: string, count: number): void {
    this.picked.update((list) => list.map((m) => (m.key === key ? { ...m, count } : m)));
  }

  protected removePicked(key: string): void {
    this.picked.update((list) => list.filter((m) => m.key !== key));
  }

  protected chooseMode(mode: EncounterMode): void {
    this.modeTouched = true;
    this.playMode.set(mode);
    this.error.set('');
  }

  private async load(): Promise<void> {
    try {
      const [entries, members, campaign] = await Promise.all([
        this.roster.list(this.data.campaignId),
        this.campaigns.listMembers(this.data.campaignId),
        this.campaigns.getCampaign(this.data.campaignId),
        this.readRule(),
      ]);
      this.dice.set(tableDice(campaign.campaign?.diceMode, members.members));
      this.entries.set(entries);
      // Adding a goblin must not bring a character along: nobody is checked.
      if (!this.adding) {
        this.included.set(new Set(this.fighters().map((e) => e.id)));
      }
      this.state.set('ready');
    } catch {
      this.state.set('error');
    }
  }

  protected roll(entry: RosterEntry): string {
    return rollText(this.dice(), entry.playerUserId);
  }

  protected rollsInApp(entry: RosterEntry): boolean {
    return this.roll(entry) === 'No app';
  }

  protected readonly playerSub = playerSub;

  protected npcSub(n: RosterEntry): string {
    return npcRowSub(npcKindLabel(n.kind), n.name, this.counts().get(n.id) ?? 0);
  }

  protected initial(label: string): string {
    return combatantInitial(label);
  }

  protected toggle(id: string): void {
    this.included.update((set) => {
      const next = new Set(set);
      if (!next.delete(id)) {
        next.add(id);
      }
      return next;
    });
  }

  protected setCount(id: string, count: number): void {
    this.counts.update((m) => new Map(m).set(id, count));
  }

  protected setHidden(id: string, hidden: boolean): void {
    this.hiddenAt.update((m) => new Map(m).set(id, hidden));
  }

  protected close(): void {
    this.ref.close();
  }

  private start(specs: readonly JoinSpec[]): Promise<Encounter> {
    const monsters = startMonsters(this.saved?.groups ?? [], this.picked());
    const extras = {
      mode: this.playMode(),
      ...(monsters.length > 0
        ? { monsters, monsterHp: this.monsterHp(), monstersHidden: this.monstersHidden() }
        : {}),
      ...(this.saved ? { mapPointId: this.saved.pointId } : {}),
    };
    return this.combat.turn.start(
      this.data.campaignId,
      this.name().trim(),
      specs,
      this.startKey.keyFor([this.name().trim(), specs, extras]),
      extras,
    );
  }

  /** First the call whose answer was lost, if any; only then the choice. What enters leaves it, so nothing is sent twice. */
  private async addToCombat(): Promise<Encounter | undefined> {
    const on: Entrances = {
      entered: (specs, encounter) => {
        this.fightIs(encounter);
        this.included.update((set) => withoutEntered(set, specs));
        this.counts.update((counts) => countsLeft(counts, specs));
      },
      monsterEntered: (key, count, encounter) => {
        this.fightIs(encounter);
        this.picked.update((list) => pickedLeft(list, key, count));
      },
    };
    const replayed = await this.adder.replay(on);
    const sent = await this.adder.send(
      {
        specs: this.specs(),
        monsters: this.picked(),
        hp: this.monsterHp(),
        hidden: this.monstersHidden(),
      },
      on,
    );
    return sent ?? replayed;
  }

  private specs(): JoinSpec[] {
    return joinSpecs({
      players: this.players(),
      included: this.included(),
      npcs: this.npcs(),
      counts: this.counts(),
      hiddenAt: this.hiddenAt(),
    });
  }

  private fightIs(encounter: Encounter): void {
    this.inFight.set(new Set(encounter.combatants.map((c) => c.characterId).filter(Boolean)));
    this.existing.set(encounter.combatants.length);
  }

  /** After a refusal: the group and the fight as they are now. Who left the list is no longer checked. Answers with the names of the
   * checked characters found in the fight, and whether the fight was found. */
  private async readAgain(): Promise<{ names: string[]; found: boolean }> {
    let found = false;
    const chosen = this.players().filter((p) => this.included().has(p.id));
    try {
      const [entries, encounter] = await Promise.all([
        this.roster.list(this.data.campaignId),
        this.combat.turn.get(this.data.campaignId),
      ]);
      this.entries.set(entries);
      if (encounter && encounter.id === this.data.encounterId) {
        found = true;
        this.fightIs(encounter);
      }
      const listed = new Set(this.fighters().map((p) => p.id));
      this.included.update((set) => new Set([...set].filter((id) => listed.has(id))));
    } catch {
      // The refusal is what matters: without a new read the dialog keeps what it had.
    }
    return { names: chosen.filter((p) => this.inFight().has(p.id)).map((p) => p.name), found };
  }

  private async failed(err: unknown): Promise<void> {
    const blocked = encounterBlocked(err);
    if (blocked?.reason === EncounterBlockedReason.MAP_HAS_NO_GRID) {
      this.noGridMap.set(blocked.mapId || this.data.map?.id || null);
    }
    let message = combatErrorMessage(
      err,
      this.adding ? 'adicionar os combatentes' : 'iniciar o combate',
    );
    if (this.adding && wasRefused(err)) {
      message = refusalText(err, await this.readAgain(), message);
    }
    this.error.set(message);
    this.busy.set(false);
  }

  protected async submit(): Promise<void> {
    if (this.blocked() || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    try {
      const encounter = this.adding ? await this.addToCombat() : await this.start(this.specs());
      this.ref.close(encounter);
    } catch (err) {
      await this.failed(err);
    }
  }
}
