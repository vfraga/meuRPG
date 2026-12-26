import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import type {
  LastingEffect,
  WeaponHitDamage,
} from '../../../gen/meurpg/play/v1/lasting_effects_pb';
import { conditionPhrases, damageChip, hitUntil, MARKED_HITS_PT } from '../content/hit-effect-read';
import {
  countsSpellAttacks,
  emptyHit,
  type HitDraft,
  type HitTriggerKey,
} from '../content/hit-effect-draft';
import { hoursText, upFirst } from '../format/text';
import { abilityName } from './ability-choice';
import { SECONDS_PER_ROUND } from './effects-text';

/**
 * The pending damage a spell adds to the caster's hits (#577), as the caster's player reads it: the card at the top of
 * "Ataques" and the line of "Seus efeitos". The server sends the numbers worked out for the slot (`LastingEffect.modifiers[].hit`,
 * only on the caster's own card); the damage words are the content editor's (`damageChip`), so the editor's preview and the card
 * are one text. Pure Portuguese, tested without a DOM. Another player never gets a `hit`, so nothing here is for them.
 */

/** One card of the caster's pending hit effects. */
export interface HitCardView {
  readonly key: string;
  /** "Sinal da Presa no Wight": the spell, and for a marked target the creature (or "no alvo marcado" when the app cannot tell who). */
  readonly title: string;
  /** The chip "Concentração" is drawn only for a concentration effect. */
  readonly concentration: boolean;
  /** "Cada golpe com arma no Wight: +1d6 do tipo da arma. 58 min restantes." */
  readonly line: string;
}

const TRIGGER_WORDS: Readonly<Record<string, string>> = {
  next_hit: 'no próximo golpe com arma',
  next_melee_hit: 'no próximo golpe corpo a corpo',
  each_hit: 'cada golpe com arma',
  marked_target: 'cada golpe com arma',
};

const SECONDS_PER_MINUTE = 60;

/** What a one-shot effect waits for, after the weapon attack that missed. */
const WAITING_FOR: Readonly<Record<string, string>> = {
  next_hit: 'o próximo golpe com arma que acertar',
  next_melee_hit: 'o próximo golpe corpo a corpo que acertar',
};

/** What the marked creature is called when the app cannot tell which one it is. */
const MARKED_FALLBACK = 'alvo marcado';

/** The weapon-hit modifier of an effect, as the caster's own card carries it; `undefined` for any other effect. */
export function hitOf(effect: LastingEffect): WeaponHitDamage | undefined {
  return effect.modifiers.find((m) => m.hit)?.hit;
}

/**
 * "58 min restantes", "1 h 52 min restantes", and under a minute "Restam 4 rodadas": the words of the server's Wild Shape
 * clock (`formTimeText`), so every effect timer reads alike.
 */
export function timeLeftText(seconds: number): string {
  if (seconds >= SECONDS_PER_MINUTE) {
    return `${hoursText(seconds)} restantes`;
  }
  const rounds = Math.floor(seconds / SECONDS_PER_ROUND);
  return rounds === 1 ? 'Resta 1 rodada' : `Restam ${rounds} rodadas`;
}

/** The hit as the content editor's draft holds it, so its damage and condition words are reused instead of written twice. */
function draftOf(hit: WeaponHitDamage): HitDraft {
  return {
    ...emptyHit(),
    enabled: true,
    trigger: hit.trigger as HitTriggerKey,
    dice: String(hit.dice),
    die: hit.die,
    perSlot: String(hit.perSlotDice),
    cap: String(hit.maxDice),
    damageType: hit.damageTypeKey,
    spellAttacks: hit.spellAttacks,
    saveAbility: hit.save,
    condition: hit.conditionKeys[0] ?? '',
    extraConditions: hit.conditionKeys.slice(1),
    conditionLasts: hit.conditionDuration === 'spell_end' ? 'spell_end' : 'next_turn',
  };
}

