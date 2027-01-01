import type { Combatant, SpellZone } from '../../../gen/meurpg/play/v1/combat_pb';
import { targetOrder } from './attack-flow';
import { sided, targetSide } from './target-side';
import type { CastTargetRow, TargetRule } from './cast-flow';
import { isPlayer, playerWord } from './combat-view';
import { isCreature } from './creature-names';
import { sphereListSpec } from './sphere-move';
import { SPHERE_SPELL_KEY } from './sphere-spell';
import { healthWord } from './zone-members';
import type { Sentence, ZoneMoveListSpec } from './zone-move-list-spec';

/**
 * The caster's move of an area in a combat without a map (RN-37): there is no square to pick, so the sheet lists
 * combatants. What each spell asks and says is data here; a spell with no entry reads the general words.
 */

function newArea(names: readonly string[]): Sentence {
  const n = names.length;
  if (n === 0) {
    return { strong: 'Ninguém na nova área.', rest: '' };
  }
  return n === 1
    ? {
        strong: '1 criatura na nova área.',
        rest: 'Faz o teste na primeira vez que estiver ali num turno.',
      }
    : {
        strong: `${n} criaturas na nova área.`,
        rest: 'Fazem o teste na primeira vez que estiverem ali num turno.',
      };
}

const GENERAL: ZoneMoveListSpec = {
  pick: 'several',
  caption: 'Quem fica na nova área? Marque todos.',
  note: 'O mestre confere quem está na área.',
  button: () => 'Mover a zona',
  status: newArea,
};

const SPECS: Readonly<Record<string, ZoneMoveListSpec>> = {
  'spell:moonbeam': { ...GENERAL, button: () => 'Mover o raio' },
};

/** `ability` is the save's name in Portuguese, which the sphere's words carry. */
export function zoneMoveListSpec(spellKey: string, ability = ''): ZoneMoveListSpec {
  return spellKey === SPHERE_SPELL_KEY ? sphereListSpec(ability) : (SPECS[spellKey] ?? GENERAL);
}

export interface ZoneMoveList {
  readonly rows: readonly CastTargetRow[];
  readonly rule: TargetRule;
  /** Marked when the sheet opens. */
  readonly start: readonly string[];
}

/** Who moves: the caster's player, the master acting for the caster ("Agir por"), or the master on his own. */
export type ZoneMover = 'player' | 'actFor' | 'master';

const row = (id: string, label: string, sub: string, blocked = ''): CastTargetRow => ({
  id,
  label,
  sub,
  blocked,
  cover: '',
  coverMark: null,
});

/**
 * The standing combatants whoever moves the area sees, the other side of the caster first. A player's encounter already carries
 * only those; the master acting for a player's character leaves the hidden ones out, as the server refuses them.
 */
export function zoneMoveList(
  zone: SpellZone,
  combatants: readonly Combatant[],
  mover: ZoneMover,
  spec = zoneMoveListSpec(zone.spellKey),
): ZoneMoveList {
  const owner = combatants.find((c) => c.id === zone.ownerCombatantId);
  const playerEyes = mover === 'actFor' && !!owner && isPlayer(owner);
  const listed = targetOrder(combatants, zone.ownerCombatantId, true, true).filter(
    (c) => !(playerEyes && c.hidden && c.id !== owner?.id),
  );
  const spared = new Set(zone.sparedIds ?? []);
  const rows = listed.map((c) =>
    row(
      c.id,
      mover === 'player' && c.id === zone.ownerCombatantId ? `${c.label} (você)` : c.label,
      isPlayer(c) && !isCreature(c) ? playerWord(c) : healthWord(c),
      spared.has(c.id) ? 'A magia poupa este lado.' : '',
    ),
  );
  const none = spec.none ? [row('', spec.none.label, spec.none.sub)] : [];
  const inside = rows.filter((r) => !r.blocked && zone.occupantIds.includes(r.id)).map((r) => r.id);
  const ids = rows.map((r) => r.id);
  const side = targetSide(combatants, zone.ownerCombatantId, ids, mover !== 'player', true);
  return {
    rows: [...none, ...sided(rows, side)],
    rule:
      spec.pick === 'one'
        ? { kind: 'single', max: 1, min: 0 }
        : { kind: 'multi', max: rows.length, min: 0 },
    start: spec.pick === 'one' ? (spec.none ? [''] : []) : inside,
  };
}
