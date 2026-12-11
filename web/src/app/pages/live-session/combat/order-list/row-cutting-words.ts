import { inject, signal } from '@angular/core';

import { CuttingWordsAsk } from '../../../../../gen/meurpg/characters/v1/characters_pb';
import {
  type Combatant,
  CombatantState,
  type Encounter,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  CUTTING_WORDS_ASKS,
  CUTTING_WORDS_NAME,
  type CuttingWordsChange,
  CuttingWordsClient,
  cuttingWordsSentence,
  effectiveAsk,
} from '../../../../core/characters/cutting-words';
import { cuttingWordsWindowOpen } from '../../../../core/combat/reactions';

/** One item of the menu group. */
export interface MenuItem {
  readonly role: 'menuitemradio' | 'menuitemcheckbox';
  readonly label: string;
  readonly icon: string;
  readonly checked: boolean;
  readonly disabled: boolean;
  readonly run: () => void;
}

/**
 * The master's view of a bard's Cutting Words on the order list (#1524): the line of the opened row, the items of the "Mais"
 * menu, the call through `SetCuttingWords` (only what changed) and the refusal, said in the row of the bard.
 */
export class RowCuttingWords {
  readonly asks = CUTTING_WORDS_ASKS;
  readonly name = CUTTING_WORDS_NAME;
  /** The combatants whose last change was refused. */
  readonly refused = signal<ReadonlySet<string>>(new Set());

  constructor(
    private readonly client: CuttingWordsClient,
    private readonly campaignId: () => string,
    private readonly encounter: () => Encounter,
  ) {}

  /** Only a character that has the feature carries the settings (the server sends them to its owner and to the master). */
  has(c: Combatant): boolean {
    return c.cuttingWords !== undefined && !!c.characterId;
  }

  dead(c: Combatant): boolean {
    return c.state === CombatantState.DEAD;
  }

  ask(c: Combatant): CuttingWordsAsk {
    return effectiveAsk(c.cuttingWords?.ask ?? CuttingWordsAsk.UNSPECIFIED);
  }

  allies(c: Combatant): boolean {
    return c.cuttingWords?.allies ?? false;
  }

  /** "Palavras de Interrupção: pergunta só em ataques · aliados também", with " · vale na próxima jogada" while a window is open. */
  line(c: Combatant): string {
    const s = cuttingWordsSentence(this.ask(c), this.allies(c));
    const text = `${CUTTING_WORDS_NAME}: ${s.charAt(0).toLowerCase()}${s.slice(1)}`;
    return cuttingWordsWindowOpen(this.encounter(), c.id)
      ? `${text} · vale na próxima jogada`
      : text;
  }

  /** Why the items do not change; empty while the bard lives. */
  deadNote(c: Combatant): string {
    return this.dead(c) ? `${c.label} morreu: os ajustes não mudam.` : '';
  }

  /** The four items of the menu group: the three of "Perguntar" and the allies switch. */
  items(c: Combatant): readonly MenuItem[] {
    const off = this.dead(c);
    const asks = this.asks.map((o): MenuItem => {
      const on = this.ask(c) === o.value;
      return {
        role: 'menuitemradio',
        label: o.label,
        icon: on ? 'radio_button_checked' : 'radio_button_unchecked',
        checked: on,
        disabled: off,
        run: () => void this.change(c, { ask: o.value }),
      };
    });
    const allies = this.allies(c);
    const toggle: MenuItem = {
      role: 'menuitemcheckbox',
      label: 'Também nas jogadas de aliados',
      icon: allies ? 'check_box' : 'check_box_outline_blank',
      checked: allies,
      disabled: off,
      run: () => void this.change(c, { allies: !allies }),
    };
    return [...asks, toggle];
  }

  /** The tap: only what differs from the combatant's value is sent; a refusal shows in the row. */
  async change(c: Combatant, change: CuttingWordsChange): Promise<void> {
    const asked: CuttingWordsChange = {
      ...(change.ask !== undefined && change.ask !== this.ask(c) ? { ask: change.ask } : {}),
      ...(change.allies !== undefined && change.allies !== this.allies(c)
        ? { allies: change.allies }
        : {}),
    };
    if (this.dead(c) || Object.keys(asked).length === 0) {
      return;
    }
    this.mark(c.id, false);
    try {
      await this.client.set(this.campaignId(), c.characterId, asked);
    } catch {
      this.mark(c.id, true);
    }
  }

  private mark(id: string, refused: boolean): void {
    this.refused.update((s) => {
      const next = new Set(s);
      if (refused) {
        next.add(id);
      } else {
        next.delete(id);
      }
      return next;
    });
  }
}

/** The master's settings of the order list, on the calls of the injection context it is made in. */
export function rowCuttingWords(
  campaignId: () => string,
  encounter: () => Encounter,
): RowCuttingWords {
  return new RowCuttingWords(inject(CuttingWordsClient), campaignId, encounter);
}
