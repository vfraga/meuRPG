import { Injectable, inject } from '@angular/core';
import { Code, ConnectError, createClient } from '@connectrpc/connect';

import {
  CharacterBlockedReason,
  CharacterBlockedSchema,
  CharacterService,
  type FullSheet,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import { CombatService, EncounterStatus } from '../../../gen/meurpg/play/v1/combat_pb';
import {
  type Content,
  ContentService,
  type Spell,
  type Spellcasting,
  type SubclassSpellcasting,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import { OutsideCastStatus } from '../../../gen/meurpg/play/v1/casting_pb';
import { CastingClient } from '../casting/casting-client';
import { type PreparableRule, preparableSpells } from '../levelup/levelup-flow';
import { isRateLimited } from '../connect/connect-errors';
import { CONNECT_TRANSPORT } from '../connect/transport';
import { spellDetailsFromGen } from '../../shared/spell-details/spell-details-map';
import type { SpellDetailsVm } from '../../shared/spell-details/spell-details.types';
import { describeCharacterError } from './character-errors';

/** One spell of level 1 or more, as the sheet "Preparar magias" offers it. */
export interface PreparedOptionVm {
  readonly key: string;
  readonly namePt: string;
  readonly level: number;
  readonly schoolPt: string;
  readonly concentration: boolean;
}

export interface AlwaysPreparedVm extends PreparedOptionVm {
  /** The subclass that always prepares it ("Círculo da Terra"), in the content's words. */
  readonly sourcePt: string;
}

/** What the sheet "Preparar magias" reads of the character. */
export interface PreparedSheetVm {
  readonly characterName: string;
  /** `Character.can_edit`: who may edit the sheet changes the list there too, at any time. */
  readonly canEdit: boolean;
  /** "Druida 5 / Mago 2", the names from the content. */
  readonly classLine: string;
  readonly revision: number;
  /** The most spells the classes prepare, together. */
  readonly limit: number;
  /** `DerivedSheet.prepared_spells_counted`. */
  readonly counted: number;
  /** `FullSheet.prepared_spell_keys`, in order. */
  readonly stored: readonly string[];
  /** The spells that can be marked, by level and name; the always-prepared ones are apart. */
  readonly options: readonly PreparedOptionVm[];
  readonly always: readonly AlwaysPreparedVm[];
  /** How many spells the spellbook has when every class that prepares keeps one; `null` otherwise. */
  readonly book: number | null;
}

export type PreparedRefusalKind = 'stale' | 'used' | 'other';

export interface PreparedRefusal {
  readonly kind: PreparedRefusalKind;
  readonly text: string;
}

/** The most rows `ListSpells` gives at once. */
const LIST_PAGE = 400;

const STALE =
  'A ficha mudou enquanto você escolhia. Nada foi salvo: confira a lista e salve de novo.';
const USED = 'Você já trocou as magias depois deste descanso longo. Nada foi salvo.';

/** The answer to a save did not come: the list may or may not be stored. */
const LOST = 'A resposta não chegou. Toque em “Salvar magias” para conferir.';
const UNKNOWN = 'Não deu para saber se a lista foi salva. Toque em “Salvar magias” para conferir.';
const HALF = 'A lista que você salvou antes foi guardada; a mudança de agora, não.';

export const PREPARED_LOST: PreparedRefusal = { kind: 'other', text: LOST };
export const PREPARED_UNKNOWN: PreparedRefusal = { kind: 'other', text: UNKNOWN };

/** The codes of a failure that says nothing of what the server did, unless it carries the server's reason. */
const NO_ANSWER: ReadonlySet<Code> = new Set([
  Code.Unavailable,
  Code.DeadlineExceeded,
  Code.Unknown,
  Code.Internal,
  Code.Canceled,
]);

/** A save turned away for speed is an answer: nothing was stored. */
export function unansweredSave(err: unknown): boolean {
  const e = ConnectError.from(err, Code.Unavailable);
  return (
    NO_ANSWER.has(e.code) && !isRateLimited(e) && e.findDetails(CharacterBlockedSchema).length === 0
  );
}

/**
 * What the sheet read again says of the lists sent with no answer: `'saved'` when the stored one is the one sent now, a
 * refusal when it is an earlier one, `null` when it is none of them. Compared as sets, the always-prepared spells aside.
 */
export function lostListVerdict(
  now: PreparedSheetVm,
  before: PreparedSheetVm,
  sent: readonly string[],
  unanswered: readonly (readonly string[])[],
): PreparedRefusal | 'saved' | null {
  const locked = new Set([...before.always, ...now.always].map((a) => a.key));
  const list = (keys: readonly string[]) =>
    [...new Set(keys.filter((k) => !locked.has(k)))].sort().join(' ');
  const stored = list(now.stored);
  if (!unanswered.some((keys) => list(keys) === stored)) {
    return null;
  }
  return stored === list(sent) ? 'saved' : { kind: 'stale', text: HALF };
}

/** What a refused `SetPreparedSpells` says; the sheet stays open with its marks. */
export function preparedRefusal(
  err: unknown,
  nameOf?: (key: string) => string | undefined,
): PreparedRefusal {
  const e = ConnectError.from(err, Code.Unavailable);
  if (e.code === Code.Aborted) {
    return { kind: 'stale', text: STALE };
  }
  if (
    e.code === Code.FailedPrecondition &&
    e
      .findDetails(CharacterBlockedSchema)
      .some((d) => d.reason === CharacterBlockedReason.PREPARE_NEEDS_LONG_REST)
  ) {
    return { kind: 'used', text: USED };
  }
  return { kind: 'other', text: describeCharacterError(e, nameOf) };
}

/** What one class that prepares can prepare from: `third` is its subclass's casting, when it casts on its own. */
function preparableRuleOf(
  c: Spellcasting,
  third: SubclassSpellcasting | undefined,
  content: Content,
  level: number,
): PreparableRule {
  const casting = third ?? content.classes.find((cl) => cl.key === c.classKey)?.spellcasting;
  return {
    listClassKey: casting?.listClassKey || c.classKey,
    maxSpellLevel: casting?.maxSpellLevelByLevel[level - 1] ?? 0,
    fromBook: c.spellbook,
  };
}

const byLevelAndName = (a: PreparedOptionVm, b: PreparedOptionVm) =>
  a.level - b.level || a.namePt.localeCompare(b.namePt, 'pt-BR');

function optionOf(s: Spell): PreparedOptionVm {
  return {
    key: s.key,
    namePt: s.namePt,
    level: s.level,
    schoolPt: s.schoolNamePt,
    concentration: s.concentration,
  };
}

/** The reads and the write of "Preparar magias". `providedIn: 'root'`, imported only by the sheet and its openers. */
@Injectable({ providedIn: 'root' })
export class PreparedSpellsClient {
  private readonly transport = inject(CONNECT_TRANSPORT);
  private readonly characters = createClient(CharacterService, this.transport);
  private readonly content = createClient(ContentService, this.transport);
  private readonly casting = inject(CastingClient);
  private readonly combat = createClient(CombatService, this.transport);

  async load(campaignId: string, characterId: string): Promise<PreparedSheetVm> {
    const { character } = await this.characters.getCharacter({ campaignId, characterId });
    const sheet = character?.sheet?.content;
    const derived = character?.derived;
    if (!character || !derived || sheet?.case !== 'full') {
      throw new ConnectError('no full sheet', Code.NotFound);
    }
    const preparing = derived.spellcasting.filter((c) => c.preparedMax > 0);
    const { content } = await this.content.listContent({ campaignId, characterId });
    if (!content) {
      throw new ConnectError('no content', Code.Unavailable);
    }
    const book = new Set(sheet.value.knownSpellKeys);
    const held = new Set([...book, ...sheet.value.preparedSpellKeys]);
    const lists = await Promise.all(
      preparing.map((c) =>
        this.listFor({ campaignId, characterId }, c, sheet.value, content, book, held),
      ),
    );
    const stored = sheet.value.preparedSpellKeys;
    const sheetSpells = derived.spells.flatMap((cs) => (cs.spell ? [{ cs, spell: cs.spell }] : []));
    const always: AlwaysPreparedVm[] = sheetSpells
      .filter(({ cs, spell }) => cs.alwaysPrepared && spell.level > 0)
      .map(({ cs, spell }) => ({ ...optionOf(spell), sourcePt: cs.alwaysPreparedSourcePt }))
      .sort(byLevelAndName);
    const locked = new Set(always.map((a) => a.key));
    const options = new Map(lists.flat().map((s) => [s.key, optionOf(s)]));
    // A spell the sheet has prepared that no list offers any more still shows, so it can be taken out.
    for (const { spell } of sheetSpells) {
      if (spell.level > 0 && stored.includes(spell.key) && !options.has(spell.key)) {
        options.set(spell.key, optionOf(spell));
      }
    }
    const onlyBooks = preparing.length > 0 && preparing.every((c) => c.spellbook);
    return {
      characterName: character.name,
      canEdit: character.canEdit,
      classLine: derived.classes.map((c) => `${c.namePt} ${c.level}`).join(' / '),
      revision: character.revision,
      limit: preparing.reduce((n, c) => n + c.preparedMax, 0),
      counted: derived.preparedSpellsCounted,
      stored,
      options: [...options.values()].filter((o) => !locked.has(o.key)).sort(byLevelAndName),
      always,
      book: onlyBooks ? lists.reduce((n, l) => n + l.length, 0) : null,
    };
  }

  /** The spells one class that prepares offers. */
  private async listFor(
    ids: { readonly campaignId: string; readonly characterId: string },
    c: Spellcasting,
    sheet: FullSheet,
    content: Content,
    book: ReadonlySet<string>,
    held: ReadonlySet<string>,
  ): Promise<Spell[]> {
    // The level-up's own rule: a third caster's list is its subclass's, not the class's.
    const own = sheet.classes.find((cl) => cl.classKey === c.classKey);
    const subclassKey = own?.subclass.case === 'subclassKey' ? own.subclass.value : '';
    const third = content.subclasses.find((s) => s.key === subclassKey)?.spellcasting;
    const rule = preparableRuleOf(c, third, content, own?.level ?? 0);
    const list = preparableSpells(rule, content.spells, book, held);
    // Only the server knows a table subclass's expanded list; a book takes nothing from it.
    if (c.spellbook || !subclassKey.endsWith('@mesa') || rule.maxSpellLevel < 1) {
      return list;
    }
    const served = await this.listSpells(
      ids.campaignId,
      ids.characterId,
      third ? subclassKey : c.classKey,
      rule.maxSpellLevel,
    );
    return [...list, ...served.filter((s) => !s.archived || held.has(s.key))];
  }

  /** `ListSpells` for one of the character's lists, circles 1 to `maxLevel`, every page. */
  private async listSpells(
    campaignId: string,
    characterId: string,
    classKey: string,
    maxLevel: number,
  ): Promise<Spell[]> {
    const levels = Array.from({ length: maxLevel }, (_, i) => i + 1);
    const spells: Spell[] = [];
    let pageToken = '';
    do {
      const page = await this.content.listSpells({
        campaignId,
        characterId,
        classKey,
        levels,
        pageSize: LIST_PAGE,
        pageToken,
      });
      spells.push(...page.spells);
      pageToken = page.nextPageToken;
    } while (pageToken);
    return spells;
  }

  /** Replaces the prepared list at the revision the caller read. */
  async save(
    campaignId: string,
    characterId: string,
    keys: readonly string[],
    revision: number,
  ): Promise<void> {
    await this.characters.setPreparedSpells({
      campaignId,
      characterId,
      preparedSpellKeys: [...keys],
      revision,
    });
  }

  /** `Character.can_prepare_spells`: whether the caller may call `SetPreparedSpells` now. */
  async mayPrepare(campaignId: string, characterId: string): Promise<boolean> {
    const { character } = await this.characters.getCharacter({ campaignId, characterId });
    return character?.canPrepareSpells ?? false;
  }

  /**
   * The spell the character concentrates on, or ''. While it fights, the combatant holds the concentration, one started
   * in the combat too; otherwise the casts tell it. Outside a session there is none to tell, and a failed read tells none.
   * A concentration started in a combat is kept nowhere once the combat ends.
   */
  async concentrating(campaignId: string, characterId: string): Promise<string> {
    const fighting = await this.inCombat(campaignId, characterId);
    if (fighting !== null) {
      return fighting;
    }
    try {
      const { active } = await this.casting.list(campaignId, characterId);
      return (
        active.find(
          (c) =>
            c.casterId === characterId && c.concentrating && c.status === OutsideCastStatus.ACTIVE,
        )?.spellKey ?? ''
      );
    } catch {
      return '';
    }
  }

  /** Whether the character is in a combat not yet ended. */
  async fighting(campaignId: string, characterId: string): Promise<boolean> {
    return (await this.inCombat(campaignId, characterId)) !== null;
  }

  /** What the character's combatant concentrates on in a combat not yet ended; `null` when it is in none. */
  private async inCombat(campaignId: string, characterId: string): Promise<string | null> {
    try {
      const { encounter } = await this.combat.getEncounter({ campaignId });
      if (!encounter || encounter.status === EncounterStatus.ENDED) {
        return null;
      }
      const mine = encounter.combatants.find((c) => c.characterId === characterId);
      return mine ? mine.concentrationSpell : null;
    } catch {
      return null;
    }
  }

  async details(campaignId: string, spellKey: string): Promise<SpellDetailsVm> {
    const res = await this.content.getSpellDetails({ campaignId, spellKey });
    return spellDetailsFromGen(res.spell!);
  }
}
