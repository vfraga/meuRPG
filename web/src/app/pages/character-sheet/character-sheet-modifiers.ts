import type { AttunementEntryVm } from '../../core/characters/attunement';
import type {
  AttackVm,
  FullSheetVm,
  HintVm,
  ItemModifierLineVm,
  ItemModifierVm,
} from './character-sheet.types';

const TARGET_WORDS: Readonly<Record<string, string>> = {
  ac: 'na CA',
  'save.all': 'nos testes de resistência',
  initiative: 'na iniciativa',
  'skill.all': 'nas perícias',
  spell_attack: 'no ataque de magia',
};

const isWeaponTarget = (t: string) => t.startsWith('attack:') || t.startsWith('damage:');

/** Where the line's numbers are added; empty for a target the app has no word for. */
function targetWords(targets: readonly string[]): string {
  if (!targets.every(isWeaponTarget)) {
    return TARGET_WORDS[targets[0]] ?? '';
  }
  const attack = targets.some((t) => t.startsWith('attack:'));
  const damage = targets.some((t) => t.startsWith('damage:'));
  if (attack && damage) {
    return 'no ataque e no dano';
  }
  return attack ? 'no ataque' : 'no dano';
}

/** "Arco longo", "Arco longo e Arco curto", "A, B e C". */
function joinNames(names: readonly string[]): string {
  const last = names.at(-1) ?? '';
  return names.length > 1 ? `${names.slice(0, -1).join(', ')} e ${last}` : last;
}

/**
 * The words of a line's targets. A weapon's number that comes from anything but the weapon itself (the Bracers of
 * Archery on each bow) says which weapons of the attacks it is added to: alone, "no dano" would read as any weapon.
 */
function lineTarget(
  sourceKey: string,
  targets: readonly string[],
  attacks: readonly Pick<AttackVm, 'key' | 'namePt'>[],
): string {
  const words = targetWords(targets);
  if (!targets.every(isWeaponTarget)) {
    return words;
  }
  const keys = new Set(targets.map((t) => t.slice(t.indexOf(':') + 1)));
  keys.delete(sourceKey);
  const names = Array.from(keys, (k) => attacks.find((a) => a.key === k)?.namePt ?? '').filter(
    Boolean,
  );
  return names.length > 0 ? `${words} com ${joinNames([...new Set(names)])}` : words;
}

/**
 * One line per source and number, in the order of the server's entries: the bonus, the name and where it is added.
 * A weapon's attack and damage share one line. A copy that does not count keeps its own line, apart from the one that
 * does.
 */
export function itemModifierLines(
  modifiers: readonly ItemModifierVm[],
  attacks: readonly Pick<AttackVm, 'key' | 'namePt'>[] = [],
): ItemModifierLineVm[] {
  const lines = new Map<string, ItemModifierVm[]>();
  for (const m of modifiers) {
    const number = isWeaponTarget(m.target) ? 'weapon' : m.target;
    const id = JSON.stringify([m.sourceKey, number, m.value, m.counts, m.reasonPt]);
    lines.set(id, [...(lines.get(id) ?? []), m]);
  }
  return Array.from(lines, ([id, own]) => ({
    id,
    sourceKey: own[0].sourceKey,
    value: own[0].value,
    namePt: own[0].sourceNamePt,
    targetPt: lineTarget(
      own[0].sourceKey,
      own.map((m) => m.target),
      attacks,
    ),
    counts: own[0].counts,
    reasonPt: own[0].reasonPt,
  }));
}

/** An acronym ("CA", "PV") keeps its capitals; any other first letter goes lower-case after the item's name. */
function lowerFirst(text: string): string {
  return /^\p{Lu}{2}/u.test(text) ? text : text.charAt(0).toLowerCase() + text.slice(1);
}

/**
 * A reminder's words, with the name of the magic item of the sheet it comes from ("Botas élficas: vantagem…"). Any
 * other source, and an item the sheet no longer lists, shows the server's text alone.
 */
export function hintText(hint: HintVm, items: readonly AttunementEntryVm[]): string {
  const item = items.find((e) => e.kind === 'magic' && e.key === hint.sourceKey);
  return item?.namePt ? `${item.namePt}: ${lowerFirst(hint.text)}` : hint.text;
}

/** The source of the server's hint that says the idle shield adds nothing (it is also the key of the shield's own modifier). */
export const SHIELD_SOURCE = 'equipment:shield';

type ShieldReasonSheet = Pick<FullSheetVm, 'shieldIdle' | 'gear' | 'itemModifiers'>;

/** The combat column's note says why the shield is idle when the shield has no bonus line of its own to say it. */
export function shieldNoteShown(sheet: ShieldReasonSheet): boolean {
  return sheet.shieldIdle && !sheet.gear.some((g) => g.kind === 'shield' && g.bonus);
}

/** The combat column says why the shield is idle, in its note or in the shield's line: "Lembretes" then leaves the server's hint out. */
export function shieldReasonShown(sheet: ShieldReasonSheet): boolean {
  return (
    shieldNoteShown(sheet) ||
    (sheet.shieldIdle &&
      itemModifierLines(sheet.itemModifiers).some(
        (l) => l.sourceKey === SHIELD_SOURCE && !l.counts && l.reasonPt !== '',
      ))
  );
}
