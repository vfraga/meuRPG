import { Component, computed, effect, input, output, signal, untracked } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant, Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { commandedLine } from '../../../../core/combat/commanded';
import {
  combatantInitial,
  initiativeFormulaParts,
  isPlayer,
  moveInGroup,
  pendingFormula,
  rollsInitiative,
  tieGroups,
  tieSentence,
} from '../../../../core/combat/combat-view';
import { initiativeMark } from '../../../../core/combat/natural-mark';
import { isCreature } from '../../../../core/combat/creature-names';
import type { HeldQuestions } from '../../../../core/held-rolls/held-questions';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import { HeldQuestion } from '../../held-questions/held-question';
import { InitiativeButtons } from '../initiative-by-master/initiative-buttons';
import { InitiativeFace } from '../initiative-by-master/initiative-face';
import type { CombatantInfo } from '../combat-info';
import { combatantArmorClass } from '../../../../core/combat/combat-effects';

/** A row of the list: a combatant, or the sentence over a tie group. */
type Item =
  | { readonly kind: 'tie'; readonly text: string }
  | {
      readonly kind: 'row';
      readonly c: Combatant;
      /** Its place in the order; `null` for one that rolls no initiative. */
      readonly place: number | null;
      readonly tie: string[] | null;
    };

/**
 * The master's initiative list (E6-04): every combatant with the formula of
 * its roll, in the order the combat will play. A tie that is not ordered yet
 * is one yellow group with arrows that move a combatant inside it only
 * (`SetInitiativeOrder`); a missing roll says who it waits for, and the
 * master may type it for the player ("Digitar pelo jogador"); "Editar" types
 * a new face for anyone else. Typing a face is the one inline edit: a field
 * inside the formula, `1d20 ( 7 ) + 2 = 9`, which updates as the number does.
 */
@Component({
  selector: 'app-initiative-setup',
  imports: [
    CombatantToken,
    HeldQuestion,
    InitiativeButtons,
    InitiativeFace,
    MatButtonModule,
    MatIconModule,
  ],
  templateUrl: './initiative-setup.html',
  styleUrl: './initiative-setup.scss',
})
export class InitiativeSetup {
  readonly encounter = input.required<Encounter>();
  readonly info = input<ReadonlyMap<string, CombatantInfo>>(new Map());
  readonly busy = input(false);
  /** The master's questions about the d20 a player's roll waits on (Lucky's 1, a Bardic Inspiration die). */
  readonly heldQuestions = input<HeldQuestions | null>(null);
  /** The master may type the face of a real die (the campaign did not force the app dice). */
  readonly heldCanType = input(true);

  /** The master typed a d20 face for a combatant. */
  readonly submit = output<{ id: string; face: number }>();
  /** The master may roll in the app for a player who has not rolled (the campaign did not force physical dice). */
  readonly canRoll = input(false);
  /** "Rolar por Brisa" (C8-05): the app rolls the initiative of a player who has not. */
  readonly rollFor = output<string>();
  /** The new order of a tie group. */
  readonly order = output<string[]>();

  protected readonly editing = signal<string | null>(null);
  /** The face the combatant had when the field opened. */
  private readonly editedFace = signal<number | undefined>(undefined);

  protected readonly groups = computed(() => tieGroups(this.encounter().combatants));
  protected readonly items = computed<Item[]>(() => {
    const groups = this.groups();
    const list = this.encounter().combatants;
    const items: Item[] = [];
    let place = 0;
    list.forEach((c) => {
      const group = groups.find((g) => g.includes(c.id)) ?? null;
      if (group && group[0] === c.id) {
        const labels = group.map((id) => list.find((x) => x.id === id)?.label ?? '');
        items.push({ kind: 'tie', text: tieSentence(labels, c.initiative) });
      }
      items.push({ kind: 'row', c, place: this.rolls(c) ? ++place : null, tie: group });
    });
    return items;
  });
  constructor() {
    // The roll the field was opened over changed (the player rolled meanwhile):
    // the field closes and the roll that stands is what the list shows.
    effect(() => {
      const combatants = this.encounter().combatants;
      const id = untracked(this.editing);
      if (id === null) {
        return;
      }
      const c = combatants.find((x) => x.id === id);
      if (!c || c.initiativeFace !== untracked(this.editedFace)) {
        this.editing.set(null);
      }
    });
  }

  protected initial(c: Combatant): string {
    return combatantInitial(c.label);
  }

  protected npc(c: Combatant): boolean {
    return !isPlayer(c) && !isCreature(c);
  }

  protected creature(c: Combatant): boolean {
    return isCreature(c);
  }

  /** Its row says who it is and asks nothing when the combatant rolls no initiative. */
  protected rolls(c: Combatant): boolean {
    return rollsInitiative(c);
  }

  /** "Age com a ação bônus de Nádia", for the row that asks nothing. */
  protected whose(c: Combatant): string {
    return commandedLine(this.encounter(), c, true);
  }

  /** A roll is still to come from this row. */
  protected waits(c: Combatant): boolean {
    return rollsInitiative(c) && c.initiative === undefined;
  }

  protected formula(c: Combatant): string {
    return initiativeFormulaParts(c)?.line ?? pendingFormula(c);
  }

  /** "d20: 3 → 12 (Pé de Vento)" under the total, when a table minimum raised the d20: the feature's name never pushes the total out of the row. */
  protected raisedNote(c: Combatant): string | null {
    return initiativeFormulaParts(c)?.note ?? null;
  }

  /** "20 natural" / "1 natural" beside the formula: information only, initiative has no automatic result. */
  protected mark(c: Combatant): string {
    return initiativeMark(c);
  }

  protected sub(c: Combatant): string {
    const info = this.info().get(c.characterId);
    if (!isPlayer(c)) {
      const parts = [info?.kindLabel ?? 'NPC'];
      // The master reads each monster's armor class and hit points before the first turn, as the order does.
      const ac = combatantArmorClass(c);
      if (ac !== undefined) {
        parts.push(`CA ${ac}`);
      }
      if (c.hitPointsMax !== undefined) {
        parts.push(`PV ${c.hitPointsCurrent ?? c.hitPointsMax} de ${c.hitPointsMax}`);
      }
      if (c.hidden) {
        parts.push('escondido');
      }
      parts.push('o app rolou');
      return parts.join(' · ');
    }
    return [info?.classSummary, info?.playerName ? `de ${info.playerName}` : null]
      .filter(Boolean)
      .join(' · ');
  }

  protected waitingFor(c: Combatant): string {
    return this.info().get(c.characterId)?.playerName ?? c.label;
  }

  protected edit(c: Combatant): void {
    this.editedFace.set(c.initiativeFace);
    this.editing.set(c.id);
  }

  protected save(c: Combatant, face: number): void {
    this.editing.set(null);
    this.submit.emit({ id: c.id, face });
  }

  protected canUp(group: string[], c: Combatant): boolean {
    return group.indexOf(c.id) > 0;
  }

  protected canDown(group: string[], c: Combatant): boolean {
    return group.indexOf(c.id) < group.length - 1;
  }

  protected move(group: string[], c: Combatant, direction: -1 | 1): void {
    const next = moveInGroup(group, c.id, direction);
    if (next.join() !== group.join()) {
      this.order.emit(next);
    }
  }
}
