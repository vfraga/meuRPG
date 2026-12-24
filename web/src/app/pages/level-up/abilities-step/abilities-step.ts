import { Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { LevelUpRefusalReason } from '../../../../gen/meurpg/characters/v1/characters_pb';
import { Ability, type DerivedAbility } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { ABILITY_LABELS, formatModifier } from '../../../core/characters/character-labels';
import { ABILITY_KEYS, type AbilityKey } from '../../../core/characters/characters.types';
import { FeatPicker } from '../../../shared/feat-picker/feat-picker';
import { itemHoldsWords } from '../../../core/levelup/levelup-summary-rows';
import { ChangeRowsList } from '../change-rows/change-rows';
import { LevelUpSession } from '../level-up-session';
import { SwapPicker } from '../swap-picker/swap-picker';

const WIRE: Record<AbilityKey, Ability> = {
  str: Ability.STRENGTH,
  dex: Ability.DEXTERITY,
  con: Ability.CONSTITUTION,
  int: Ability.INTELLIGENCE,
  wis: Ability.WISDOM,
  cha: Ability.CHARISMA,
};

/** What the Habilidades step lists about one ability. */
interface AbilityRow {
  readonly key: AbilityKey;
  readonly label: string;
  /** The character's own score: "18", or "18 → 20" once it is picked. */
  readonly score: string;
  /** What the sheet shows, for an ability a worn item gives a score to ("na ficha continua 19, com o item"), empty otherwise. */
  readonly item: string;
  /** "modificador +4 → +5" for a picked one, empty otherwise. */
  readonly modifier: string;
  readonly picked: boolean;
  /** The server's reason the increase cannot raise it, empty when it can. */
  readonly why: string;
}

/** One ability's row, from the sheet before the level and the preview of it after. */
function abilityRow(
  key: AbilityKey,
  picked: boolean,
  was: DerivedAbility | undefined,
  now: DerivedAbility | undefined,
  why: string,
): AbilityRow {
  const row = { key, label: ABILITY_LABELS[key], picked, modifier: '', item: '', why };
  if (!was || !now) {
    return { ...row, score: String(was?.ownScore ?? 0) };
  }
  const moved = picked && now.ownScore !== was.ownScore;
  const score = moved ? `${was.ownScore} → ${now.ownScore}` : String(was.ownScore);
  if (picked && now.score !== was.score) {
    return {
      ...row,
      score,
      item: now.itemScore ? `na ficha, ${was.score} → ${now.score}` : '',
      modifier: `modificador ${formatModifier(was.modifier)} → ${formatModifier(now.modifier)}`,
    };
  }
  const covered = was.itemScore > 0 && (moved || was.itemScore > was.ownScore);
  return { ...row, score, item: covered ? itemHoldsWords(was.score) : '' };
}

/** The changes the step shows under "O que muda com ...": what an ability moves, not the level's own. */
const ABILITY_DERIVED = /^(dc|attack|prepared|armor|initiative|save-|skills-|passive-)/;

/**
 * Step "Habilidades" of the guided level-up (MR-040, E8-15): the SRD's Ability Score
 * Improvement, "+2 em uma habilidade" or "+1 em duas", no own score above 20 (or the limit of a
 * feature that raises it), with the score before → after of the picked ones and "O que muda com
 * Inteligência 20", read from the preview (the browser computes no modifier). When the table
 * allows feats (MR-025) the server lists them and the step offers "Aumentar habilidades" or "Um
 * talento" (`app-feat-picker`); with no feats listed it is the increase alone.
 */
@Component({
  selector: 'app-abilities-step',
  imports: [ChangeRowsList, FeatPicker, MatIconModule, SwapPicker],
  templateUrl: './abilities-step.html',
  styleUrl: './abilities-step.scss',
})
export class AbilitiesStep {
  readonly s = input.required<LevelUpSession>();

  protected readonly missing = computed(() => this.s().draft.missingIn('abilities').length > 0);
  protected readonly one = computed(() => this.s().draft.abilityMode() === 'one');

  protected readonly hasFeats = computed(() => this.s().draft.hasFeats());
  protected readonly taking = computed(() => this.s().draft.taking());
  protected readonly nameOf = computed(() => {
    const names = this.s().draft.names();
    return (key: string) => names.get(key) ?? key.replace(/^[a-z-]+:/, '');
  });

  protected readonly rows = computed<AbilityRow[]>(() => {
    const s = this.s();
    const d = s.draft;
    const picked = d.pickedKeys();
    const after = s.after();
    return ABILITY_KEYS.map((key) =>
      abilityRow(
        key,
        picked.includes(key),
        s.before.abilities.find((a) => a.ability === WIRE[key]),
        after.abilities.find((a) => a.ability === WIRE[key]),
        d.blockedAbilities.get(key) ?? '',
      ),
    );
  });

  /** A tap on a row that is off changes nothing: the browser gives its state back. */
  protected refuse(event: Event, row: AbilityRow): void {
    if (row.why) {
      event.preventDefault();
    }
  }

  /** "Inteligência 20", or "Inteligência 19 e Sabedoria 14": the abilities picked, as they will be. */
  protected readonly title = computed(() => {
    const s = this.s();
    const names = s.draft.pickedKeys().map((key) => {
      const now = s.after().abilities.find((a) => a.ability === WIRE[key]);
      return `${ABILITY_LABELS[key]} ${now?.ownScore ?? ''}`;
    });
    return names.length === 0
      ? ''
      : new Intl.ListFormat('pt-BR', { type: 'conjunction' }).format(names);
  });

  /**
   * "com o item, Força continua 19": the pick raises own scores a worn item still covers, so the sheet keeps its
   * numbers; empty when any picked ability moves on the sheet, or the server has not answered for it yet.
   */
  private readonly coveredByItem = computed(() => {
    const s = this.s();
    const covered = s.draft.pickedKeys().map((key) => {
      const was = s.before.abilities.find((a) => a.ability === WIRE[key]);
      const now = s.after().abilities.find((a) => a.ability === WIRE[key]);
      return was && now?.itemScore && now.ownScore !== was.ownScore && now.score === was.score
        ? `${ABILITY_LABELS[key]} continua ${now.score}`
        : '';
    });
    if (covered.length === 0 || covered.includes('')) {
      return '';
    }
    const list = new Intl.ListFormat('pt-BR', { type: 'conjunction' }).format(covered);
    return `com ${covered.length === 1 ? 'o item' : 'os itens'}, ${list}`;
  });

  /** The "O que muda" panel when there is nothing to show. */
  protected readonly noChange = computed(() => {
    const d = this.s().draft;
    const held = this.coveredByItem();
    if (held) {
      // A feat may change more than the abilities, so it says only what the item holds.
      return d.taking()
        ? `${held.charAt(0).toUpperCase()}${held.slice(1)}.`
        : `Nada muda na ficha por enquanto: ${held}.`;
    }
    if (!d.taking()) {
      return 'Escolha uma habilidade para ver o que muda.';
    }
    const feat = d.feat();
    if (!feat) {
      return 'Escolha um talento para ver o que muda.';
    }
    return feat.increase
      ? 'Escolha as habilidades para ver o que muda.'
      : 'Este talento não muda habilidades.';
  });
  protected readonly changes = computed(() =>
    this.s()
      .rows()
      .filter((r) => ABILITY_DERIVED.test(r.key)),
  );
  /** The server says the pick would take the own score past its limit (20, or a feature's): the rule is its, the page only shows it. */
  protected readonly aboveTwenty = computed(() => {
    const p = this.s().preview.state();
    return !p.loading && p.refusal?.reason === LevelUpRefusalReason.ABILITY_ABOVE_20;
  });
  protected readonly constitutionPicked = computed(() =>
    this.s().draft.pickedKeys().includes('con'),
  );
}