/** "teste de resistência de Constituição ou fica Cego até o fim do próximo turno dele"; empty with no test. */
function saveText(hit: WeaponHitDamage, d: HitDraft): string {
  if (hit.save === '') {
    return '';
  }
  const test = `teste de resistência de ${abilityName(hit.save, '')}`;
  const known = conditionPhrases(hit.conditionKeys);
  const names = known.length > 0 ? known : [...hit.conditionNamesPt];
  if (names.length === 0) {
    return test;
  }
  const list =
    names.length === 1 ? names[0] : `${names.slice(0, -1).join(', ')} e ${names[names.length - 1]}`;
  return `${test} ou fica ${list} ${hitUntil(d.conditionLasts)}`;
}

/** The time the effect has left, or empty when its clock says no end (a concentration with no count). */
function timeText(effect: LastingEffect): string {
  return effect.roundsLeft === undefined ? '' : timeLeftText(effect.roundsLeft * SECONDS_PER_ROUND);
}

/**
 * The creature a marked-target effect is on: the combatant `marked_combatant_id` names, as the viewer's combatant list has it.
 * Empty when the server sent no id (the creature is hidden from the viewer, or the effect marks nobody) or the creature is not
 * in the list: the line then says "no alvo marcado". The name is never guessed from the labels other creatures carry.
 */
export function markedNameOf(effect: LastingEffect, combatants: readonly Combatant[]): string {
  if (effect.markedCombatantId === '') {
    return '';
  }
  return combatants.find((c) => c.id === effect.markedCombatantId)?.label ?? '';
}

/**
 * The one sentence of the effect: "Cada golpe com arma no Wight: +1d6 do tipo da arma. 58 min restantes.", and "Cada golpe
 * com arma ou ataque de magia no Wight: +1d6 do tipo do ataque." when it counts on spell attacks.
 */
export function hitCardLine(effect: LastingEffect, markName: string): string {
  const hit = hitOf(effect);
  if (!hit) {
    return '';
  }
  const d = draftOf(hit);
  const nameOf = (key: string): string => (key === hit.damageTypeKey ? hit.damageTypePt : '');
  const trigger =
    hit.trigger === 'marked_target'
      ? `${countsSpellAttacks(d) ? MARKED_HITS_PT : TRIGGER_WORDS[hit.trigger]} no ${markName || MARKED_FALLBACK}`
      : (TRIGGER_WORDS[hit.trigger] ?? '');
  const save = saveText(hit, d);
  const time = timeText(effect);
  const damage = `${damageChip(d, nameOf)}${save ? `; ${save}` : ''}.`;
  return `${upFirst(trigger)}: ${damage}${time ? ` ${time}.` : ''}`;
}

/** The caster's pending hit effects: their own rows with a hit that no hit has spent yet, in the server's order. */
export function hitCards(own: Combatant, combatants: readonly Combatant[]): HitCardView[] {
  return own.effects
    .filter((e) => e.casterId === own.id && !e.spent && hitOf(e))
    .map((e) => {
      const isMark = hitOf(e)?.trigger === 'marked_target';
      const marked = isMark ? markedNameOf(e, combatants) : '';
      return {
        key: e.id,
        title: isMark ? `${e.sourceNamePt} no ${marked || MARKED_FALLBACK}` : e.sourceNamePt,
        concentration: e.concentration,
        line: hitCardLine(e, marked),
      };
    });
}

/**
 * After a miss: "Clarão na Lâmina continua esperando o próximo golpe com arma que acertar." for each of the caster's own
 * pending effects that a hit uses up (`next_hit`, `next_melee_hit`). An effect on every hit or on the marked creature waits for
 * nothing, so it has no line.
 */
export function waitingHitLines(own: Combatant): string[] {
  return own.effects
    .filter((e) => e.casterId === own.id && !e.spent)
    .flatMap((e) => {
      const waits = WAITING_FOR[hitOf(e)?.trigger ?? ''];
      return waits ? [`${e.sourceNamePt} continua esperando ${waits}.`] : [];
    });
}
