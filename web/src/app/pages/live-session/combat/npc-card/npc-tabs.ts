import { type Signal, computed } from '@angular/core';

import type {
  Combatant,
  GetTurnOptionsResponse,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { article } from '../../../../core/format/article';
import { type TabItem, tabId, tabPanelId } from '../../../../shared/tab-list/tab-list';
import type { NpcCardMemory } from './npc-card-memory';
import { hasSpells, npcSpellView } from './npc-spells-view';

let nextCard = 0;

/** The card's two tabs, "Ataques e ações" and "Magias": whether they show, which is open and what they say. */
export class NpcTabs {
  readonly prefix = `npc-card-${nextCard++}`;
  /** An NPC whose options hold a spell. */
  readonly on: Signal<boolean>;
  /** What the card remembers for this combatant in this combat. */
  readonly key: Signal<string>;
  readonly current: Signal<string>;
  readonly items: Signal<TabItem[]>;
  readonly label: Signal<string>;

  constructor(
    private readonly memory: NpcCardMemory,
    read: {
      readonly encounterId: () => string;
      readonly subject: () => Combatant;
      readonly npc: () => boolean;
      readonly options: () => GetTurnOptionsResponse | null;
    },
  ) {
    this.on = computed(() => read.npc() && hasSpells(read.options()));
    this.key = computed(() => `${read.encounterId()}/${read.subject().id}`);
    this.current = computed(() => memory.read(this.key()).tab);
    this.items = computed(() => itemsOf(npcSpellView(read.options()).count));
    this.label = computed(() => {
      const name = read.subject().label;
      return `O que ${article(name)} ${name} faz`;
    });
  }

  pick(tab: string): void {
    this.memory.write(this.key(), { tab });
  }

  panelId(id: string): string {
    return tabPanelId(this.prefix, id);
  }

  buttonId(id: string): string {
    return tabId(this.prefix, id);
  }
}

function itemsOf(count: number): TabItem[] {
  return [
    { id: 'actions', label: 'Ataques e ações', icon: 'swords' },
    {
      id: 'spells',
      label: 'Magias',
      icon: 'auto_fix_high',
      badge: String(count),
      words: count === 1 ? '1 magia' : `${count} magias`,
    },
  ];
}
