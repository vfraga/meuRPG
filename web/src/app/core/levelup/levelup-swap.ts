import { computed, signal } from '@angular/core';
import { create } from '@bufbuild/protobuf';

import {
  LevelUpNamedKeySchema,
  type LevelUpNamedKey,
  type LevelUpOptions,
  type LevelUpSwapGroup,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import type { Spell } from '../../../gen/meurpg/rules/v1/rules_pb';
import { isTableKey } from '../content/catalog';
import type { LevelUpChoicesInit } from './levelup-client';
import { type PickItem, isPatronSpell, spellSub } from './levelup-flow';
import type { ChangeRow } from './levelup-summary-rows';

/** One swap of one group: the pick to give up and the pick to take (either may still be empty). */
interface Selection {
  readonly from: string;
  readonly to: string;
}

/** A swap whole enough to send: the group, the pick given up and the pick taken. */
export interface WholeSwap {
  readonly group: string;
  readonly fromKey: string;
  readonly toKey: string;
}

const COLLATOR = new Intl.Collator('pt-BR');

/** What the class's own swaps are read against: the draft's picks and the sheet. */
export interface SwapContext {
  /** The subclass picked at this level, whose expanded spells join the spell swap's pool. */
  readonly subclassKey: () => string;
  /** The level's new spells, which the spell swap cannot take again. */
  readonly newSpells: () => ReadonlySet<string>;
  /** The options picked for the level's features: an invocation among them cannot come in by the swap too. */
  readonly newOptions: () => ReadonlySet<string>;
  /** The spells the sheet knows. */
  readonly knownSpells: readonly string[];
}

const NO_CONTEXT: SwapContext = {
  subclassKey: () => '',
  newSpells: () => new Set<string>(),
  newOptions: () => new Set<string>(),
  knownSpells: [],
};

/**
 * Whether a group is one of a table feature (`TableFeature.swap_levels`, sent in `swap_feature_options`) and not one
 * of the table rule's groups (`swap_pick`). The server names a feature group by the feature's key, and every feature
 * key starts with `feature:`; the rule's groups are fixed words (`cantrip`, `fighting_style`, `metamagic`,
 * `invocation`, `pact_boon`) that never do.
 */
export function isFeatureGroup(group: string): boolean {
  return group.startsWith('feature:');
}

/**
 * "Trocar uma escolha" of a level-up: one earlier pick of a group given up for another of the same pool.
 *
 * The groups come from the server and are of three kinds: the table rule "Trocar uma escolha no aumento de atributo"
 * (MR-025), which lets the level swap one pick in only one of its groups; the table features that allow a swap at
 * the level (`swap_levels`); and the class's own swaps, of one Eldritch Invocation (`invocation_swap`) and of one known
 * spell (`known_spell_swap`). Each feature and class group lets one pick of its own group be swapped. So the draft holds
 * one selection per group; the rule's groups share one swap (starting a second one drops the first), the others are
 * independent. The swap is optional and each one is sent only once whole.
 */
export class LevelUpSwap {
  /** The group open in the panel ('' for "Não trocar"). */
  readonly groupKey = signal('');
  private readonly selections = signal<Readonly<Record<string, Selection>>>({});

  readonly groups: () => readonly LevelUpSwapGroup[];
  readonly group = computed(() => this.groups().find((g) => g.group === this.groupKey()) ?? null);
  /** The open group's picks are spells: its rows have the level line, the "?" and a search. */
  readonly spellGroup = computed(() => this.group()?.picks[0]?.key.startsWith('spell:') ?? false);

  /** "Abrir mão de" of the open group: a pick already given up in another group is off, with why. */
  readonly fromItems = computed<PickItem[]>(() => {
    const g = this.group();
    if (!g) {
      return [];
    }
    return this.ordered(g.picks).map((p) => {
      const item = this.item(g, p);
      return this.givenUpElsewhere(p.key)
        ? { ...item, disabled: 'já sai em outro conjunto' }
        : item;
    });
  });

  /** "Pegar no lugar" of the open group: what can be taken, then the blocked options with the server's reason. */
  readonly toItems = computed<PickItem[]>(() => {
    const g = this.group();
    if (!g) {
      return [];
    }
    const twice = this.pickedNew(g.group);
    return [
      ...this.ordered(g.pool).map((p) => {
        const item = this.item(g, p);
        return twice?.keys.has(p.key) ? { ...item, disabled: twice.why } : item;
      }),
      ...g.blocked.flatMap((b) =>
        b.option ? [{ ...this.item(g, b.option), disabled: b.reasonPt }] : [],
      ),
    ];
  });

  /** Opens the "?" of a spell; the session says how. */
  describe: (key: string, name: string) => void = () => undefined;

  /** The pick to give up of the open group. */
  readonly fromKey = computed(() => this.selections()[this.groupKey()]?.from ?? '');
  /** The pick to take of the open group. */
  readonly toKey = computed(() => this.selections()[this.groupKey()]?.to ?? '');

  /** Every group whose swap is whole, in the order the server lists the groups. */
  private readonly whole = computed<WholeSwap[]>(() => {
    const out: WholeSwap[] = [];
    for (const g of this.groups()) {
      const s = this.selections()[g.group];
      if (s && g.picks.some((p) => p.key === s.from) && g.pool.some((p) => p.key === s.to)) {
        out.push({ group: g.group, fromKey: s.from, toKey: s.to });
      }
    }
    return out;
  });

  /** The swap of the table rule's groups to send (`swap_pick`), or `undefined` while it is not whole. */
  readonly pick = computed<LevelUpChoicesInit['swapPick']>(() =>
    this.whole().find((w) => !this.standsAlone(w.group)),
  );

  /** The swaps of the table features' groups to send (`swap_feature_options`), one per group. */
  readonly featurePicks = computed<NonNullable<LevelUpChoicesInit['swapFeatureOptions']>>(() =>
    this.whole().filter((w) => isFeatureGroup(w.group)),
  );

  /** Every whole swap, in the fields of the request's source. */
  readonly request = computed(() => ({
    swapPick: this.pick(),
    swapFeatureOptions: this.featurePicks(),
    swapInvocation: this.whole().find((w) => w.group === this.invocationGroupKey),
    swapSpell: this.whole().find((w) => w.group === this.spellGroupKey),
  }));

  /** The spell and the invocation the class's swaps take: the level's new picks cannot take them too. */
  readonly taken = computed<ReadonlySet<string>>(
    () =>
      new Set(
        [this.spellGroupKey, this.invocationGroupKey]
          .map((group) => this.selections()[group]?.to ?? '')
          .filter((key) => key !== ''),
      ),
  );

  /** One row for each whole swap, for the lists "O que muda até aqui" and the summary: the group, the pick given up → the pick taken. */
  readonly rows = computed<ChangeRow[]>(() =>
    this.whole().flatMap((w) => {
      const g = this.groups().find((x) => x.group === w.group);
      return g
        ? [
            {
              key: `swap:${w.group}`,
              label: g.namePt,
              before: nameIn(g.picks, w.fromKey, g.namePt),
              after: nameIn(g.pool, w.toKey, g.namePt),
              sub: '',
            },
          ]
        : [];
    }),
  );

  /** The line of the open group's swap, or '' while it is not whole. */
  readonly summary = computed(() => {
    const g = this.group();
    const w = this.whole().find((x) => x.group === g?.group);
    return g && w
      ? `Trocar ${nameIn(g.picks, w.fromKey, g.namePt)} por ${nameIn(g.pool, w.toKey, g.namePt)}`
      : '';
  });

  /** The groups with a part of a swap chosen and not the rest: a missing choice of the step, until it is whole or cleared. */
  readonly halfGroups = computed<LevelUpSwapGroup[]>(() =>
    this.groups().filter((g) => this.selections()[g.group] !== undefined && !this.isWhole(g.group)),
  );

  /** Whether the swap of this group is whole (the panel marks the group). */
  isWhole(group: string): boolean {
    return this.whole().some((w) => w.group === group);
  }

  /** The pick is already given up in another group: the same pick cannot leave twice. */
  givenUpElsewhere(key: string): boolean {
    const open = this.groupKey();
    return Object.entries(this.selections()).some(([g, s]) => g !== open && s.from === key);
  }

  /** Some part of a swap was chosen: leaving the level then asks first. */
  readonly started = computed(
    () => this.groupKey() !== '' || Object.keys(this.selections()).length > 0,
  );

  private readonly spells: ReadonlyMap<string, Spell>;
  private readonly patron: () => ReadonlySet<string>;
  private readonly listClassKey: string;
  private readonly invocationGroupKey: string;
  private readonly spellGroupKey: string;

  constructor(
    options: LevelUpOptions,
    spells: readonly Spell[] = [],
    private readonly context: SwapContext = NO_CONTEXT,
  ) {
    this.spells = new Map(spells.map((s) => [s.key, s]));
    this.invocationGroupKey = options.invocationSwap?.group ?? '';
    this.spellGroupKey = options.knownSpellSwap?.group ?? '';
    this.listClassKey = options.spellListClassKey;
    const expanded = computed(() => {
      const sub = options.subclasses.find((s) => s.key === context.subclassKey());
      return sub?.expandedSpellKeys ?? [];
    });
    this.patron = computed(() => new Set([...options.expandedSpellKeys, ...expanded()]));
    this.groups = computed(() => [
      ...options.swapGroups,
      ...(options.invocationSwap ? [options.invocationSwap] : []),
      ...(options.knownSpellSwap ? [this.withSpells(options.knownSpellSwap, expanded())] : []),
    ]);
  }

  /** The spell swap with the picked subclass's expanded spells in its pool, without the ones the sheet knows: the server's
   * pool does not count a subclass picked at this level. */
  private withSpells(g: LevelUpSwapGroup, keys: readonly string[]): LevelUpSwapGroup {
    const there = new Set([
      ...g.pool.map((p) => p.key),
      ...g.picks.map((p) => p.key),
      ...this.context.knownSpells,
    ]);
    const more = keys.flatMap((key) => {
      const spell = this.spells.get(key);
      return spell && !there.has(key)
        ? [create(LevelUpNamedKeySchema, { key, namePt: spell.namePt })]
        : [];
    });
    return more.length > 0 ? { ...g, pool: [...g.pool, ...more] } : g;
  }

  /** The level's new picks a class group's swap cannot take again, and why. */
  private pickedNew(group: string): { keys: ReadonlySet<string>; why: string } | null {
    if (group === this.spellGroupKey) {
      return { keys: this.context.newSpells(), why: 'Já escolhida como magia nova' };
    }
    return group === this.invocationGroupKey
      ? { keys: this.context.newOptions(), why: 'Já escolhida como invocação nova' }
      : null;
  }

  /** A group whose swap does not take the place of another's: a table feature's or the class's own. */
  private standsAlone(group: string): boolean {
    return (
      isFeatureGroup(group) || group === this.invocationGroupKey || group === this.spellGroupKey
    );
  }

  /** Drops a pick to take that the pool no longer offers (the subclass changed): nothing stale is sent. */
  prune(): void {
    const next: Record<string, Selection> = {};
    for (const [group, s] of Object.entries(this.selections())) {
      const pool = this.groups().find((g) => g.group === group)?.pool ?? [];
      const to = pool.some((p) => p.key === s.to) ? s.to : '';
      if (s.from !== '' || to !== '') {
        next[group] = { from: s.from, to };
      }
    }
    this.selections.set(next);
  }

  /** Spells go by level and then by name; the other options keep the server's order. */
  private ordered(list: readonly LevelUpNamedKey[]): readonly LevelUpNamedKey[] {
    const level = (p: LevelUpNamedKey) => this.spells.get(p.key)?.level ?? 0;
    return this.spellGroup()
      ? [...list].sort((a, b) => level(a) - level(b) || COLLATOR.compare(a.namePt, b.namePt))
      : list;
  }

  private item(g: LevelUpSwapGroup, p: LevelUpNamedKey): PickItem {
    const spell = this.spells.get(p.key);
    return {
      key: p.key,
      name: plainName(g.namePt, p.namePt),
      sub: spell ? spellSub(spell) : '',
      ...(spell && isTableKey(p.key) ? { table: true } : {}),
      ...(spell && isPatronSpell(spell, this.listClassKey, this.patron()) ? { patron: true } : {}),
    };
  }

  /** Opens a group in the panel; what was chosen in the other groups stays. */
  setGroup(key: string): void {
    this.groupKey.set(this.groups().some((g) => g.group === key) ? key : '');
  }

  setFrom(key: string): void {
    if (this.givenUpElsewhere(key)) {
      return;
    }
    this.choose('from', this.group()?.picks.some((p) => p.key === key) ? key : '');
  }

  setTo(key: string): void {
    this.choose('to', this.toItems().some((i) => i.key === key && !i.disabled) ? key : '');
  }

  /** "Não trocar": nothing is swapped in any group. */
  clear(): void {
    this.groupKey.set('');
    this.selections.set({});
  }

  /** Takes over what `other` had chosen, if these options still offer it. */
  adopt(other: LevelUpSwap): void {
    this.clear();
    for (const [group, s] of Object.entries(other.selections())) {
      this.setGroup(group);
      if (this.groupKey() === group) {
        this.setFrom(s.from);
        this.setTo(s.to);
      }
    }
    this.setGroup(other.groupKey());
  }

  private choose(side: 'from' | 'to', key: string): void {
    const group = this.groupKey();
    if (group === '') {
      return;
    }
    const next: Record<string, Selection> = {};
    for (const [g, s] of Object.entries(this.selections())) {
      // The table rule lets one swap be made among its groups: a new one in another of them replaces it.
      if (g === group || this.standsAlone(g) || this.standsAlone(group)) {
        next[g] = s;
      }
    }
    const was = next[group] ?? { from: '', to: '' };
    const now = { ...was, [side]: key };
    if (now.from === '' && now.to === '') {
      delete next[group];
    } else {
      next[group] = now;
    }
    this.selections.set(next);
  }
}

/** A pick's name without its group's name ("Estilo de Luta: Defesa" is "Defesa" under "Estilo de luta"; the case of the lead is not compared). */
export function plainName(groupName: string, name: string): string {
  const lead = `${groupName}: `;
  const same = name.toLocaleLowerCase('pt-BR').startsWith(lead.toLocaleLowerCase('pt-BR'));
  return same && name.length > lead.length ? name.slice(lead.length) : name;
}

function nameIn(list: readonly LevelUpNamedKey[], key: string, groupName = ''): string {
  return plainName(groupName, list.find((p) => p.key === key)?.namePt ?? key);
}
